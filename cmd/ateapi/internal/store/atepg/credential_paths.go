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
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.ate.dev/substrate/api/ateapi/v1"
	"go.ate.dev/substrate/internal/egresspolicy"
	"google.golang.org/protobuf/proto"
)

func migrateCredentialPaths(ctx context.Context, tx *sql.Tx) error {
	for _, table := range []struct {
		name    string
		key     string
		message proto.Message
	}{
		{"actor_egress_policies", "actor_name", &ateapi.EgressPolicy{}},
		{"actor_templates", "name", &ateapi.ActorTemplate{}},
	} {
		if _, err := tx.ExecContext(ctx, "DECLARE credential_rows CURSOR FOR SELECT atespace, "+table.key+", proto FROM "+table.name+" FOR UPDATE"); err != nil {
			return err
		}
		for {
			var space, name string
			var data []byte
			err := tx.QueryRowContext(ctx, "FETCH NEXT FROM credential_rows").Scan(&space, &name, &data)
			if errors.Is(err, sql.ErrNoRows) {
				break
			}
			if err != nil {
				return err
			}
			if err := proto.Unmarshal(data, table.message); err != nil {
				return fmt.Errorf("%s %s/%s: %w", table.name, space, name, err)
			}
			changed, err := egresspolicy.UpgradePathHeaderReplacements(table.message)
			if err != nil {
				return fmt.Errorf("%s %s/%s: %w", table.name, space, name, err)
			}
			if !changed {
				continue
			}
			encoded, err := proto.Marshal(table.message)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE "+table.name+" SET proto = $1 WHERE CURRENT OF credential_rows", encoded); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, "CLOSE credential_rows"); err != nil {
			return err
		}
	}
	return nil
}
