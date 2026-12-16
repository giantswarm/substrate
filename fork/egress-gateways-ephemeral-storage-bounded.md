---
id: egress-gateways-ephemeral-storage-bounded
fork: substrate
theme: chart-knobs
category: gs-specific
status: carried
commits:
  - 'fix(chart): bound the egress gateway''s ephemeral storage'
upstream:
  outcome: to-file
  refs: []
  exit: 'the kagent-dev/substrate pin defaults `atenetEgress.agentgateway.resources` with bounded ephemeral storage; the re-pin onto such a pin drops the commit'
depends_on: []
verified: 2026-12-17
---
# The egress gateway's ephemeral storage is bounded

## Change

The egress gateway's ephemeral storage is bounded: `09e186efd` adds an ephemeral-storage request of `16Mi` and a limit of `256Mi` to the pin's `atenetEgress.agentgateway.resources` defaults in `charts/substrate/values.yaml`, next to the pin's CPU and memory; `charts/substrate/tests/atenet_egress_resources_test.yaml` holds the rendered values. The pin's gateway runs agentgateway alone, with no ext_proc container and no drain-signal volume

## Reason

the chart rendered the gateway without bounded ephemeral storage, so a cluster policy that requires bounded ephemeral storage for a container mounting an emptyDir (Kyverno's `require-emptydir-requests-and-limits`) reported the egress gateway on every install ([giantswarm/agent-platform#880](https://github.com/giantswarm/agent-platform/issues/880))

## History

to file: upstream's `atenet-egress.yaml` renders the same unbounded shape and no upstream issue covers it

`9246909a` ([#255](https://github.com/giantswarm/substrate/pull/255), rebase-merged 2026-10-10; first release 1.8.0-rc.4)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): onto `atenetEgress.agentgateway.resources`; the ext_proc keys are gone..

2026-12-17: matching kagent-dev/substrate chart defaults are queued as the exit, to be filed after GA; the ext_proc and drain-volume parts are gone with the pin.
