---
id: assignment-names-selector-no-worker-matches
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(ateapi): name the selector when no worker matches it'
upstream:
  outcome: to-file
  refs: []
  exit: 'agent-substrate/substrate''s scheduler names the selector when no worker matches it (`cmd/ateapi/internal/scheduling/scheduling.go`, answered from `cmd/ateapi/internal/controlapi/workflow_resume.go`) and keeps ResourceExhausted when the matching pool is full; the re-pin onto a pin carrying that selector diagnostic drops the commit'
depends_on: []
verified: 2026-12-17
---
# An assignment names the selector when no worker matches it

## Change

`Schedule` counts the workers whose labels the template's and the actor's worker selectors match, in any state and of any sandbox class. When the fleet has workers and none of them matches, it returns `NoMatchingWorkerError` (still `ErrNoCapacity` through `errors.Is`), and the assignment answers `ResourceExhausted` with `no worker matches the selector "<selector>" (none of the <n> worker(s) carries its labels)`. Matching workers that are all full, and an empty fleet, keep `no worker has room for the actor`. Only the message changes: the status, the router's parking and the scheduler metric's outcome stay those of a full pool.

## Reason

A WorkerPool label rename left no worker matching an agent template's selector, and the resume answered "no worker has room for the actor", which sent the investigation to capacity first ([#393](https://github.com/giantswarm/substrate/issues/393), [#394](https://github.com/giantswarm/substrate/issues/394)).

## History

not opened yet: the upstream-ready commit is on the branch `upstream/assign-selector-mismatch`, on the mirror `main` at the pin (v0.5.0-alpha2)

[#395](https://github.com/giantswarm/substrate/pull/395): the fork's own commit, a `git cherry-pick -x` of the upstream-ready one, its refusal folded into the line's `noFreeWorkerError`

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: `NoMatchingWorkerError` wrapping ErrNoCapacity; message unchanged; no proto change.

2026-12-17: queued for agent-substrate/substrate as the branch `upstream/assign-selector-mismatch` (`b9c8b819`), the patch of the line's `f5b846e8c` in `scheduling.go` and `workflow_resume.go`, to be filed after GA; the cross-reference to the PAUSED node restriction is removed, PAUSED being gone at v1.0.1.
