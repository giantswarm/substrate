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
	"fmt"

	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/cmd/ateapi/internal/apivalidation"
	"go.ate.dev/substrate/cmd/ateapi/internal/ateletauth"
	"go.ate.dev/substrate/internal/apierror"
	"go.ate.dev/substrate/internal/resources"
)

func (s *Server) ListGoneActors(ctx context.Context, request *ateapi.ListGoneActorsRequest) (*ateapi.ListGoneActorsResponse, error) {
	caller, err := ateletauth.Authenticate(ctx, s.ateletSPIFFEID)
	if err != nil {
		return nil, err
	}
	if errs := apivalidation.ValidateListGoneActorsRequest(ctx, request); len(errs) > 0 {
		return nil, resources.ToAPIError(errs)
	}
	if request.GetNodeName() != caller.NodeName {
		return nil, apierror.PermissionDenied("caller is not on the requested node")
	}
	existing, err := s.store.ListExistingActorUIDs(ctx, request.GetActorUids())
	if err != nil {
		return nil, fmt.Errorf("checking actor existence: %w", err)
	}
	present := make(map[string]struct{}, len(existing))
	for _, uid := range existing {
		present[uid] = struct{}{}
	}
	response := &ateapi.ListGoneActorsResponse{}
	for _, uid := range request.GetActorUids() {
		if _, ok := present[uid]; !ok {
			response.GoneActorUids = append(response.GoneActorUids, uid)
		}
	}
	return response, nil
}
