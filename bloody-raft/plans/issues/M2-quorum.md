---
id: M2
title: "M2: Port majority and joint quorum"
depends_on: [M1]
status: merged
workstream: quorum
owns:
  - raft/quorum.blood
  - M2 tests, issue-owned fixture copies outside reference/, and differential scenarios
---

# M2: Port majority and joint quorum

## Objective

Implement MajorityConfig, JointConfig, and AckedIndexer with exact upstream voting, committed-index, and deterministic iteration semantics.

## Tasks

- [x] Read the pinned upstream quorum source, `majority_test.go`, `quick_test.go`, datadriven tests, and `testdata/*.txt`.
- [x] Implement MajorityConfig and JointConfig, including voter/learner-related behavior present in the pinned revision and all relevant quorum calculations.
- [x] Implement the AckedIndexer abstraction and committed-index behavior required by tracker and raft.
- [x] Preserve upstream handling of empty configs, duplicate IDs, zero IDs, majority thresholds, joint quorums, and error cases.
- [x] Use sorted keys for every traversal whose result can affect output, errors, messages, or subsequent state.
- [x] Port majority, joint, and quick tests; replace uncontrolled randomness with recorded fixed seeds while retaining generated-case coverage.
- [x] Parse and replay upstream `quorum/testdata/*.txt` unchanged.
- [x] Add differential cases for exhaustive small configurations and seeded larger/random configurations, comparing votes, indexes, errors, and canonical config output with Go.
- [x] Record seeds and a replay/minimization path for any divergence.

## Deliverables

- `raft/quorum.blood` and comprehensive in-package tests.
- Unmodified upstream datadriven fixtures with provenance/checksums.
- Fixed-seed property tests and Go differential scenarios.
- Documentation of any semantic or test-coverage divergence.

## Verification

- Run quorum unit tests and every datadriven fixture.
- Run fixed-seed quick/property tests and replay them with identical output.
- Run Go differential scenarios for single and joint configs, committed indexes, votes, invalid configs, and sorted output.
- Run the full existing Blood check/test suite to detect shared-type regressions.

## Acceptance criteria

- Quorum results match the pinned Go implementation for all ported, fixture, and differential cases.
- Joint consensus requires the upstream-defined majorities in both configurations; no simplified single-config shortcut remains.
- Empty, duplicate, zero, and invalid inputs follow upstream behavior.
- Output and error selection do not depend on Map/Set iteration order.
- Randomized coverage is reproducible from recorded seeds.
- M3 can consume the quorum API without redefining its behavior.

## Collaboration boundaries

M2 owns quorum semantics. M3 and M5 consume them and must report suspected quorum bugs with a minimal differential case rather than patching around them locally.

## Out of scope

- ProgressTracker state transitions.
- ConfChange validation and application.
- Consensus message handling.

## Verification evidence

See [M2 verification](../M2-verification.md) for fixture hashes, fixed seeds, differential counts, replay instructions, and exact command results.
