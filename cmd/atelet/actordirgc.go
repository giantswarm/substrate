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
	"log/slog"
	"os"
	"slices"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"k8s.io/apimachinery/pkg/util/wait"

	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/cmd/atelet/internal/actordirs"
	"go.ate.dev/substrate/cmd/atelet/internal/ateletpath"
	"go.ate.dev/substrate/internal/nodepath"
)

const actorDirGCBatchSize = 256 // ListGoneActorsRequest.actor_uids limit.
const actorDirGCCallTimeout = 30 * time.Second

type goneActorLister interface {
	ListGoneActors(context.Context, *ateapi.ListGoneActorsRequest, ...grpc.CallOption) (*ateapi.ListGoneActorsResponse, error)
}

func (s *Atelet) runActorDirGC(ctx context.Context, workers goneActorLister, nodeName string, period time.Duration, dryRun bool) {
	wait.UntilWithContext(ctx, func(ctx context.Context) {
		s.collectActorDirs(ctx, workers, nodeName, dryRun)
	}, period)
}

func (s *Atelet) collectActorDirs(ctx context.Context, workers goneActorLister, nodeName string, dryRun bool) {
	entries, err := os.ReadDir(nodepath.ActorsDir)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.WarnContext(ctx, "Failed to list actor directories for garbage collection", slog.Any("err", err))
		}
		return
	}
	var candidates []string
	for _, entry := range entries {
		uid := entry.Name()
		parsed, err := uuid.Parse(uid)
		if !entry.IsDir() || err != nil || uid != parsed.String() || actorDirHasLocalState(ctx, uid) {
			continue
		}
		candidates = append(candidates, uid)
	}
	for batch := range slices.Chunk(candidates, actorDirGCBatchSize) {
		if ctx.Err() != nil {
			return
		}
		callCtx, cancel := context.WithTimeout(ctx, actorDirGCCallTimeout)
		response, err := workers.ListGoneActors(callCtx, &ateapi.ListGoneActorsRequest{NodeName: nodeName, ActorUids: batch})
		cancel()
		if err != nil {
			slog.WarnContext(ctx, "Failed to check actor directories for garbage collection", slog.Any("err", err))
			continue
		}
		for _, uid := range response.GetGoneActorUids() {
			if slices.Contains(batch, uid) {
				s.collectActorDir(ctx, uid, dryRun)
			}
		}
	}
}

// A state file belongs to the snapshot tracker. A leftover-volumes record
// belongs to the volume sweep. An unreadable marker cannot prove absence.
func actorDirHasLocalState(ctx context.Context, uid string) bool {
	for _, path := range []string{ateletpath.ActorSnapshotStateFile(uid), ateletpath.LeftoverVolumesFile(uid)} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			if err != nil {
				slog.WarnContext(ctx, "Failed to check actor directory state", slog.String("actor_uid", uid), slog.Any("err", err))
			}
			return true
		}
	}
	return false
}

func (s *Atelet) collectActorDir(ctx context.Context, uid string, dryRun bool) {
	if ctx.Err() != nil || !s.actorLocks.Lock(ctx, uid) {
		return
	}
	defer s.actorLocks.Unlock(uid)
	if ctx.Err() != nil {
		return
	}

	s.sweepMu.Lock()
	sweeping := s.leftoverSweeps[uid] != nil
	s.sweepMu.Unlock()
	info, err := os.Lstat(ateletpath.ActorPath(uid))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			slog.WarnContext(ctx, "Failed to check actor directory", slog.String("actor_uid", uid), slog.Any("err", err))
		}
		return
	}
	if sweeping || !info.IsDir() || actorDirHasLocalState(ctx, uid) {
		return
	}
	if dryRun {
		slog.InfoContext(ctx, "Would reclaim directory of gone actor", slog.String("actor_uid", uid))
		return
	}
	slog.InfoContext(ctx, "Reclaiming directory of gone actor", slog.String("actor_uid", uid))
	if err := actordirs.RemoveActorDirs(uid); err != nil {
		slog.WarnContext(ctx, "Failed to reclaim directory of gone actor", slog.String("actor_uid", uid), slog.Any("err", err))
	}
}
