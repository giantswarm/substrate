---
id: fork-infrastructure-release-asset-cache
fork: substrate
theme: ci-publish-infra
category: infra
status: carried
commits:
  - 'ci(fork): cache and retry release asset downloads'
upstream:
  outcome: fork-only
  refs: [giantswarm/substrate#577]
  exit: Remove when the fork no longer owns these CI workflows.
depends_on: []
verified: 2026-12-08
---
# CI release asset caches

## Change

Cache Weaver and helm-unittest archives and checksums by version and runner
platform, and the installed envtest control plane by version selector and tool
lockfile. Retry cold downloads with bounded backoff; verify archive checksums
on both cold and warm runs. Publish a downloaded file only after curl succeeds.

See [CI release asset caches](../docs/dev/ci-release-asset-cache.md) for cache
paths and keys, retry behavior, checksum failures, and invalidation.

## Reason

Transient release-download failures must not invalidate cached tools or hold
unrelated pull requests. The fork owns these workflow setup steps.

## History

Release-download 504s exposed the uncached setup paths. The fork now retains
verified archives and the installed envtest control plane between CI runs.

2026-11-27: re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): folded into the fork infrastructure commit (fork-only files carried whole).

2026-12-08: wired at the re-pin onto v1.0.1: the 2026-11-27 fold carried the scripts and the doc but no workflow ran them. `run-tests` now runs the download fault-injection tests, caches and installs the pinned Weaver, and prepares envtest with retries from a cache keyed on its selector and lockfile; `helm-verify` caches and installs helm-unittest and runs `helm unittest` on the four charts (v1.0.1's workflows run no chart tests). CircleCI downloads none of these assets. Workflow-only; the fault-injection test passes locally.
