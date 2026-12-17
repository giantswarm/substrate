---
id: atelet-dockerconfig-keychain
fork: substrate
theme: chart-knobs
category: feature
status: carried
commits:
  - 'feat(atelet): pull actor images with dockerconfigjson Secrets'
upstream:
  outcome: open
  refs: [kagent-dev/substrate#117, kagent-dev/substrate#88, agent-substrate/substrate#2799]
  exit: 'the pin pulls private actor images with credentials from mounted dockerconfigjson Secrets that a rotation updates without a restart, and its chart wiring and the line''s consumers of `atelet.registryCredentialSecrets` agree on the value; the direct exit is kagent-dev/substrate#117, kagent-dev/substrate#88 and agent-substrate/substrate#2799 are open alternatives'
depends_on: []
verified: 2026-12-17
---
# atelet pulls actor images with dockerconfigjson Secrets

## Change

atelet reads `.dockerconfigjson` files, the content of a `kubernetes.io/dockerconfigjson` Secret, through the repeatable `--image-pull-secret-file` flag, next to the kubelet credential providers. Their credentials are matched to an image as the kubelet matches a Pod's `imagePullSecrets` (URL globbing, most specific key first, Docker Hub's aliases folded onto `index.docker.io`) and tried before the providers'; every lookup re-reads the files, so a rotated Secret needs no restart. The chart's `atelet.registryCredentialSecrets` (`[{name: ...}]`, `charts/substrate` at `8a51153dd`) mounts each Secret read-only and passes its file; the default render is unchanged. Unit tests for the keychain, the chain and the chart wiring.

## Reason

atelet pulls a session's tool images itself and had no pull-secret path: a registry with static credentials needed a credential provider binary on every node, and a cluster whose node image cannot change could not pull private tool images at all. No persisted format changes.

## History

to file — prepared in the fork: branch `upstream/atelet-dockerconfig-keychain`

[#540](https://github.com/giantswarm/substrate/pull/540): the upstream-ready commit, rebase-merged

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): value renamed `atelet.registryCredentialSecrets` (v1.0.1's `imagePullSecrets` means pod pull secrets)..

2026-12-17: the direct exit is open as [kagent-dev/substrate#117](https://github.com/kagent-dev/substrate/pull/117); [kagent-dev/substrate#88](https://github.com/kagent-dev/substrate/pull/88) and [agent-substrate/substrate#2799](https://github.com/agent-substrate/substrate/pull/2799) are open alternatives.
