---
id: fork-infrastructure-this-file-readme-pointer-codeowners
fork: substrate
theme: ci-publish-infra
category: infra
status: carried
commits:
  - 'chore(fork): the Giant Swarm line''s CI, publish, sync and ledger checks on kagent-dev/substrate v1.0.1'
  - 'fix(ci): build the line images on the nonroot base .ko.yaml pins'
  - 'ci(fork): the land treats a candidate branch GitHub already deleted as landed'
upstream:
  outcome: fork-only
  refs: []
  exit: 'none while the line builds, signs and publishes its own images and charts to gsoci from CircleCI; it leaves with the fork'
depends_on: []
verified: 2026-12-23
---
# Fork infrastructure

## Change

Fork infrastructure: `FORK.md`, the `fork/` ledger, the README pointer, `CLAUDE.md` (`@FORK.md`, so Claude Code sessions load this file, [#500](https://github.com/giantswarm/substrate/pull/500)), `CODEOWNERS`, `.circleci/config.yml` (the publish to gsoci from CircleCI: the nine regular images for linux/amd64 and linux/arm64, `ateapi`, `atecontroller`, `atelet`, `atenet`, `podcertcontroller`, `ateworker-gvisor`, `kubernetes-secrets`, `objectstore-plugin` and `ate-idp-server`, the tenth, `ate-convert`, being the converter's ([`ate-convert-converts-1x-state-into-2x.md`](ate-convert-converts-1x-state-into-2x.md), `build(ci): an ate-convert image for the 1.x to 2.0 conversion`), the Trivy gate, the two charts, everything signed with the organisation's CircleCI identity; with the `agentgateway-image` pin and the drift check against the chart default — nothing publishes from GitHub Actions and nothing pushes to ghcr.io; upstream's dispatch-only `release.yaml` and `agentgateway-image.yaml` are removed, and `fork-ledger.yaml` fails a tree with a workflow naming ghcr.io), `.github/workflows/sync-upstream.yaml`, `.trivyignore.yaml`, and the branch triggers of `pr-workflow.yaml`, `helm-e2e.yaml`, `govulncheck.yaml` and `helm-verify.yaml` ([#301](https://github.com/giantswarm/substrate/pull/301)) (`main` → `giantswarm` and `sync/**` — a re-pin candidate is a rebased branch, so a pull request from it runs no `pull_request` workflow; the push runs the suites and the chart check — govulncheck also on pull requests); the residual `actions/checkout` v5.1.0 pins of `helm-verify.yaml` and `helm-e2e.yaml` and helm-verify's Helm v4.3.0 ([`helm-verify-pins-actions-checkout-v5-1.md`](helm-verify-pins-actions-checkout-v5-1.md)); the chart default `images.agentgateway` and its comment (`7a1263d0`, the rest of #9 after upstream #28 made the same frontend-policy move); `hack/util/verify-boilerplate.py` skips the files the organisation's repository alignment writes here (`.github/workflows/zz_generated.*`, `.pre-commit-config.yaml`, `.yamllint.yaml`, `.nancy-ignore.generated`, `DCO`), which carry no license header; the ledger check `.github/workflows/fork-ledger.yaml` with `.github/scripts/fork-ledger.sh` and its fixture runs ([#206](https://github.com/giantswarm/substrate/pull/206)), its step keeping the ledger's citations public, `.github/scripts/fork-public-links.sh` with its fixture runs (#454), the land accepting a candidate GitHub already shows merged ([#222](https://github.com/giantswarm/substrate/pull/222)), the publish pipeline's `release-tag` job refusing a release tag whose commit carries another version's release tag, `.github/scripts/release-tag.sh` with its fixture runs (#460); `.circleci/Dockerfile`'s runtime stage on `gcr.io/distroless/static-debian13:nonroot`, the base `.ko.yaml` pins, so the CircleCI-built images run as the same non-root user as upstream's ko builds (`fix(ci): build the line images on the nonroot base .ko.yaml pins`, its own commit)

## Reason

the line's CI, publishing and sync

## History

not for upstream

the `giantswarm` branch history; also [#568](https://github.com/giantswarm/substrate/pull/568) (`ci(e2e): run the networking suite on the Envoy ext_proc dataplane`), [#546](https://github.com/giantswarm/substrate/pull/546) (`ci(fork): the ledger header check requires the Go yq`), [#538](https://github.com/giantswarm/substrate/pull/538) (`ci(fork): a pull request closes no issue by keyword`), [#506](https://github.com/giantswarm/substrate/pull/506) (`ci(e2e): read helm-e2e's whole logs before the atelet restart lane deletes them`), [#460](https://github.com/giantswarm/substrate/pull/460) (`ci(fork): refuse a release tag on a commit that already carries another version's tag`), [#47](https://github.com/giantswarm/substrate/pull/47) (`ci(fork): remove upstream's release.yaml; docs(fork): release table v0.0.30-gs.5`), [#454](https://github.com/giantswarm/substrate/pull/454) (`ci(fork): the ledger cites public repositories only`), [#428](https://github.com/giantswarm/substrate/pull/428) (`ci(fork): remove upstream's agentgateway-image.yaml; fail a workflow naming ghcr.io`), [#197](https://github.com/giantswarm/substrate/pull/197) (`ci(e2e): upload each pod's whole log when the e2e job fails`), [#192](https://github.com/giantswarm/substrate/pull/192) (`fix(sync): delete the candidates a re-pin supersedes`), [#185](https://github.com/giantswarm/substrate/pull/185) (`fix(sync): land a re-pin as the candidate its checks passed on`), [#181](https://github.com/giantswarm/substrate/pull/181) (`fix(ci): validate skips the tagged maintenance branches`), [#97](https://github.com/giantswarm/substrate/pull/97) (`ci: the boilerplate check skips the aligned cliff.toml`), [#93](https://github.com/giantswarm/substrate/pull/93) (`fix(deps): otlploggrpc v0.21.0 for GO-2026-6508`), [#67](https://github.com/giantswarm/substrate/pull/67) (`ci: pin giantswarm/architect orb 10.10.0`), [#62](https://github.com/giantswarm/substrate/pull/62) (`ci: skip the alignment-managed files in the boilerplate check`), [#3](https://github.com/giantswarm/substrate/pull/3) (`ci(fork): the sync cancels the runs the mirror starts and opens hand-over PRs in this repository`), [#2](https://github.com/giantswarm/substrate/pull/2) (`ci(fork): the sync workflow pushes as the HeraldBot GitHub App`), [#1](https://github.com/giantswarm/substrate/pull/1) (`Bootstrap the Giant Swarm line: CI on the giantswarm branch, publishing to ghcr.io/giantswarm/substrate, upstream sync, ledger`)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: image set changes: `ateworker-gvisor`, `ateworker-microvm`, `objectstore-plugin`, `dataplane`, `ate-idp-server`, `kubernetes-secrets`; module path `go.ate.dev/substrate`.

2026-12-17: names `fix(ci): build the line images on the nonroot base .ko.yaml pins`, kept its own commit on the line.

2026-12-17: the publish inventory names the nine regular images of `.circleci/config.yml` at the fork infrastructure commit and the converter's tenth; the exit is the line's own publish and signing.

1.x line: [#54](https://github.com/giantswarm/substrate/pull/54) (`renovate.json5`, Renovate off on the line), [#355](https://github.com/giantswarm/substrate/pull/355) and [#411](https://github.com/giantswarm/substrate/pull/411) (the chart default `images.agentgateway` at the agentgateway line's 2.3.5 and 2.3.6), [#429](https://github.com/giantswarm/substrate/pull/429) (its stable 2.4.0).

2026-12-22: the glibc base of atelet and ate-convert (`.circleci/Dockerfile`, `.ko.yaml`) moves to `gcr.io/distroless/base-debian13@sha256:923cd614…`, which carries the fixed libc6 2.41-12+deb13u6, libssl3t64 3.5.10-1~deb13u1, libzstd1 1.5.7+dfsg-1+deb13u1 and zlib1g 1:1.3.dfsg+really1.3.1-1+deb13u1; the old digest failed the publish's Trivy gate on v2.0.0-rc.1.

2026-12-22: the scan's ignore file is Trivy's YAML form, `.trivyignore.yaml`, so an accepted finding names the paths it covers; it accepts the findings of gVisor's release build bundled in `ate-convert` (`opt/ate-convert/gvisor/**`: Go 1.27.4 stdlib, containerd, grpc, go-jose and x/net, still in gVisor 20261222.0) until 2027-01-31, where the v2.0.0-rc.2 scan stopped the chart publish.

2026-12-22: the architect orb moves from 10.10.0 to 10.21.0 for giantswarm/architect-orb#1006: an image whose digest a release reproduces finds its Rekor entry already logged, and 10.10.0 then skipped the signature and attestation and failed its verify (ate-idp-server, ateworker-gvisor and objectstore-plugin at the first v2.0.0-rc.1 publish); 10.21.0 checks the registry and signs again.

2026-12-22: the publish pushes and signs `substrate-podcert` and `substrate-atelet` beside `substrate-crds` and `substrate`, their images stamped the same way: on v1.0.1 the pod certificate controller and atelet are charts of their own, and agent-platform installs all four.

2026-12-22: `.github/workflows/release-preflight.yaml` runs the release path on pull requests and `sync/**` pushes, with `.github/scripts/release-charts.sh` shared with the charts job: every chart stamped, packaged and checked for non-gsoci images, every image built and scanned with the publish gate. The v2.0.0 candidates failed after their tags on the scan, the signing and the missing charts, each found only then.

2026-12-22: the publish builds, scans and signs `ateworker-microvm` beside `ateworker-gvisor` (the push and validate jobs, `COMPONENTS` and the Dockerfile stage), so a micro-VM `WorkerPool` and the kagent line's micro-VM e2e lanes run the line's own worker.

2026-12-23: the land deletes the candidate branch and fails only if it is still there afterwards ([#593](https://github.com/giantswarm/substrate/pull/593)): GitHub deletes the branch of a pull request it marks merged, and that race failed four complete lands on 2026-12-22.
