---
id: require-go-jose-v4-1-8
fork: substrate
theme: version-pins
category: pin
status: carried
commits:
  - 'fix(deps): bump github.com/go-jose/go-jose/v4 to v4.1.8 for CVE-2026-116587'
upstream:
  outcome: drops-at-repin
  refs: []
  exit: 'the re-pin onto an upstream commit whose modules require github.com/go-jose/go-jose/v4 v4.1.6 or later (the fix of GHSA-mgcc-cww5-fp2q) does not replay the commit; agent-substrate/substrate `main`''s Go module, which requires v4.1.6, is the candidate'
depends_on: []
verified: 2026-12-17
---
# Require `github.com/go-jose/go-jose/v4` v4.1.8

## Change

Require `github.com/go-jose/go-jose/v4` v4.1.8 in the root module and its vendor directory, indirect (`go get github.com/go-jose/go-jose/v4@v4.1.8 && go mod tidy && go mod vendor`). `hack/tools/ko/go.mod`, the ko tool's own module, remains at v4.1.4. Nothing else moves.

## Reason

CVE-2026-116587 (HIGH, a denial of service, fixed in 4.1.6) in v4.1.4, which ate-api reaches through `github.com/spiffe/go-spiffe/v2`. The trivy scan of the CircleCI publish fails on it for the `ateapi` and `atelet` images, so no release from 1.18.0-rc.4 on published its images' charts.

## History

not for upstream as such: changes versions only. On 2026-11-05 agent-substrate/substrate and kagent-dev/substrate `main` both require v4.1.4.

[#556](https://github.com/giantswarm/substrate/pull/556) (`fix(deps): bump github.com/go-jose/go-jose/v4 to v4.1.8 for CVE-2026-116587`)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: keep v4.1.8.

2026-12-17: the root module and `vendor/modules.txt` pin v4.1.8; `hack/tools/ko/go.mod` remains at v4.1.4. v4.1.6 is the minimum fixed by [GHSA-mgcc-cww5-fp2q](https://github.com/advisories/GHSA-mgcc-cww5-fp2q). agent-substrate/substrate `main`'s Go module requires v4.1.6 and is the candidate mechanism; the line keeps the commit until the re-pin includes a patched dependency.
