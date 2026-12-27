# M8 trace, TLA+, verify, and benchmark verification

## Status and scope

M8 is `in_progress`. Slice 1 merged in PR #23 at `ae08e07d4d24cde10a3999d8a2ea43bcd4cbf94f`, slice 2 in PR #24 at `b2abbc4fef81da4af73e7b61703152f9a52a2ee0`, slice 3 in PR #25 at `554bcf784110a13cb245f3635b7c15d2f7234154`, and slice 4 in PR #28 at `bc622c4a66927602a2731ce3dbd7ac9dba6f0cec`. Slice 5 adds a Go/Blood RawNode performance smoke test and function/allocation profiles on `vibe/rawnode-bench-28ea62`. Snapshot/read scenarios, `Traceetcdraft.tla` validation, the Blood verify model, and the complete benchmark suite remain separate slices.

The authoritative schema is pinned etcd/raft `v3.7.0` commit `b867cf13f6bc0dae21204302df97bc2355c3af55`, especially `state_trace.go` under the `with_tla` build tag.

## Slice 1: trace schema and NDJSON

- All 19 `stateMachineEventType` names are represented in pinned order, from `InitState` through `ReceiveSnapshot`.
- `TracingEvent`, `TracingState`, `TracingMessage`, `TracingConfChange`, and `SingleConfChange` preserve the upstream JSON names, field order, nested values, and `omitempty` behavior.
- The fixed Go `[2][]string` Conf value maps to exactly two Blood voter lists; the adapter rejects any other length with `TraceError.InvalidConf`.
- Properties use a closed Blood value for the pinned `cc`, `match`, and `next` keys rather than `dyn` or an arbitrary object. Empty property maps are omitted; present zero values remain present.
- `TraceLogger` is an explicit Blood service. Its `TraceLogger.NDJSON` layer returns one canonical NDJSON line to the caller; only the oracle root holds `std.sys.Host` and writes output. Consensus code has no hidden logging I/O.
- `format_conf` emits sorted decimal IDs, matching upstream `MajorityConfig.Slice`. `make_tracing_message` preserves message fields and applies the pinned MsgSnap normalization: index/logTerm become zero and entries becomes the snapshot metadata index.

The canonical envelope is `{"tag":"trace","event":...}` followed by LF. It contains the required fields consumed by `Traceetcdraft.tla`. Upstream zap metadata such as `level`, `ts`, `caller`, and `msg` is intentionally not fabricated; variable adapter metadata can be added at the outer adapter boundary without changing the event object. This slice claims byte equality for the canonical envelope and complete pinned event object, not byte equality with timestamped zap log lines.

## Exact slice 1 evidence

- Focused native tests: **5 picked, 5 executed, 5 passed, 0 failed, 0 skipped, 0 refused**.
- Final uncached workspace suite: **388 picked, 388 executed, 388 passed, 0 failed, 0 skipped, 0 refused**. `blood --db .blood check` passed, `blood --db .blood lint` reported **0 findings**, and all eleven binary targets built, including `raft.trace_oracle.main`.
- `bash scripts/oracle/check-m8-trace.sh` builds a disposable `with_tla` Go copy and `raft.trace_oracle.main`, then runs both scenarios twice per implementation:
  - `names`: **19 NDJSON lines**, covering every pinned event name in order.
  - `core`: **6 NDJSON lines**, covering minimal events, full messages, sorted map-key properties, ConfChange variants, direct event `cc`, empty-property omission, and snapshot values.
- Total: **25 lines**, byte-identical between Go and Blood and across repeated runs. Unknown scenarios are rejected by both drivers without canonical output.
- Pinned `go test -tags=with_tla . -count=1`: passed. The reference remained at the required commit with clean status.
- No dedicated upstream `*trace*test*` or `*tla*test*` Go files exist in the pinned checkout; the disposable adapter and pinned `with_tla` package tests provide the Go-side check.

## Slice 2: opt-in core execution tracing

- `Config.trace_enabled` defaults to `false`. Enabled nodes append `TracingEvent` values to an ordered internal buffer; `RawNode.take_trace_events` drains it without performing I/O. Draining clears the buffer, and disabled nodes retain empty traces.
- Instrumentation covers initialization, follower/candidate/leader transitions, send/receive mapping, normal-entry replication, commit, ConfChange proposal/application, and Ready acceptance at the pinned call sites. Receive tracing does not copy upstream's 1 ms sleep; no wall-clock behavior is introduced.
- Event construction reads the current log index through the owned raft log. When tracing is enabled, resulting `LogError` values propagate through the affected send paths; disabled tracing returns before that read and preserves existing behavior.
- The first real scenario drives one node through campaign, two Ready/persist/Advance cycles, a proposal, and two more cycles. Go uses the pinned `TraceLogger`; Blood drains the same core buffer and uses the canonical NDJSON layer.

The first differential exposed a Blood ordering error: `Replicate` was emitted after append. Upstream emits it before append, so the event's `log` value is the pre-append size. The Blood call was moved to the pinned point; the adapter was not changed to hide the divergence.

### Exact slice 2 evidence

