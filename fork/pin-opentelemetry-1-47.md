---
id: pin-opentelemetry-1-47
fork: substrate
theme: version-pins
category: pin
status: carried
commits:
  - 'test: clear lint diagnostics in migrated logging tests'
  - 'fix(deps): require OpenTelemetry 1.47.0 and use its log provider API'
upstream:
  outcome: drops-at-repin
  refs: [giantswarm/substrate#591, giantswarm/substrate#592]
  exit: 'Drop when the upstream pin requires OpenTelemetry 1.47.0 or later and uses the root otel log-provider API.'
depends_on: []
verified: 2026-11-30
---
# OpenTelemetry security and log-provider API

The root module and separate Secret Manager plugin select the fixed OpenTelemetry
SDK and trace API for GO-2026-6974. Log-provider access uses
`otel.GetLoggerProvider` and `otel.SetLoggerProvider`, the supported replacements
for the deprecated `otel/log/global` package in OpenTelemetry 1.47.0.

## History

The security pins cover the stable line and the v1.0.1 re-pin candidate.
