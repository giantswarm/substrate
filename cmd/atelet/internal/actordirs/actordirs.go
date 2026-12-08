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

// Package actordirs manages each actor's on-node directory tree.
package actordirs

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"go.ate.dev/substrate/cmd/atelet/internal/ateletpath"
	"go.ate.dev/substrate/internal/imagecache"
)

// ResetDir empties dir with remove and recreates it with mode. what names the
// directory in errors.
func ResetDir(what, dir string, remove func(string) error, mode os.FileMode) error {
	if err := remove(dir); err != nil {
		return fmt.Errorf("while deleting %s: %w", what, err)
	}
	if err := os.MkdirAll(dir, mode); err != nil {
		return fmt.Errorf("while creating %s: %w", what, err)
	}
	return nil
}

// removeEmptyVolumeDirs removes each empty mountpoint directory under the
// actor's external volumes directory, refusing to delete through a populated
// directory in case an unmount failed.
func removeEmptyVolumeDirs(actorUID string) error {
	volumesDir := ateletpath.ExternalVolumeMountsDir(actorUID)
	entries, err := os.ReadDir(volumesDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("while reading volumes dir: %w", err)
	}
	for _, entry := range entries {
		volPath := filepath.Join(volumesDir, entry.Name())
		if err := os.Remove(volPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("while removing volume dir: %w", err)
		}
	}
	return nil
}

// ResetActorDirs empties the actor's directories and leaves them in place for
// its next activation. Use RemoveActorDirs when the actor will not come back.
func ResetActorDirs(actorUID string) error {
	if err := ResetActorDirsKeepingVolumes(actorUID); err != nil {
		return err
	}
	// Do not call RemoveAll on volume directories in case the unmount failed.
	// We do not want to delete mount content.
	return removeEmptyVolumeDirs(actorUID)
}

// ResetActorDirsKeepingVolumes is ResetActorDirs for Run and Restore, which
// leave the external volume mount points alone: a failed earlier attempt can
// leave a volume published there, and publishing it again is a no-op.
func ResetActorDirsKeepingVolumes(actorUID string) error {
	// Explicitly leave runsc logs dir untouched.

	// RemoveAllWritable, not os.RemoveAll: the bundle's upper dir can hold
	// copied-up actor-image directories keeping the image's (possibly
	// read-only) modes, which atelet can't remove as plain root without first
	// making them writable. (The rootfs itself is just an empty mountpoint
	// here: the overlay is mounted in the worker pod's mount namespace, not
	// atelet's, and is detached by worker at teardown.)
	if err := ResetDir("bundle dir", ateletpath.OCIBundleDir(actorUID), imagecache.RemoveAllWritable, 0o700); err != nil {
		return err
	}
	if err := ResetDir("checkpoint-state dir", ateletpath.CheckpointStateDir(actorUID), os.RemoveAll, 0o700); err != nil {
		return err
	}
	if err := ResetDir("restore-state dir", ateletpath.RestoreStateDir(actorUID), os.RemoveAll, 0o700); err != nil {
		return err
	}
	if err := ResetDir("durable-dir volumes mount dir", ateletpath.DurableDirVolumeMountsDir(actorUID), os.RemoveAll, 0o755); err != nil {
		return err
	}
	// World-readable (0o755): bind-mounted read-only into the actor, whose
	// workload reads it through the gofer.
	if err := ResetDir("system-info volume roots dir", ateletpath.SystemInfoVolumeRootsDir(actorUID), os.RemoveAll, 0o755); err != nil {
		return err
	}
	if err := os.MkdirAll(ateletpath.ExternalVolumeMountsDir(actorUID), 0o755); err != nil {
		return fmt.Errorf("while creating volumes dir: %w", err)
	}
	return nil
}

// RemoveActorFilesKeepingVolumes is RemoveActorFilesExceptState for an actor
// whose external volumes are still mounted: it leaves the volumes directory,
// and the record of the volumes still mounted, in place.
func RemoveActorFilesKeepingVolumes(actorUID string) error {
	if err := os.RemoveAll(ateletpath.ActorSnapshotPath(actorUID)); err != nil {
		return fmt.Errorf("while deleting actor snapshot dir: %w", err)
	}
	return removeAllExcept(ateletpath.ActorPath(actorUID),
		ateletpath.ExternalVolumeMountsDir(actorUID),
		ateletpath.ActorSnapshotStateFile(actorUID),
		ateletpath.LeftoverVolumesFile(actorUID))
}

