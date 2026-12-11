---
id: egress-scopes-credential-header-to-request-path-prefix
fork: substrate
theme: credential-injection
category: feature
status: carried
commits:
  - "feat(egress): replace credential headers by request path prefix"
  - 'feat(egress): scope a credential header to a request path prefix'
  - 'feat(ateapi): name the credential path prefix in the egress contract'
  - 'test(egress): prove a path-scoped credential cannot escape its prefix'
upstream:
  outcome: fork-only
  refs: [agent-substrate/substrate#4493, agent-substrate/substrate#2515, agent-substrate/substrate#2541]
  exit: "Release pins contain the scoped effects list from agent-substrate/substrate#4493 and a gateway that enforces it."
depends_on: [ate-api-reports-egress-policy-contract-kubectl, giantswarm/agentgateway-upstream:substrate-egress-applies-credential-header-by-request-path-prefix]
verified: 2026-12-11
---
# The egress gateway scopes a credential header to a request path prefix

## Change

The API writes scoped replacements in `HttpRuleEffects.path_header_replacements`. Host-wide defaults are explicit entries in `replace_headers`. The converter groups existing 1.x credential headers by path, and the database migration does the same for stored v1.0.1 policies and template defaults. The gateway must support the new list before rollout. [Upstream proposal](https://github.com/agent-substrate/substrate/pull/4493) and [gateway reader](https://github.com/giantswarm/agentgateway-upstream/pull/156).

## Reason

One host can take different credentials on different paths: a Git server takes `Basic` for Git over HTTPS and `Bearer` for its REST API under `/api/`. With one credential per header and host, an agent could either push with git or call the API, never both. Path-scoped caller credentials in kagent and a workspace's Git host bindings build on it.

## Re-pin

`path_prefix` is field 5 of `CredentialHeader`, a number upstream has not assigned. While upstream does not carry the field, every re-pin checks the new pin's `CredentialHeader` in `pkg/proto/ateapipb/ateapi.proto`. If upstream gave field 5 (or the name `path_prefix`) another meaning, the replay stops, and the line moves its field to a free number with an automatic migration of stored policies before the re-pin lands: a stored policy with a prefix must read back with the same meaning. If upstream adopts the field as proposed, the re-pin drops this commit and the contract suffix `+path-prefix` with it.

## History

proposed in [agent-substrate/substrate#2541](https://github.com/agent-substrate/substrate/issues/2541) (open). Upstream's maintainers call the egress API locked for GA and ask for API changes as issues first. The implementation, [agent-substrate/substrate#2515](https://github.com/agent-substrate/substrate/pull/2515) from the branch `upstream/egress-credential-path-prefix` on upstream `main` @ `c4129c94`, is a draft that waits on the issue.

[#349](https://github.com/giantswarm/substrate/pull/349) (ledger: [#370](https://github.com/giantswarm/substrate/pull/370)): the fork's cherry-pick of the upstream commit, resolved against the line's `applyEffects`; the escape-case tests: [#468](https://github.com/giantswarm/substrate/pull/468)

2026-10-20, decided on internal issue 38652, comment 6301541135: class 6 fork-only until 2026-11-17; destination agent-substrate/substrate#2541, where the smaller scheme-keyed shape (several entries per header chosen by the prefix the request carries, no new field, no path parsing) was posted on 2026-10-20; acceptance uncertain (the API was called locked on #2515, two proto renames merged after it); no standard fits, neither dataplane has a path input; first step rework #2515 if accepted; branch `upstream/egress-credential-path-prefix` @ `35009eff8`; test `TestActorEgressCredentialInjection`; depends on no theme; owner unassigned; draft: internal issue 38652, comment 6301545833.

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): `CredentialHeader.path_prefix = 5` on `substrate.ateapi.v1` (free at v1.0.1), validation and `internal/egresspolicy` matcher; enforcement is the agentgateway line's (3.0.0). The encoded-slash and contract follow-ups are folded in..
