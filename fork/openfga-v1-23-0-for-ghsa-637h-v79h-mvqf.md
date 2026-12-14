---
id: openfga-v1-23-0-for-ghsa-637h-v79h-mvqf
fork: substrate
theme: version-pins
category: pin
status: carried
commits:
  - 'Bump github.com/openfga/openfga to v1.23.0 (GHSA-637h-v79h-mvqf)'
upstream:
  outcome: merged
  refs: [agent-substrate/substrate#4412]
  exit: 'drops at the first pin that contains agent-substrate/substrate#4412 (its manifests were regenerated on the line, so by subject, not patch identity)'
depends_on: []
verified: 2026-12-14
---
# Bump github.com/openfga/openfga to v1.23.0 (GHSA-637h-v79h-mvqf)

## Change

The root module requires github.com/openfga/openfga v1.23.0 and the versions it needs (controller-runtime v0.25.2, pgx v5.11.0, goose v3.29.0, the OpenTelemetry exporters), vendored, with the cel.dev/cel-go license.

## Reason

govulncheck reports GO-2026-7047 (GHSA-637h-v79h-mvqf) in openfga v1.20.0, reachable from the ate-api authorizer, and the line's security check refuses it.

## History

2026-12-14: picked with `cherry-pick -x` from upstream `main` (`c55dceb17`) onto the compaction candidate (giantswarm/substrate#596); go.mod, go.sum and vendor/ regenerated on the line's dependency set (`hack/update/go-modules.sh`, `hack/update/licenses.sh`).
