---
id: egress-credential-cache-ttl-per-extra-provider
fork: substrate
theme: credential-injection
category: pin
status: carried
commits:
  - 'charts: set the egress credential cache TTL per extra provider'
upstream:
  outcome: merged
  refs: [kagent-dev/substrate#170, agentgateway/agentgateway#4170]
  exit: "drops by patch identity at the first pin that contains kagent-dev/substrate 968ff36c4 (v1.1.0 and later)"
depends_on: [egress-gateway-takes-further-credential-providers]
verified: 2026-12-14
---
# The egress credential cache TTL per extra provider

## Change

`atenetEgress.extraCredentialProviders[].cacheTtl` sets how long the egress gateway reuses a credential it fetched from that provider (agentgateway's per-provider `cacheTtl`, 5m by default, `0s` sends every request to the provider); an entry with an unknown key or a malformed duration fails the render (`charts/substrate/tests/control_plane_test.yaml`). Carried as the `cherry-pick -x` of kagent-dev/substrate#170 (`968ff36c4`).

## Reason

The egress gateway caches each fetched credential for 5 minutes per actor and URI, and a cache hit never reaches the provider. A person who reconnects a ChatGPT, GitHub or GitLab account through muster keeps getting the revoked credential until the entry expires, so the platform sets `cacheTtl: 0s` on the muster provider. kagent-dev/substrate v1.0.1, the pin, renders no `cacheTtl`; the agentgateway image the chart pins (2.7.0-rc.1) already reads it (agentgateway/agentgateway#4170).

## History

2026-12-14: carried onto the line on kagent-dev/substrate v1.0.1 for giantswarm/giantswarm#39902; kagent-dev/substrate#170 merged on 2026-11-13 and is in the v1.1.0 pre-releases only.
