---
id: M0
title: "M0: Bootstrap the workspace, pin references, and validate the toolchain"
depends_on: []
status: merged-partial
workstream: foundation
owns:
  - workspace.blood
  - raft/package.blood
  - reference/
  - scripts/oracle/ shared protocol and harness
  - scripts/tla/ baseline runner
  - scripts/spikes/
  - M0 spike sources and tests
---

# M0: Bootstrap the workspace, pin references, and validate the toolchain

## Objective

Establish a reproducible foundation for all later agents and prove that the required Blood, Go-oracle, and TLA+ workflows are viable before porting consensus code.

## Decision gates

- D1–D6 are resolved as recorded in `plans/DECISIONS.md`; implement those choices without reopening them. **D2 was subsequently revised during M1:** the no-wire tasks below are historical M0 scope, while current milestones must provide exact proto2 wire compatibility.
- D6 was resolved by this issue's spike evidence; M0 remains open until the blocked TLC baseline and tool record are completed.
- If a new gate appears, limit work to reversible spikes and document the blocker rather than choosing a public design unilaterally.

## Tasks

- [x] Record the resolved D1–D6 choices and propagate them to affected plan and issue files.
- [x] Create the minimal Blood workspace and `raft` package skeleton using the resolved D3 layout.
- [x] Record the actual Blood, Go, Java, tla2tools/TLC, and CommunityModules versions in `reference/`. Java and both jars were initially absent; their installation/download received explicit maintainer approval, and the exact versions and hashes are now recorded.
- [x] Pin `etcd-io/raft` `v3.7.0` to commit `b867cf13f6bc0dae21204302df97bc2355c3af55` in `reference/`; record annotated tag object `5b12b7a153e856cc09c711679b36a0997bf38204` if useful.
- [x] Record reference provenance, license notices, fixture checksums, and reproduction commands. Do not use a floating upstream branch.
- [ ] Run TLC on the pinned upstream `MCetcdraft.tla` with Java, `tla2tools.jar`, and `CommunityModules-deps.jar`; save the command, configuration, output, and result. **Stopped incomplete:** tools and hashes were verified, but the maintainer stopped the four-worker run with 57,224,076 states still queued; no passing baseline is claimed.
- [x] Spike Storage/Logger/TraceLogger as Blood traits with `dyn`; test construction, calls, ownership, and failure behavior. If blocked, reproduce the limitation and evaluate generic `Raft<S: Storage>`. **Result:** `dyn` is refused; generic traits and services/layers pass and resolve D6.
- [x] Spike the effect boundary: owned in-memory mutation and unit-returning private helpers inside the core, inspectable outcomes and ordered effect data at public APIs, and external I/O only in drivers/adapters. Show how Blood's effect tracking exposes accidental hidden interactions.
- [x] Spike Map/Set storage for `uint64` keys and Progress values, including sorted iteration and the borrow patterns needed by tracker and raft.
- [x] Spike typed `fails` enums, `Option<T>` mappings, value `Vec<Entry>` ownership, and clones at message/Ready boundaries.
- [x] Spike hand-written internal struct representation and canonical value tests under the original D2. The no-wire-codec limitation was historical M0 scope and was superseded during M1.
- [x] Spike access to Blood's existing verify package, including `Model<S, A>` and `explore`/`conform`, so M8 can implement the required small model. Do not implement that model in M0.
- [x] Spike parsing an unchanged upstream datadriven `.txt` fixture and running it from a Blood test. All 22 `majority_vote.txt` cases execute; `zero.txt` also covers input/output parsing.
- [x] Define the versioned differential scenario/canonical-output protocol and implement a minimal Go oracle plus Blood harness smoke path using a spike-only synthetic scenario. Defer real construct/tick/step/ready scenarios until the corresponding production components exist.
- [x] Spike oracle access to unexported upstream internals such as raftLog and raft. Use a package-local Go test adapter in a separate oracle overlay if needed, keep the pinned reference read-only, and document the approach for M4/M6.
- [x] Capture the pinned `state_trace.go`, `etcdraft.tla`, `MCetcdraft.tla`, and `Traceetcdraft.tla` references and record the trace-schema source that M8 must match.
- [x] Write a [spike report](../M0-spike-report.md) with supported patterns, concrete blockers, chosen fallbacks, and required changes to later issues.

## Deliverables

- Buildable workspace/package skeleton and repeatable check command.
- `reference/` pin and provenance record with exact versions and checksums.
- Reproducible TLC baseline result and logs.
- Blood spike tests and a concise spike report resolving D6 and demonstrating the effect-tracked core/adapter boundary.
- Verify-package tooling spike for M8.
- Differential protocol documentation, minimal Go oracle, Blood harness, one passing synthetic smoke scenario, and an adapter strategy for unexported Go internals.
- Updated decision log and any dependency/ownership adjustments required by spike findings.

## Verification

- Run the workspace's discovered Blood check/test commands, including `blood check` if supported by the pinned toolchain.
- Run the TLC baseline and confirm it completes without a model-checking error; record state counts and any configuration-specific diagnostics.
- Run the Go oracle and Blood harness on the same synthetic smoke scenario and diff canonical output; do not represent this as production raft coverage.
- Run the fixture-parser and sorted-iteration spikes repeatedly to confirm stable output.
- Record exact commands, tool versions, and failures; do not claim unrun checks.

## Acceptance criteria

- Another agent can use the preinstalled toolchain and reproduce the reference pins and TLC baseline from documentation alone, without provisioning tools.
- The upstream revision is immutable and all later path references resolve against it.
- D6 has an evidence-based outcome; no later agent needs to rediscover basic trait/map/ownership limitations.
- The effect-boundary spike demonstrates owned state mutation, inspectable public outcomes, ordered effect data, and no hidden external I/O in core signatures.
- M8 has a demonstrated import and execution path for Blood's existing verify package.
- The oracle protocol has stable ordering, explicit schema versioning, and deterministic scenario inputs.
- M4/M6 have a documented way to observe unexported Go internals without modifying the pinned reference or changing its behavior.
- The proposed layout and test workflow are buildable, or blocking language limitations are documented with approved alternatives.
- D1–D6 choices are recorded and propagated; any new blocker is explicit.

## Collaboration boundaries

M0 owns shared scaffolding and oracle protocol. Later agents may add component scenarios but must not change the canonical schema without coordinating with affected issues. Keep spikes separate from the real raft implementation so throwaway code does not become accidental API.

## Out of scope

- Routine toolchain installation or provisioning; any exceptional install or download requires explicit maintainer approval.
- Porting production raft components.
- Re-porting the full `etcdraft.tla`; the required small verify-package model belongs to M8.
- Etcd protobuf wire compatibility was excluded from the original M0 spike under the superseded D2; it is required from M1 onward under the revised D2.
- Node implementation or performance optimization.
