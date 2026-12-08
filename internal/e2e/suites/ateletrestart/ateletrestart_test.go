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

// Package ateletrestart restarts the atelet on a running actor's node and
// requires the next suspend to return within the budget a client gives a
// suspend after a turn, and the snapshot it captured to reach durable storage
// through the new atelet. A routine DaemonSet roll (a release, an image cache
// change) restarts every atelet while actors keep running on their workers, so
// the first suspend on each node after it must behave like any other.
//
// It deletes the atelet pod of the node, so it runs only where no other suite
// uses that atelet concurrently: CI runs it as its own step. Locally:
//
//	E2E_ATELET_RESTART=1 hack/run-e2e-kind.sh ./internal/e2e/suites/ateletrestart -v -args --no-color
package ateletrestart

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/internal/e2e"
	"go.ate.dev/substrate/internal/portforward"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/types"
)

// suspendBudget is the deadline a client puts on a suspend after a turn
// (kagent's quiesce). A suspend that outlives it leaves the client without
// the snapshot it just wrote.
const suspendBudget = 30 * time.Second

// ateletReadyTimeout bounds the DaemonSet replacing the deleted atelet pod.
const ateletReadyTimeout = 3 * time.Minute

// durableTimeout bounds the background upload of the snapshot the suspend
// captured. The e2e install shortens atelet's snapshot delays.
const durableTimeout = 2 * time.Minute

func TestFirstSuspendAfterAteletRestart(t *testing.T) {
	if os.Getenv("E2E_ATELET_RESTART") == "" {
		t.Skip("restarts the atelet of the actor's node: needs E2E_ATELET_RESTART=1, with no other suite running")
	}
	ctx := t.Context()
	clients := e2e.GetClients()

	atespace, template := e2e.DeployProbe(t, "ateletrestart")
	ref := &ateapi.ObjectRef{Atespace: atespace, Name: "restart"}
	_, err := clients.SubstrateAPI.CreateActor(ctx, &ateapi.CreateActorRequest{Actor: &ateapi.Actor{
		Metadata:      &ateapi.ResourceMetadata{Atespace: atespace, Name: ref.GetName()},
		ActorTemplate: e2e.TemplateRef(template),
	}})
	require.NoError(t, err, "CreateActor")
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		_, _ = clients.SubstrateAPI.SuspendActor(cleanupCtx, &ateapi.SuspendActorRequest{Actor: ref})
		if _, err := clients.SubstrateAPI.DeleteActor(cleanupCtx, &ateapi.DeleteActorRequest{Actor: ref}); err != nil && status.Code(err) != codes.NotFound {
			t.Logf("cleanup: DeleteActor %s/%s: %v", atespace, ref.GetName(), err)
		}
	})

	// Two rounds: the second resumes from the snapshot the first round's
	// suspend wrote, so that snapshot is proven usable, and the restart is
	// proven on an actor restored by the new atelet as well.
	for round := 1; round <= 2; round++ {
		running := resumeRunning(t, clients, ref)
		node := running.GetStatus().GetWorkerAssignment().GetNodeName()
		require.NotEmpty(t, node, "round %d: running actor has no worker node: %v", round, running.GetStatus())
		restartAtelet(t, clients, node)

		suspendCtx, cancel := context.WithTimeout(ctx, suspendBudget)
		start := time.Now()
		suspended, err := clients.SubstrateAPI.SuspendActor(suspendCtx, &ateapi.SuspendActorRequest{
			Actor:   ref,
			Options: &ateapi.SuspendOptions{Mode: ateapi.DurabilityMode_DURABILITY_MODE_ASYNCHRONOUS},
		})
		elapsed := time.Since(start)
		cancel()
		require.NoError(t, err, "round %d: first suspend after the atelet restart on %s failed after %v", round, node, elapsed)
		require.Equal(t, ateapi.ActorState_ACTOR_STATE_SUSPENDED, suspended.GetActor().GetStatus().GetState(), "round %d: suspend state", round)
		snap := latestActorSnapshot(suspended.GetActor())
		require.NotNil(t, snap, "round %d: suspend returned no actor snapshot: %v", round, suspended.GetActor().GetStatus())
		t.Logf("round %d: first suspend after the atelet restart on %s captured generation %d in %v (durable state %v)",
			round, node, snap.GetGeneration(), elapsed, snap.GetDurableSnapshot().GetState())

		awaitDurable(t, clients, ref, snap.GetGeneration())
		t.Logf("round %d: generation %d reached durable storage", round, snap.GetGeneration())
	}
}

