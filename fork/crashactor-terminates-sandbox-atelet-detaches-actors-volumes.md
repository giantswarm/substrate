---
id: crashactor-terminates-sandbox-atelet-detaches-actors-volumes
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(ateapi): tear a crashed actor''s workload down before it is deleted'
upstream:
  outcome: open
  refs: [agent-substrate/substrate#1953]
  exit: as#1953 merged
depends_on: [existing-volume-mounted-per-actor-at-sub]
verified: 2026-12-17
---
# `crashActor` terminates the sandbox on atelet, detaches the actor's volumes and only then releases …

## Change

`crashActor` terminates the sandbox on atelet, detaches the actor's volumes and only then releases the worker, in the write that marks the actor `CRASHED` (a failed step leaves the actor `CRASHED` with its worker assignment, for `DeleteActor` or `RevertActor` to retry); `DeleteActor` refuses with `FailedPrecondition` while the sandbox cannot be stopped or a volume released, keeping the assignment for the retry; a worker deletion that releases an actor so crashed keeps its first crash record

## Reason

a failed checkpoint crashed the actor and released its worker with the sandbox still running on it, so `DeleteActor` found no worker to reach and removed the record: the sandbox, its existing-volume NFS mounts and the worker's capacity leaked until the worker pod restarted, and the PersistentVolume stayed `Released` on `directory not empty` ([giantswarm/substrate#237](https://github.com/giantswarm/substrate/issues/237))

## History

[agent-substrate/substrate#1953](https://github.com/agent-substrate/substrate/pull/1953) (open: the crash tears the workload down before `CRASHED` and keeps the assignment when it fails, the shape adapted here) and [agent-substrate/substrate#1972](https://github.com/agent-substrate/substrate/pull/1972) (open: refuses the DATA scope without a durable dir, for agent-substrate/substrate#1936); falls away at the re-pin onto the first release that carries both

[#258](https://github.com/giantswarm/substrate/pull/258) (`fix(ateapi): tear a crashed actor's workload down before it is deleted`)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: drop the `CreateActorTemplate` DATA `on_pause` refusal (field gone); keep terminate→detach→release ordering.

2026-12-17: re-ported onto the 2.0 line; the 2026-11-27 replay never landed on the line

2026-12-17: the exit is agent-substrate/substrate#1953 alone (open). agent-substrate/substrate#1972 was closed unmerged on 2026-10-28 and covered only the `CreateActorTemplate` DATA-scope refusal, which this row stopped carrying at the 2026-11-27 replay; it and agent-substrate/substrate#1936 leave `upstream.refs`.
