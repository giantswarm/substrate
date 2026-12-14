---
id: atelet-checkpoint-keeps-snapshot-volume-stays-mounted
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(atelet): keep a persisted checkpoint whose volume stays mounted'
upstream:
  outcome: to-file
  refs: []
  exit: "the retried unmount is independent of access modes and can go upstream alone (not filed yet); the sweep of a shared volume leaves with the existing-volume carry, at the re-pin that carries a shared-volume API (agent-substrate/substrate#1637 open; the access-mode PR #1988 was closed unmerged 2026-11-20, so v1.0.1 has none)"
depends_on: [existing-volume-mounted-per-actor-at-sub]
verified: 2026-12-08
---
# atelet keeps a persisted checkpoint whose volume stays mounted

## Change

`unmountExternalVolumes` retries a failed unmount with a doubling wait for up to a minute within the caller's context, for `Checkpoint` and `Terminate` alike. Once `Checkpoint` has persisted the snapshot, a shared volume (`READ_WRITE_MANY` or `READ_ONLY_MANY`, which other nodes may mount meanwhile) that still does not unmount is logged, its mount point is left in place and the checkpoint succeeds, and a background sweep keeps unmounting it (first after a minute, then doubling up to 15 minutes) and removes its mount point once it lets go, since a suspended actor is deleted without a terminate on the node; its record `leftover-volumes.pb` in the actor's directory resumes the sweep after an atelet restart; a `READ_WRITE_ONCE` volume that stays mounted still fails it, since the suspend detaches that volume from the node next. `Run`, `Restore` and `Terminate` first stop the actor's sweep, and `Run` and `Restore` drop its record and publish the volumes again, which is a no-op for one still mounted. The sweep takes the actor's lock for each attempt and gives up waiting for it once stopped. The retry unmounts with the access mode of the volume's API reference, so an existing volume unmounts as it mounted.

## Reason

A failed unmount after the persisted snapshot failed `Checkpoint`. ateapi crashed the actor on it, the snapshot was never committed, and a Session with a workspace lost its conversation at suspend. The target was busy for a while after the sandbox was gone, outside atelet's control, and `Terminate` failed the same way until the mount was let go ([#501](https://github.com/giantswarm/substrate/issues/501)).

## History

not opened yet: the upstream-ready change is on the branch `upstream/atelet-checkpoint-keeps-snapshot-volume-busy` (`5864c6b5` and `93b55ff0`, squashed into one commit when it is opened; mirror `main` @ `e2fc0fa9`, DCO-signed; `main` names the type `Atelet`, the hosts `ExternalVolumeHostPath`). `main` has no shared access modes yet (agent-substrate/substrate#1988, open), so there every external volume is single-node-writer and a checkpoint still fails while one stays mounted; the upstream change is the retried unmount and the cleanup of a leftover mount point, and keeping the snapshot for a shared volume follows agent-substrate/substrate#1988

[#502](https://github.com/giantswarm/substrate/pull/502): the fork's own commit, the same change on the line

[#503](https://github.com/giantswarm/substrate/pull/503): the same commit on `release-1.16`, a `git cherry-pick -x` for `v1.16.4`

2026-11-27: not replayed at the re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): the unmount retry and background sweep (about 840 lines) were not ported; the shared RWX case now exists with the existing-volume carry, so this is the next port. Recorded as open in the re-pin record (FORK.md).

2026-12-08: ported onto the v1.0.1 line: one commit for the retried unmount, the shared-volume rule and the sweep; the cleanup that keeps a mount point is `actordirs.RemoveActorFilesKeepingVolumes` and `ResetActorDirsKeepingVolumes` (v1.0.1 keeps mount points on Run and Restore, so the old unmount of leftovers there is not needed); tested with fake volume plugins, the real gVisor and CSI paths are not exercised.
