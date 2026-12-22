---
id: lifecycle-workflow-outlives-callers-cancellation
fork: substrate
theme: session-lifecycle
category: bugfix
status: dropped
commits:
  - 'ateapi: a lifecycle workflow outlives its caller''s cancellation; chart: the router''s request-parking budget covers a cold restore'
upstream:
  outcome: superseded
  refs: [kagent-dev/kagent#3860, agent-substrate/substrate#4225, agent-substrate/substrate#4356, agent-substrate/substrate#1383, agent-substrate/substrate#1761, agent-substrate/substrate#1914, agent-substrate/substrate#646, agent-substrate/substrate#991]
  exit: "Dropped on 2026-12-22, following upstream: a Resume or Suspend runs under its caller's context again, so a cancelled resume frees the Actor's lease and kagent v1.0.x deletes the Session (upstream's TestSessionDeletionAfterInterruptedResume); upstream makes the cancelled resume safe to retry (agent-substrate/substrate#4225, #4356) and kagent recovers it (kagent-dev/kagent#3860, from the 1.1 re-pin on). The fixup that reverts it folds the commit away at the next re-pin"
depends_on: []
verified: 2026-12-22
---
# A lifecycle workflow outlives its caller's cancellation

## Change

A lifecycle workflow outlives its caller's cancellation (Resume and Suspend run under `context.WithoutCancel` of the caller's, bounded by `--actor-workflow-deadline`, 5m, and the lease as before); the chart sets the ingress dataplane's request parking (`atenetRouter.requestParking`: budget 30 s, max 1024, on all four `substrateIngress` blocks)

## Reason

a Resume ran under the caller's context, and the caller that gave up was the dataplane: agentgateway's `substrateIngress.requestParking.budget` defaults to 5 s and the chart set nothing, so on every first turn after an idle spell on a node whose cache had evicted the image it cancelled the atelet Restore at 5.0 s (`context canceled`, reason UNKNOWN) after the workflow had durably claimed the worker and moved the actor to `RESUMING`; nothing reclaimed either, and every retry fast-forwarded to the same step and died at the same budget (six retries, each in the same layer). `helm-e2e` pins the old 5 s budget so upstream's parking suite keeps its timing

## History

to file: the upstream-shaped patch is branch [`upstream/actor-lifecycle-budgets`](https://github.com/giantswarm/substrate/tree/upstream/actor-lifecycle-budgets) here (`40b3d12c` + `861e41d1`, on the mirror `main` @ `007eb1ee`; the messages are the pull-request text). agent-substrate/substrate#646 is the shape (`Canceled` strands actors in RESUMING/SUSPENDING), #1383 the failure; agent-substrate/substrate#991 (closed unmerged 2026-08-25) was the same `WithoutCancel` fix, #1761 and #1914 report the same problems. A team member opens the pull request with DCO sign-off once the team has reviewed it

`76a6abc8`, [#22](https://github.com/giantswarm/substrate/pull/22) (rebase-merged 2026-09-12); also [#201](https://github.com/giantswarm/substrate/pull/201) (`fix(ateapi): finish suspends and pauses whose replica died`)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): `acquireActorLease` uses `context.WithoutCancel`; the parking budget is upstream's (`values.yaml:153` 60s). Not replayed: the stuck-SUSPENDING scan (`fix(ateapi): finish suspends and pauses whose replica died`), which needs a transition reconciler..

2026-12-22: dropped, following upstream. The detached workflow kept the Actor's lease for up to `--actor-workflow-deadline` after the router gave up, so kagent v1.0.x's delete of a Session whose resume was interrupted answered `Unavailable` (Substrate's `Aborted: another operation is in progress`) until the resume ended, which upstream's `TestSessionDeletionAfterInterruptedResume` refuses. The reason it was carried, the router's 5 s parking budget cancelling a cold restore, left with v1.0.1 (60 s, `values.yaml:153`), and the line keeps `--actor-restore-budget`. A `fixup!` commit reverts the change; the next re-pin folds both into an empty commit and drops it.
