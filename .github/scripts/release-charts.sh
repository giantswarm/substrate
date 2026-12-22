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

# Fork (giantswarm/substrate): stamps and packages every chart under charts/
# for a release, the publish pipeline's charts job and the release preflight
# alike, into dist/<chart>-<version>.tgz.
#
#   release-charts.sh <version> <registry> <agentgateway-image>
#
# <registry> is the image registry with its path (gsoci.azurecr.io/giantswarm/substrate).
# A chart with an `image:` block gets image.registry, image.repository and
# image.tag; the substrate chart also gets images.agentgateway. Every image the
# packaged charts render with their defaults must then be on gsoci.

set -o errexit -o nounset -o pipefail

version="${1:?version}"
registry="${2:?registry}"
agentgateway="${3:?agentgateway image}"
root="$(cd "$(dirname "$0")/../.." && pwd)"
cd "${root}"

substrate_values=charts/substrate/values.yaml
# The agentgateway stamp anchors on the key, not on upstream's value:
# upstream moves that value between pins.
test "$(grep -c '^  agentgateway: ' "${substrate_values}")" = 1
# The chart default must already be the pinned build: the egress config is
# written for its schema, and helm-e2e installs the unstamped chart.
if [ "$(sed -n 's/^  agentgateway: //p' "${substrate_values}")" != "${agentgateway}" ]; then
  echo "ERROR: ${substrate_values} images.agentgateway differs from ${agentgateway}; move both together" >&2
  exit 1
fi

mkdir -p dist
for chart_yaml in charts/*/Chart.yaml; do
  chart_dir="$(dirname "${chart_yaml}")"
  chart="$(basename "${chart_dir}")"
  values="${chart_dir}/values.yaml"
  if [ -f "${values}" ] && grep -q '^image:$' "${values}"; then
    # image.registry is the host and image.repository the path (the chart's
    # registry/repository split); the component name follows.
    sed -i \
      -e "s|^  registry: ghcr.io$|  registry: ${registry%%/*}|" \
      -e "s|^  repository: kagent-dev/substrate$|  repository: ${registry#*/}|" \
      -e "s|^  tag: \"\"$|  tag: \"${version}\"|" \
      "${values}"
    grep -q "^  registry: ${registry%%/*}$" "${values}"
    grep -q "^  repository: ${registry#*/}$" "${values}"
    grep -q "^  tag: \"${version}\"$" "${values}"
  fi
  if [ -f "${values}" ] && grep -n "kagent-dev/substrate" "${values}"; then
    echo "ERROR: ${values} still references upstream's registry after stamping" >&2
    exit 1
  fi
  helm package "${chart_dir}" --destination dist --version "${version}" --app-version "${version}" >/dev/null
  echo "packaged ${chart} ${version}"
done

failed=0
# The third-party image defaults, rendered or not, are gsoci copies.
while read -r key image; do
  case "${image}" in
    gsoci.azurecr.io/*) ;;
    *)
      echo "ERROR: ${substrate_values} images.${key%:} defaults to ${image}, which is not on gsoci" >&2
      failed=1
      ;;
  esac
done < <(awk '/^images:/{in_images=1; next} /^[^[:space:]#]/{in_images=0} in_images && /^  [A-Za-z0-9]+: /{print $1, $2}' "${substrate_values}")
for archive in dist/*-"${version}".tgz; do
  count=0
  while read -r image; do
    count=$((count + 1))
    case "${image}" in
      gsoci.azurecr.io/*) ;;
      *)
        echo "ERROR: $(basename "${archive}") renders ${image}, which is not on gsoci" >&2
        failed=1
        ;;
    esac
  done < <(helm template release "${archive}" --namespace ate-system |
    sed -n 's/^[[:space:]]*-\{0,1\}[[:space:]]*image:[[:space:]]*"\{0,1\}\([^"[:space:]]*\)"\{0,1\}$/\1/p' | sort -u)
  echo "$(basename "${archive}"): ${count} image(s) checked"
done
exit "${failed}"
