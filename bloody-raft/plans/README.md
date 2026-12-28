# Multi-agent planning guide

This folder is the coordination hub for the Blood port. M0 is merged with the TLC baseline explicitly accepted as incomplete; M1–M7 are complete. M7 includes the synchronous/asynchronous Ready/RawNode API, all 12 upstream RawNode tests, unchanged interaction replay, invalid-operation coverage, Go differential scenarios, [public API notes](M7-api.md), and the complete M1–M7 verification sweep. The asynchronous `Node` driver (etcd/raft `node.go`) is also ported — see [node-api.md](node-api.md) for the design, the ported `node_test.go` suite, and the wiring oracle. M8 is in progress with pinned trace-schema/NDJSON compatibility, opt-in single-node/three-node/ConfChange execution tracing, and an initial Go/Blood RawNode performance smoke test with function/allocation profiles; it still owns trace validation, the supplemental Blood verify model, final cross-milestone combinations, and broader benchmarks. The [M0 spike report](M0-spike-report.md) distinguishes passing evidence from the stopped/incomplete TLC baseline and other incomplete acceptance criteria.

## Read in this order

1. [PLAN.md](PLAN.md) for the architecture, verification strategy, milestones, and risks.
2. [DECISIONS.md](DECISIONS.md) for proposed defaults and decisions that still gate implementation.
3. [issues/README.md](issues/README.md) for the issue format and agent workflow.
4. The issue assigned to the current agent. Read every issue in its `depends_on` list before starting.

## Contents

| File | Purpose |
| --- | --- |
| [PLAN.md](PLAN.md) | Project charter and cross-milestone technical plan |
| [DECISIONS.md](DECISIONS.md) | Decision log, recommendations, and affected milestones |
| [M0-spike-report.md](M0-spike-report.md) | M0 evidence, resolved mappings, commands, and blockers |
| [M1-compatibility.md](M1-compatibility.md) | M1 value/wire mappings, test disposition, and verification |
| [M2-verification.md](M2-verification.md) | M2 fixtures, fixed seeds, differential evidence, and replay |
| [M3-verification.md](M3-verification.md) | M3 test disposition, API mappings, differential evidence, and replay |
| [M4-verification.md](M4-verification.md) | M4 test disposition, storage mappings, differential and persistence evidence |
| [M5-verification.md](M5-verification.md) | M5 fixtures, membership mappings, differential evidence, and representation limits |
| [M6-verification.md](M6-verification.md) | M6 core implementation, differential evidence, and complete test-port coverage |
| [M7-verification.md](M7-verification.md) | M7 vertical-slice evidence, API mappings, complete M1–M7 verification, and M8 handoff |
| [M7-api.md](M7-api.md) | RawNode caller responsibilities, Ready/Advance and async-storage contracts, errors, and I/O boundaries |
| [M8-verification.md](M8-verification.md) | M8 trace-schema evidence, remaining TLC/verify/benchmark slices, and explicit proof boundaries |
| [M8-benchmarks.md](M8-benchmarks.md) | Go/Blood RawNode timings, matched allocation counters, function/allocation hotspots, reproduction commands, and performance limitations |
| [network-api.md](network-api.md) | Same-package Node runtime polling, deterministic memory transport, loopback TCP framing, smoke scenarios, and network limitations |
| [file-storage-api.md](file-storage-api.md) | Syscall-backed file persistence, Ready flushing, format version 1, durability boundaries, and verification |
| [issues/README.md](issues/README.md) | Coordination rules and dependency waves |
| [issues/M0-foundation.md](issues/M0-foundation.md) | Repository, pinned references, TLC baseline, and Blood spikes |
| [issues/M1-raftpb-types.md](issues/M1-raftpb-types.md) | Internal raftpb structs, `entryID`, and `logSlice` |
| [issues/M2-quorum.md](issues/M2-quorum.md) | Majority and joint quorum |
| [issues/M3-tracker.md](issues/M3-tracker.md) | Progress, inflights, and progress tracking |
| [issues/M4-log-storage.md](issues/M4-log-storage.md) | Unstable log, raft log, storage, and MemoryStorage |
| [issues/M5-confchange.md](issues/M5-confchange.md) | Membership changes and restore |
| [issues/M5-representation-followups.md](issues/M5-representation-followups.md) | Invalid-only outgoing-map identity and deterministic validation errors |
| [issues/M6-raft-core.md](issues/M6-raft-core.md) | Consensus state machine |
| [issues/M7-rawnode.md](issues/M7-rawnode.md) | Ready and synchronous RawNode |
| [issues/M8-trace-tla-benchmarks.md](issues/M8-trace-tla-benchmarks.md) | Trace validation, Blood verify model, final differential suite, and benchmarks |

