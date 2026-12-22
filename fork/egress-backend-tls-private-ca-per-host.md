---
id: egress-backend-tls-private-ca-per-host
fork: substrate
theme: credential-injection
category: feature
status: carried
commits:
  - 'feat(chart): verify an origin under a private CA against its CA, per host'
upstream:
  outcome: fork-only
  refs: [kagent-dev/substrate#100, agent-substrate/substrate#4297]
  exit: "Upstream's chart verifies an https origin against a CA chosen per host, or a BackendTLSPolicy-shaped API replaces the value."
depends_on: []
verified: 2026-12-22
---
# The egress gateway verifies an origin under a private CA against that CA, per host

## Change

`atenetEgress.backendTLS` lists origins under a private CA in the shape of Gateway API's BackendTLSPolicy: `hostnames` (DNS names or `*.` wildcards, never an IP, each listed once) and exactly one `caCertificateRefs` item, a ConfigMap of the release namespace (key `ca.crt` unless set). The chart renders one route per entry on the egress gateway's HTTPS listener, ahead of the default route, with the same `substrateEgress` policy and credential providers (`substrate.egressRoutePolicies`), whose dynamic backend verifies the origin against the mounted ConfigMap key only. Every other origin keeps the image's public roots. Each ConfigMap is mounted whole (no `subPath`), so kubelet's updates reach the file, which agentgateway watches and reloads. Empty by default; the default render is unchanged. `charts/substrate/tests/atenet_egress_backend_tls_test.yaml` covers the routes, the mounts and the refusals.

## Reason

An actor's `https` egress is terminated by the gateway, which dials the origin and verifies it itself, so an origin behind a private CA (an in-cluster model server, a corporate TLS proxy) fails with `UnknownIssuer` whatever the actor trusts. The 1.x line's `atenetEgress.upstreamTrust.caBundle` added the CA to the public roots for every host, so that CA could vouch for any public host; upstream's agent-substrate/substrate#4297 replaces the public roots for every host on the Envoy dataplane. Scoping the CA to the hosts it signs keeps public origins on the public roots and needs no copy of them.

## History

2026-12-22: the 2.0 re-pin dropped the 1.x `upstreamTrust` row (kagent-dev/substrate#101 closed 2026-12-10 for alignment with #4297) although agentlab's serving-test sets it; this row replaces it, per host. Upstream exit: offer the per-host form on kagent-dev/substrate#100.
