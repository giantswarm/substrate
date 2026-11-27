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

package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestCRDsRejectInvalidArgumentsBeforeLoadingClients(t *testing.T) {
	for _, phase := range []string{"prepare", "restore"} {
		for _, scenario := range []struct {
			name      string
			arguments []string
			wantUsage bool
		}{
			{name: "verify", arguments: []string{"--verify"}},
			{name: "positional before verify", arguments: []string{"extra", "--verify"}, wantUsage: true},
			{name: "positional", arguments: []string{"extra"}, wantUsage: true},
		} {
			t.Run(phase+"/"+scenario.name, func(t *testing.T) {
				stateDir := filepath.Join(t.TempDir(), "state")
				kubeconfig := filepath.Join(t.TempDir(), "missing-kubeconfig")
				arguments := []string{"crds", phase, "--state-dir", stateDir, "--kubeconfig", kubeconfig}
				err := run(t.Context(), append(arguments, scenario.arguments...), io.Discard)
				if scenario.wantUsage {
					if !errors.Is(err, errUsage) {
						t.Fatalf("run() error = %v, want %v", err, errUsage)
					}
				} else if err == nil || err.Error() != "--verify is not supported for crds; use --dry-run to inspect changes" {
					t.Fatalf("run() error = %v, want unsupported --verify", err)
				}
				if _, err := os.Stat(stateDir); !errors.Is(err, os.ErrNotExist) {
					t.Fatalf("state directory exists or could not be checked: %v", err)
				}
			})
		}
	}
}