// RemoveActorFilesExceptState removes the actor's snapshot directory tree and
// all files and subdirectories under the actor's directory except
// snapshot-state.json, refusing to proceed while an external volume mount
// directory is still populated.
func RemoveActorFilesExceptState(actorUID string) error {
	if err := removeEmptyVolumeDirs(actorUID); err != nil {
		return err
	}
	volumesDir := ateletpath.ExternalVolumeMountsDir(actorUID)
	if err := os.Remove(volumesDir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("while removing volumes dir: %w", err)
	}
	if err := os.RemoveAll(ateletpath.ActorSnapshotPath(actorUID)); err != nil {
		return fmt.Errorf("while deleting actor snapshot dir: %w", err)
	}
	actorDir := ateletpath.ActorPath(actorUID)
	stateFile := filepath.Base(ateletpath.ActorSnapshotStateFile(actorUID))
	entries, err := os.ReadDir(actorDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("while reading actor dir: %w", err)
	}
	for _, entry := range entries {
		if entry.Name() == stateFile {
			continue
		}
		if err := imagecache.RemoveAllWritable(filepath.Join(actorDir, entry.Name())); err != nil {
			return fmt.Errorf("while deleting actor dir: %w", err)
		}
	}
	return nil
}

// RemoveActorDirs reclaims both of the actor's directory trees, roots
// included: nothing else on the node deletes them, and no later activation
// will look there.
//
// A volume directory is only ever removed empty, so a failed unmount cannot
// become a deletion of the mount's contents. One that cannot be removed is
// logged and left in place, with the volumes dir and the actor dir around it,
// and the rest of the actor's files are reclaimed: the actor is gone, and a
// directory left behind must not keep its terminate from completing. It
// removes a bundle upper dir carrying an image's read-only modes without
// recreating directories. Terminate calls Forget first, which has already
// deleted snapshot-state.json; after a crash here, Start finds no state file,
// so only a retried Terminate finishes the cleanup.
func RemoveActorDirs(actorUID string) error {
	if left := removeVolumeDirs(actorUID); len(left) > 0 {
		slog.Warn("Leaving the volume dirs of a terminated actor that cannot be removed",
			slog.String("actor_uid", actorUID), slog.Any("volume_dirs", left))
		if err := os.RemoveAll(ateletpath.ActorSnapshotPath(actorUID)); err != nil {
			return fmt.Errorf("while deleting actor snapshot dir: %w", err)
		}
		return removeAllExcept(ateletpath.ActorPath(actorUID), ateletpath.ExternalVolumeMountsDir(actorUID))
	}
	if err := RemoveActorFilesExceptState(actorUID); err != nil {
		return err
	}
	if err := os.Remove(ateletpath.ActorSnapshotStateFile(actorUID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("while deleting the actor's snapshot state: %w", err)
	}
	if err := os.Remove(ateletpath.ActorPath(actorUID)); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("while deleting actor dir: %w", err)
	}
	return nil
}

// removeVolumeDirs removes each of the actor's volume directories that is
// empty, and returns those it could not remove.
func removeVolumeDirs(actorUID string) []string {
	volumesDir := ateletpath.ExternalVolumeMountsDir(actorUID)
	entries, err := os.ReadDir(volumesDir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		slog.Warn("Failed to read the volumes dir of a terminated actor", slog.String("actor_uid", actorUID), slog.Any("err", err))
		return []string{volumesDir}
	}
	var left []string
	for _, entry := range entries {
		volPath := filepath.Join(volumesDir, entry.Name())
		if err := os.Remove(volPath); err != nil && !os.IsNotExist(err) {
			slog.Warn("Volume dir of a terminated actor stays in place", slog.String("actor_uid", actorUID), slog.String("volume_dir", volPath), slog.Any("err", err))
			left = append(left, volPath)
		}
	}
	return left
}

// removeAllExcept removes every entry of dir other than the paths in keep.
func removeAllExcept(dir string, keep ...string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("while reading actor dir: %w", err)
	}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if slices.Contains(keep, path) {
			continue
		}
		if err := imagecache.RemoveAllWritable(path); err != nil {
			return fmt.Errorf("while deleting actor dir: %w", err)
		}
	}
	return nil
}
