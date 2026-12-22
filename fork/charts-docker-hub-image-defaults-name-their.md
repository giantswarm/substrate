---
id: charts-docker-hub-image-defaults-name-their
fork: substrate
theme: chart-knobs
category: bugfix
status: carried
commits:
  - 'fix(chart): name the registry of every Docker Hub image default'
upstream:
  outcome: to-file
  refs: []
  exit: 'the kagent-dev/substrate pin qualifies the same image references with their registry: the chart''s `images.rustfs`, `images.awsCli` and `images.busybox` defaults and the RustFS and AWS CLI images of `manifests/ate-install/rustfs.yaml`; the re-pin onto such a pin drops the commit'
depends_on: []
verified: 2026-12-17
---
# The chart's Docker Hub image defaults name their registry

## Change

The chart's Docker Hub image defaults name their registry: on the line they are the gsoci copies giantswarm/retagger mirrors (`images.rustfs`, `images.awsCli`, `images.busybox` → `gsoci.azurecr.io/giantswarm/rustfs:1.0.3`, `gsoci.azurecr.io/giantswarm/aws-cli:2.38.5`, `gsoci.azurecr.io/giantswarm/busybox:1.36`, each pinned by digest), and `manifests/ate-install/rustfs.yaml` names the same RustFS and AWS CLI images. `images.awsCli` is the `rustfs-bucket-init` Job's image and a Job's pod template is immutable, so the chart README's upgrade notes have an installation delete the completed Job before `helm upgrade`; `charts/substrate/tests/rustfs_test.yaml` holds the defaults

## Reason

which registry a short name means is the node runtime's call, and only containerd defaults it to docker.io — CRI-O (short-name mode enforcing, the containers-common alias table only) refuses `rustfs/rustfs`, `postgres` and `amazon/aws-cli` with `ImageInspectError: … returns ambiguous list`. On a bare-metal installation (containerd Sparks, CRI-O control planes, no taints) a drain rescheduled rustfs onto a CRI-O node on 2026-09-17 and the snapshot store was gone for 25 min; the bundled postgres and the bucket-init Job carry the same exposure. The installation overrides `substrate.images.*` in the meta chart until a release of the line ships this. On the line the `docker.io` names are superseded by the gsoci copies (next row); this row's upstream-shaped form is what upstream gets

## History

to file: the upstream-shaped patch is branch [`upstream/qualified-image-refs`](https://github.com/giantswarm/substrate/tree/upstream/qualified-image-refs) here (`27ae1f9`, on the mirror `main`); upstream's `manifests/ate-install/**` carry the same short names (rustfs, aws-cli, postgres; in `kind/` prometheus, otel, jaeger, envoy) and should travel with it; `images.awsCli` moved to the gsoci copy with the hook row below

`735555b1` ([#42](https://github.com/giantswarm/substrate/pull/42)), [#43](https://github.com/giantswarm/substrate/pull/43)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: fully qualified defaults; `images.awsCli` change needs the Job delete T README:208-212 already documents.

2026-12-17: at the line's head `charts/substrate/values.yaml` defaults `images.rustfs` to `docker.io/rustfs/rustfs:1.0.3@sha256:…`, `images.awsCli` to `docker.io/amazon/aws-cli:2.38.5@sha256:…` and `images.busybox` to `docker.io/library/busybox:1.36` (the pin deploys no PostgreSQL), and `manifests/ate-install/rustfs.yaml` names the same RustFS and AWS CLI images; the chart README's upgrade notes tell an installation with RustFS to delete the completed `rustfs-bucket-init` Job before `helm upgrade`. Queued for kagent-dev/substrate as the branch `upstream/qualified-image-refs`, carrying the `e41d1654f` chart values, the RustFS manifest and that upgrade step, to be filed after GA.

2026-12-22: the defaults move to the gsoci copies on the 2.x line, so an installation pulls no third-party image off gsoci (the agent platform's `tests/verify-substrate-images.py` requires it); the upstream-shaped branch keeps the `docker.io` names.
