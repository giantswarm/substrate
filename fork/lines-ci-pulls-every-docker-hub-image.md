---
id: lines-ci-pulls-every-docker-hub-image
fork: substrate
theme: ci-publish-infra
category: infra
status: carried
commits:
  - 'ci(fork): pull Docker Hub images through mirror.gcr.io'
upstream:
  outcome: fork-only
  refs: []
  exit: "Remove when the line's CI no longer runs on GitHub-hosted runners that share Docker Hub's unauthenticated pull limit, or when upstream's CI pulls through a registry mirror"
depends_on: []
verified: 2026-12-08
---
# The line's CI pulls every Docker Hub image through `mirror.gcr.io`, Google's public pull-through …

## Change

The line's CI pulls every Docker Hub image through `mirror.gcr.io`, Google's public pull-through cache of Docker Hub: `hack/create-kind-cluster.sh` takes `DOCKER_HUB_MIRROR` (the host pulls the registry, the KVM probe's busybox and the node image — kind's own default, read from the kind module, or `KIND_NODE_IMAGE` — from it under their Docker Hub names, so docker and kind find them locally; every node's containerd resolves `docker.io` through it, Docker Hub as the fallback, so the install's postgres, rustfs, prometheus, otel collector, jaeger and socat pulls go the same way; a pull the mirror refuses, its per-minute quota being shared, is retried with backoff, 5 attempts from 10 s doubling, then served by Docker Hub, and the log names the source of each image; unset, the script is unchanged), `run-tests` sets `TESTCONTAINERS_HUB_IMAGE_NAME_PREFIX` for the Postgres test containers and installs the Weaver release `hack/verify/metrics.sh` pins, checksum-verified, instead of pulling its image, and both e2e jobs set `DOCKER_HUB_MIRROR`

## Reason

GitHub-hosted runners share IPs that exhaust Docker Hub's unauthenticated pull limit: `run-tests` failed every Postgres-backed test on the pull of `postgres:18-alpine` and both e2e workflows stopped at the kind registry's `registry:3` with `toomanyrequests` ([#241](https://github.com/giantswarm/substrate/issues/241)); the kagent line fixed the same class the same way ([giantswarm/kagent-upstream#340](https://github.com/giantswarm/kagent-upstream/pull/340))

## History

fork-only, never upstream: upstream's CI runs on its own runners and never meets the limit; the script's knobs are unset there and change nothing

[#242](https://github.com/giantswarm/substrate/pull/242) (`ci(fork): pull Docker Hub images through mirror.gcr.io`)

[#537](https://github.com/giantswarm/substrate/pull/537) (`ci(fork): retry a refused mirror pull, then pull from Docker Hub`): a `toomanyrequests` of `mirror.gcr.io` on `registry:3` failed every e2e lane at `Create cluster` ([#535](https://github.com/giantswarm/substrate/issues/535)); gsoci.azurecr.io holds no copy of `registry`, so the pull retries and falls back to Docker Hub

2026-11-27: not replayed at the re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): v1.0.1 reworked `pr-workflow.yaml`; the mirror.gcr.io prefix was not re-applied. Recorded as open in the re-pin record (FORK.md).

2026-12-08: ported onto the v1.0.1 line in one commit with the retry: `hack/create-kind-cluster.sh` takes `DOCKER_HUB_MIRROR` as before, and `pr-workflow` (`run-tests` `TESTCONTAINERS_HUB_IMAGE_NAME_PREFIX`, `e2e-test` `DOCKER_HUB_MIRROR`) and `helm-e2e` set it. The Weaver release install that kept `hack/verify/metrics.sh` off Docker Hub is part of `fork-infrastructure-release-asset-cache`. Workflow and script only; not run locally.
