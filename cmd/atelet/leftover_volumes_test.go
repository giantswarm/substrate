// Copyright 2026 The Agent Substrate Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.ate.dev/substrate/cmd/atelet/internal/ateletpath"
	"go.ate.dev/substrate/internal/apierror"
	"go.ate.dev/substrate/internal/proto/ateletpb"
	"go.ate.dev/substrate/internal/volume"
	"google.golang.org/grpc/codes"
)

// stuckPlugin refuses to unmount a volume while it is held, and records the
// access mode of every unmount.
type stuckPlugin struct {
	mu       sync.Mutex
	held     map[string]bool
	attempts map[string]int
	modes    []volume.AccessMode
}

func newStuckPlugin(heldIDs ...string) *stuckPlugin {
	p := &stuckPlugin{held: map[string]bool{}, attempts: map[string]int{}}
	for _, id := range heldIDs {
		p.held[id] = true
	}
	return p
}

func (p *stuckPlugin) release(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.held[id] = false
}

func (p *stuckPlugin) attemptsOf(id string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.attempts[id]
}

func (p *stuckPlugin) MountVolume(context.Context, volume.MountVolumeRequest) error { return nil }

func (p *stuckPlugin) UnmountVolume(_ context.Context, volumeID, _ string, mode volume.AccessMode) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.attempts[volumeID]++
	p.modes = append(p.modes, mode)
	if p.held[volumeID] {
		return errors.New("device or resource busy")
	}
	return nil
}

// sharedVolume is an existing volume as atelet receives it: shared, mounted
// read-write many.
func sharedVolume(name, id string, mode ateletpb.VolumeAccessMode) *ateletpb.Volume {
	return &ateletpb.Volume{Name: name, External: &ateletpb.ExternalVolumeSource{
		StorageVolumeId: id,
		VolumeType:      "mock-driver",
		AccessMode:      mode,
	}}
}

func shortenSweep(t *testing.T) {
	t.Helper()
	window, retry, sweep := unmountRetryWindow, unmountRetryInterval, leftoverSweepInterval
	unmountRetryWindow, unmountRetryInterval, leftoverSweepInterval = 50*time.Millisecond, time.Millisecond, 5*time.Millisecond
	t.Cleanup(func() { unmountRetryWindow, unmountRetryInterval, leftoverSweepInterval = window, retry, sweep })
}

func newSweepAtelet(t *testing.T, plugin volume.VolumePluginWorkerPlane) *Atelet {
	t.Helper()
	s := &Atelet{volumePlugins: map[string]volume.VolumePluginWorkerPlane{"mock-driver": plugin}}
	stopSweepsOnCleanup(t, s)
	return s
}

// stopSweepsOnCleanup ends every sweep s still runs when the test ends. A
// sweep reads the node directories and the sweep timings that earlier
// cleanups restore, so it is registered after them and runs first.
func stopSweepsOnCleanup(t *testing.T, s *Atelet) {
	t.Helper()
	t.Cleanup(func() {
		s.sweepMu.Lock()
		actors := make([]string, 0, len(s.leftoverSweeps))
		for actorUID := range s.leftoverSweeps {
			actors = append(actors, actorUID)
		}
		s.sweepMu.Unlock()
		for _, actorUID := range actors {
			s.stopLeftoverSweep(actorUID)
		}
	})
}

func makeMountPoint(t *testing.T, actorUID, name string) string {
	t.Helper()
	path := ateletpath.ExternalVolumeHostPath(actorUID, name)
	require.NoError(t, os.MkdirAll(path, 0o750))
	return path
}

func TestUnmountExternalVolumesRetriesAnExistingVolume(t *testing.T) {
	shortenSweep(t)
	unmountRetryWindow = time.Minute
	vol := sharedVolume("workspace", "pv-1", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)
	plugin := &flakyUnmountPlugin{failures: 3}
	s := newSweepAtelet(t, plugin)

	require.NoError(t, s.unmountExternalVolumes(t.Context(), "actor-1", []*ateletpb.Volume{vol}))
	require.Equal(t, 4, plugin.calls)
	for _, m := range plugin.modes {
		require.Equal(t, volume.ReadWriteMany, m)
	}
}

type flakyUnmountPlugin struct {
	failures int
	calls    int
	modes    []volume.AccessMode
}

func (p *flakyUnmountPlugin) MountVolume(context.Context, volume.MountVolumeRequest) error {
	return nil
}

func (p *flakyUnmountPlugin) UnmountVolume(_ context.Context, _, _ string, mode volume.AccessMode) error {
	p.calls++
	p.modes = append(p.modes, mode)
	if p.calls <= p.failures {
		return errors.New("device or resource busy")
	}
	return nil
}

func TestUnmountExternalVolumesGivesUpAfterTheWindow(t *testing.T) {
	shortenSweep(t)
	vol := sharedVolume("workspace", "pv-1", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)
	plugin := newStuckPlugin("pv-1")
	s := newSweepAtelet(t, plugin)

	err := s.unmountExternalVolumes(t.Context(), "actor-1", []*ateletpb.Volume{vol})
	require.Error(t, err)
	require.Greater(t, plugin.attemptsOf("pv-1"), 1)
	require.True(t, onlySharedVolumesStayMounted(err))
}

