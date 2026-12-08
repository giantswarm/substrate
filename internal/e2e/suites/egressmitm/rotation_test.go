// Copyright 2026 The Agent Substrate Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package egressmitm

import (
	"context"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/internal/e2e"
	"go.ate.dev/substrate/internal/localca"
	"go.ate.dev/substrate/internal/resources"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// signerWait bounds the gateway switching to the CA the pool signs with: it
// reads tls.crt and tls.key from a Secret volume kubelet refreshes on its own
// schedule.
const signerWait = 4 * time.Minute

// TestEgressMITMCARotation rotates the egress MITM CA from the CA the gateway
// signs with to a new one, the way an operator does with `kubectl-ate admin
// add-ca`, `activate-ca` and `retire-ca`, while actors keep making HTTPS
// requests through the gateway, and requires that none of them fails.
//
// The actors cover every way an actor holds its trust anchors:
//
//   - a long-running actor fetching throughout, alternately trusting only the
//     root the pool had before the rotation ("old root only", the anchors a
//     process loaded once and never reloads) and the re-read projected bundle;
//   - an actor suspended before the rotation that resumes after the gateway
//     switched, still trusting only the old root: its snapshot restores the old
//     anchors;
//   - new actors started in every phase, the last one after the old root was
//     retired, whose projected bundle must no longer carry it.
//
// The old-root-only fetches keep working after the switch only because the new
// CA is cross-certified by the old one (localca.ConcretePool.AddCA) and the
// gateway presents that certificate: a rotation that relied on actors reloading
// their anchors would fail them the moment the gateway switched. The gateway
// must reload tls.crt and tls.key as one pair; one that reloads them as two
// events mints leaves under a mismatched key in between, and fails this test.
//
// It rotates the cluster-wide pool and leaves it rotated, so it runs only where
// nothing else uses the pool concurrently: CI runs it as its own step per
// sandbox class, after the parallel suites. Locally, against an install with
// the MITM egress gateway (see TestActorEgressMITMTrust):
//
//	hack/setup-e2e-egress-tls-kind.sh
//	E2E_EGRESS_MITM_ROTATION=1 hack/run-e2e-kind.sh ./internal/e2e/suites/egressmitm -run '^TestEgressMITMCARotation$' -timeout 20m -v -args --no-color
func TestEgressMITMCARotation(t *testing.T) {
	if os.Getenv("E2E_EGRESS_MITM_ROTATION") == "" {
		t.Skip("rotates the cluster-wide egress MITM CA: needs E2E_EGRESS_MITM_ROTATION=1, with no other suite running")
	}
	if _, err := e2e.CheckEnv("KO_DOCKER_REPO"); err != nil {
		t.Fatalf("CheckEnv failed: %v", err)
	}
	ctx := t.Context()
	clients := e2e.GetClients()

	e2e.EnsureEgressTrustBundle(t, ctx, clients)
	origin := e2e.DeployServerPod(t, ctx, originSpec("rotation-origin"))
	probeNamespace, _ = e2e.DeployProbe(t, "egressrotation", e2e.WithTrustBundle())
	rc, err := e2e.NewRouterClient(t, ctx)
	require.NoError(t, err, "NewRouterClient")
	defer rc.Close()

	r := &rotation{t: t, ctx: ctx, clients: clients, rc: rc, origin: origin, url: "https://" + origin.SvcName() + "/healthz", sent: map[string]int{}}

	oldCA, err := e2e.EgressTrustPool(t, ctx, clients).SigningCA()
	require.NoError(t, err, "the egress CA pool has no signing CA")
	r.oldRoot = rootPEM(oldCA)
	r.phase.Store("before the rotation")

	const longRunning, suspended = "long-running", "suspended"
	for _, id := range []string{longRunning, suspended} {
		r.startActor(id)
	}
	// Anchor on the pool's signing CA only once the gateway serves it: an
	// earlier rotation's switch may still be propagating to it.
	r.waitForSigner(longRunning, oldCA)
	for _, id := range []string{longRunning, suspended} {
		r.expectFetch(id, "old root only", oldCA)
	}
	_, err = clients.SubstrateAPI.SuspendActor(ctx, &ateapi.SuspendActorRequest{Actor: r.ref(suspended)})
	require.NoError(t, err, "SuspendActor %q", suspended)
	waitForActorState(t, ctx, clients, probeNamespace, suspended, ateapi.ActorState_ACTOR_STATE_SUSPENDED)

	stop := r.startTraffic(longRunning)
	defer stop()

	// add-ca: the new CA is trusted from now on, cross-certified by the old
	// one, but does not sign.
	keyType, err := oldCA.KeyType()
	require.NoError(t, err, "CA %q", oldCA.ID)
	newID := fmt.Sprintf("e2e-ca-rotation-%d", time.Now().Unix())
	var newCA *localca.CA
	e2e.UpdateEgressTrustPool(t, ctx, clients, func(p *localca.ConcretePool) error {
		var err error
		newCA, err = p.AddCA(newID, keyType, 365*24*time.Hour)
		return err
	})
	require.NotNil(t, newCA.CrossCertificate, "AddCA did not cross-certify CA %q under the signing CA", newID)
	r.phase.Store("CA added")
	r.newActor(oldCA)

	// activate-ca: the gateway switches once kubelet refreshes its Secret
	// volume.
	e2e.UpdateEgressTrustPool(t, ctx, clients, func(p *localca.ConcretePool) error {
		_, err := p.Activate(newID, time.Now())
		return err
	})
	r.phase.Store("CA activated")
	r.waitForSigner(longRunning, newCA)
	r.phase.Store("gateway signs with the new CA")

	// The overlap: leaves signed by the new CA verify for anchors that hold
	// only the old root, through the cross-certificate the gateway presents.
	r.expectFetch(longRunning, "old root only", newCA)
	_, err = e2e.ResumeActorAwaitCapacity(t, ctx, clients, &ateapi.ResumeActorRequest{Actor: r.ref(suspended)})
	require.NoError(t, err, "ResumeActor %q", suspended)
	waitForActorState(t, ctx, clients, probeNamespace, suspended, ateapi.ActorState_ACTOR_STATE_RUNNING)
	r.expectFetch(suspended, "old root only", newCA)
	r.expectFetch(suspended, "bundle", newCA)
	r.newActor(newCA)

	// retire-ca, without the minimum signing age the command defaults to: the
	// gateway under test starts a fresh leaf cache with every CA it loads, so
	// none of its leaves chains to the old CA any more.
	e2e.UpdateEgressTrustPool(t, ctx, clients, func(p *localca.ConcretePool) error {
		return p.Retire(oldCA.ID, time.Now(), 0)
	})
	r.phase.Store("old CA retired")
	require.Nil(t, e2e.EgressTrustPool(t, ctx, clients).CA(oldCA.ID), "CA %q is still in the pool", oldCA.ID)
	r.expectRetiredNotTrusted(oldCA, newCA)
	r.expectFetch(longRunning, "bundle", newCA)
	r.expectFetch(suspended, "bundle", newCA)

	stop()
	sent, failures := r.results()
	total := 0
	for _, n := range sent {
		total += n
	}
	if total == 0 {
		t.Errorf("the long-running actor made no fetch during the rotation; the traffic did not run")
	}
	for i, f := range failures {
		if i == 10 {
			t.Errorf("... %d more failures", len(failures)-i)
			break
		}
		t.Error(f)
	}
	t.Logf("rotation from CA %q to %q: fetches by the long-running actor per phase %v, %d new actors, %d failures", oldCA.ID, newID, sent, r.newActors, len(failures))
}

// rotation drives the actors of TestEgressMITMCARotation.
type rotation struct {
	t       *testing.T
	ctx     context.Context
	clients *e2e.Clients
	rc      *e2e.RouterClient
	origin  e2e.Server
	url     string
	// oldRoot is the PEM of the root the pool signed with before the rotation.
	oldRoot string

	// phase names the rotation step in progress, for failure messages.
	phase     atomic.Value
	newActors int

	mu       sync.Mutex
	sent     map[string]int
	failures []string
}

func (r *rotation) ref(id string) *ateapi.ObjectRef {
	return &ateapi.ObjectRef{Atespace: probeNamespace, Name: id}
}

func rootPEM(ca *localca.CA) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.RootCertificate.Raw}))
}

