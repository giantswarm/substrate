---
id: resources-schema-url-every-semconv-import-follow
fork: substrate
theme: chart-knobs
category: bugfix
status: carried
commits:
  - 'fix(otel): use the semantic conventions of the SDK''s own detectors'
upstream:
  outcome: to-file
  refs: []
  exit: 'every binary of the agent-substrate/substrate pin builds its startup resource on the semantic conventions of its SDK''s detectors, so the merge keeps the schema URL, as `TestNewResourceDefaults` (`internal/serverboot`) and the atepg tracing test prove; the re-pin onto such a pin drops the commit'
depends_on: []
verified: 2026-12-17
---
# The resource's schema URL and every `semconv` import follow the semantic conventions of the SDK's …

## Change

The resource's schema URL and every `semconv` import follow the semantic conventions of the SDK's own detectors (v1.43.0 for `go.opentelemetry.io/otel/sdk` v1.45.0); `TestNewResourceDefaults` asserts the resource keeps the SDK's schema URL

## Reason

ate-api, ate-controller and atelet logged `partial telemetry resource: conflicting Schema URL .../1.40.0 and .../1.43.0` at every start and exported a resource without a schema URL; `newResource` tolerates `ErrSchemaURLConflict`, so no test saw it

## History

not filed; upstream `main` carries the same v1.40.0 imports since its SDK bump to v1.45.0

`04c3342f`; also [#129](https://github.com/giantswarm/substrate/pull/129) (`fix(otel): use the semantic conventions of the SDK's own detectors`)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: align with the SDK's detectors.

2026-12-17: queued for agent-substrate/substrate, `b441a419c` in `cmd/ateapi/internal/store/atepg/tracing.go`, `tracing_test.go` and the semconv imports of `internal/ateclient/builder.go`, `cmd/atelet/main.go` and `internal/otlprelay/relay.go` that differ from the SDK's, to be filed after GA.
