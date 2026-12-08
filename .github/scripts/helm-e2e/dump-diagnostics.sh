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

# Prints the state of the kind cluster after a failed helm-e2e run: the worker
# pools and pods, how each restarted container ended (termination reason, exit
# code, finish time), the current log of every ate-system pod, the previous log
# of every ate-system container that restarted, and the Warning events. A
# container that restarted mid-suite leaves only its new run in the current log.
#
# Used by .github/workflows/helm-e2e.yaml. Every command is best effort.

# The single-quoted strings are Go templates for kubectl.
# shellcheck disable=SC2016
set -o nounset -o pipefail

context="${KUBECTL_CONTEXT:-kind-kind}"
k() { kubectl --context "${context}" "$@"; }

k get workerpool,pods -A -o wide || true

ended='{{range .items}}{{$p := .}}{{range $c := .status.containerStatuses}}{{with $c.lastState.terminated}}'
ended+='{{$p.metadata.namespace}}/{{$p.metadata.name}} {{$c.name}}: restarts={{$c.restartCount}}'
ended+=' reason={{.reason}} exitCode={{.exitCode}} finishedAt={{.finishedAt}}{{"\n"}}{{end}}{{end}}{{end}}'
echo "=== restarted containers ==="
k get pods -A -o go-template="${ended}" || true

for p in $(k get pods -n ate-system -o name 2>/dev/null); do
  echo "=== logs: ate-system/${p} ==="
  k logs -n ate-system "${p}" --all-containers --tail=300 || true
done

previous='{{range .items}}{{$p := .metadata.name}}{{range .status.containerStatuses}}{{if .lastState.terminated}}{{$p}} {{.name}}{{"\n"}}{{end}}{{end}}{{end}}'
k get pods -n ate-system -o go-template="${previous}" 2>/dev/null \
  | while read -r pod container; do
    echo "=== previous logs: ate-system/${pod} ${container} ==="
    k logs -n ate-system "${pod}" -c "${container}" --previous --tail=300 || true
  done

echo "=== warning events ==="
k get events -A --field-selector type=Warning --sort-by=.lastTimestamp || true