// latestActorSnapshot returns the actor's snapshot of the highest generation
// owned by the actor, or nil when it has none.
func latestActorSnapshot(actor *ateapi.Actor) *ateapi.Snapshot {
	var latest *ateapi.Snapshot
	for _, snap := range actor.GetStatus().GetSnapshots() {
		if snap.GetOwner() == ateapi.SnapshotOwner_SNAPSHOT_OWNER_ACTOR && (latest == nil || snap.GetGeneration() > latest.GetGeneration()) {
			latest = snap
		}
	}
	return latest
}

// awaitDurable waits until the actor's snapshot of the given generation is
// COMPLETED in durable storage: the upload a suspend leaves to the atelet that
// holds the snapshot, here the one that replaced the restarted atelet.
func awaitDurable(t *testing.T, clients *e2e.Clients, ref *ateapi.ObjectRef, generation int32) {
	t.Helper()
	deadline := time.Now().Add(durableTimeout)
	var last *ateapi.Snapshot
	for time.Now().Before(deadline) {
		actor, err := clients.SubstrateAPI.GetActor(t.Context(), &ateapi.GetActorRequest{Actor: ref})
		require.NoError(t, err, "GetActor")
		last = nil
		for _, snap := range actor.GetStatus().GetSnapshots() {
			if snap.GetGeneration() == generation {
				last = snap
			}
		}
		if last.GetDurableSnapshot().GetState() == ateapi.SnapshotStorageState_SNAPSHOT_STORAGE_STATE_COMPLETED {
			return
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("snapshot generation %d of %s/%s not COMPLETED in durable storage after %v: %v", generation, ref.GetAtespace(), ref.GetName(), durableTimeout, last)
}

// resumeRunning resumes the actor and returns its record once RUNNING.
func resumeRunning(t *testing.T, clients *e2e.Clients, ref *ateapi.ObjectRef) *ateapi.Actor {
	t.Helper()
	ctx := t.Context()
	_, err := e2e.ResumeActorAwaitCapacity(t, ctx, clients, &ateapi.ResumeActorRequest{Actor: ref})
	require.NoError(t, err, "ResumeActor")
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		actor, err := clients.SubstrateAPI.GetActor(ctx, &ateapi.GetActorRequest{Actor: ref})
		if err == nil && actor.GetStatus().GetState() == ateapi.ActorState_ACTOR_STATE_RUNNING {
			return actor
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("timed out waiting for actor %s/%s to run", ref.GetAtespace(), ref.GetName())
	return nil
}

// restartAtelet deletes the atelet pod on node and waits until the DaemonSet's
// replacement is ready, the way a rollout restarts it.
func restartAtelet(t *testing.T, clients *e2e.Clients, node string) {
	t.Helper()
	ctx := t.Context()
	pods := clients.K8s.CoreV1().Pods(e2e.SystemNamespace())
	old := ateletOnNode(t, clients, node, "")
	require.NoError(t, pods.Delete(ctx, old.Name, metav1.DeleteOptions{}), "deleting atelet pod %s", old.Name)
	t.Logf("deleted atelet pod %s on %s", old.Name, node)

	deadline := time.Now().Add(ateletReadyTimeout)
	for time.Now().Before(deadline) {
		if pod := ateletOnNode(t, clients, node, old.UID); pod != nil && portforward.IsPodReady(pod) {
			t.Logf("atelet pod %s on %s is ready", pod.Name, node)
			return
		}
		time.Sleep(2 * time.Second)
	}
	t.Fatalf("timed out after %v waiting for a new atelet pod on %s", ateletReadyTimeout, node)
}

// ateletOnNode returns the live atelet pod on node other than the one with
// UID skip, or nil when there is none yet. With an empty skip it requires
// exactly one.
func ateletOnNode(t *testing.T, clients *e2e.Clients, node string, skip types.UID) *corev1.Pod {
	t.Helper()
	list, err := clients.K8s.CoreV1().Pods(e2e.SystemNamespace()).List(t.Context(), metav1.ListOptions{
		LabelSelector: "app=atelet",
		FieldSelector: fields.OneTermEqualSelector("spec.nodeName", node).String(),
	})
	require.NoError(t, err, "listing atelet pods on %s", node)
	var live []*corev1.Pod
	for i := range list.Items {
		pod := &list.Items[i]
		if pod.UID != skip && pod.DeletionTimestamp == nil {
			live = append(live, pod)
		}
	}
	if skip == "" {
		require.Len(t, live, 1, "atelet pods on %s", node)
	}
	if len(live) == 0 {
		return nil
	}
	return live[0]
}