func TestOnlySharedVolumesStayMounted(t *testing.T) {
	shortenSweep(t)
	rwx := sharedVolume("workspace", "pv-1", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)
	rox := sharedVolume("mirrors", "pv-2", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_ONLY_MANY)
	rwo := sharedVolume("scratch", "pv-3", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_ONCE)
	s := newSweepAtelet(t, newStuckPlugin("pv-1", "pv-2", "pv-3"))

	err := s.unmountExternalVolumes(t.Context(), "actor-1", []*ateletpb.Volume{rwx, rox})
	require.True(t, onlySharedVolumesStayMounted(err))

	err = s.unmountExternalVolumes(t.Context(), "actor-1", []*ateletpb.Volume{rwx, rwo})
	require.False(t, onlySharedVolumesStayMounted(err))

	require.False(t, onlySharedVolumesStayMounted(errors.New("not an unmount failure")))
	require.False(t, onlySharedVolumesStayMounted(nil))
}

func TestLeftoverSweepUnmountsAndRemovesTheMountPoint(t *testing.T) {
	useTempNodeDirs(t)
	shortenSweep(t)
	const actorUID = "actor-1"
	rwx := sharedVolume("workspace", "pv-1", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)
	rox := sharedVolume("mirrors", "pv-2", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_ONLY_MANY)
	plugin := newStuckPlugin("pv-1", "pv-2")
	s := newSweepAtelet(t, plugin)
	workspace := makeMountPoint(t, actorUID, "workspace")
	mirrors := makeMountPoint(t, actorUID, "mirrors")
	volumes := []*ateletpb.Volume{rwx, rox}

	require.NoError(t, s.sweepLeftoverVolumes(t.Context(), actorUID, volumes))
	require.FileExists(t, ateletpath.LeftoverVolumesFile(actorUID))

	require.Eventually(t, func() bool { return plugin.attemptsOf("pv-1") >= 3 }, 5*time.Second, time.Millisecond)
	require.DirExists(t, workspace)

	plugin.release("pv-2")
	require.Eventually(t, func() bool { _, err := os.Stat(mirrors); return os.IsNotExist(err) }, 5*time.Second, time.Millisecond)
	require.DirExists(t, workspace)
	// The attempt removes the mount point before it rewrites the record.
	var left []*ateletpb.Volume
	require.Eventually(t, func() bool {
		var err error
		left, err = readLeftoverVolumes(actorUID)
		return err == nil && len(left) == 1
	}, 5*time.Second, time.Millisecond)
	require.Equal(t, "workspace", left[0].GetName())

	plugin.release("pv-1")
	require.Eventually(t, func() bool { _, err := os.Stat(workspace); return os.IsNotExist(err) }, 5*time.Second, time.Millisecond)
	require.Eventually(t, func() bool { _, err := os.Stat(ateletpath.LeftoverVolumesFile(actorUID)); return os.IsNotExist(err) }, 5*time.Second, time.Millisecond)
	require.Eventually(t, func() bool {
		s.sweepMu.Lock()
		defer s.sweepMu.Unlock()
		return len(s.leftoverSweeps) == 0
	}, 5*time.Second, time.Millisecond)
}

func TestLeftoverSweepYieldsToTheActorLockAndStops(t *testing.T) {
	useTempNodeDirs(t)
	shortenSweep(t)
	const actorUID = "actor-1"
	plugin := newStuckPlugin("pv-1")
	s := newSweepAtelet(t, plugin)
	makeMountPoint(t, actorUID, "workspace")
	volumes := []*ateletpb.Volume{sharedVolume("workspace", "pv-1", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)}
	require.NoError(t, s.sweepLeftoverVolumes(t.Context(), actorUID, volumes))

	// A Run holds the lock: the sweep makes no attempt, and ends once the Run
	// stops it and forgets the record.
	unlock, err := s.lockActor(t.Context(), actorUID)
	require.NoError(t, err)
	before := plugin.attemptsOf("pv-1")
	time.Sleep(30 * time.Millisecond)
	require.Equal(t, before, plugin.attemptsOf("pv-1"))
	require.NoError(t, s.endLeftoverSweep(actorUID))
	unlock()

	time.Sleep(30 * time.Millisecond)
	require.Equal(t, before, plugin.attemptsOf("pv-1"))
	require.NoFileExists(t, ateletpath.LeftoverVolumesFile(actorUID))
	require.DirExists(t, ateletpath.ExternalVolumeHostPath(actorUID, "workspace"))
}

func TestResumeLeftoverSweepsContinuesFromTheRecord(t *testing.T) {
	useTempNodeDirs(t)
	shortenSweep(t)
	const actorUID = "actor-1"
	plugin := newStuckPlugin()
	s := newSweepAtelet(t, plugin)
	workspace := makeMountPoint(t, actorUID, "workspace")
	require.NoError(t, os.MkdirAll(ateletpath.ActorPath("actor-without-record"), 0o750))
	volumes := []*ateletpb.Volume{sharedVolume("workspace", "pv-1", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)}
	require.NoError(t, writeLeftoverVolumes(actorUID, volumes))

	s.resumeLeftoverSweeps(t.Context())

	require.Eventually(t, func() bool { _, err := os.Stat(workspace); return os.IsNotExist(err) }, 5*time.Second, time.Millisecond)
}

