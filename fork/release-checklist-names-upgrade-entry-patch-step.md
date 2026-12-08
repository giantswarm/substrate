---
id: release-checklist-names-upgrade-entry-patch-step
fork: substrate
theme: ci-publish-infra
category: infra
status: carried
commits:
  - 'docs(release): the release checklist names the upgrade entry of a patch'
upstream:
  outcome: fork-only
  refs: []
  exit: "Remove when the line stops keeping per-release upgrade entries in docs/guides/upgrade.md; upstream's releasing.md names none"
depends_on: []
verified: 2026-12-08
---
# release checklist names the upgrade entry of a patch release

## Change

`docs/dev/releasing.md`, "Cut a release", gains the step "add the `docs/guides/upgrade.md` entry for this patch" before the tag is pushed, and the later steps are renumbered.

## Reason

`docs/upgrade.md` carries one entry per released patch line (what changes in persisted data, whether a migration runs, whether a reset is needed); without a release step that names it, a patch ships without its entry and the statement that it needs no reset rests on reading the diff.

## History

not ours: the step names `docs/upgrade.md`, a file of this line

[#378](https://github.com/giantswarm/substrate/pull/378)

2026-11-27: re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): folded into the fork infrastructure commit (fork-only files carried whole).

2026-12-08: written onto the v1.0.1 line: the 2026-11-27 fold claimed this text but v1.0.1's `release-notes.md` has no "Cut a release" section and the checklist is `docs/dev/releasing.md`; the entry file is `docs/guides/upgrade.md` (the per-step entries of the line follow its "Giant Swarm line" section). Subject shortened to fit the 72 characters the line requires of a commit subject.
