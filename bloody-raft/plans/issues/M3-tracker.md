---
id: M3
title: "M3: Port Progress, Inflights, and ProgressTracker"
depends_on: [M2]
status: merged
workstream: tracker
owns:
  - raft/tracker.blood
  - M3 tests and differential scenarios
---

# M3: Port Progress, Inflights, and ProgressTracker

## Objective

Reproduce upstream replica-progress state, flow-control windows, and tracker configuration behavior using the quorum and data-model semantics from M1/M2.

## Tasks

- [x] Read all pinned upstream `tracker/` source and `tracker/*_test.go`, including progress, inflights, and tracker tests.
- [x] Implement Progress with upstream fields, defaults, state representations, and observable string/status behavior where tested.
- [x] Implement Probe, Replicate, and Snapshot behavior, including paused/pending-snapshot state, recent-active tracking, match/next indexes, and state transitions.
- [x] Implement Inflights with exact capacity, full/reset/free, append, and buffer-wrap semantics.
- [x] Implement ProgressTracker and Config, including voter/learner/configuration views and mutation operations required by confchange and raft.
- [x] Preserve upstream invariants and edge cases for progress updates, optimistic replication updates, probe/snapshot transitions, and inflight limitations.
- [x] Apply M0's map-of-Progress borrow pattern and iterate IDs in sorted order for observable operations.
- [x] Port all applicable tracker tests without replacing state-specific assertions with summary-only checks.
- [x] Extend the differential oracle with sequences of progress/tracker/inflight operations and compare complete canonical state and errors after each operation.
- [x] Add fixed-seed randomized operation sequences and record replay information for failures.

## Deliverables

- `raft/tracker.blood` and ported unit/property tests.
- Differential scenario definitions and canonical expected outputs.
- Documentation of invariants, intentional divergences, and any Blood ownership-driven API adjustment.

## Verification

- Run progress, inflights, and tracker test groups independently, then the full Blood suite.
- Exercise every Progress state transition covered upstream and verify match/next/paused/pending-snapshot fields after each transition.
- Run boundary tests for empty/full/wrapped inflights and zero/invalid index updates.
- Run deterministic and fixed-seed differential sequences against Go; repeat canonical output comparisons.
- Run sorted-iteration checks with insertion orders that would expose accidental map-order dependence.

## Acceptance criteria

- Ported tracker tests pass with upstream-equivalent assertions.
- Progress and Inflights match Go at operation boundaries, including errors and no-op cases.
- ProgressTracker configuration and quorum views agree with M2 and the pinned upstream behavior.
- No behavioral result depends on hash-map iteration or unrecorded randomness.
- M5 and M6 can inspect and mutate progress through the approved API without weakening tracker invariants.

## Collaboration boundaries

M3 owns progress semantics. M5 requests tracker operations needed for membership changes; M6 consumes them for replication. Suspected M2 quorum defects require a minimal reproducer and integrator coordination rather than a local workaround.

## Out of scope

- Log storage and unstable entries.
- ConfChange parsing/application.
- Election, append, snapshot, or Ready handling in the core state machine.

## Verification evidence

See [M3 verification](../M3-verification.md) for the upstream test disposition, ownership/API mappings, fixed seed, canonical differential coverage, replay commands, and exact full-suite results. The focused suite has 27 passing tests; the Go differential matches 236 operations and 478 lines byte-for-byte.
