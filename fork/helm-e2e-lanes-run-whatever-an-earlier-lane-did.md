---
id: helm-e2e-lanes-run-whatever-an-earlier-lane-did
fork: substrate
theme: ci-publish-infra
category: infra
status: carried
commits:
  - 'ci(helm-e2e): run every lane whatever an earlier lane did'
upstream:
  outcome: to-file
  refs: [kagent-dev/substrate#71]
  exit: "kagent-dev/substrate#71 (open at 2026-12-08) carries it; falls away at the re-pin onto the first release that contains it"
  class: 5
  destination: 'kagent-dev/substrate#71, which also carries helm-e2e-dumps-restarted-containers-end'
  first_step: 'comment on kagent-dev/substrate#71 asking a maintainer to approve its workflow runs (action_required) and to review it'
  source: 'upstream/helm-e2e-independent-lanes@51a66afaf (90931ad3c +7, then the dump commit +10; merges cleanly on kagent-dev/substrate main)'
  test: 'make the gVisor lane fail: the later lanes still run and the step that requires every lane reports the failed one'
  recheck: 2026-11-17
  owner: teemow
  draft: issuecomment-6301363233
  decision: issuecomment-6301358702
depends_on: []
verified: 2026-12-08
---
# helm-e2e's lanes each run, whatever an earlier lane did

## Change

Every `Run E2E tests (…)` step of helm-e2e runs once the setup before it succeeded (the `lanes-ready` step), unless the run is cancelled, and reports its own outcome. The job and its name (`e2e-test`) are unchanged.

## Reason

The lanes are steps of one job, so a failed lane skipped every later one: a flake in the gVisor lane hid the micro-VM lane on the same head until a re-run ([#365](https://github.com/giantswarm/substrate/issues/365)). Workflow-only.

## History

[kagent-dev/substrate#71](https://github.com/kagent-dev/substrate/pull/71); agent-substrate/substrate has no helm-e2e. Falls away at the re-pin onto the first release that carries it

[#366](https://github.com/giantswarm/substrate/pull/366)

2026-10-20: placed by the T16 ci-publish-infra theme review (the decision comment is `upstream.decision` on the theme issue): upstream PR kagent-dev/substrate#71, unreviewed since 2026-10-13.

2026-10-23: kagent-dev/substrate#71 also carries the restarted-container dump (helm-e2e-dumps-restarted-containers-end) as its second commit, so both changes share one review.

2026-11-27: not replayed at the re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): v1.0.1 reworked `helm-e2e.yaml`; not re-applied. Recorded as open in the re-pin record (FORK.md).

2026-12-08: ported onto the v1.0.1 line: the `lanes-ready` id sits on the last setup step (`Trust local E2E TLS origins`), and the guard covers every step after it up to the manifest check, the node-focus steps and the two egress credential lanes included; the atelet-restart lane is a lane of its own (`test(e2e): require the first suspend after an atelet restart to commit`). Workflow-only; not run locally.
