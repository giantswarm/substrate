---
id: atelet-removes-dirs-of-gone-actors
fork: substrate
theme: session-lifecycle
category: bugfix
status: dropped
commits:
  - 'fix(atelet): remove the directories of actors gone from the control plane'
upstream:
  outcome: to-file
  refs: []
  exit: "not ported at v1.0.1, blocked on a decision: `ListWorkerActorAssignments` is a `Control` RPC, not a `WorkerService` one, and OpenFGA gives atelet no `can_list_actor_assignments` on a worker (`cmd/ateapi/internal/authz/model.fga:35`, `interceptor_test.go` pins the controller as denied and grants no system role the call); an assignment list also names only actors running on a node's workers, so it cannot tell a deleted suspended actor from a live one whose node-local snapshot must stay. v1.0.1's snapshot tracker already gets a positive answer: `ReportActorSnapshotState` refuses an actor gone or not on the node with NotFound (`cmd/ateapi/internal/controlapi/snapshot_report.go:93-115`) and atelet then forgets a detached actor's state file and directory (`snapshottracker/report.go:336-343`). Re-port only after measuring whether directories still leak on v1.0.1; if so, add a node-scoped existence answer to `WorkerService` (the shape of `ReportActorSnapshotState`) rather than widening Control"
depends_on: [atelet-checkpoint-keeps-snapshot-volume-stays-mounted]
verified: 2026-12-08
---
# atelet removes the directories of actors gone from the control plane

## Change

A new `WorkerService.ListGoneActors`, served to an atelet's own client certificate, names the actor UIDs of a request (at most 256) that no stored actor carries (`SELECT uid FROM actors WHERE uid = ANY($1)`); the answer is positive only, and a failed read answers for none. atelet runs a pass at start and every `--actor-dir-gc-period` (default `10m`, `0` disables it): it lists `/var/lib/ate/actors`, skips every entry not named by a UID and every actor whose leftover volumes a sweep still owns (`leftover-volumes.pb`), asks about the rest, and removes the directories of the actors named gone with `removeActorDirs`, as `Terminate` does, logging each; `--actor-dir-gc-dry-run` logs them without removing them. A failed call removes nothing.

## Reason

`Terminate` was the only path that removed an actor's directory, and an actor deleted while it had no node (suspended, its snapshot in the store) is deleted without a terminate anywhere, so the directory it left on the node it last ran on stayed for good with its bundles, checkpoints and state ([#522](https://github.com/giantswarm/substrate/issues/522)). With a Harness that suspends after every turn, every Session deleted by its user leaves one.

## History

not opened yet: the upstream-ready change is on the branch `upstream/atelet-actor-dir-gc` (`0d59c18d`, mirror `main` @ `e2fc0fa9`, DCO-signed; `main` names the volume paths `ExternalVolumeHostPath`, and its `ServiceImpl` takes a pass-through of the new store method). `main` has no sweep of leftover volumes, so the branch skips no actor for one.

[#524](https://github.com/giantswarm/substrate/pull/524): the fork's own commit on the line; [#523](https://github.com/giantswarm/substrate/pull/523): the same change, closed for the merge commit its branch carried

2026-11-27: not replayed at the re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): the reshape (atelet-local GC against `WorkerService.ListWorkerActorAssignments`, no `ListGoneActors` RPC) needs an atelet client of WorkerService that v1.0.1 lacks; invariant: never remove a uid the control plane lists, nor a suspended actor's node-local snapshot on this node. Recorded as open in the re-pin record (FORK.md).

2026-12-08: still not ported on the v1.0.1 line: see the exit. Nothing is removed on the strength of an empty or failed answer; a port must treat only a positive "not this node's" answer as grounds, and never a directory that holds a snapshot-state file the tracker has not forgotten.
