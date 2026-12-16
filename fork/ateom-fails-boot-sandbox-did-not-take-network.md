---
id: ateom-fails-boot-sandbox-did-not-take-network
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'ateom-gvisor: fail a boot whose sandbox did not take the actor''s network'
upstream:
  outcome: to-file
  refs: []
  exit: 'two parts: agent-substrate/substrate''s gVisor worker fails a start or restore whose sandbox did not take the actor''s network (the `cmd/ateworker-gvisor/main.go` and `internal/ateworker/actornet/sandbox.go` hunks), and its resume and golden retry treat that crash as transient (the `cmd/ateapi/internal/controlapi/workflow_resume_retry.go` hunk); the whole commit drops only when the pin carries both'
depends_on: []
verified: 2026-12-17
---
# Fail a boot whose sandbox did not take the actor's network, and retake its golden

## Change

ateom-gvisor checks right after the pause container starts or is restored that the sandbox took the actor's network: gVisor moves the addresses of every interface in the actor's namespace into its own stack, so a kernel that still carries 169.254.17.2 means the sandbox has no interface. Such a boot fails at once with `the sandbox did not take the actor's network: eth0 in its namespace still carries 169.254.17.2`, and a missed wakeup probe states whether the sandbox holds the actor's network. ate-api names that cause among the transient crash causes, so the template reconciler takes the golden again and a resume that crashed for it returns the actor to its snapshot.

## Reason

a sandbox without the actor's interface leaves the kernel holding the address, and the kernel resets every connection to it: the wakeup probe was refused for its whole 30 s while the workload's own output said it was ready, and the template failed for good with `GoldenActorCrashed` ([#398](https://github.com/giantswarm/substrate/issues/398), helm-e2e on `395070a5`, gVisor lane). The failure named neither the network nor the worker, and a retry would have outlived it.

## History

to file: the branch [`upstream/sandbox-network-taken`](https://github.com/giantswarm/substrate/tree/upstream/sandbox-network-taken) (`3f05e24c`, on v0.5.0-alpha2) carries the ateom half; the transient cause is the line's own, beside its other transient crash causes

[#418](https://github.com/giantswarm/substrate/pull/418): a `cherry-pick -x` of the upstream-ready commit and the line's transient cause

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: port check into `cmd/ateworker-gvisor` after `cmdStart(SandboxID)` (`main.go:763`, `main.go:1250`).

2026-12-17: the gVisor start and restore hunks of `51ffe40ce` (`cmd/ateworker-gvisor/main.go`, `hosted.go`, `internal/ateworker/actornet/sandbox.go` and its test) are queued for agent-substrate/substrate as the branch `upstream/sandbox-network-taken`, to be filed after GA; the transient cause in `workflow_resume_retry.go` needs an equivalent upstream resume and golden retry before the full carry drops.
