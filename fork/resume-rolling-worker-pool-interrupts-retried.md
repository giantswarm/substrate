---
id: resume-rolling-worker-pool-interrupts-retried
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(ateapi): retry a resume a rolling worker pool interrupts'
upstream:
  outcome: to-file
  refs: [agent-substrate/substrate#2477, agent-substrate/substrate#2479, agent-substrate/substrate#2480, agent-substrate/substrate#3116]
  exit: "upstream PR (to file, under agent-substrate/substrate#3116): ResumeActor returns an actor a transient worker crash interrupted to rest and retries it, answering Unavailable, read beyond the caller's context, when the retries run out or the caller cancels"
depends_on: [actortemplate-reconciler-retries-golden-take-rolling-worker, crash-records-worker-leaving-once-crashs-teardown]
verified: 2026-12-17
---
# A resume a rolling worker pool interrupts is retried

## Change

A resume a rolling worker pool interrupts is retried (a crash recorded by a resume whose cause a roll produces — the causes of the golden take retry's row above, plus a worker call cancelled under it (a nested gRPC `Canceled`, a `wakeup probe cancelled`) and a crash whose teardown cannot reach the worker any more, which the crash records as `worker unreachable while tearing down the failed actor`; one list in `crash.go` that the golden take retry reads too: `ResumeActor` returns the actor under its lease to the state it was resumed from, PAUSED while it holds its pause snapshot and SUSPENDED otherwise, with its worker torn down and freed and its crash cleared, and resumes it again with backoff, 1 s doubling to 15 s, at most six resumes per call, waiting for a free worker while the pool rolls; a call that runs out of resumes or whose caller cancels answers `Unavailable` naming the crash, with the crash read beyond the caller's context under a bounded timeout as the crash itself is recorded, so a call that ends under its crash still answers for it; the `ActorTransitionReconciler` returns to rest such an actor no request recovers; a sandbox killed on a live worker, any other cause, and a crash by any other operation stay terminal)

## Reason

a session actor resumed while the worker pool rolled crashed for good on a draining worker, a missing ateom socket, a cancelled wakeup probe or its worker pod going away mid-restore, although its snapshot was intact; kagent's `ResumeSession` then failed for that conversation until someone reverted the actor by hand, and `RevertActor` drops a pause snapshot ([#297](https://github.com/giantswarm/substrate/issues/297)). Now the session resumes by itself once a worker is up

## History

[agent-substrate/substrate#2479](https://github.com/agent-substrate/substrate/pull/2479), from the branch `upstream/session-resume-transient-retry`, stacked on [agent-substrate/substrate#2477](https://github.com/agent-substrate/substrate/pull/2477) (upstream `main` @ `29c049fc`): the recovery and retry of the resume, the shared list with the cancelled worker call; a paused actor keeps its local snapshot and node and has only its worker claim released, since upstream's terminate reaches the snapshot's node. The unreachable-worker cause and the `ActorTransitionReconciler`'s healing stay fork-only: upstream's crash frees the worker without a teardown that could observe it, and upstream has no transition reconciler

[#303](https://github.com/giantswarm/substrate/pull/303): the fork's own commit

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: retry set = T crash constants.

2026-12-17: absorbs `resume-cut-by-worker-drain-answers-unavailable` (now `status: superseded`): the line's compacted commit carries its bounded post-cancellation crash read and its `Unavailable` on an exhausted budget or a cancelled caller (`cmd/ateapi/internal/controlapi/workflow_resume_retry.go`, `ResumeActor` and `recoverTransientCrash`). agent-substrate/substrate#2477, #2479 and #2480 were closed unmerged for inactivity on 2026-11-20 and no open upstream item carries the change; agent-substrate/substrate#3116 (open) asks for consistent `Unavailable` handling of `ResumeActor`, the issue the PR to file answers.
