---
id: M8
title: "M8: Add trace validation, Blood verify model, differential coverage, and benchmarks"
depends_on: [M0, M6, M7]
status: in_progress
workstream: verification
owns:
  - raft/trace.blood
  - scripts/trace/
  - scripts/bench/
  - scripts/oracle/final/
  - Verify-model source and tests in the location confirmed by M0's Blood verify-package spike
  - M8 verification reports
---

# M8: Add trace validation, Blood verify model, differential coverage, and benchmarks

## Objective

Complete the primary verification story—ported tests, Go differential testing, and upstream TLA+ trace validation—then add the required supplemental Blood verify model and reproducible performance and allocation baselines.

## Decision gates

- D4 is resolved: upstream TLC and trace validation are required, followed by a small election/replication model in Blood's existing verify package.
- D5 fixes the reference at `etcd-io/raft` `v3.7.0`, commit `b867cf13f6bc0dae21204302df97bc2355c3af55`; trace schema and tool versions come from M0's pin record.
- D6 is resolved: TraceLogger uses explicit service/layer wiring at the adapter boundary, not `dyn`. M0 demonstrated verify-package execution in an isolated workspace; M8 must replace the spike's machine-specific source path with reproducible dependency packaging.

## Entry handoff from M7

- M7's final documentation/verification slice merged in PR #22 at `cf7f3816312fa4c2721ef316e71b19028d251b5f`; the differential slice previously merged in PR #21 at `3309021bf98da2ae7dd4a7d519b6fe80d0a830b9`.
- M7 is done: all 12 pinned RawNode tests, 28 unchanged interaction fixtures, invalid-operation coverage, and four Go differential scenarios are verified. See [M7 verification](../M7-verification.md) and [M7 public API notes](../M7-api.md).
- The final M1–M7 sweep passed every milestone oracle, 27 wire cases plus 10 edge and 6 malformed inputs, 383/383 Blood tests, check/lint, ten binary builds, and all six pinned Go packages. The reference remains clean at `b867cf13f6bc0dae21204302df97bc2355c3af55`.
- RawNode is caller-driven; persist through `raw.raft.raft_log.storage`. Sync Advance ignores its Ready parameter, async storage responses replace Advance, and invalid operations use typed errors. Asynchronous `Node` remains deferred under D1.
- D7 excluded 605 logger records from interaction comparison. M8 must implement exact TraceLogger/NDJSON behavior rather than claiming M7 logger equality. Start with `state_trace.go`, its tests/adapters, `Traceetcdraft.tla`, and the M0 TLC record; upstream trace validation precedes the small verify-package model under D4.

## Current vertical slices

Slice 1 implements all 19 pinned event names, the nested trace values, closed D6 properties, and a pure `TraceLogger.NDJSON` service layer. Its canonical `tag`/`event` envelope omits variable zap metadata without changing the event object. Five focused tests pass, and `bash scripts/oracle/check-m8-trace.sh` proves 25 Go/Blood NDJSON lines byte-identical and repeatable. It merged in PR #23 at `ae08e07d4d24cde10a3999d8a2ea43bcd4cbf94f`.

Slice 2 adds default-disabled core recording and caller-drained buffers across the pinned transition call sites. Three focused tests and a real single-node campaign/proposal/Ready/Advance scenario pass; 19 execution NDJSON lines match pinned Go byte-for-byte. The differential caught and fixed the pre-append `Replicate` ordering. Full suite is 391/391 with clean check/lint and twelve builds; M6/M7 canonical behavior is unchanged. It merged in PR #24 at `b2abbc4fef81da4af73e7b61703152f9a52a2ee0`.

Slice 3 adds a fixed-seed three-node election/append/response/commit scenario with per-node buffers drained into one deterministic global order. Four focused tests pass, and 42 cluster NDJSON lines match pinned Go byte-for-byte alongside the 25 schema and 19 single-node lines. Full suite is 392/392 with clean check/lint and twelve builds. A TLC attempt was blocked before startup because `java` is missing (exit 127); no TLC pass is claimed. It merged in PR #25 at `554bcf784110a13cb245f3635b7c15d2f7234154`.

Slice 4 adds a real V1 AddNode proposal, committed-entry decoding/application, and Ready/Advance cycles. Five focused tests pass, and 23 ConfChange NDJSON lines match pinned Go byte-for-byte alongside the 25 schema, 19 single-node, and 42 cluster lines. It merged in PR #28 at `bc622c4a66927602a2731ce3dbd7ac9dba6f0cec`. Snapshot/read goldens remain. Java 21 and both pinned jars are now present, but TLC has not been rerun.

Slice 5 adds the reproducible `scripts/bench/check-rawnode.sh` smoke comparison, correctness assertion, and `scripts/bench/profile-rawnode.sh` function/allocation profiles. Blood 0.0.19 runs showed a 3.8–16.7% single-voter median advantage and 0.3–2.5% slower two-voter time; the integrated 0.0.22 run showed 9.6% lower single-voter median time and 9.2% slower two-voter time. Matched-iteration runs under both versions reported 29 versus 34 allocs/op single-voter and 56 versus 56 two-voter, with Blood at 6.83× and 7.09× reported allocated bytes. SIGPROF and allocation profiles identify Ready/Advance message ownership, entry cloning, HardState comparison, and buffer movement as measured candidates; no optimization is included. The final 0.0.22 suite is 394/394 with check passed and thirteen builds including `raft.rawnode_profile.main`; lint has one pre-existing `needless_clone` advice at `raft/raft_membership_tests.blood:133:37`. Direct 0.0.22 allocation/benchmark checks passed, but the source-verifying profile wrapper still needs a 0.0.22 Blood source checkout. These are not general performance claims; the complete benchmark suite and workload-specific profiles remain. See [M8 performance checks](../M8-benchmarks.md).

