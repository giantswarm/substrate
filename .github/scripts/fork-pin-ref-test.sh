#!/usr/bin/env bash

# Copyright 2026 The Agent Substrate Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Fork (giantswarm/substrate): fixture runs of fork-pin-ref.sh.

set -o errexit -o nounset -o pipefail

PIN_REF="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/fork-pin-ref.sh"

dir="$(mktemp -d)"
trap 'rm -rf "${dir}"' EXIT
failures=0

g() { git -C "${dir}" -c user.name=pin-test -c user.email=pin-test@example.invalid -c commit.gpgsign=false -c tag.gpgsign=false "$@"; }

# case <name> <want exit code> <want output> <pin>
case_() {
  local name="$1" want="$2" out="$3" pin="$4" got=0 printed
  printed="$(cd "${dir}" && "${PIN_REF}" "${pin}" 2>/dev/null)" || got=$?
  if [[ "${got}" != "${want}" || "${printed}" != "${out}" ]]; then
    echo "FAIL ${name}: exit ${got} printing '${printed}', want ${want} printing '${out}'"
    failures=$((failures + 1))
  else
    echo "ok   ${name}"
  fi
}

g init -q -b line
g commit -q --allow-empty -m upstream-1
g tag -a upstream/v1.0.0 -m v1.0.0
up1="$(g rev-parse HEAD)"
g commit -q --allow-empty -m upstream-2
up2="$(g rev-parse HEAD)"
g update-ref refs/remotes/upstream/main HEAD
g commit -q --allow-empty -m carried-1
carried="$(g rev-parse HEAD)"
g tag -a v1.0.0 -m "line release"
g tag -a v1.18.0 -m "line release"
g tag "${up1:0:12}" HEAD

case_ "an upstream tag resolves under upstream/" 0 refs/tags/upstream/v1.0.0 v1.0.0
case_ "a fork release with no upstream tag of that name is refused" 1 "" v1.18.0
case_ "a commit upstream main contains resolves to its full id" 0 "${up2}" "${up2}"
case_ "an abbreviated upstream commit resolves to its full id" 0 "${up2}" "${up2:0:12}"
case_ "a commit only the line carries is refused" 1 "" "${carried}"
case_ "a fork tag named like an upstream commit id is refused" 1 "" "${up1:0:12}"
case_ "a fork branch is refused" 1 "" line
case_ "a name escaping the upstream namespace is refused" 1 "" ../../heads/line
case_ "an empty pin is refused" 1 "" ""

if [[ "${failures}" -gt 0 ]]; then
  echo "${failures} case(s) failed"
  exit 1
fi
