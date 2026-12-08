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
	"slices"
	"time"

	"go.ate.dev/substrate/cmd/atelet/internal/ateletpath"
	"go.ate.dev/substrate/cmd/atelet/internal/atomicfile"
	"go.ate.dev/substrate/internal/nodepath"
	"go.ate.dev/substrate/internal/proto/ateletpb"
	"google.golang.org/protobuf/proto"
)

// leftoverSweepInterval is the first wait of a sweep of volumes a checkpoint
// left mounted; it doubles up to leftoverSweepMaxInterval.
var leftoverSweepInterval = time.Minute

const leftoverSweepMaxInterval = 15 * time.Minute

// leftoverSweep is the background sweep of one actor's leftover volumes.
type leftoverSweep struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// leftoverVolumes returns the volumes whose unmount failed in err, an error of
// unmountExternalVolumes.
func leftoverVolumes(actorUID string, volumes []*ateletpb.Volume, err error) []*ateletpb.Volume {
	failed := map[string]bool{}
	for _, v := range unmountFailures(err) {
		failed[v.hostPath] = true
	}
	var leftover []*ateletpb.Volume
	for _, vol := range volumes {
		if vol.GetExternal() != nil && failed[ateletpath.ExternalVolumeHostPath(actorUID, vol.GetName())] {
			leftover = append(leftover, vol)
		}
	}
	return leftover
}

// sweepLeftoverVolumes records the volumes a checkpoint left mounted and keeps
// unmounting them in the background until they let go, then removes their
// mount points and the record. The actor need not come back to this node: a
// suspended actor is deleted without a terminate here. The actor's next Run,
// Restore or Terminate on this node stops the sweep first.
func (s *Atelet) sweepLeftoverVolumes(ctx context.Context, actorUID string, volumes []*ateletpb.Volume) error {
	if err := writeLeftoverVolumes(actorUID, volumes); err != nil {
		return err
	}
	s.startLeftoverSweep(context.WithoutCancel(ctx), actorUID, volumes)
	return nil
}

// resumeLeftoverSweeps starts the sweep of every actor whose record of
// leftover volumes an earlier atelet left on the node.
func (s *Atelet) resumeLeftoverSweeps(ctx context.Context) {
	entries, err := os.ReadDir(nodepath.ActorsDir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.WarnContext(ctx, "Failed to list actor directories for leftover volumes", slog.Any("err", err))
		}
		return
	}
	for _, entry := range entries {
		actorUID := entry.Name()
		volumes, err := readLeftoverVolumes(actorUID)
		if err != nil {
			slog.WarnContext(ctx, "Failed to read the record of leftover volumes", slog.String("actor_uid", actorUID), slog.Any("err", err))
			continue
		}
		if len(volumes) > 0 {
			s.startLeftoverSweep(ctx, actorUID, volumes)
		}
	}
}

func writeLeftoverVolumes(actorUID string, volumes []*ateletpb.Volume) error {
	record, err := proto.Marshal(&ateletpb.WorkloadSpec{Volumes: volumes})
	if err != nil {
		return fmt.Errorf("while encoding the leftover volumes: %w", err)
	}
	if err := atomicfile.Write(ateletpath.LeftoverVolumesFile(actorUID), record, 0o600); err != nil {
		return wrapFileSystemErr("while recording the leftover volumes", err)
	}
	return nil
}

// readLeftoverVolumes returns the volumes recorded for the actor, none when
// there is no record.
func readLeftoverVolumes(actorUID string) ([]*ateletpb.Volume, error) {
	record, err := os.ReadFile(ateletpath.LeftoverVolumesFile(actorUID))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var spec ateletpb.WorkloadSpec
	if err := proto.Unmarshal(record, &spec); err != nil {
		return nil, err
	}
	return spec.GetVolumes(), nil
}

