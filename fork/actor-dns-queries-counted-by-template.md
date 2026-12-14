---
id: actor-dns-queries-counted-by-template
fork: substrate
theme: new-rpcs
category: feature
status: carried
commits:
  - 'feat(ateom,atelet): count each sandbox''s DNS queries'
upstream:
  outcome: to-file
  refs: []
  exit: "upstream takes the DNS query counter (branch `upstream/actor-dns-query-counter` to be rebased onto v1.0.1; no upstream item yet)"
depends_on: [podmonitors-six-workloads-that-serve-metrics]
verified: 2026-12-08
---
# The sandbox's DNS relay counts each actor's queries, and atelet exports them by template

## Change

Each sandbox's DNS relay (`internal/atunnel/dns`, the `dnsHandler`) counts every query it receives, answered, dropped, refused by the egress policy or failed: one per UDP datagram and one per length-prefixed message of a TCP stream. Both ateworkers put the activation's count on `WorkloadStatsSample.dns_queries` (`internal/proto/ateworkerpb`, field 10001, in the fork range), and atelet's stats poller adds each activation's increase (a new epoch counts in full, like CPU) onto the counter `ate.actor.stats.dns.queries` (`{query}`; Prometheus `ate_actor_stats_dns_queries_total` on atelet's `metrics` port, which the chart's atelet PodMonitor scrapes), labeled like `ate.actor.stats.cpu.time`: template, sandbox class, stats source and worker pool. The per-actor usage record the ateworkers write (`ate.actor.usage_sampled`) carries `ate.stats.dns.queries`. Registry entries in `docs/metrics/registry/` (metric, attribute, event field); unit tests for the relay's UDP and TCP counts, the poller's deltas and the exported counter.

## Reason

An actor can carry data out in the names it looks up, including names the egress policy allows. The only DNS signal was CoreDNS's, which sees the worker pod, not the actor. A count per template, set against `ate.actor.stats.sampled_actors`, gives an alert on DNS volume per actor; the actor stays off the labels (the registry's no-actor-identity rule) and on the usage record.

## History

to file — prepared in the fork: branch `upstream/actor-dns-query-counter`

[#475](https://github.com/giantswarm/substrate/pull/475): the upstream-ready commit, rebase-merged

2026-11-27: not replayed at the re-pin onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`): a feature, not a fix: `WorkloadStatsSample.dns_queries` in `internal/proto/ateworkerpb`, counters in the DNS relay and both workers (about 500 lines). Recorded as open in the re-pin record (FORK.md).

2026-12-08: ported onto the v1.0.1 line: the relay moved to `internal/atunnel/dns`, where the count sits at the `dnsHandler`'s request entry points (UDP and TCP) instead of a TCP framing reader; the sample field is `ateworkerpb.WorkloadStatsSample.dns_queries = 10001`; the poller keeps the DNS reading in the per-activation `cpuBaseline`; the usage record gains `ate.stats.dns.queries`.
