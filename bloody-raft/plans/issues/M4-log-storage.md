---
id: M4
title: "M4: Port unstable log, raftLog, Storage, and MemoryStorage"
depends_on: [M1]
status: merged
workstream: log-storage
owns:
  - raft/log.blood
  - raft/storage.blood
  - M4 tests and differential scenarios
---

# M4: Port unstable log, raftLog, Storage, and MemoryStorage

## Objective

Implement the log and storage subsystem with exact upstream index, term, compaction, snapshot, stability, and error behavior. This issue may run concurrently with M2/M3 after M1.

## Decision gates

- D6 is resolved by M0's spike report: Storage uses a generic trait parameter with static dispatch; `dyn` is unsupported. Use the demonstrated borrow and ownership patterns.
- D2 is revised: use M1's exact proto2 values/codecs and add persistence/wire round-trip scenarios. Canonical behavioral differential tests remain separately required.

## Tasks

- [x] Read the pinned upstream unstable log, raft log, storage, MemoryStorage, and all associated tests.
- [x] Implement the Storage abstraction and MemoryStorage with upstream initial-state, entries, term, first/last index, and snapshot behavior.
- [x] Implement unstable with exact offset, snapshot, entries, truncation, stability, and restoration semantics.
- [x] Implement raftLog append, find/term/entries, commit, stable-to, stable-snapshot, first/last index, matching-term, and snapshot/restore behavior required by the pinned source.
- [x] Map failures to typed Blood errors, including Compacted, Unavailable, and SnapshotTemporarilyUnavailable where applicable; preserve upstream error categories and messages observed by tests.
- [x] Use `Option<T>` only where it preserves Go `(T, bool)` semantics and retain all other return information.
- [x] Port `log_unstable_test.go`, `log_test.go`, `storage_test.go`, and other directly applicable pinned tests.
- [x] Cover empty logs, zero indexes/terms, compaction boundaries, snapshot boundaries, stale appends, truncation, conflicting entries, and unavailable/compacted requests.
- [x] Extend the differential oracle with deterministic and fixed-seed operation sequences over MemoryStorage/unstable/raftLog, using M0's approved package-local Go adapter for unexported internals and comparing canonical state, returned entries, and errors after every operation.
- [x] Keep canonical storage differential scenarios and add Go/Blood persistence interoperability using M1's Entry, Snapshot, HardState, and ConfState wire codecs.

## Deliverables

- `raft/log.blood`, `raft/storage.blood`, and comprehensive tests.
- Storage polymorphism implementation following M0's D6 outcome.
- Differential operation sequences with fixed seeds and canonical outputs.
- Documentation of error mappings, ownership choices, and intentional divergences.

## Verification

- Run unstable, raftLog, and MemoryStorage test groups independently, then all existing Blood checks/tests.
- Run every applicable ported upstream log/storage test.
- Run differential sequences containing append, compact, snapshot, restore, term, entries, commit, and stability operations; compare after each step.
- Repeat fixed-seed scenarios and verify byte-identical canonical output.
- Confirm canonical behavioral outputs independently, then verify storage persistence bytes and decoded values against Go using the M1 wire codecs.

## Acceptance criteria

- Index and term calculations match Go at all tested boundaries.
- Compaction, snapshot, truncation, and unstable/stable transitions preserve upstream semantics and errors.
- MemoryStorage returns the same entries/state or failure category as Go for identical operation sequences.
- No implementation panic replaces an expected upstream error.
- Storage construction and ownership follow the documented D6 decision.
- M6 can drive log/storage through deterministic caller-controlled operations.
- Persisted entries, snapshots, hard state, and conf state interoperate with Go through M1's proto2 codecs.

## Collaboration boundaries

M4 owns log/storage semantics and may run parallel with quorum/tracker work. Changes to M1 types or the M0 oracle schema require coordination. M6 must report log/storage divergences with a minimal operation sequence rather than compensating in raft logic.

## Out of scope

- Quorum and ProgressTracker.
- Election and replication decisions in the raft state machine.
- RawNode/Ready delivery.
- File-backed storage or a new on-disk format; pinned upstream provides only MemoryStorage.

## Verification evidence

See [M4 verification](../M4-verification.md) for the complete upstream test disposition, ownership/error mappings, persistence-byte evidence, fixed seed, replay commands, and exact regression results. The suite has 47 M4 tests and 122 passing workspace tests; the Go differential matches 141 operations and 306 lines byte-for-byte.
