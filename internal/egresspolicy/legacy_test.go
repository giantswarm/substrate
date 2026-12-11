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

package egresspolicy

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.ate.dev/substrate/api/ateapi/v1"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestUpgradePathHeaderReplacements(t *testing.T) {
	header := func(name, prefix string) *ateapi.CredentialHeader {
		h := &ateapi.CredentialHeader{Header: name, CredentialUri: "ate-secret://fixture/p/example"}
		if prefix != "" {
			h.ProtoReflect().SetUnknown(protowire.AppendString(protowire.AppendTag(nil, 5, protowire.BytesType), prefix))
		}
		return h
	}
	for _, tc := range []struct {
		name      string
		effects   *ateapi.HttpRuleEffects
		wantError bool
	}{
		{"group by prefix", &ateapi.HttpRuleEffects{ReplaceHeaders: []*ateapi.CredentialHeader{header("A", "/api/"), header("B", "/api/"), header("A", ""), header("A", "/api/v2/")}}, false},
		{"unknown nested restriction", &ateapi.HttpRuleEffects{PathHeaderReplacements: []*ateapi.HttpPathHeaderReplacements{{PathPrefix: "/api/", ReplaceHeaders: []*ateapi.CredentialHeader{header("A", "/api/v2/")}}}}, true},
		{"invalid legacy prefix", &ateapi.HttpRuleEffects{ReplaceHeaders: []*ateapi.CredentialHeader{header("A", "/api/"), header("B", "relative")}}, true},
		{"duplicate scoped header", &ateapi.HttpRuleEffects{ReplaceHeaders: []*ateapi.CredentialHeader{header("A", "/api/"), header("a", "/api/")}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := &ateapi.EgressPolicy{Rules: []*ateapi.EgressRule{{Http: &ateapi.HttpRule{Effects: tc.effects}}}}
			before := proto.CloneOf(policy)
			changed, err := UpgradePathHeaderReplacements(policy)
			if tc.wantError {
				require.Error(t, err)
				require.True(t, proto.Equal(before, policy))
				return
			}
			require.NoError(t, err)
			require.True(t, changed)
			require.Len(t, tc.effects.ReplaceHeaders, 1)
			require.Len(t, tc.effects.PathHeaderReplacements, 2)
			require.Len(t, tc.effects.PathHeaderReplacements[0].ReplaceHeaders, 2)
			require.Equal(t, "/api/v2/", tc.effects.PathHeaderReplacements[1].PathPrefix)
			changed, err = UpgradePathHeaderReplacements(policy)
			require.NoError(t, err)
			require.False(t, changed)
		})
	}
}
