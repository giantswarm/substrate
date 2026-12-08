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
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.ate.dev/substrate/cmd/atelet/internal/ateletpath"
	"go.ate.dev/substrate/internal/proto/ateletpb"
	"go.ate.dev/substrate/internal/volume"
	"go.ate.dev/substrate/internal/volume/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Atelet) mountExternalVolumes(ctx context.Context, actorUID string, volumes []*ateletpb.Volume) error {
	for _, vol := range volumes {
		// Given that external volumes has been in the codebase for a while and
		// its preview-ness is solely around the API, and that the impact of
		// disabling the gate while in use would be an orphaned volume
		// attachment, we are NOT checking the ExternalVolumes gate in the
		// mount/unmount logic.
		ext := vol.GetExternal()
		if ext == nil {
			continue
		}
		hostPath := ateletpath.ExternalVolumeHostPath(actorUID, vol.GetName())
		if err := os.MkdirAll(hostPath, 0o750); err != nil {
			return fmt.Errorf("failed to create mount point %q: %w", hostPath, err)
		}
		slog.InfoContext(ctx, "Mounting volume", slog.String("volume_id", ext.GetStorageVolumeId()), slog.String("host_path", hostPath), slog.String("volume_type", ext.GetVolumeType()))
		plugin, err := s.getPlugin(ctx, ext.GetVolumeType())
		if err != nil {
			return fmt.Errorf("failed to get volume plugin for %q: %w", ext.GetVolumeType(), err)
		}
		if err := plugin.MountVolume(ctx, volume.MountVolumeRequest{
			VolumeID:       ext.GetStorageVolumeId(),
			TargetPath:     hostPath,
			VolumeContext:  ext.GetVolumeContext(),
			PublishContext: ext.GetPublishContext(),
			Mode:           accessMode(ext),
			ReadOnly:       ext.GetReadOnly(),
		}); err != nil {
			return fmt.Errorf("failed to mount volume %q to %q: %w", ext.GetStorageVolumeId(), hostPath, err)
		}
	}
	return nil
}

// unmountRetryWindow bounds how long unmountExternalVolumes retries a failed
// unmount. A target is busy while anything on the node still holds a path
// beneath it, which is often let go seconds later.
var unmountRetryWindow = time.Minute

// unmountRetryInterval is the first wait between two unmount attempts; it
// doubles up to unmountRetryMaxInterval.
var unmountRetryInterval = time.Second

const unmountRetryMaxInterval = 10 * time.Second

// unmountExternalVolumes unmounts the external volumes, retrying a failed
// unmount until unmountRetryWindow ends, and returns the failures that
// outlast it, each a *volumeUnmountError.
func (s *Atelet) unmountExternalVolumes(ctx context.Context, actorUID string, volumes []*ateletpb.Volume) error {
	return s.unmountExternalVolumesWithin(ctx, actorUID, volumes, unmountRetryWindow)
}

// unmountExternalVolumesWithin is unmountExternalVolumes with its own retry
// window; zero makes one attempt per volume.
func (s *Atelet) unmountExternalVolumesWithin(ctx context.Context, actorUID string, volumes []*ateletpb.Volume, window time.Duration) error {
	deadline := time.Now().Add(window)
	var errs []error
	for _, vol := range volumes {
		// Given that external volumes has been in the codebase for a while and
		// its preview-ness is solely around the API, and that the impact of
		// disabling the gate while in use would be an orphaned volume
		// attachment, we are NOT checking the ExternalVolumes gate in the
		// mount/unmount logic.
		ext := vol.GetExternal()
		if ext == nil {
			continue
		}
		hostPath := ateletpath.ExternalVolumeHostPath(actorUID, vol.GetName())
		slog.InfoContext(ctx, "Unmounting volume", slog.String("volume_id", ext.GetStorageVolumeId()), slog.String("host_path", hostPath), slog.String("volume_type", ext.GetVolumeType()))
		// TODO: Standardize volume plugin lookup and error handling across control plane
		// and worker plane (e.g. via a shared helper).
		plugin, err := s.getPlugin(ctx, ext.GetVolumeType())
		if err != nil {
			errs = append(errs, &volumeUnmountError{hostPath: hostPath, shared: isSharedVolume(ext), err: fmt.Errorf("failed to get volume plugin for %q (volume %q): %w", ext.GetVolumeType(), ext.GetStorageVolumeId(), err)})
			continue
		}
		if err := unmountVolumeUntil(ctx, plugin, ext, hostPath, deadline); err != nil {
			errs = append(errs, &volumeUnmountError{hostPath: hostPath, shared: isSharedVolume(ext), err: fmt.Errorf("failed to unmount volume %q from %q: %w", ext.GetStorageVolumeId(), hostPath, err)})
		}
	}
	return errors.Join(errs...)
}

