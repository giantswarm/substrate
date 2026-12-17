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

package controlapi

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/cmd/ateapi/internal/store"
	"go.ate.dev/substrate/cmd/ateapi/internal/store/storetest"
	"go.ate.dev/substrate/internal/apierror"
	"go.ate.dev/substrate/internal/ateattr"
	"go.ate.dev/substrate/internal/resources"
	"go.ate.dev/substrate/internal/volume"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	teardownTestVolumeID   = "storage-vol-1"
	teardownTestVolumeType = "mock"
)

// teardownFixture is a RUNNING actor placed on the worker wireTestAssignment
// names, with one external volume, served by a capturing atelet and a volume
// plugin whose failures a test sets.
type teardownFixture struct {
	st         store.Interface
	w          *ActorWorkflow
	atelet     *capturingAtelet
	plugin     *detachDeletePlugin
	actorRef   resources.ActorRef
	terminates atomic.Int32
	// boundAtTerminate records, for each Terminate, whether the worker still
	// held the actor's assignment when atelet was asked to stop its sandbox.
	boundAtTerminate []bool
}

func newTeardownFixture(t *testing.T) *teardownFixture {
	t.Helper()
	ctx := context.Background()
	st := newTestPersistence(t)
	w, atelet := newWireCaptureWorkflow(t, st)
	plugin := &detachDeletePlugin{mockDetachVolumePlugin{detachErrs: map[string]error{}}}
	w.pluginRegistry = &mockPluginRegistry{plugins: map[string]volume.VolumePluginControlPlane{teardownTestVolumeType: plugin}}

	actor := storetest.MustCreateActor(t, ctx, st, &ateapi.Actor{
		Metadata:      &ateapi.ResourceMetadata{Atespace: "team-a", Name: "actor-1"},
		ActorTemplate: &ateapi.ObjectRef{Atespace: "team-a", Name: "missing-tmpl"},
		Status: &ateapi.ActorStatus{
			State:            ateapi.ActorState_ACTOR_STATE_RUNNING,
			AssignedNode:     wireTestAssignment().GetNodeName(),
			WorkerAssignment: wireTestAssignment(),
			ExternalVolumes: &ateapi.ExternalVolumes{Volumes: []*ateapi.ExternalVolumeStatus{
				{Name: "data", StorageVolumeId: teardownTestVolumeID, VolumeType: teardownTestVolumeType},
			}},
		},
	})
	seedWireWorker(t, ctx, st, assignmentOf(actor))

	f := &teardownFixture{st: st, w: w, atelet: atelet, plugin: plugin, actorRef: resources.ActorRefFromActor(actor)}
	uid := actor.GetMetadata().GetUid()
	atelet.onTerminate = func() {
		f.terminates.Add(1)
		f.boundAtTerminate = append(f.boundAtTerminate, f.workerHosts(t, uid))
	}
	return f
}

func (f *teardownFixture) workerHosts(t *testing.T, actorUID string) bool {
	t.Helper()
	assigned := firstAssignment(t, f.st, wireTestAssignment().GetWorker().GetName())
	return assigned.GetActorUid() == actorUID
}

func (f *teardownFixture) failTerminate(err error) {
	f.atelet.mu.Lock()
	defer f.atelet.mu.Unlock()
	f.atelet.terminateErr = err
}

func (f *teardownFixture) actor(t *testing.T) *ateapi.Actor {
	t.Helper()
	got, err := f.st.GetActor(context.Background(), f.actorRef)
	if err != nil {
		t.Fatalf("GetActor(%v): %v", f.actorRef, err)
	}
	return got
}

// assertBound fails unless the actor still names its worker and the worker
// still books the actor's assignment.
func (f *teardownFixture) assertBound(t *testing.T) {
	t.Helper()
	actor := f.actor(t)
	if got, want := actor.GetStatus().GetWorkerAssignment().GetWorker().GetName(), wireTestAssignment().GetWorker().GetName(); got != want {
		t.Errorf("status.worker_assignment names %q, want %q kept for the retry", got, want)
	}
	if !f.workerHosts(t, actor.GetMetadata().GetUid()) {
		t.Error("worker no longer holds the actor's assignment, want it kept while the workload may still be placed")
	}
}

// crashTheActor crashes the fixture's actor as a failed atelet call does.
func (f *teardownFixture) crashTheActor(t *testing.T) {
	t.Helper()
	if err := f.w.crashActor(context.Background(), f.actorRef, nil, ateattr.OperationSuspend, "atelet Checkpoint: boom"); err != nil {
		t.Fatalf("crashActor() = %v, want nil", err)
	}
	if got := f.actor(t).GetStatus().GetState(); got != ateapi.ActorState_ACTOR_STATE_CRASHED {
		t.Fatalf("state = %v, want CRASHED", got)
	}
}

func TestCrashActor_TearsDownBeforeReleasingWorker(t *testing.T) {
	f := newTeardownFixture(t)

	f.crashTheActor(t)

	if got := f.terminates.Load(); got != 1 {
		t.Errorf("Terminate calls = %d, want 1", got)
	}
	if !slices.Equal(f.boundAtTerminate, []bool{true}) {
		t.Errorf("worker held the assignment at Terminate = %v, want [true]: the sandbox stops before the worker is freed", f.boundAtTerminate)
	}
	if want := []detachCall{{VolumeID: teardownTestVolumeID, Node: wireTestAssignment().GetNodeName()}}; !slices.Equal(f.plugin.detachCalls, want) {
		t.Errorf("detach calls = %v, want %v", f.plugin.detachCalls, want)
	}
	actor := f.actor(t)
	if wa := actor.GetStatus().GetWorkerAssignment(); wa != nil {
		t.Errorf("status.worker_assignment = %v, want cleared once the teardown succeeded", wa)
	}
	if got := firstAssignment(t, f.st, wireTestAssignment().GetWorker().GetName()); got != nil {
		t.Errorf("worker assignment = %v, want released", got)
	}
}

