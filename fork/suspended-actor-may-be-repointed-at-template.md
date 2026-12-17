---
id: suspended-actor-may-be-repointed-at-template
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(ateapi): repoint across templates differing in system_info volumes'
upstream:
  outcome: to-file
  refs: []
  exit: 'agent-substrate/substrate lets a suspended Actor be repointed at a template that changes system_info volumes and still refuses a durable volume change; the re-pin onto a pin carrying that drops the commit. kagent''s move of converted sessions onto their new template needs it for GA'
depends_on: []
verified: 2026-12-17
---
# A suspended actor may be repointed at a template that adds, removes or changes `system_info` …

## Change

A suspended actor may be repointed at a template that adds, removes or changes `system_info` volumes and their mounts (`validateTemplateVolumesUnchanged` compares only the other volumes, order included, and each shared container's mounts of them; a durable volume added, removed, renamed, re-sourced or remounted is still refused)

## Reason

kagent's 1.2 line renders every ActorTemplate with an `egress-trust` `system_info` volume; a conversation started on the 1.0 line sits on a template with the `data` volume only, `UpdateActor` refused the move (`volumes differ between the current and the new actor template`), and the conversation stayed on its old template without the egress gateway's CA, every model call failing x509 ([giantswarm/substrate#134](https://github.com/giantswarm/substrate/issues/134), giantswarm/kagent-upstream#170)

## History

to file — prepared in the fork: branch `upstream/repoint-systeminfo-volumes` on the mirror `main`: upstream's check (agent-substrate/substrate `cmd/ateapi/internal/controlapi/actor.go`) predates `system_info` volumes

[#148](https://github.com/giantswarm/substrate/pull/148); on `release-1.3` [#149](https://github.com/giantswarm/substrate/pull/149) (1.3.3)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`).

2026-12-17: queued for agent-substrate/substrate as the branch `upstream/repoint-systeminfo-volumes` (`d0c403bc`), from `ac80e39c4` in `cmd/ateapi/internal/controlapi/actor.go` and `actor_test.go`, to be filed after GA. kagent's move of converted sessions onto their 2.0 templates is the GA dependency.