// forgetLeftoverVolumes removes the actor's record of leftover volumes.
func forgetLeftoverVolumes(actorUID string) error {
	if err := os.Remove(ateletpath.LeftoverVolumesFile(actorUID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return wrapFileSystemErr("while removing the record of leftover volumes", err)
	}
	return nil
}

func (s *Atelet) startLeftoverSweep(ctx context.Context, actorUID string, volumes []*ateletpb.Volume) {
	s.stopLeftoverSweep(actorUID)
	ctx, cancel := context.WithCancel(ctx)
	sweep := &leftoverSweep{cancel: cancel, done: make(chan struct{})}
	s.sweepMu.Lock()
	if s.leftoverSweeps == nil {
		s.leftoverSweeps = map[string]*leftoverSweep{}
	}
	s.leftoverSweeps[actorUID] = sweep
	s.sweepMu.Unlock()

	go func() {
		defer close(sweep.done)
		defer func() {
			s.sweepMu.Lock()
			if s.leftoverSweeps[actorUID] == sweep {
				delete(s.leftoverSweeps, actorUID)
			}
			s.sweepMu.Unlock()
		}()
		wait := leftoverSweepInterval
		for len(volumes) > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			var ok bool
			if volumes, ok = s.sweepLeftoverVolumesOnce(ctx, actorUID, volumes); !ok {
				return
			}
			wait = min(2*wait, leftoverSweepMaxInterval)
		}
	}()
}

// stopLeftoverSweep ends the actor's sweep, if any, and waits for it. The
// caller holds the actor's lock, which a sweep takes for each of its attempts
// and gives up waiting for once canceled.
func (s *Atelet) stopLeftoverSweep(actorUID string) {
	s.sweepMu.Lock()
	sweep := s.leftoverSweeps[actorUID]
	s.sweepMu.Unlock()
	if sweep == nil {
		return
	}
	sweep.cancel()
	<-sweep.done
}

// sweepLeftoverVolumesOnce makes one attempt, under the actor's lock, to
// unmount the volumes, and returns those still mounted. ok is false when the
// sweep was canceled. A volume that let go has its mount point removed, and
// the record is rewritten to the volumes left, or removed once none is.
func (s *Atelet) sweepLeftoverVolumesOnce(ctx context.Context, actorUID string, volumes []*ateletpb.Volume) (left []*ateletpb.Volume, ok bool) {
	if !s.actorLocks.Lock(ctx, actorUID) {
		return nil, false
	}
	defer s.actorLocks.Unlock(actorUID)
	// A Run, Restore or Terminate that canceled the sweep may have held the
	// lock first.
	if ctx.Err() != nil {
		return nil, false
	}

	err := s.unmountExternalVolumesWithin(ctx, actorUID, volumes, 0)
	left = leftoverVolumes(actorUID, volumes, err)
	for _, vol := range volumes {
		if slices.Contains(left, vol) {
			continue
		}
		if err := os.Remove(ateletpath.ExternalVolumeHostPath(actorUID, vol.GetName())); err != nil && !errors.Is(err, os.ErrNotExist) {
			slog.WarnContext(ctx, "Failed to remove the mount point of an unmounted volume", slog.String("actor_uid", actorUID), slog.String("volume", vol.GetName()), slog.Any("err", err))
		}
	}
	if len(left) == len(volumes) {
		return left, true
	}
	if len(left) == 0 {
		slog.InfoContext(ctx, "Unmounted the volumes a checkpoint left mounted", slog.String("actor_uid", actorUID))
		err = forgetLeftoverVolumes(actorUID)
	} else {
		err = writeLeftoverVolumes(actorUID, left)
	}
	if err != nil {
		slog.WarnContext(ctx, "Failed to update the record of leftover volumes", slog.String("actor_uid", actorUID), slog.Any("err", err))
	}
	return left, true
}

// endLeftoverSweep ends the actor's sweep and forgets its record: a Run or
// Restore publishes the volumes again, so what an earlier checkpoint left
// mounted is the actor's again.
func (s *Atelet) endLeftoverSweep(actorUID string) error {
	s.stopLeftoverSweep(actorUID)
	return forgetLeftoverVolumes(actorUID)
}
