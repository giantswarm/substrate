---
id: lifecycle-notfound-only-for-missing-actor
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(ateapi): lifecycle RPCs answer NotFound only for a missing actor'
upstream:
  outcome: to-file
  refs: []
  exit: 'agent-substrate/substrate''s Suspend, Resume and Revert answer NotFound only for a missing Actor and Aborted for any other missing record; the re-pin onto a pin carrying that drops the commit'
depends_on: []
verified: 2026-12-17
---
# NotFound on Resume, Suspend and Revert only for a missing actor

## Change

`ResumeActor`, `SuspendActor` and `RevertActor` map a workflow's `store.ErrNotFound` through one helper, `lifecycleError` (`cmd/ateapi/internal/controlapi/actor.go`): it re-reads the actor and answers `NotFound "Actor … not found"` only when the actor's own record is gone. Any other missing record (its worker, a worker's assignment of it) answers the named `errLifecycleRecordGone`, `Aborted`, with the store error in its message; the answer no longer matches `store.ErrNotFound`.

## Reason

Before, the handlers mapped any `store.ErrNotFound` to `NotFound`, so a worker or assignment lookup that lost a race told the caller its actor does not exist. `TestLifecycleRPCsNotFoundOnlyForMissingActor` (`actor_lifecycle_error_test.go`) covers each RPC.

## History

none opened

[#410](https://github.com/giantswarm/substrate/pull/410): the fork's own commit

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: PauseActor gone: Suspend/Resume/Revert only.

2026-12-17: queued for agent-substrate/substrate, `42f561eae` in `cmd/ateapi/internal/controlapi/actor.go` and `actor_lifecycle_error_test.go`, to be filed after GA; the Pause example and the paused finalization are removed, PauseActor being gone at v1.0.1.
