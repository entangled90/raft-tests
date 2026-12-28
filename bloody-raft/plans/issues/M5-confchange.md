---
id: M5
title: "M5: Port confchange Changer and restore"
depends_on: [M2, M3]
status: merged
workstream: membership
owns:
  - raft/confchange.blood
  - M5 tests, issue-owned fixture copies outside reference/, and differential scenarios
---

# M5: Port confchange Changer and restore

## Objective

Implement membership changes and restore with exact upstream simple/joint consensus, validation, error, and tracker/quorum outcomes.

## Tasks

- [x] Read the pinned upstream `confchange/` source, datadriven test runner, all `testdata/*.txt`, restore source, and associated tests.
- [x] Implement Changer for the ConfChange and ConfChangeV2 forms supported by the pinned revision.
- [x] Implement simple and joint membership transitions, including enter/leave joint behavior and automated leaving where upstream provides it.
- [x] Preserve validation and errors for duplicates, invalid voter/learner transitions, demotions, empty changes, joint-configuration mistakes, and other upstream cases.
- [x] Implement restore of tracker/quorum state from ConfState with exact upstream ordering and error behavior.
- [x] Use sorted IDs for canonical output and any operation where iteration order could select different errors or state.
- [x] Port the datadriven runner and parse upstream `confchange/testdata/*.txt` byte-for-byte unchanged.
- [x] Port applicable non-datadriven confchange/restore tests.
- [x] Extend the differential oracle to replay every fixture and additional fixed-seed change sequences against Go, comparing ConfState, ProgressTracker, quorum config, output, and errors.
- [x] Document any upstream fixture that cannot be parsed or any assertion that cannot be represented, with a follow-up issue.

## Deliverables

- `raft/confchange.blood` and ported tests.
- Unmodified datadriven fixtures with provenance/checksums.
- Differential fixture replay and seeded membership-change scenarios.
- Compatibility notes for errors, ordering, and any intentional divergence.

## Verification

- Run each upstream datadriven fixture independently and then the complete confchange suite.
- Run restore and validation unit tests, including invalid transitions and error precedence.
- Diff Blood versus Go after every datadriven command, not only at the final state.
- Run fixed-seed differential sequences and repeat them to confirm deterministic output.
- Run the full existing Blood check/test suite for regressions in shared tracker/quorum types.

## Acceptance criteria
- Every in-scope upstream fixture and ported test passes without modifying expected output.
- Simple, joint, and restore behavior match the pinned Go implementation, including intermediate states and errors.
- Resulting voter/learner sets, ConfState, and ProgressTracker state are canonically identical to Go.
- Error selection and output ordering are deterministic.
- M6 can apply approved membership changes without embedding confchange policy in the core state machine.

## Collaboration boundaries

M5 consumes M2/M3 APIs and owns membership policy. It may overlap M4, but M6 waits for both M4 and M5. Requests for tracker/quorum changes need a minimal differential reproducer and integrator coordination.

## Out of scope

- Log append and storage.
- Stepping membership messages through the raft state machine.
- RawNode application of committed entries.

## Verification evidence

See [M5 verification](../M5-verification.md) for the complete test disposition, ownership/error mappings, representation limits, fixed seed, replay commands, and exact regression results. The suite has 19 M5 tests and 141 passing workspace tests; the Go differential matches 170 operations and 889 lines byte-for-byte, and both drivers reject four malformed-directive fixtures. Two invalid-only representation details are tracked in [M5 representation follow-ups](M5-representation-followups.md).
