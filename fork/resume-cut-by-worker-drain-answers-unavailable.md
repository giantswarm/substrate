---
id: resume-cut-by-worker-drain-answers-unavailable
fork: substrate
theme: session-lifecycle
category: bugfix
status: superseded
commits:
  - 'fix(ateapi): answer Unavailable for a resume a worker drain cuts'
upstream:
  outcome: to-file
  refs: [agent-substrate/substrate#2480, agent-substrate/substrate#3116]
  exit: "with resume-rolling-worker-pool-interrupts-retried: upstream PR (to file, under agent-substrate/substrate#3116): ResumeActor answers Unavailable for a transient crash it reads beyond the caller's context"
depends_on: [resume-rolling-worker-pool-interrupts-retried, crash-records-worker-leaving-once-crashs-teardown]
verified: 2026-12-17
---
# A resume cut by a worker drain answers `Unavailable` naming its crash

## Change

A resume cut by a worker drain answers `Unavailable` naming its crash: `ResumeActor` reads the crash beyond the caller's context, as the crash is recorded, and a crash with a transient cause answers `Unavailable` whether or not the call's own recovery of the actor finished; the actor's return to rest is unchanged (the next attempt or the ActorTransitionReconciler)

## Reason

a resume whose restore the drain cut answered the restore's `Internal`, or the next attempt's `FailedPrecondition` (`AssignWorker prerequisite not met … ACTOR_STATE_CRASHED`), whenever the recovery of the transient crash did not finish within the call — the crash's worker still being torn down, or the call's context ended under the crash — so a caller that retries `Unavailable`, `Aborted` or `ResourceExhausted` gave up although the actor was back at rest seconds later ([#310](https://github.com/giantswarm/substrate/issues/310), [#311](https://github.com/giantswarm/substrate/issues/311))

## History

to file, from the branch `upstream/resume-cut-retryable-code`, stacked on `upstream/resume-restore-cut-by-drain`: upstream's lease honors the caller's context, so there the caller's retry returns the actor to rest

[#320](https://github.com/giantswarm/substrate/pull/320): the fork's own commit

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`).

2026-12-17: folded into `fix(ateapi): retry a resume a rolling worker pool interrupts` (`resume-rolling-worker-pool-interrupts-retried`): the 2026-12-14 compaction left no commit with this subject, and the compacted resume retry carries the behaviour (`cmd/ateapi/internal/controlapi/workflow_resume_retry.go`: the bounded crash read beyond the caller's context, `Unavailable` on an exhausted budget or a cancelled caller). agent-substrate/substrate#2480 was closed unmerged on 2026-11-20.