## Dependency waves

An issue is ready only when all of its dependencies are merged, its decision gates are resolved, and its acceptance criteria are still accurate against the pinned upstream revision.

| Wave | Issues that may run | Required predecessors | Parallelization note |
| --- | --- | --- | --- |
| 0 | M0 | None | Foundation and spikes; no other implementation issue should start. |
| 1 | M1 | M0 | Establishes the shared data model. |
| 2 | M2, M4 | M1 | Independent file owners; may run concurrently. |
| 3 | M3 | M2 | Consumes quorum semantics. |
| 4 | M5 | M2, M3 | May run concurrently with M4 if M4 has not merged, but M6 needs both. |
| 5 | M6 | M4, M5 | Single owner or sequential sub-PRs; avoid concurrent edits to the core state machine. |
| 6 | M7 | M6 | Consumes the core state machine and log/storage behavior. |
| 7 | M8 | M0, M6, M7 | Uses the TLC baseline and end-to-end Blood traces. |

M0 also defines the differential-oracle protocol. Every implementation issue from M1 through M7 extends that protocol for its component; M8 completes the end-to-end suite.

## Non-negotiable invariants

- Pin one upstream etcd/raft revision and treat its source, tests, fixtures, and trace schema as the behavioral reference.
- Match upstream semantics before optimizing. Record every intentional divergence; never silently substitute a “cleaner” design.
- Iterate map and set keys in sorted order wherever order can affect messages, state, errors, traces, or test output.
- Use fixed seeds and explicit inputs for randomized tests. Do not use wall-clock time or unordered iteration to drive consensus behavior.
- Keep upstream datadriven `.txt` fixtures byte-for-byte unchanged and parse them from Blood tests.
- Compare canonical state, errors, messages, and Ready values with the Go differential oracle, not only final booleans.
- Allow mutation of owned in-memory state, but keep external interactions out of hidden core behavior. Public operations expose inspectable outcomes and ordered effect data; drivers or adapters execute I/O. Private `void`/unit-returning helpers are acceptable.
- Run the narrowest relevant checks, then the full relevant suite. Record exact commands and results in the PR.
- Do not hand-edit generated files or commit test/build artifacts.

Toolchain provisioning is already handled through agent instructions. Use the supplied installation, record the actual versions in M0, and do not add installation or provisioning tasks to milestone issues.

## Definition of done for every issue

- [ ] Scope and acceptance criteria in the issue are satisfied.
- [ ] Required upstream tests and fixtures are ported or replayed.
- [ ] Required Go differential scenarios pass and their cases are listed in the PR.
- [ ] Repeated deterministic runs produce identical canonical output.
- [ ] Public behavior and intentional divergences are documented.
- [ ] Only files owned by the issue, or explicitly coordinated shared files, changed.
- [ ] Verification commands and any unrelated failures are reported exactly.
- [ ] Dependents can consume the result without rewriting their planned interfaces.

## Changing the plan

Open decisions are resolved in [DECISIONS.md](DECISIONS.md), not implicitly by an implementation agent. If new evidence requires changing scope, interfaces, fixture policy, or verification requirements, update the affected issue and its dependents in the same change. The integrator resolves conflicts between agents; implementation agents must not rewrite another issue's ownership boundaries to avoid a conflict.