- Focused execution tests: **3 picked, 3 executed, 3 passed**. They prove disabled tracing, initial event order, drain clearing, deterministic output, and candidate/leader/replication/Ready/send/receive coverage.
- `bash scripts/oracle/check-m8-trace.sh`: the original **25 schema lines** still match, and the new single-node execution produces **19 NDJSON lines** that are byte-identical between pinned Go and Blood and across repeated runs.
- Final uncached workspace suite: **391 picked, 391 executed, 391 passed, 0 failed, 0 skipped, 0 refused**. Check passed, lint reported **0 findings**, and all twelve binary targets built, including `raft.trace_execution.main`.
- `bash scripts/oracle/check-m6.sh`: **138 operations, 315 lines** still match. `bash scripts/oracle/check-m7.sh`: **101 operations, 255 lines**, all 28 interaction fixtures and 558 commands still pass. Default-disabled tracing did not change canonical behavior.

## Slice 3: three-node execution traces

The cluster scenario reuses the proven M6 three-node message sequence through election, the leader's first append, follower responses, and commit delivery to all three nodes. Each node has fixed seed `5489` and an independent event buffer. The drivers drain after every step into one global sequence, preserving deterministic cross-node order without timestamps or hidden transport.

### Exact slice 3 evidence

- Focused execution suite: **4 picked, 4 executed, 4 passed**, adding deterministic three-node election/replication/commit assertions to the single-node and buffer tests.
- `bash scripts/oracle/check-m8-trace.sh`: **25 schema lines, 19 single-node execution lines, and 42 cluster execution lines** are byte-identical between pinned Go and Blood and across repeated runs. The cluster comparison passed without adapter changes.
- Final uncached workspace suite: **392 picked, 392 executed, 392 passed, 0 failed, 0 skipped, 0 refused**. Check passed, lint reported **0 findings**, and all twelve binary targets built.
- TLC was attempted with the unchanged `Traceetcdraft.tla`/`Traceetcdraft.cfg`, pinned jar classpath, one worker, and `JSON=/tmp/blood-execution-cluster.ndjson`. It did not start: the command exited **127** with `env: ‘java’: No such file or directory`. No TLC result is claimed. The next TLC slice requires the pinned Java runtime to be restored and the jar hashes reverified; no software was provisioned implicitly.

## Slice 4: ConfChange execution traces

The ConfChange scenario campaigns a single node, proposes a V1 AddNode change for node 2, persists and commits the entry, decodes and applies the committed ConfChange, and advances through three Ready cycles. Both drivers execute the same operations and compare the complete event stream, including the proposal-time `ChangeConf` and the later application-time `ApplyConfChange` with `newconf=["1","2"]`.

### Exact slice 4 evidence

- Focused execution suite: **5 picked, 5 executed, 5 passed**, adding deterministic ConfChange proposal/application assertions.
- `bash scripts/oracle/check-m8-trace.sh`: **25 schema lines, 19 single-node lines, 42 cluster lines, and 23 ConfChange lines** match byte-for-byte between pinned Go and Blood and across repeated runs.
- Final uncached workspace suite: **393 picked, 393 executed, 393 passed, 0 failed, 0 skipped, 0 refused**. Check passed, lint reported **0 findings**, and all twelve binary targets built.
- Java remained unavailable in this sandbox after the parallel setup report (`java: command not found`), so TLC is still blocked and unclaimed. The ConfChange differential itself is complete and independent of that environment issue.

## Slice 5: Go/Blood RawNode performance smoke test and profiles

Equivalent caller-driven RawNode propose/Ready/persist/respond/Advance workloads run in pinned Go and Blood with fixed seed `5489`. Three Blood 0.0.19 runs showed single-voter median time lower by **3.8–16.7%** and two-voter time **0.3–2.5% slower**. The integrated Blood 0.0.22 run showed **9.6% lower** single-voter median time and **9.2% slower** two-voter time. These are noisy, version-specific smoke results, not a general performance claim.

Matched-iteration allocation runs under both Blood versions reported **29 versus Go's 34 allocs/op** single-voter and **56 versus 56** two-voter, but **6.83× and 7.09×** the reported allocated bytes respectively. A Blood 0.0.19 10-million-iteration SIGPROF sample mapped 4,702/4,702 samples and ranked `stabilize_bench`, HardState comparison, and libc/buffer movement highest in self-time. The one-million-iteration allocation profile, repeated identically under 0.0.22, attributed **62.9%** of bytes to three Ready/Advance message-vector growth sites, with entry cloning next. These measurements identify candidates only; no production optimization is included. See [M8 performance checks](M8-benchmarks.md) for raw values, matched commands, environment, and proof limits. The final Blood 0.0.22 suite passed **394/394**, check passed, all thirteen binaries built, and lint reported one pre-existing `needless_clone` advice at `raft/raft_membership_tests.blood:133:37`. The source-verifying profile wrapper still requires a 0.0.22 Blood source checkout; direct 0.0.22 allocation and benchmark checks passed, but no wrapper pass is claimed.

## Remaining M8 slices

- Extend execution goldens to snapshot and read paths; investigate any resulting event-order or state divergence against the pinned call sites.
- Validate the single-node, cluster, ConfChange, and additional representative traces with unchanged `Traceetcdraft.tla` and the pinned TLC/CommunityModules jars. Java 21 and both jars are now present, but no validation run has completed.
- After upstream trace validation, add the small election/replication `Model<S, A>` in Blood's verify package with deterministic `explore`/`conform` checks and reproducible dependency packaging.
- Add final cross-milestone combinations, the complete election/replication/snapshot/Ready benchmark suite with workload-specific allocation profiles, and the final verification report.

The M0 exhaustive TLC baseline remains stopped incomplete at maintainer request; no passing baseline is claimed here. Asynchronous `Node` remains deferred under D1.
