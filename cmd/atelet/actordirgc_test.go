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
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/cmd/atelet/internal/ateletpath"
	"go.ate.dev/substrate/internal/nodepath"
)

type goneActorLookup func(*ateapi.ListGoneActorsRequest) (*ateapi.ListGoneActorsResponse, error)

func (lookup goneActorLookup) ListGoneActors(_ context.Context, request *ateapi.ListGoneActorsRequest, _ ...grpc.CallOption) (*ateapi.ListGoneActorsResponse, error) {
	return lookup(request)
}

func TestCollectActorDirs(t *testing.T) {
	for _, test := range []struct {
		name     string
		dryRun   bool
		empty    bool
		callErr  error
		reclaims bool
	}{
		{name: "confirmed gone", reclaims: true},
		{name: "dry run", dryRun: true},
		{name: "empty answer", empty: true},
		{name: "failed answer", callErr: status.Error(codes.Unavailable, "unavailable")},
		{name: "older server", callErr: status.Error(codes.Unimplemented, "unimplemented")},
	} {
		t.Run(test.name, func(t *testing.T) {
			useTempNodeDirs(t)
			gone, live, tracked, leftover, sweeping, lateRecord := uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString()
			upper := "AAAAAAAA-AAAA-4AAA-AAAA-AAAAAAAAAAAA"
			unrequested := uuid.NewString()
			symlink := uuid.NewString()
			for _, uid := range []string{gone, live, tracked, leftover, sweeping, lateRecord, upper, "unrelated"} {
				require.NoError(t, os.MkdirAll(ateletpath.ActorPath(uid), 0o700))
			}
			require.NoError(t, os.Symlink(ateletpath.ActorPath(live), ateletpath.ActorPath(symlink)))
			require.NoError(t, os.MkdirAll(ateletpath.ActorSnapshotPath(gone), 0o700))
			require.NoError(t, os.MkdirAll(ateletpath.ActorSnapshotPath(tracked), 0o700))
			require.NoError(t, os.WriteFile(ateletpath.ActorSnapshotStateFile(tracked), []byte("snapshot state"), 0o600))
			require.NoError(t, os.WriteFile(ateletpath.LeftoverVolumesFile(leftover), nil, 0o600))

			service := &Atelet{leftoverSweeps: map[string]*leftoverSweep{sweeping: {}}}
			calls := 0
			service.collectActorDirs(t.Context(), goneActorLookup(func(request *ateapi.ListGoneActorsRequest) (*ateapi.ListGoneActorsResponse, error) {
				calls++
				require.Equal(t, "node-1", request.GetNodeName())
				require.ElementsMatch(t, []string{gone, live, sweeping, lateRecord}, request.GetActorUids())
				require.NoError(t, os.WriteFile(ateletpath.ActorSnapshotStateFile(lateRecord), nil, 0o600))
				require.NoError(t, os.MkdirAll(ateletpath.ActorPath(unrequested), 0o700))
				response := &ateapi.ListGoneActorsResponse{}
				if !test.empty {
					response.GoneActorUids = []string{gone, tracked, leftover, sweeping, lateRecord, upper, symlink, unrequested, live + "/../unrelated"}
				}
				return response, test.callErr
			}), "node-1", test.dryRun)
			require.Equal(t, 1, calls)
			for _, uid := range []string{live, tracked, leftover, sweeping, lateRecord, upper, unrequested, "unrelated"} {
				require.DirExists(t, ateletpath.ActorPath(uid))
			}
			require.DirExists(t, ateletpath.ActorSnapshotPath(tracked))
			_, err := os.Readlink(ateletpath.ActorPath(symlink))
			require.NoError(t, err)
			if test.reclaims {
				require.NoDirExists(t, ateletpath.ActorPath(gone))
				require.NoDirExists(t, ateletpath.ActorSnapshotPath(gone))
			} else {
				require.DirExists(t, ateletpath.ActorPath(gone))
				require.DirExists(t, ateletpath.ActorSnapshotPath(gone))
			}
		})
	}
}

func TestCollectActorDirsBatches(t *testing.T) {
	useTempNodeDirs(t)
	uids := make([]string, actorDirGCBatchSize+1)
	for i := range uids {
		uids[i] = uuid.NewString()
		require.NoError(t, os.MkdirAll(filepath.Join(nodepath.ActorsDir, uids[i]), 0o700))
	}
	slices.Sort(uids)
	var batches [][]string
	service := &Atelet{}
	service.collectActorDirs(t.Context(), goneActorLookup(func(request *ateapi.ListGoneActorsRequest) (*ateapi.ListGoneActorsResponse, error) {
		batches = append(batches, request.GetActorUids())
		return &ateapi.ListGoneActorsResponse{GoneActorUids: uids[actorDirGCBatchSize:]}, nil
	}), "node-1", false)
	require.Equal(t, [][]string{uids[:actorDirGCBatchSize], uids[actorDirGCBatchSize:]}, batches)
	require.DirExists(t, ateletpath.ActorPath(uids[0]))
	require.NoDirExists(t, ateletpath.ActorPath(uids[actorDirGCBatchSize]))
}
