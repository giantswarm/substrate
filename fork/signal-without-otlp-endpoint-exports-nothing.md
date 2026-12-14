---
id: signal-without-otlp-endpoint-exports-nothing
fork: substrate
theme: chart-knobs
category: feature
status: carried
commits:
  - 'fix(chart): no OTLP export when a signal has no endpoint'
upstream:
  outcome: drops-at-repin
  refs: [kagent-dev/substrate#116]
  exit: "Drops at the re-pin onto the first release that contains kagent-dev/substrate#116 (accaa5027, on main since 2026-11-13, in v1.1.0-alpha1; not in v1.0.1 or release-1.0)"
depends_on: []
verified: 2026-12-08
---
# A signal without an OTLP endpoint exports nothing

## Change

A signal without an OTLP endpoint exports nothing (`substrate.otel.env` sets `OTEL_<SIGNAL>_EXPORTER=none` for every signal that resolves no endpoint, neither `otel.endpoint` nor `otel.<signal>.endpoint`, as it did for a disabled one; metrics keep the scraped endpoint with `prometheus` while enabled; chart unit tests for the default, a per-signal and the shared endpoint)

## Reason

the signals are enabled by default with no endpoint, so the chart rendered no `OTEL_*` variable and every Go component's SDK exported traces and metrics to the default `localhost:4317`: on a cluster without a collector the credential provider and the egress ext-proc logged a refused export once a minute ([#123](https://github.com/giantswarm/substrate/issues/123)). The committed manifests render with an endpoint and stay unchanged; a release with the default values rolls its Go components once

## History

upstream-ready (upstream `main`'s `_helpers.tpl` turns off only a disabled signal); to file

[#136](https://github.com/giantswarm/substrate/pull/136)

2026-12-08: restored at the re-pin onto v1.0.1: the 2026-11-27 drop cited `_helpers.tpl:131-134`, which turns off a disabled signal only; with the default values (enabled, no endpoint) the chart still rendered no `OTEL_<SIGNAL>_EXPORTER`, so the Go components pushed to `localhost:4317`. Carried as `git cherry-pick -x` of kagent-dev/substrate#116 (`accaa5027`), the upstream fix on `main`, with the credential provider hunk left out (v1.0.1 already sets its OTEL env). Metrics keep `prometheus` rather than `none` because `none` turns the Go components' scraped endpoint off (`internal/serverboot`).
