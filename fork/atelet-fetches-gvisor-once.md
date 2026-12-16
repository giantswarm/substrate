---
id: atelet-fetches-gvisor-once
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(atelet): fetch an uncached gVisor release once per node, flushed to disk'
upstream:
  outcome: to-file
  refs: []
  exit: 'agent-substrate/substrate''s atelet syncs extracted asset files to disk before publishing them and decodes zstd single-threaded with low-memory buffers; the re-pin onto a pin carrying both drops the commit'
depends_on: []
verified: 2026-12-17
---
# atelet flushes an uncached gVisor release to disk and extracts it in low memory

## Change

`cmd/atelet/sandbox_assets.go` and `pkg/assetfetch/assetfetch.go` (`d043d4981`) `fsync` every downloaded, extracted or
staged asset file before close, before the file cache publishes it, and decode zstd with one goroutine and low-memory
buffers. A cache miss already runs once per asset: the pin's file cache (`filecache.Store`) makes concurrent callers share
one fetch.

## Reason

A gVisor nightly is a 123 MiB tarball with a 128 MiB zstd window that inflates to 311 MiB. Two callers that missed the
cache at once (the sandbox-asset prewarm and a workload, or two workloads) each downloaded and extracted it; the
unflushed writes stay dirty page cache charged to atelet's cgroup, which is not reclaimable until written back. Measured
against a cgroup on the 2026-09-09 nightly, two concurrent first users: 1179 MiB peak with 311 MiB dirty before, 591 MiB
peak with none dirty after. atelet's limit is 1Gi; it was OOM-killed on a test installation stepping to 1.17.5-rc.3, the
release that moves the `gvisor-default` SandboxConfig to that nightly, failing the in-flight Run, Restore and Checkpoint
calls.

## History

not opened yet: the upstream-ready change is on the branch `upstream/atelet-gvisor-extract-memory` (`429a9340`, mirror
`main` @ `e2fc0fa9`, DCO-signed): the `fsync`s and the zstd decoder options only. `main` already fetches each asset once
at a time through its `filecache.Store` single flight, so the branch carries no single flight of its own.

[#533](https://github.com/giantswarm/substrate/pull/533), for [#532](https://github.com/giantswarm/substrate/issues/532)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): fsync and the low-memory decoder only; single flight is upstream's (`filecache/getfileto.go:83`)..

2026-12-17: queued for agent-substrate/substrate as the branch `upstream/atelet-gvisor-extract-memory` (`429a9340`), the `d043d4981` hunks, to be filed after GA; the single flight is the pin's file cache.
