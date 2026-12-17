---
id: glutton-cpu-burn-test-bounded-by-scheduler-share
fork: substrate
theme: test-flakes
category: test
status: carried
commits:
  - 'test(glutton): bound the CPU burn test by the scheduler''s share'
upstream:
  outcome: to-file
  refs: []
  exit: 'agent-substrate/substrate''s `TestUseCPUBurnsCPUTime` compares the worker''s CPU burn against a runnable reference thread under the same load; the re-pin onto a pin carrying that drops the commit'
depends_on: []
verified: 2026-12-17
---
# The glutton CPU burn test is bounded by the scheduler's share

## Change

`internal/benchmarking/glutton`'s `TestUseCPUBurnsCPUTime` runs a reference goroutine that spins on its own OS thread
for the test's window and requires the 100%-duty worker's CPU time to reach half of the reference's. Test-only; nothing
that ships changes.

## Reason

The test required half of a 300 ms wall-clock window as the worker's user CPU time. On a loaded machine the scheduler
grants a runnable thread less than that, so the test failed under a loaded `go test ./...` while the worker burned CPU
as intended ([#448](https://github.com/giantswarm/substrate/issues/448)). The reference measures what the scheduler
grants a spinning thread right now; a worker that sleeps still fails.

## History

not opened yet: the upstream-ready commit is on the branch `upstream/glutton-cpu-time-scheduler-share` (`7c724a01`, mirror `main` @ `5cf1c245` + the change, DCO-signed)

[#449](https://github.com/giantswarm/substrate/pull/449): a `git cherry-pick -x` of the upstream-ready commit, its subject in the line's conventional form

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: re-apply there if still flaky.

2026-12-17: queued for agent-substrate/substrate as the branch `upstream/glutton-cpu-time-scheduler-share` (`7c724a01`), the port of `8d79598ff` in `internal/benchmarking/glutton/cpu_load_test.go`, to be filed after GA. The original wall-clock bound overstated what a loaded runner grants a thread.
