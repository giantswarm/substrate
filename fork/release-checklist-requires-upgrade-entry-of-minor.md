---
id: release-checklist-requires-upgrade-entry-of-minor
fork: substrate
theme: ci-publish-infra
category: infra
status: carried
commits:
  - 'docs(release): require the upgrade entry of a minor before its first rc'
upstream:
  outcome: fork-only
  refs: []
  exit: "Remove when the line stops keeping per-release upgrade entries in docs/guides/upgrade.md; upstream's releasing.md names none"
depends_on: []
verified: 2026-12-08
---
# release checklist requires the upgrade entry of a minor, before its first release candidate

## Change

`docs/dev/releasing.md`, "Cut a release", step 1 requires the `docs/guides/upgrade.md` entry for every release that changes the line's version step, a minor (`vX.Y.0`, the step from the previous minor) as well as a patch, and makes the minor's entry a precondition of cutting its first release candidate (`vX.Y.0-rc.1`).

## Reason

The step named the entry for patch releases only, so a minor shipped without one: v1.10.0-rc.5 had no 1.9 to 1.10 entry until it was added by hand. A candidate that ships without the entry gives a tester no statement on persisted data, migration or reset for the step.

## History

not ours: the step names `docs/upgrade.md`, a file of this line

[#459](https://github.com/giantswarm/substrate/pull/459)

2026-11-27: re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): folded into the fork infrastructure commit (fork-only files carried whole).

2026-12-08: written onto the v1.0.1 line: the 2026-11-27 fold claimed this text but v1.0.1's `release-notes.md` has no "Cut a release" section and the checklist is `docs/dev/releasing.md`; the entry file is `docs/guides/upgrade.md` (the per-step entries of the line follow its "Giant Swarm line" section). Subject shortened to fit the 72 characters the line requires of a commit subject.