func keyID(ca *localca.CA) string { return hex.EncodeToString(ca.RootCertificate.SubjectKeyId) }

// startActor creates actor id, allowing HTTPS to the origin only, resumes it
// and waits for it to run. Actor records outlive the fixture namespace, so a
// leftover of an earlier run is removed first.
func (r *rotation) startActor(id string) {
	r.t.Helper()
	ref := r.ref(id)
	api := r.clients.SubstrateAPI
	_, _ = api.SuspendActor(r.ctx, &ateapi.SuspendActorRequest{Actor: ref})
	_, _ = api.DeleteActor(r.ctx, &ateapi.DeleteActorRequest{Actor: ref})
	_, err := api.CreateActor(r.ctx, &ateapi.CreateActorRequest{Actor: &ateapi.Actor{
		Metadata:      &ateapi.ResourceMetadata{Atespace: probeNamespace, Name: id},
		ActorTemplate: &ateapi.ObjectRef{Atespace: probeNamespace, Name: probeTemplate},
	}})
	require.NoError(r.t, err, "CreateActor %q", id)
	r.t.Cleanup(func() {
		ctx := context.Background()
		_, _ = api.SuspendActor(ctx, &ateapi.SuspendActorRequest{Actor: ref})
		if _, err := api.DeleteActor(ctx, &ateapi.DeleteActorRequest{Actor: ref}); err != nil && status.Code(err) != codes.NotFound {
			r.t.Logf("cleanup: DeleteActor %q failed, actor leaked (remove with: kubectl ate delete actor %s -a %s): %v", id, id, probeNamespace, err)
		}
	})
	e2e.EnsureEgressPolicy(r.t, r.ctx, r.clients, ref, e2e.EgressAllowHTTPS(r.origin.SvcName()))
	_, err = e2e.ResumeActorAwaitCapacity(r.t, r.ctx, r.clients, &ateapi.ResumeActorRequest{Actor: ref})
	require.NoError(r.t, err, "ResumeActor %q", id)
	waitForActorState(r.t, r.ctx, r.clients, probeNamespace, id, ateapi.ActorState_ACTOR_STATE_RUNNING)
}

