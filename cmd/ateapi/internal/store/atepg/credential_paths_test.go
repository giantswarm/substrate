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

package atepg

import (
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
	"go.ate.dev/substrate/api/ateapi/v1"
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestMigrateCredentialPaths(t *testing.T) {
	ctx := t.Context()
	db := stdlib.OpenDBFromPool(requirePool(t))
	t.Cleanup(func() { _ = db.Close() })
	tx, err := db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()
	_, err = tx.ExecContext(ctx, "CREATE TEMP TABLE actor_egress_policies (atespace text, actor_name text, proto bytea); CREATE TEMP TABLE actor_templates (atespace text, name text, proto bytea)")
	require.NoError(t, err)
	scoped := &ateapi.CredentialHeader{Header: "Authorization", CredentialUri: "ate-secret://fixture/p/scoped"}
	scoped.ProtoReflect().SetUnknown(protowire.AppendString(protowire.AppendTag(nil, 5, protowire.BytesType), "/api/"))
	fallback := &ateapi.CredentialHeader{Header: "Authorization", CredentialUri: "ate-secret://fixture/p/default"}
	rules := []*ateapi.EgressRule{{Https: &ateapi.HttpsRule{Effects: &ateapi.HttpRuleEffects{ReplaceHeaders: []*ateapi.CredentialHeader{fallback, scoped}}}}}
	for _, row := range []struct {
		table   string
		message proto.Message
	}{
		{"actor_egress_policies", &ateapi.EgressPolicy{Rules: rules}},
		{"actor_templates", &ateapi.ActorTemplate{GoldenEgressPolicy: &ateapi.EgressPolicyTemplate{Rules: rules}}},
	} {
		wire, err := proto.Marshal(row.message)
		require.NoError(t, err)
		_, err = tx.ExecContext(ctx, "INSERT INTO "+row.table+" VALUES ('workspace','example',$1)", wire)
		require.NoError(t, err)
	}
	require.NoError(t, migrateCredentialPaths(ctx, tx))
	for _, table := range []string{"actor_egress_policies", "actor_templates"} {
		var wire []byte
		require.NoError(t, tx.QueryRowContext(ctx, "SELECT proto FROM "+table).Scan(&wire))
		policy := new(ateapi.EgressPolicy)
		if table == "actor_templates" {
			template := new(ateapi.ActorTemplate)
			require.NoError(t, proto.Unmarshal(wire, template))
			policy.Rules = template.GetGoldenEgressPolicy().GetRules()
		} else {
			require.NoError(t, proto.Unmarshal(wire, policy))
		}
		effects := policy.GetRules()[0].GetHttps().GetEffects()
		require.Len(t, effects.ReplaceHeaders, 1)
		require.True(t, proto.Equal(fallback, effects.ReplaceHeaders[0]))
		require.Len(t, effects.PathHeaderReplacements, 1)
		require.Equal(t, "/api/", effects.PathHeaderReplacements[0].PathPrefix)
		require.Len(t, effects.PathHeaderReplacements[0].ReplaceHeaders, 1)
		require.Equal(t, scoped.CredentialUri, effects.PathHeaderReplacements[0].ReplaceHeaders[0].CredentialUri)
		require.Empty(t, effects.PathHeaderReplacements[0].ReplaceHeaders[0].ProtoReflect().GetUnknown())
	}
	require.NoError(t, migrateCredentialPaths(ctx, tx))
}
