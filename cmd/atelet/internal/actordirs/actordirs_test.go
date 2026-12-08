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

package actordirs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.ate.dev/substrate/cmd/atelet/internal/ateletpath"
	"go.ate.dev/substrate/internal/nodepath"
)

func TestRemoveActorFilesKeepingVolumes(t *testing.T) {
	root := t.TempDir()
	origActors, origSnapshots := nodepath.ActorsDir, nodepath.SnapshotsDir
	nodepath.ActorsDir = filepath.Join(root, "actors")
	nodepath.SnapshotsDir = filepath.Join(root, "snapshots")
	t.Cleanup(func() { nodepath.ActorsDir, nodepath.SnapshotsDir = origActors, origSnapshots })
	const actorUID = "actor-1"

	mount := ateletpath.ExternalVolumeHostPath(actorUID, "workspace")
	require.NoError(t, os.MkdirAll(mount, 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(mount, "held"), []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(ateletpath.ActorSnapshotStateFile(actorUID), []byte("{}"), 0o600))
	require.NoError(t, os.WriteFile(ateletpath.LeftoverVolumesFile(actorUID), []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(ateletpath.ActorPath(actorUID), "other"), []byte("x"), 0o600))
	require.NoError(t, os.MkdirAll(ateletpath.OCIBundleDir(actorUID), 0o700))
	require.NoError(t, os.MkdirAll(ateletpath.ActorSnapshotPath(actorUID), 0o700))

	require.NoError(t, RemoveActorFilesKeepingVolumes(actorUID))

	require.FileExists(t, filepath.Join(mount, "held"))
	require.FileExists(t, ateletpath.ActorSnapshotStateFile(actorUID))
	require.FileExists(t, ateletpath.LeftoverVolumesFile(actorUID))
	require.NoFileExists(t, filepath.Join(ateletpath.ActorPath(actorUID), "other"))
	require.NoDirExists(t, ateletpath.OCIBundleDir(actorUID))
	require.NoDirExists(t, ateletpath.ActorSnapshotPath(actorUID))
}
