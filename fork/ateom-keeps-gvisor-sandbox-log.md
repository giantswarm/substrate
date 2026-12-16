---
id: ateom-keeps-gvisor-sandbox-log
fork: substrate
theme: session-lifecycle
category: bugfix
status: carried
commits:
  - 'fix(ateom): keep the gVisor sandbox''s own log in the actor''s log'
upstream:
  outcome: to-file
  refs: [agent-substrate/substrate#2212, agent-substrate/substrate#4357, agent-substrate/substrate#2330]
  exit: 'the pin writes the gVisor sandbox''s own boot and failure output (the sentry''s log) to the actor''s log, attributed to the actor; agent-substrate/substrate#2330 covers only the runsc CLI output and stdout, agent-substrate/substrate#4357 only panics'
depends_on: [ateom-reports-workload-container-exit]
verified: 2026-12-17
---
# ateom keeps the gVisor sandbox's own log in the actor's log

## Change

ateom-gvisor's create of an actor's pause container, which boots the sandbox, passes runsc a log pipe as its first
extra file and points both `-log` and `-debug-log` at it (`/proc/self/fd/3`), with `-debug-command boot`. `-log`
carries runsc's fatal errors; the debug log is what runsc donates to the sandbox's boot process, and `-debug-command
boot` keeps it to that process, which keeps it until it exits (and dups it onto its stderr, so a sentry panic lands there
too). ateom writes every line it reads to the actor's log under the pause container's name
(`ate.actor.container.name: _pause`), as it does for an application container's output. The level stays runsc's
default (no `-debug`): a few lines per boot and restore, and what the sentry warns about. `-log` alone, the first
commit, reached only the create command's own log and fatal errors: runsc gives the boot process `--log-fd` as its
fatal-error writer and sends its log to the debug log or nowhere.

## Reason

Without a log file runsc connects the sandbox's own output to `/dev/null`, so the sentry's account of what it did to
the application was lost. In the kagent e2e on gVisor a restored claude actor loses one process, the harness or its
Claude Code child, to a SIGKILL about two seconds after `runsc restore -background`, with the sandbox still running,
no memory pressure and nothing in ateom or atelet sending it; the turn ends failed. The only path in the sentry that
ends a single process that way logs a warning first (`Unexpected SwitchToApp error`, the platform failing the switch
into the application), and that warning is what this log now carries, so the next occurrence names the error.

## History

not opened yet: the upstream-ready change is on the branch `upstream/ateom-sandbox-debug-log` (`b64df5fb`, both commits in one, the pin
v0.5.0-alpha2, DCO-signed; there `StartJSONLogPipe` keeps no output tail).

[#525](https://github.com/giantswarm/substrate/pull/525), [#529](https://github.com/giantswarm/substrate/pull/529)

2026-11-27: replayed onto kagent-dev/substrate v1.0.1 (`release-1.0@7ce6f439`); shape on v1.0.1: port to ateworker-gvisor `runsc.go` buildArgs.

2026-12-17: the boot log pipe of `b8473f073` in `cmd/ateworker-gvisor/runsc.go` and its test are queued for agent-substrate/substrate under the open issue [agent-substrate/substrate#2212](https://github.com/agent-substrate/substrate/issues/2212), to be filed after GA. Merged [agent-substrate/substrate#2330](https://github.com/agent-substrate/substrate/pull/2330) covers the runsc CLI output and stdout and open [agent-substrate/substrate#4357](https://github.com/agent-substrate/substrate/issues/4357) covers panics; neither carries the sentry's boot and failure log.
