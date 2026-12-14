---
id: helm-e2e-pins-azure-setup-helm-v4
fork: substrate
theme: ci-publish-infra
category: pin
status: dropped
commits:
  - 'ci: pin setup-helm and the Helm version in helm-e2e'
upstream:
  outcome: to-file
  refs: [kagent-dev/substrate#86, kagent-dev/substrate#96]
  exit: "Stays dropped: setup-helm is pinned by commit upstream (kagent-dev/substrate#86, 9d1968a9), v1.0.1's helm-e2e installs no Helm plugin, and helm-verify keeps its `version` input; kagent-dev/substrate#96 (open) proposes the version input upstream"
  class: 5
  destination: 'kagent-dev/substrate#96 (version input on azure/setup-helm in helm-e2e.yaml and helm-verify.yaml); the SHA pin half is upstream since kagent-dev/substrate#86 (9d1968a9)'
  first_step: 'a maintainer reviews kagent-dev/substrate#96 and approves its workflow runs'
  source: 'upstream/helm-version-pin@fd43d8446 (+4, merges cleanly on kagent-dev/substrate main); upstream/helm-e2e-pin-setup-helm@5b47d3578 is retired (it conflicts with #86)'
  test: 'the helm-e2e and helm-verify logs show Helm v4.3.1; azure/setup-helm v4.3.1 without a version falls back to v3.18.4 when its latest-version lookup fails (src/run.ts:13,49-59)'
  recheck: '2026-11-17, then each Substrate re-pin'
  owner: QuentinBisson
  draft: issuecomment-6301362157
  decision: issuecomment-6301358702
  couplings: [compat-migrations]
depends_on: []
verified: 2026-12-08
---
# helm-e2e pins `azure/setup-helm` to its v4.3.1 release by commit and installs Helm v4.3.0 on every …

## Change

helm-e2e pins `azure/setup-helm` to its v4.3.1 release by commit and installs Helm v4.3.0 on every run (`with: version: v4.3.0`)

## Reason

the action ran without a version and installed whatever Helm it resolved that day: a run got Helm 3.18.4 instead of Helm 4, and the step's `helm plugin install … --verify=false`, a Helm 4 flag, failed with `unknown flag: --verify` until a rerun ([#246](https://github.com/giantswarm/substrate/issues/246)). Workflow-only

## History

to file: the upstream-shaped patch is branch [`upstream/helm-e2e-pin-setup-helm`](https://github.com/giantswarm/substrate/tree/upstream/helm-e2e-pin-setup-helm) here (`5b47d357`, on kagent-dev/substrate `main` @ `9c4b1fb5`, DCO-signed; its message is the pull-request text). kagent-dev/substrate's own helm-e2e carries the same unpinned step; agent-substrate/substrate has no helm-e2e. A team member opens the kagent-dev/substrate pull request. Falls away at the re-pin onto the first release that carries it

[#275](https://github.com/giantswarm/substrate/pull/275): `git cherry-pick -x` of `5b47d357`, adapted to the line's indentation

2026-10-20: placed by the T16 ci-publish-infra theme review (the decision comment is `upstream.decision` on the theme issue): the SHA pin is upstream (kagent-dev/substrate#86, `9d1968a9`); the Helm version goes upstream as its own pull request; the commit rides the Substrate conversion re-pin of the compat-migrations theme.

2026-10-23: opened as kagent-dev/substrate#96, ready for review, from `upstream/helm-version-pin` (`fd43d844`); Helm v4.3.1 is still the latest Helm 4 release.

2026-11-27: not replayed at the re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): v1.0.1 reworked `helm-e2e.yaml`; not re-applied (helm-verify keeps the pin). Recorded as open in the re-pin record (FORK.md).

2026-12-08: stays dropped, not ported: v1.0.1's helm-e2e takes the SHA-pinned `azure/setup-helm` from upstream and installs no Helm plugin, so the unversioned install that broke `helm plugin install --verify=false` has no consumer there; helm-unittest is installed by the release asset cache in helm-verify, which pins Helm v4.3.0.
