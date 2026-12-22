---
id: egress-upstream-ca-bundle-from-v1-1-0
fork: substrate
theme: credential-injection
category: pin
status: carried
commits:
  - 'feat(chart): trust a CA bundle ConfigMap on the egress gateway''s upstream TLS'
upstream:
  outcome: merged
  refs: [kagent-dev/substrate#203, kagent-dev/substrate#100]
  exit: "drops at the re-pin onto kagent-dev/substrate v1.1.0, which contains kagent-dev/substrate#203 (the pick drops cacheTtl, so patch identity does not match)"
depends_on: []
verified: 2026-12-22
---
# The egress gateway trusts a CA bundle ConfigMap for HTTPS origins

## Change

Upstream's kagent-dev/substrate#203, picked with `git cherry-pick -x` from v1.1.0: `atenetEgress.upstreamCABundle.configMap` and `key` (default `ca.crt`) name a ConfigMap key in the release namespace whose PEM bundle replaces the roots the egress gateway trusts for HTTPS origins. The ConfigMap is mounted as a directory, so the gateway reloads a change without a restart. Empty by default; the rendered manifests are unchanged. The pick takes the CA bundle only: the `cacheTtl` of `extraCredentialProviders` that conflicted in the README and values is not part of it.

## Reason

An origin behind a private CA (an in-cluster model server, a corporate TLS proxy) fails with `UnknownIssuer`, because the gateway terminates the actor's TLS and verifies the origin itself. The 1.x line's `atenetEgress.upstreamTrust.caBundle` was not carried onto 2.0; this is upstream's mechanism for the same need, ahead of the re-pin onto v1.1.0. The bundle replaces the public roots, so a bundle for origins that also reach public hosts carries the public roots too.

## History

2026-12-22: picked for 2.0.0-rc.2 instead of a per-host variant of our own; agentlab's lab CA is the only user found.