## Tasks

- [x] Read the pinned upstream `state_trace.go`, trace tests/adapters, `Traceetcdraft.tla`, and M0's TLC baseline record. No dedicated upstream trace/TLA Go test files exist; the pinned `with_tla` package tests and disposable schema adapter provide the Go-side checks.
- [x] Implement TraceLogger using the D6-approved polymorphism pattern at the adapter boundary. Opt-in core operations record ordered trace-event data and callers drain them without hidden I/O; the adapter emits matching NDJSON for the initial real execution scenario. Multi-node golden coverage remains below.
- [ ] Add golden compatibility tests that compare both core-produced Blood event data and adapter-written NDJSON with Go-produced events for identical scenarios; make timestamps or other variable metadata injectable/canonicalized according to the upstream adapter contract.
- [ ] Generate representative Blood traces from ported and deterministic multi-node tests, including the election/replication/snapshot/read paths supported by the upstream trace specification.
- [ ] Add a reproducible script that runs upstream `Traceetcdraft.tla` over Blood NDJSON traces with the pinned TLC and CommunityModules jars.
- [ ] Investigate every trace violation against the pinned Go source, trace adapter, and TLA+ assumptions; document any specification limitation rather than hiding or filtering events.
- [ ] Complete the end-to-end Go differential suite across M1–M7 scenarios and add interaction combinations that isolated component tests miss. Keep canonical behavioral tests and the revised-D2 bidirectional wire interoperability suite as separate evidence.
- [ ] Re-run all ported/datadriven suites and fixed-seed differential scenarios; compare repeated canonical outputs for determinism.
- [ ] Using M0's verify-package spike, implement a small election/replication `Model<S, A>` in Blood's existing verify package after upstream trace validation passes.
- [ ] Add `explore`/`conform` checks for the model's intended safety and liveness properties, with deterministic seeds and documented state-space or exploration limits.
- [ ] Run the verify model in the repository's CI workflow and document how its results supplement, but do not replace, upstream TLC and trace validation.
- [x] Add an initial same-workload RawNode Go/Blood performance smoke test with fixed seed, repeated samples, a correctness assertion, raw values, and a reproducible script. Broader workloads remain below.
- [x] Record matched-iteration RawNode allocation counters, reproducible SIGPROF function self-time, and `blood profile --alloc` sites; distinguish reported allocation throughput from peak RSS and do not change production code without a separate reviewed optimization.
- [ ] Add benchmark scenarios for representative election, replication, snapshot, and RawNode/Ready workloads using the repository's supported Blood bench tooling.
- [ ] Complete benchmark commands, environment, iterations, latency/throughput results, and workload-specific `blood profile --alloc` findings for the remaining scenarios.
- [ ] Propose optimizations only from measured evidence; keep correctness-first value Vec/clones unless a separate reviewed change demonstrates equivalent behavior.
- [ ] Write the final verification report with coverage, commands, tool pins, known divergences, wire interoperability evidence required by revised D2, deferred Node scope, and reproduction steps.

## Deliverables

- `raft/trace.blood`, NDJSON golden tests, and representative Blood traces.
- Reproducible TLC trace-validation scripts and logs.
- Small verify-package election/replication model, `explore`/`conform` tests, and CI result.
- Final Go differential suite and divergence report.
- Benchmark/allocation baseline with raw results and environment details.
- Final verification report and follow-up issues for measured optimizations or remaining coverage gaps.

## Verification

- Run trace-schema golden tests against Go and validate every generated Blood trace with upstream `Traceetcdraft.tla`.
- Re-run the M0 TLC baseline to confirm the toolchain and reference configuration remain reproducible.
- Run the complete ported, datadriven, and canonical differential suites against the same upstream pin.
- Re-run `scripts/oracle/wire/check.sh` and the M4 persistence interoperability scenarios in both directions.
- Run `explore`/`conform` for the verify model and record explored states, property results, seeds, and limits.
- Repeat deterministic scenarios and diff canonical outputs byte-for-byte.
- Run benchmark/profiling commands exactly as documented and retain raw output.
- Report any unrun or blocked check with its exact command and error.

## Acceptance criteria

- Blood trace events match the pinned upstream schema in golden tests; no custom incompatible event format is substituted.
- `Traceetcdraft.tla` completes with no validation violation on the required Blood trace suite.
- TLC baseline and trace-validation results are reproducible from recorded commands and tool versions.
- The small verify-package model passes its documented `explore`/`conform` checks and runs in CI after upstream trace validation.
- No known unexplained Go differential divergence remains across the final canonical behavioral suite.
- Determinism checks pass and benchmark results include enough context to compare future changes.
- The final report distinguishes proven coverage from unported/deferred scope and includes the bidirectional proto2 wire compatibility evidence required by revised D2.
- Performance optimizations are not represented as completed unless separately implemented and verified.

## Collaboration boundaries

M8 owns verification tooling, trace formatting, and the small verify model but must not weaken tests, filter inconvenient events, or alter core behavior to make validation pass. Implementation fixes require minimal reproducers and coordination with the owning milestone.

## Out of scope

- Re-porting the full upstream TLA+ specification as the primary proof.
- Substituting the small verify model for upstream TLC or trace validation.
- Node work deferred under D1.
- Weakening or omitting the exact proto2 wire interoperability required under revised D2.
- Unmeasured optimization.
