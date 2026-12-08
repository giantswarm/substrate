---
id: resume-takes-lost-golden-again
fork: substrate
theme: golden-boot
category: bugfix
status: carried
commits:
  - 'fix(ateapi): take a lost golden again on the first resume'
upstream:
  outcome: to-file
  refs: [giantswarm/substrate#170, giantswarm/substrate#561]
  exit: "upstream accepts the prepared branch `upstream/golden-resnapshot` (to file; or a golden re-take upstream that keeps the actors borrowing it restorable)"
depends_on: []
verified: 2026-12-08
---
# A resume takes a lost golden again

## Change

A resume of an actor that still borrows its template's golden (created without a source tag, never suspended since, its snapshot owned by the tag) first checks, in the step `EnsureGoldenSource` before the worker is assigned, that the golden tag it was copied from (named after the template, in the template's atespace) still holds that snapshot's UUID; the control object-store plugin has no list or existence call, so the check reads the tag's row, not its objects. When the tag is gone or holds another snapshot, the actor is moved onto its template's current golden tag as a new snapshot generation when that one is complete, as a create from the template would start it now. When the template has no restorable golden, the recorded golden tag is deleted, only while it is still the lost one (read, the observed template version checked, the delete pinned to the tag's uid and version), and the record cleared, which sends the template back to the ActorTemplate reconciler to boot a new golden actor on the current workers; the resume waits for the new golden within a budget of its own (two minutes, polled every two seconds) and answers `Unavailable` once it is spent, so a retry outlives it. A golden the take fails on for good (a terminal `GoldenSnapshotStatus.error_message`) refuses the resume with `FailedPrecondition`, ErrorInfo reason `TERMINAL_STATE` (`apierror.TerminalState`). The record is cleared under the observed template version, so a concurrent writer's change is left to it. An actor that owns its snapshot never reads the golden and is left alone. Unit tests against PostgreSQL cover the move, the new take, the spent budget, the refusal and a replacement golden surviving a stale resume.

## Reason

Since the v0.4.0-alpha1 pin no resume reads the template's golden: an actor restores its own snapshot, and only an actor created from the golden and never suspended still borrows the golden tag's snapshot. A golden tag deleted while such actors exist, by hand or by the reconciler replacing a golden taken in an older snapshot layout (its ledger file), collects that snapshot, so their resume restored a snapshot with no objects and crashed them, although they held nothing beyond the golden, and every later resume was refused as `ACTOR_CRASHED`. A template whose recorded golden tag was gone also kept that record for good, so every create on it failed.

## History

`giantswarm`: [#561](https://github.com/giantswarm/substrate/pull/561).

to file — prepared in the fork: branch [`upstream/golden-resnapshot`](https://github.com/giantswarm/substrate/tree/upstream/golden-resnapshot) (`88bdd021` on the mirror `main` @ `c2edd34d`, DCO-signed, no fork references, its message the pull-request text). Upstream keeps object storage behind a plugin with no list call, places the golden in the template's atespace and names it after the template, and has no golden re-take that replaces a tag, so the port detects the lost golden by the source tag's row and snapshot UUID instead of by its objects, moves the actor onto the current golden as a new snapshot generation, and refuses a failed golden with a plain `FailedPrecondition`; its unit tests and the `controlapi` and functional suites pass on the mirror.

2026-11-27: not replayed at the re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): needs an object-existence check on the control object-store plugin (new internal plugin RPC) and a resume-refusal reason (about 1,080 lines). Recorded as open in the re-pin record (FORK.md).

2026-12-08: ported onto the v1.0.1 line: the prepared upstream branch's shape (detection by the source tag's row and snapshot UUID, no object-store call, no plugin RPC), the failed-golden refusal as `apierror.TerminalState`; the old row's reconciler-lease commit is not needed: the record is cleared under the observed template version and the tag delete is pinned to the tag read.

2026-12-08: the recovery deletes the lost tag only while it is still the lost one.
