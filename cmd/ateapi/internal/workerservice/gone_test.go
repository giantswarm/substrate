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

package workerservice

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"

	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/cmd/ateapi/internal/ateletauth/ateletauthtest"
	"go.ate.dev/substrate/cmd/ateapi/internal/store"
	"go.ate.dev/substrate/internal/apierror"
)

type actorExistenceStore struct {
	store.Interface
	requested []string
	existing  []string
	err       error
}

func (s *actorExistenceStore) ListExistingActorUIDs(_ context.Context, uids []string) ([]string, error) {
	s.requested = slices.Clone(uids)
	return s.existing, s.err
}

func TestListGoneActors(t *testing.T) {
	present, absent := uuid.NewString(), uuid.NewString()
	onNode := ateletauthtest.ContextWith(ateletauthtest.CertOn(t, testNode))
	requested := []string{present, absent}
	unavailable := errors.New("store unavailable")
	tooMany := make([]string, 257)
	for i := range tooMany {
		tooMany[i] = uuid.NewString()
	}

	for _, test := range []struct {
		name      string
		ctx       context.Context
		node      string
		uids      []string
		existing  []string
		storeErr  error
		wantCode  codes.Code
		wantQuery bool
		wantGone  []string
	}{
		{name: "returns only absent UIDs", ctx: onNode, node: testNode, uids: requested, existing: []string{present}, wantQuery: true, wantGone: []string{absent}},
		{name: "all present", ctx: onNode, node: testNode, uids: requested, existing: requested, wantQuery: true},
		{name: "store error", ctx: onNode, node: testNode, uids: requested, existing: []string{present}, storeErr: unavailable, wantQuery: true, wantCode: codes.Internal},
		{name: "missing certificate", ctx: t.Context(), node: testNode, uids: requested, wantCode: codes.Unauthenticated},
		{name: "wrong identity", ctx: ateletauthtest.ContextWith(ateletauthtest.CertIn(t, "other-namespace", testNode)), node: testNode, uids: requested, wantCode: codes.PermissionDenied},
		{name: "wrong node", ctx: onNode, node: "another-node", uids: requested, wantCode: codes.PermissionDenied},
		{name: "missing node", ctx: onNode, uids: requested, wantCode: codes.InvalidArgument},
		{name: "missing UIDs", ctx: onNode, node: testNode, wantCode: codes.InvalidArgument},
		{name: "malformed UID", ctx: onNode, node: testNode, uids: []string{"invalid"}, wantCode: codes.InvalidArgument},
		{name: "duplicate UID", ctx: onNode, node: testNode, uids: []string{present, present}, wantCode: codes.InvalidArgument},
		{name: "batch too large", ctx: onNode, node: testNode, uids: tooMany, wantCode: codes.InvalidArgument},
	} {
		t.Run(test.name, func(t *testing.T) {
			persistence := &actorExistenceStore{existing: test.existing, err: test.storeErr}
			service := New(persistence, nil, testAteletSPIFFEID, nil, "", nil)
			response, err := service.ListGoneActors(test.ctx, &ateapi.ListGoneActorsRequest{NodeName: test.node, ActorUids: test.uids})
			require.Equal(t, test.wantCode, apierror.Code(err))
			if test.wantCode != codes.OK {
				require.Nil(t, response)
			}
			if test.wantQuery {
				require.Equal(t, test.uids, persistence.requested)
			} else {
				require.Nil(t, persistence.requested)
			}
			require.Equal(t, test.wantGone, response.GetGoneActorUids())
		})
	}
}
