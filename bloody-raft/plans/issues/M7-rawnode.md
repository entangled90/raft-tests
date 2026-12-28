---
id: M7
title: "M7: Port Ready and synchronous RawNode"
depends_on: [M6]
status: done
workstream: public-api
owns:
  - raft/rawnode.blood
  - M7 tests, interaction replays, and differential scenarios
---

# M7: Port Ready and synchronous RawNode

## Objective

Expose the core through upstream-compatible Ready/RawNode semantics while keeping the v1 API synchronous and caller-driven.

## Decision gates

- D1 is resolved: v1 is RawNode-only. Any future Node work requires a separately approved issue with Blood channel/scope/fork spikes.
- The pinned upstream revision determines Ready fields, Advance/apply behavior, and asynchronous storage-message semantics; do not implement an older RawNode from memory.

## Tasks

- [x] Read the pinned upstream `rawnode.go`, `node.go` only where it defines shared Ready semantics, associated tests, and interaction testdata.
- [x] Implement Ready with every field and helper required by the pinned revision, including state, entries, snapshot, committed entries, messages, and must-sync behavior.
- [x] Implement synchronous RawNode construction, tick, campaign, step, propose, confchange, read, transfer, status, and reporting methods exposed upstream.
- [x] Implement Ready generation, acceptance/Advance, applied cursor, commit application, and persistence/stable transitions with exact upstream ordering.
- [x] Implement async storage-message behavior present in the pinned revision, including in-flight acceptance restrictions and message/Ready ordering. Full unchanged interaction replay is covered below.
- [x] Preserve upstream behavior when Ready is empty, when no Advance is required, and when callers repeat or reorder invalid operations. Five focused tests cover repeated empty Ready/Advance, conditional double acceptance, ignored/empty/stale Advance parameters, reversed and duplicate async responses, early apply rejection, and async Advance rejection.
- [x] Keep consensus execution deterministic and caller-controlled; do not introduce background goroutines in the v1 critical path.
- [x] Keep RawNode/Ready as the explicit outcome boundary: return Ready, status, errors, and ordered effect data for the caller to execute rather than hiding transport, persistence, clock, or logging I/O in RawNode methods.
- [x] Port `rawnode_test.go` and other applicable RawNode/Ready tests. All 12 pinned RawNode tests have Blood counterparts, and all 28 interaction fixtures replay as recorded below.
- [x] Replay upstream interaction testdata unchanged where the pinned suite provides it, comparing each interaction rather than only final state. D7 defines canonical behavioral comparison: execute unchanged commands and compare state, Ready, messages, storage work, and errors; exclude DEBUG/INFO/WARN/ERROR logger records until M8 rather than claiming byte-for-byte logger equality. All 28 fixtures and 558 commands pass, covering 3,979 non-logger lines and excluding 605 logger records.
- [x] Extend the Go differential harness to run identical new/tick/step/propose/confchange/ready/advance scenarios and diff canonical RawNode state, Ready values, messages, and errors after every step. Four shared scenarios cover 101 operations and 255 lines, including synchronous, multi-node message, joint ConfChange/auto-leave, and async storage-response paths; repeated Go and Blood runs are byte-identical.
- [x] Document the public caller contract, including owned-storage persistence, synchronous Advance semantics, async storage responses, typed errors, intentional mappings, and the D1/D7 boundaries in [M7 public API notes](../M7-api.md).
- [x] Run and record the complete M1–M7 regression and differential verification sweep before marking M7 complete. All milestone oracles, wire interoperability, 383/383 Blood tests, check/lint, ten binary builds, and all six pinned Go packages pass; exact totals are in [M7 verification](../M7-verification.md#final-m1m7-verification).

## Current vertical slices

The eighth and final slice adds the [public API notes](../M7-api.md) and completes the M1–M7 verification sweep. All milestone differential totals, unchanged interactions, wire interoperability, pinned Go packages, 383/383 Blood tests, check/lint, and ten binary builds pass. M7 is complete; exact evidence and the M8 handoff are in [M7 verification](../M7-verification.md#final-m1m7-verification).

The seventh slice merged in PR #21 at `3309021bf98da2ae7dd4a7d519b6fe80d0a830b9`. It adds the shared text-driven Go/Blood differential harness. Its `sync`, `messages`, `confchange`, and `async` scenarios total 101 operations and 255 canonical lines. They cover construction, ticks, campaigns, proposals, message delivery, Ready/Advance, caller persistence/apply, joint ConfChange and auto-leave, async storage work, stale/duplicate operations, and expected errors. `raft.m7_oracle.main differential SCENARIO` and the disposable Go `m7oracle` command consume the same files; `bash scripts/oracle/check-m7.sh` proves repeatability and byte-for-byte equality. The final slice records the public API contract and complete M1–M7 sweep.

The sixth slice merged in PR #20 at `8cb2675`. It adds five invalid-operation tests without requiring production changes. It locks the upstream distinction between repeated empty Ready calls and acceptance with pending `stepsOnAdvance`, verifies that sync Advance ignores actual, empty, and stale Ready parameters and is repeatable, and covers reversed/duplicate async storage responses plus early-apply and async-Advance errors with exact text and unchanged state.

The fifth slice merged in PR #19 at `f642dae` and adds the unchanged interaction runner and canonical Ready/message descriptions. It replays all 28 fixtures and 558 commands, covering 3,979 non-logger expected lines with 605 logger records excluded under D7. Sync/async Ready handling, storage work, snapshots, confchanges, status/log/state output, proposal drops, and unknown-peer step errors match the canonical expectations. `raft.interaction_oracle.main` and `scripts/oracle/check-m7.sh` make the replay directly runnable and repeatable; the pinned Go `TestInteraction` also passes. Exact logger matching remains M8 work.

The first synchronous slice implements the complete `Ready` value, `MustSync`, construction and previous-state tracking, tick/tick-quiesced, campaign, propose, step validation, status/basic-status, `readyWithoutAccept`, `Ready`, `HasReady`, acceptance, and `Advance`. It records self-directed and storage responses in upstream order, accepts unstable/applying cursors, and leaves transport and persistence to the caller through the explicit `RawNode.raft.raft_log.storage` path.

Focused ports cover `TestRawNodeStep`, `TestRawNodeStart`, `TestRawNodeStatus`, and `TestRawNodeConsumeReady`. The second slice adds ConfChange proposal/application, read-index, reporting, leader transfer, forget-leader, and progress visitation, with all eight upstream ConfChange table cases and the duplicate-node/read-index ports. The third slice ports joint auto-leave after leadership loss, restart and restart-from-snapshot, commit pagination with a size-hint-ignoring Storage, and bounded log growth under partition, completing all 12 pinned `rawnode_test.go` ports. The fourth slice implements async storage append/apply commands and nested responses, stable-prefix commit gating, response-driven applied cursors, Ready pipelining, snapshot acknowledgement, and stale/mismatched-term ABA protection. The M7 canonical oracle exercises the synchronous and async APIs and repeats deterministically. Async `Advance` fails with `RawNodeError.AdvanceWithAsyncStorageWrites`; storage responses drive advancement instead. See [M7 verification](../M7-verification.md) for exact evidence, final verification, and the M8 handoff.

## Deliverables

- `raft/rawnode.blood` and ported RawNode/Ready tests.
- Interaction fixture replays with provenance and unchanged expected files.
- End-to-end Go differential scenarios covering Ready and Advance/apply cycles.
- [Public API notes](../M7-api.md) describing caller responsibilities, async-storage behavior, and intentional divergences.

## Verification

- Run RawNode/Ready unit tests and every interaction replay.
- Run multi-step differential scenarios with repeated Ready/Advance cycles, proposals, confchanges, snapshots, and async storage messages where supported.
- Compare canonical output after each operation and verify identical results across repeated fixed-seed runs.
- Run the full M1–M7 regression suite and all existing Blood checks.
- Record Node as deferred under D1; do not run or claim Node coverage.

## Acceptance criteria

- Ready contents and ordering match the pinned Go implementation for all ported and differential scenarios.
- Advance/apply and async-storage behavior preserve upstream caller contracts and restrictions.
- No background execution or unordered message delivery is required for correct v1 behavior.
- RawNode returns inspectable Ready/status/error outcomes and ordered effect data; transport, persistence, and other external I/O remain in the caller or explicit adapters.
- Interaction fixture commands and non-logger behavioral expectations pass without modifying the fixtures; exact logger-output comparison remains M8 work under D7.
- No known unexplained RawNode differential divergence remains.
- The resulting API is sufficient for M8 to generate representative execution traces and benchmarks.

## Collaboration boundaries

M7 owns the public synchronous API and may not change core/log semantics to simplify Ready handling. Dependency defects need minimal end-to-end reproducers and coordinated fixes. Node is not an implicit stretch task for the assigned agent.

## Out of scope

- Node implementation deferred under D1.
- Trace-schema definition beyond instrumentation needs coordinated with M8.
- Performance optimization without profile evidence.