// volumeUnmountError is an external volume that stayed mounted.
type volumeUnmountError struct {
	hostPath string
	// shared is set for an access mode other nodes may mount the volume in
	// meanwhile, so detaching it from this node is no step of its own.
	shared bool
	err    error
}

func (e *volumeUnmountError) Error() string { return e.err.Error() }

func (e *volumeUnmountError) Unwrap() error { return e.err }

// isSharedVolume reports whether ext is mounted in an access mode other nodes
// may use at the same time: the existing volumes an actor shares a workspace
// through, never a volume the suspend detaches from the node next.
func isSharedVolume(ext *ateletpb.ExternalVolumeSource) bool {
	return accessMode(ext).MultiNode()
}

// unmountFailures returns the volumeUnmountErrors an error of
// unmountExternalVolumes holds.
func unmountFailures(err error) []*volumeUnmountError {
	errs := []error{err}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		errs = joined.Unwrap()
	}
	var failures []*volumeUnmountError
	for _, e := range errs {
		var v *volumeUnmountError
		if errors.As(e, &v) {
			failures = append(failures, v)
		}
	}
	return failures
}

// onlySharedVolumesStayMounted reports whether err, an error of
// unmountExternalVolumes, holds failures of shared volumes only.
func onlySharedVolumesStayMounted(err error) bool {
	failures := unmountFailures(err)
	if len(failures) == 0 {
		return false
	}
	for _, v := range failures {
		if !v.shared {
			return false
		}
	}
	return true
}

// unmountVolumeUntil unmounts one external volume, retrying a failure with a
// doubling wait while the next attempt still starts before deadline and ctx
// lasts. A volume the plugin no longer finds counts as unmounted.
func unmountVolumeUntil(ctx context.Context, plugin volume.VolumePluginWorkerPlane, ext *ateletpb.ExternalVolumeSource, hostPath string, deadline time.Time) error {
	wait := unmountRetryInterval
	for {
		err := plugin.UnmountVolume(ctx, ext.GetStorageVolumeId(), hostPath, accessMode(ext))
		if err == nil {
			return nil
		}
		if status.Code(err) == codes.NotFound || errors.Is(err, os.ErrNotExist) {
			slog.WarnContext(ctx, "Volume not found during unmount, assuming already unmounted", slog.String("volume_id", ext.GetStorageVolumeId()), slog.Any("error", err))
			return nil
		}
		if time.Now().Add(wait).After(deadline) {
			return err
		}
		slog.WarnContext(ctx, "Unmounting volume failed, retrying", slog.String("volume_id", ext.GetStorageVolumeId()), slog.String("host_path", hostPath), slog.Duration("retry_in", wait), slog.Any("error", err))
		select {
		case <-ctx.Done():
			return err
		case <-time.After(wait):
		}
		wait = min(2*wait, unmountRetryMaxInterval)
	}
}

// accessMode maps an external volume's access mode to the volume plugins'.
func accessMode(ext *ateletpb.ExternalVolumeSource) volume.AccessMode {
	switch ext.GetAccessMode() {
	case ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_ONLY_MANY:
		return volume.ReadOnlyMany
	case ateletpb.VolumeAccessMode_VOLUME_ACCESS_MODE_READ_WRITE_MANY:
		return volume.ReadWriteMany
	default:
		return volume.ReadWriteOnce
	}
}

func (s *Atelet) getPlugin(ctx context.Context, driverName string) (volume.VolumePluginWorkerPlane, error) {
	s.mu.RLock()
	plugin, ok := s.volumePlugins[driverName]
	s.mu.RUnlock()
	if ok {
		return plugin, nil
	}

	csiPlugin, err := csi.NewCSIPlugin(ctx, s.csiDriverConfigGetter, driverName, false /*isController*/)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	s.volumePlugins[driverName] = csiPlugin
	s.mu.Unlock()
	return csiPlugin, nil
}