func TestCheckpointKeepsASnapshotWhoseSharedVolumeStaysMounted(t *testing.T) {
	a := runPluginActor(t)
	shortenSweep(t)
	stopSweepsOnCleanup(t, a.s)
	leftoverSweepInterval = time.Hour
	plugin := newStuckPlugin("pv-shared")
	a.s.volumePlugins = map[string]volume.VolumePluginWorkerPlane{"mock-driver": plugin}
	a.spec.Volumes = []*ateletpb.Volume{sharedVolume("workspace", "pv-shared", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)}
	workspace := makeMountPoint(t, pluginActorUID, "workspace")

	resp, err := a.checkpoint(t, a.snapshot("suspend-snap-1", 1), ateletpb.UploadMode_UPLOAD_MODE_DEFERRED)
	require.NoError(t, err)
	require.NotNil(t, resp.GetState().GetLatestLocal(), "the snapshot is committed")
	require.DirExists(t, workspace, "the mount point stays while the volume is mounted")
	left, err := readLeftoverVolumes(pluginActorUID)
	require.NoError(t, err)
	require.Len(t, left, 1)
	require.FileExists(t, ateletpath.ActorSnapshotStateFile(pluginActorUID))
	require.NoError(t, a.s.endLeftoverSweep(pluginActorUID))
}

func TestCheckpointFailsWhenAReadWriteOnceVolumeStaysMounted(t *testing.T) {
	a := runPluginActor(t)
	shortenSweep(t)
	stopSweepsOnCleanup(t, a.s)
	plugin := newStuckPlugin("pv-once")
	a.s.volumePlugins = map[string]volume.VolumePluginWorkerPlane{"mock-driver": plugin}
	a.spec.Volumes = []*ateletpb.Volume{sharedVolume("scratch", "pv-once", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_ONCE)}
	makeMountPoint(t, pluginActorUID, "scratch")

	_, err := a.checkpoint(t, a.snapshot("suspend-snap-1", 1), ateletpb.UploadMode_UPLOAD_MODE_DEFERRED)
	require.Error(t, err)
	require.NotEqual(t, codes.OK, apierror.Code(err))
	require.NoFileExists(t, ateletpath.LeftoverVolumesFile(pluginActorUID))
}

func TestRestoreEndsTheSweepOfTheVolumesAnEarlierCheckpointLeft(t *testing.T) {
	a := runPluginActor(t)
	shortenSweep(t)
	stopSweepsOnCleanup(t, a.s)
	leftoverSweepInterval = time.Hour
	plugin := newStuckPlugin("pv-shared")
	a.s.volumePlugins = map[string]volume.VolumePluginWorkerPlane{"mock-driver": plugin}
	a.spec.Volumes = []*ateletpb.Volume{sharedVolume("workspace", "pv-shared", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)}
	makeMountPoint(t, pluginActorUID, "workspace")
	snap := a.checkpointed(t, "suspend-snap-1", 1)
	require.FileExists(t, ateletpath.LeftoverVolumesFile(pluginActorUID))

	_, err := a.s.Restore(t.Context(), a.restoreRequest(t, snap))
	require.NoError(t, err)

	require.NoFileExists(t, ateletpath.LeftoverVolumesFile(pluginActorUID))
	a.s.sweepMu.Lock()
	defer a.s.sweepMu.Unlock()
	require.Empty(t, a.s.leftoverSweeps)
}

func TestTerminateEndsTheSweepAndRemovesTheActorDirs(t *testing.T) {
	a := runPluginActor(t)
	shortenSweep(t)
	stopSweepsOnCleanup(t, a.s)
	leftoverSweepInterval = time.Hour
	plugin := newStuckPlugin("pv-shared")
	a.s.volumePlugins = map[string]volume.VolumePluginWorkerPlane{"mock-driver": plugin}
	a.spec.Volumes = []*ateletpb.Volume{sharedVolume("workspace", "pv-shared", ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY)}
	makeMountPoint(t, pluginActorUID, "workspace")
	a.checkpointed(t, "suspend-snap-1", 1)
	require.FileExists(t, ateletpath.LeftoverVolumesFile(pluginActorUID))
	plugin.release("pv-shared")

	_, err := a.s.Terminate(t.Context(), &ateletpb.TerminateRequest{
		Atespace:              "ate-demo",
		ActorName:             "counter",
		ActorUid:              pluginActorUID,
		ActorTemplateAtespace: "default",
		ActorTemplateName:     "counter",
		Spec:                  a.spec,
	})
	require.NoError(t, err)

	require.NoDirExists(t, ateletpath.ActorPath(pluginActorUID))
	a.s.sweepMu.Lock()
	defer a.s.sweepMu.Unlock()
	require.Empty(t, a.s.leftoverSweeps)
}
