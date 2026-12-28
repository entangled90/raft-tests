---
id: M6
title: "M6: Port the core raft consensus state machine"
depends_on: [M4, M5]
status: done
workstream: consensus-core
owns:
  - raft/raft.blood
  - raft/types.blood
  - raft/util.blood
  - M6 core tests and differential scenarios
---

# M6: Port the core raft consensus state machine

## Objective

Implement the pinned upstream raft state machine and its election, replication, read, snapshot, membership, and leader-transfer behavior on top of M1–M5.

## Decision gates

- D1 is resolved: synchronous core/RawNode is the v1 target; asynchronous Node is deferred and out of scope.
- D6 is resolved: Storage and static collaborators use generic traits; Logger and other explicit effects use services/layers at adapter boundaries. Public generics and `needs` signatures must make those dependencies visible, with no `dyn` or hidden I/O.
- Any upstream behavior not representable with the approved Blood mappings requires a documented decision before implementation proceeds.

## Recommended implementation order

Use one owner or sequential sub-PRs. Do not assign these phases to concurrent agents editing the same state machine:

1. Config validation, raft state/bootstrap/status, Step routing, ticks, campaigns, elections, and votes.
2. Leader append/replication, commit advancement, flow control, and progress interaction.
3. readOnly/read-index behavior, snapshots, membership application, and leader transfer.
4. Full ported and differential regression suite across all phases.

## Tasks

- [x] Read the pinned upstream `raft.go`, read-only/status/bootstrap-related source, and relevant core tests before fixing public semantics.
- [x] Implement Config validation/defaults, raft roles and state, SoftState/status views, and deterministic error behavior required upstream. Bootstrap remains explicitly assigned to M7.
- [x] Implement Step and message routing with exact term, vote, leader, self-message, and invalid/stale-message handling.
- [x] Expose Step's observable results through an explicit outcome or equivalent inspectable return value, including outgoing messages and errors. Trace events remain explicitly assigned to M8. Do not hide network, storage, clock, or logging I/O inside Step; owned state mutation and unit-returning private helpers remain allowed.
- [x] Implement election/heartbeat ticks, campaign types, election eligibility, voting, polling, and timeout randomization through an injectable fixed-seed source.
- [x] Implement leader heartbeat/append handling, replication responses, reject/hint behavior, commit advancement, and flow-control interaction with Progress/Inflights.
- [x] Implement readOnly and read-index behavior for every mode supported by the pinned revision, including pending/read-context handling.
- [x] Implement snapshot send/receive/restore/report behavior and its interaction with log, storage, and Progress.
- [x] Implement membership-change application using M5 and leader-transfer behavior using the pinned upstream rules.
- [x] Preserve deterministic message ordering by sorting IDs wherever upstream ranges over maps or sets.
- [x] Complete the file-by-file port and coverage review of `raft_test.go`, `raft_paper_test.go`, `raft_snap_test.go`, `raft_flow_control_test.go`, and other directly applicable core tests. The mechanically checked matrix in [M6 test coverage](../M6-test-coverage.md) maps all 159 in-scope upstream functions to 152 Blood tests, with no omissions.
- [x] Extend the differential oracle with new/tick/step/campaign/propose/read/snapshot/transfer/confchange scenarios, using M0's approved package-local Go adapter where core internals are unexported; compare complete canonical state, outgoing messages, and errors after every operation.
- [x] Add fixed-seed multi-node scenarios and record enough replay detail to minimize and reproduce every divergence.
- [x] Document intentional divergences and unported tests explicitly; do not mark the milestone complete by excluding difficult cases silently.

## Deliverables

- `raft/raft.blood` with the complete v1 core.
- Ported core tests and fixed-seed multi-node scenarios.
- Go differential scenarios covering each state-machine subsystem and interactions between subsystems.
- A divergence/coverage report linked to any follow-up issues.

## Verification

- Run each ported upstream test file/group, then the complete Blood check/test suite.
- Run election, vote, replication, commit, flow-control, read, snapshot, membership, and transfer differential scenarios against Go.
- Compare HardState/SoftState, role/term/vote/leader, log/progress state, pending reads/snapshots, messages, and errors after each scenario step.
- Repeat fixed-seed scenarios and sorted-message checks to verify deterministic output.
- Run relevant M1–M5 regression suites after integrating core behavior.

## Acceptance criteria

- All in-scope ported core tests pass with upstream-equivalent assertions.
- Election safety, voting, term handling, append consistency, commit rules, and flow control match Go in differential scenarios.
- Read-only, snapshot, membership, and leader-transfer behavior match the pinned revision, including edge cases covered upstream.
- Outgoing messages and errors are deterministic across repeated runs and insertion orders.
- Public core operations expose inspectable outcomes and ordered effect data; no hidden external I/O remains in consensus logic, while owned state mutation is preserved.
- No known unexplained state or message divergence remains.
- M7 can consume the core through a synchronous API without embedding Ready policy in the state machine.

## Collaboration boundaries

M6 integrates every prior milestone but does not unilaterally rewrite their semantics. File minimal differential reproducers for suspected dependencies and coordinate shared fixes. Keep this issue single-owner or sequential because apparently independent features share term, log, and progress state.

## Current implementation and verification

The core implementation and verification are recorded in [M6 verification](../M6-verification.md): 329 workspace tests and 138 Go-differential operations / 315 lines. Election, replication/flow control, readOnly, snapshots, membership/auto-leave, leader transfer, core async storage responses, message classification, entry description, and state equality are implemented; the former unsupported placeholder has been removed. All fourteen tasks above are checked. The full upstream coverage matrix is linked above. PR #14 merged at `a16c59dbfb647ed81f7e8465db0f4e138eb556a6`; M7 consumes the synchronous core.

## Out of scope

- RawNode/Ready public API and Advance handling.
- Node goroutines/channels deferred under D1.
- Final TLA+ trace validation and benchmark optimization.
