---
id: pin-go-1-27-4
fork: substrate
theme: version-pins
category: pin
status: carried
commits:
  - 'chore(deps): line pins'
  - 'fix(deps): require Go 1.27.5 for the standard library''s security fixes'
upstream:
  outcome: drops-at-repin
  refs: [giantswarm/substrate#582, giantswarm/substrate#581]
  exit: 'Drops when the upstream pin selects Go 1.27.4 or later for the root and plugin modules.'
depends_on: []
verified: 2026-12-14
---
# Require Go 1.27.4

## Change

The root module and GCP Secret Manager plugin require Go 1.27.4. Their
security scans select Go from go.mod. The apitool module also requires
1.27.4 because it imports the root module through a local replacement.
Standalone development-tool modules keep their existing minimum versions;
CI runs them with the Go version selected from the root module.

## Reason

GO-2026-6859 is an HTTP/1 server crash caused by a MaxBytesReader header
race in net/http. Both required module scans report reachable paths under
Go 1.27.3 and identify Go 1.27.4 as the fixed release. The security checks
remain enabled without exclusions.

## History

The failure on e77170e35641441c29b7bda52ed565cf6ba33f3b blocked the release
asset cache change. The toolchain repair is included in the same pull request.

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: require go 1.27.4.

2026-12-14: the root and apitool modules require Go 1.27.5, which fixes GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052 (govulncheck on the compaction candidate, giantswarm/substrate#596).
