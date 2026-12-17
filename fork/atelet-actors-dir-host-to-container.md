---
id: atelet-actors-dir-host-to-container
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(atelet): leave a volume dir still busy at terminate in place'
upstream:
  outcome: to-file
  refs: []
  exit: 'agent-substrate/substrate''s atelet Terminate keeps a busy, empty volume mount point for later cleanup and reclaims the rest of the actor''s directory; the re-pin onto a pin carrying that drops the commit'
depends_on: [atelet-checkpoint-keeps-snapshot-volume-stays-mounted]
verified: 2026-12-17
---
# atelet leaves a volume directory still busy at terminate in place

## Change

`Terminate` no longer fails on a volume directory that cannot be removed (`cmd/atelet/internal/actordirs/actordirs.go`, from `040fb243f`): it is logged and left in place with the actor's `volumes` directory, and the rest of the actor's directory is reclaimed; a volume directory is only ever removed empty. `cmd/atelet/lifecycle_test.go` keeps the retried Terminate on an undeletable snapshot directory, since a populated volume directory no longer fails it.

## Reason

The busy mount point came from atelet's `/var/lib/ate` bind without mount propagation: the bind took a private copy of every mount under `/var/lib/ate` when atelet started, and the copy outlived `NodeUnpublishVolume`: the volume's mount point stayed busy in atelet's mount namespace, `Terminate` failed with `device or resource busy` on every retry, and an actor whose volume was mounted across an atelet restart could never be deleted; its Session stayed `RUNTIME_STATE_DELETING` ([#514](https://github.com/giantswarm/substrate/issues/514)). atelet cannot unmount the copy itself: it runs with `DAC_OVERRIDE` as its only capability. Any other mount that outlives its unmount leaves the same busy directory, and the actor's delete must not wait on it.

## History

not opened yet: the upstream-ready change is on the branch `upstream/atelet-actors-dir-host-to-container` (`70974e7a`, mirror `main` @ `e2fc0fa9`, DCO-signed; `main` names the mount `ate-base` and the volume paths `ExternalVolumeMountsDir` and `ExternalVolumeHostPath`, and the commit splits `resetActorStateDirs` out of `resetActorDirs` there; `main` has no chart test for atelet). It replaces the branch `upstream/atelet-terminate-detaches-busy-volume-dir`, whose lazy detach in atelet cannot work without `CAP_SYS_ADMIN`

[#515](https://github.com/giantswarm/substrate/pull/515): the first attempt, a lazy detach of the busy directory in atelet; closed unmerged

[#521](https://github.com/giantswarm/substrate/pull/521): the fork's own commits on the line

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): Terminate half only; the chart half is upstream's (`atelet.yaml:193,284`)..

2026-12-17: the host mount propagation (`mountPropagation: HostToContainer` on atelet's `/var/lib/ate` mount) is the pin's, in `charts/substrate/templates/atelet.yaml` and `manifests/ate-install/atelet.yaml`; the line carries the Terminate half only. Queued for agent-substrate/substrate as the Terminate half of the branch `upstream/atelet-actors-dir-host-to-container` (`70974e7a`), to be filed after GA.