// fetch asks actor id to fetch the origin. roots is "bundle" for the projected
// bundle, or "old root only" for the root the pool signed with before the
// rotation. Unlike probeFetch it never fails the test, so the traffic goroutine
// can use it.
func (r *rotation) fetch(ctx context.Context, id, roots string) (fetchResponse, error) {
	// The actor dials the origin by address: the gateway resolves the name.
	path := "/fetch?url=" + url.QueryEscape(r.url) + "&dial=" + url.QueryEscape(r.origin.TLSAddress())
	if roots == "old root only" {
		path += "&roots=pem&ca=" + url.QueryEscape(r.oldRoot)
	} else {
		path += "&roots=bundle"
	}
	resp, err := r.rc.Get(ctx, resources.ActorRef{Atespace: probeNamespace, Name: id}, path)
	if err != nil {
		return fetchResponse{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fetchResponse{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return fetchResponse{}, fmt.Errorf("router answered %d: %q", resp.StatusCode, body)
	}
	var out fetchResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return fetchResponse{}, fmt.Errorf("decoding %q: %w", body, err)
	}
	return out, nil
}

// check records a fetch that did not return 200 as a failure.
func (r *rotation) check(id, roots string, out fetchResponse, err error) bool {
	if err == nil && out.Error == "" && out.Status == "200" {
		return true
	}
	msg := fmt.Sprintf("%s: actor %s, anchors %s: ", r.phase.Load(), id, roots)
	switch {
	case err != nil:
		msg += err.Error()
	case out.Error != "":
		msg += out.Error
	default:
		msg += "status " + out.Status
	}
	msg = time.Now().UTC().Format(time.TimeOnly) + " " + msg
	r.mu.Lock()
	r.failures = append(r.failures, msg)
	r.mu.Unlock()
	// Logged at once as well: a later fatal step must not hide it.
	r.t.Log("fetch failed: " + msg)
	return false
}

// expectFetch fetches through actor id and requires a leaf signed by signer.
func (r *rotation) expectFetch(id, roots string, signer *localca.CA) {
	r.t.Helper()
	out, err := r.fetch(r.ctx, id, roots)
	if r.check(id, roots, out, err) && out.LeafAuthorityKeyID != keyID(signer) {
		r.t.Errorf("%s: actor %s, anchors %s: served a leaf signed by key %s, want CA %q's %s", r.phase.Load(), id, roots, out.LeafAuthorityKeyID, signer.ID, keyID(signer))
	}
}

// newActor starts an actor, fetches through it with both anchor sets,
// requiring leaves signed by signer, and suspends it again to free its worker.
func (r *rotation) newActor(signer *localca.CA) {
	r.t.Helper()
	r.newActors++
	id := fmt.Sprintf("new-%d", r.newActors)
	r.startActor(id)
	r.expectFetch(id, "old root only", signer)
	r.expectFetch(id, "bundle", signer)
	_, _ = r.clients.SubstrateAPI.SuspendActor(r.ctx, &ateapi.SuspendActorRequest{Actor: r.ref(id)})
}

// expectRetiredNotTrusted starts an actor after the retirement and requires
// that the bundle projected into it holds the new root and no longer the old
// one, and that it fetches through the gateway with that bundle.
func (r *rotation) expectRetiredNotTrusted(oldCA, newCA *localca.CA) {
	r.t.Helper()
	r.newActors++
	id := fmt.Sprintf("new-%d", r.newActors)
	r.startActor(id)
	bundle := probeTrust(r.t, r.ctx, r.rc, id)
	require.True(r.t, bundleHolds(r.t, bundle, newCA.RootCertificate), "the bundle projected after the retirement lacks the new root %q", newCA.ID)
	require.False(r.t, bundleHolds(r.t, bundle, oldCA.RootCertificate), "the bundle projected after the retirement still trusts the retired root %q", oldCA.ID)
	r.expectFetch(id, "bundle", newCA)
	_, _ = r.clients.SubstrateAPI.SuspendActor(r.ctx, &ateapi.SuspendActorRequest{Actor: r.ref(id)})
}

// bundleHolds reports whether bundle has cert.
func bundleHolds(t *testing.T, bundle string, cert *x509.Certificate) bool {
	t.Helper()
	for rest := []byte(bundle); ; {
		var block *pem.Block
		if block, rest = pem.Decode(rest); block == nil {
			return false
		}
		if block.Type == "CERTIFICATE" && slices.Equal(block.Bytes, cert.Raw) {
			return true
		}
	}
}

// waitForSigner waits until the leaf the gateway serves to actor id is signed
// by want.
func (r *rotation) waitForSigner(id string, want *localca.CA) {
	r.t.Helper()
	deadline := time.Now().Add(signerWait)
	for {
		var got string
		out, err := r.fetch(r.ctx, id, "bundle")
		switch {
		case err != nil:
			r.t.Logf("%s: waiting for CA %q through actor %s: %v", r.phase.Load(), want.ID, id, err)
		case out.Error != "":
			r.t.Logf("%s: waiting for CA %q through actor %s: %s", r.phase.Load(), want.ID, id, out.Error)
		default:
			got = out.LeafAuthorityKeyID
		}
		if got == keyID(want) {
			return
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("%s: the gateway still serves leaves signed by key %q after %s, want CA %q's %s", r.phase.Load(), got, signerWait, want.ID, keyID(want))
		}
		time.Sleep(2 * time.Second)
	}
}

// startTraffic fetches through actor id, alternately with the old root only
// and the re-read bundle, until the returned function is called.
func (r *rotation) startTraffic(id string) (stop func()) {
	ctx, cancel := context.WithCancel(r.ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; ctx.Err() == nil; i++ {
			roots := "old root only"
			if i%2 == 1 {
				roots = "bundle"
			}
			out, err := r.fetch(ctx, id, roots)
			if ctx.Err() != nil {
				return
			}
			if r.check(id, roots, out, err) {
				r.mu.Lock()
				r.sent[r.phase.Load().(string)]++
				r.mu.Unlock()
			}
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			cancel()
			<-done
		})
	}
}

func (r *rotation) results() (map[string]int, []string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return maps.Clone(r.sent), slices.Clone(r.failures)
}