func TestCrashActor_FailedTeardownKeepsAssignment(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(f *teardownFixture)
		// wantDetach is whether the volume detach ran: it follows the terminate.
		wantDetach bool
	}{
		{
			name:  "terminate fails",
			setup: func(f *teardownFixture) { f.failTerminate(status.Error(codes.Internal, "runsc kill: device busy")) },
		},
		{
			name:  "atelet unavailable",
			setup: func(f *teardownFixture) { f.failTerminate(status.Error(codes.Unavailable, "connection refused")) },
		},
		{
			name: "volume detach fails",
			setup: func(f *teardownFixture) {
				f.plugin.detachErrs[teardownTestVolumeID] = status.Error(codes.Internal, "volume busy")
			},
			wantDetach: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTeardownFixture(t)
			tc.setup(f)

			f.crashTheActor(t)

			if got := f.actor(t).GetStatus().GetCrash().GetMessage(); !strings.Contains(got, "atelet Checkpoint: boom") {
				t.Errorf("crash message = %q, want the crash's cause", got)
			}
			f.assertBound(t)
			if got := len(f.plugin.detachCalls) > 0; got != tc.wantDetach {
				t.Errorf("volume detach ran = %v, want %v", got, tc.wantDetach)
			}
		})
	}
}

// A crash whose teardown failed is torn down again by the delete, which
// refuses with FailedPrecondition while the teardown keeps failing and keeps
// the assignment, and removes the actor and frees the worker once it succeeds.
func TestDeleteActor_RetriesCrashTeardown(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fail    func(f *teardownFixture)
		recover func(f *teardownFixture)
	}{
		{
			name:    "terminate",
			fail:    func(f *teardownFixture) { f.failTerminate(status.Error(codes.Internal, "runsc kill: device busy")) },
			recover: func(f *teardownFixture) { f.failTerminate(nil) },
		},
		{
			name: "volume detach",
			fail: func(f *teardownFixture) {
				f.plugin.detachErrs[teardownTestVolumeID] = status.Error(codes.Internal, "volume busy")
			},
			recover: func(f *teardownFixture) { delete(f.plugin.detachErrs, teardownTestVolumeID) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			f := newTeardownFixture(t)
			tc.fail(f)
			f.crashTheActor(t)
			before := f.terminates.Load()

			_, err := f.w.DeleteActor(ctx, f.actorRef, store.DeletePreconditions{})
			if got := apierror.Code(err); got != codes.FailedPrecondition {
				t.Fatalf("DeleteActor() = %v (code %v), want FailedPrecondition", err, got)
			}
			if got := f.terminates.Load(); got != before+1 {
				t.Errorf("Terminate calls during the delete = %d, want 1", got-before)
			}
			if got := f.actor(t).GetStatus().GetState(); got != ateapi.ActorState_ACTOR_STATE_DELETING {
				t.Errorf("state = %v, want DELETING", got)
			}
			f.assertBound(t)

			tc.recover(f)
			if _, err := f.w.DeleteActor(ctx, f.actorRef, store.DeletePreconditions{}); err != nil {
				t.Fatalf("DeleteActor() after the teardown can succeed = %v, want nil", err)
			}
			if _, err := f.st.GetActor(ctx, f.actorRef); !errors.Is(err, store.ErrNotFound) {
				t.Errorf("GetActor() after the delete = %v, want ErrNotFound", err)
			}
			if got := firstAssignment(t, f.st, wireTestAssignment().GetWorker().GetName()); got != nil {
				t.Errorf("worker assignment = %v, want released", got)
			}
		})
	}
}

// A crash whose teardown failed is torn down again by the revert, which frees
// the worker only once the sandbox is stopped and the volumes detached.
func TestRevertActor_RetriesCrashTeardown(t *testing.T) {
	ctx := context.Background()
	f := newTeardownFixture(t)
	f.failTerminate(status.Error(codes.Internal, "runsc kill: device busy"))
	f.crashTheActor(t)

	if _, err := f.w.RevertActor(ctx, f.actorRef); err == nil {
		t.Fatal("RevertActor() = nil while the sandbox cannot be stopped, want an error")
	}
	if got := f.actor(t).GetStatus().GetState(); got != ateapi.ActorState_ACTOR_STATE_REVERTING {
		t.Errorf("state = %v, want REVERTING for the retry", got)
	}
	f.assertBound(t)

	f.failTerminate(nil)
	f.plugin.detachCalls = nil
	reverted, err := f.w.RevertActor(ctx, f.actorRef)
	if err != nil {
		t.Fatalf("RevertActor() after the teardown can succeed = %v, want nil", err)
	}
	if got := reverted.GetStatus().GetState(); got != ateapi.ActorState_ACTOR_STATE_SUSPENDED {
		t.Errorf("state = %v, want SUSPENDED", got)
	}
	if wa := reverted.GetStatus().GetWorkerAssignment(); wa != nil {
		t.Errorf("status.worker_assignment = %v, want cleared", wa)
	}
	if want := []detachCall{{VolumeID: teardownTestVolumeID, Node: wireTestAssignment().GetNodeName()}}; !slices.Equal(f.plugin.detachCalls, want) {
		t.Errorf("detach calls = %v, want %v", f.plugin.detachCalls, want)
	}
	if got := firstAssignment(t, f.st, wireTestAssignment().GetWorker().GetName()); got != nil {
		t.Errorf("worker assignment = %v, want released", got)
	}
}
