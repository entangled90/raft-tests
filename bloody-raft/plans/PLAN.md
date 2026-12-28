# Blood port of etcd/raft: architecture and verification plan

## Status

M0 scaffolding and M1 are merged. D1–D6 are resolved as recorded in [DECISIONS.md](DECISIONS.md), with D6 based on the [M0 spike evidence](M0-spike-report.md). Java and the pinned TLC jars were provisioned with explicit maintainer approval; the four-worker TLC baseline was stopped incomplete at maintainer request, and M0 remains incomplete. M2 quorum is in review with ported, fixed-seed, and differential evidence. Later milestones remain gated by their dependencies and acceptance criteria.

## 1. Objective

Build a faithful, deterministic Blood port of etcd/raft's core library: consensus state machine, log, storage, quorum, tracker, confchange, and RawNode. Verify it in three complementary ways:

1. Port upstream tests and replay upstream datadriven fixtures.
2. Differentially test Blood against the pinned Go implementation.
3. Validate Blood execution traces with the upstream TLA+ trace specification, after establishing a TLC baseline.

D4 additionally requires a small election/replication model in Blood's existing verify package as a supplemental fast-CI check after upstream trace validation. It does not replace the three primary verification methods.

The port must preserve upstream behavior, including edge cases and error behavior, rather than merely implementing a similar Raft algorithm.

## 2. Scope and non-goals

### v1 scope

- `raftpb` data types using hand-written Blood structs and exact proto2 wire codecs over `pkg/proto` (**D2 revised during M1: etcd wire compatibility required**).
- `entryID` and `logSlice` helpers.
- Majority and joint quorum.
- Progress, inflights, and ProgressTracker.
- Unstable log, raftLog, Storage abstraction, and MemoryStorage.
- ConfChange processing and restore.
- Core raft state machine: Step, ticks, elections, replication, flow control, reads, snapshots, membership application, and leader transfer.
- Synchronous RawNode, Ready, Advance/apply behavior, and async-storage-message behavior present in the pinned upstream revision.
- Trace logging, upstream TLA+ trace validation, differential end-to-end scenarios, and benchmarks.
- A small election/replication model in Blood's verify package using `Model<S, A>` and `explore`/`conform` (**D4: now required after upstream trace validation**).

### Deferred or excluded

- Node's goroutine/channel API is **deferred and out of scope** for v1 (**D1: Core + RawNode only**).
- Converting the pinned proto2 schema to proto3 or depending on `bproto` generation is excluded: upstream is proto2 and `bproto` accepts only proto3. The exact schema and explicit runtime codecs are used instead (**revised D2**).
- Allocation optimizations using Shared/move or other Blood features wait until correctness is established and profiling shows a need.
- No floating upstream reference: behavior is defined by the exact revision pinned in M0.

Toolchain provisioning is not a milestone task. Use the preinstalled toolchain supplied through agent instructions and record actual versions in M0. Exceptional installation or downloads require explicit maintainer approval and must not become hidden milestone bootstrap steps.

## 3. Repository layout

Paths are relative to this repository; the layout is confirmed by D3.

```text
workspace.blood
raft/
  package.blood
  raft.proto          # exact pinned proto2 schema; provenance and SHA-256 recorded
  raftpb.blood        # Message, Entry, Snapshot, ConfState, ConfChange*, HardState
  raftpb_wire.blood   # explicit proto2 codecs over Blood pkg/proto
  types.blood         # entryID, logSlice
  quorum.blood        # MajorityConfig, JointConfig, AckedIndexer
  tracker.blood       # Progress, Inflights, ProgressTracker, Config
  confchange.blood    # Changer, restore
  log.blood           # unstable, raftLog
  storage.blood       # Storage trait + MemoryStorage
  raft.blood          # raft state machine, readOnly, status, bootstrap
  rawnode.blood       # Ready, RawNode
  trace.blood         # TraceLogger / NDJSON events
reference/            # M0 pin record, provenance, and reference-tool configuration
scripts/              # TLC runner, Go differential/wire oracles, trace validation, benchmarks
vendor/blood-proto/   # exact Blood v0.0.19 proto runtime; license and provenance included
plans/                # This coordination hub and issue drafts
```

**Resolved by D3:** Use a single Blood package `raft` with namespaces mirroring the Go packages so in-package tests can inspect internals like Go's tests. Vendored dependencies such as `proto` are separate workspace packages, not additional raft implementation packages.

The required election/replication model uses **Blood's existing verify package**; no `raft/verify.blood` file is added to this layout. M0 confirmed `Model<S, A>`, `explore`, and `conform` in an isolated version-matched workspace. M8 must use reproducible dependency packaging rather than the spike's machine-specific source path.

## 4. Mapping constraints

| Go / upstream concept | Blood starting point | Constraint |
| --- | --- | --- |
| Storage, Logger, TraceLogger interfaces | Generic traits for static dependencies; services/layers for explicit effects | **D6 resolved by M0 spike:** `dyn` is unsupported; no hidden I/O in core signatures. |
| `map[uint64]*Progress` and sets | Blood Map/Set | Always iterate sorted keys when order can affect behavior or output. |
| Shared `*pb.Entry` slices | Value `Vec<Entry>` and clones at boundaries | Correctness first; profile before optimizing. |
| Go errors | Typed `fails` enums | Preserve upstream categories and messages where tests depend on them. |
| Go `(T, bool)` | `Option<T>` | Only where optionality has the same meaning; do not erase other return information. |
| Protobuf generated types | Hand-written structs plus explicit proto2 codecs over `pkg/proto` | **D2 revised during M1:** the exact pinned `raft.proto` is authoritative; optional presence and unknown fields are retained, and bidirectional Go wire tests are required. |
| Node goroutines/channels | **Deferred and out of scope** | **D1 resolved:** RawNode remains synchronous and caller-driven in v1. |
| Randomized upstream tests | Fixed-seed Blood equivalents | Record seeds and retain upstream invariant coverage. |

M0 must demonstrate the required trait/object, borrow, collection, error, internal-struct, fixture-parser, verify-package, and effect-boundary patterns. Any necessary mapping adjustment is recorded as a decision with affected issues, not silently introduced by one agent.

### Effect and API boundaries

Use an **interaction-free deterministic core with an effectful driver**, not a purely functional implementation:

- Mutation of owned in-memory Raft state is allowed. Private helpers may also return `void`/unit when their caller can observe the result through state or an explicit outcome.
- Public commands return operation-appropriate, inspectable outcomes rather than hiding external interactions. Depending on the operation, these include messages, state or persistence descriptions, Ready values, trace events, and errors. A `StepOutcome`-style return is one option, not a mandatory replacement for upstream semantics.
- Network, disk, wall-clock, unseeded randomness, and other external I/O belong in the driver or explicit adapters. Inject time and random inputs where deterministic behavior requires them.
- RawNode/Ready forms the main execution boundary: Blood produces values and ordered effects; the caller executes transport and persistence. Trace event data likewise crosses this boundary before an adapter writes NDJSON.
- Blood's effect tracking should make these boundaries visible and prevent accidental hidden I/O in core signatures. It is not a reason to spread effects throughout the consensus logic.
- If the pinned upstream algorithm requires a Storage interaction during an operation, keep that dependency explicit and deterministic. Use an adapter where necessary rather than changing upstream semantics to satisfy a purity rule.

## 5. Milestones

| ID | Scope | Primary verification | Depends on |
| --- | --- | --- | --- |
| M0 | Repository/workspace, pinned reference, TLC baseline, Blood polymorphism/map/internal-struct/verify-package/effect-boundary spikes, oracle protocol | `blood check`, spike tests, TLC run, Go oracle smoke test | None |
| M1 | raftpb types and proto2 codecs, `entryID`, `logSlice` | Ported raftpb/helper tests plus repeated bidirectional Go wire fixtures | M0 |
| M2 | MajorityConfig, JointConfig, AckedIndexer | `majority_test.go`, `quick_test.go`, `testdata/*.txt`, differential quorum cases | M1 |
| M3 | Progress, Inflights, ProgressTracker, Config | Ported tracker tests and differential state transitions | M2 |
| M4 | unstable, raftLog, Storage, MemoryStorage | `log_unstable_test.go`, `log_test.go`, `storage_test.go`, differential operation sequences | M1 |
| M5 | Changer and restore | Datadriven `confchange/testdata/*.txt`, ported tests, differential confchanges | M2, M3 |
| M6 | Core raft state machine and readOnly/status/bootstrap | `raft_test.go`, `raft_paper_test.go`, `raft_snap_test.go`, `raft_flow_control_test.go`, differential scenarios | M4, M5 |
| M7 | Ready, synchronous RawNode, Advance and async storage messages | `rawnode_test.go`, interaction replay fixtures, end-to-end RawNode differential scenarios (**D1: Node deferred**) | M6 |
| M8 | TraceLogger, TLA+ trace validation, Blood verify model, final differential suite, benchmarks | Upstream trace-schema golden tests, `Traceetcdraft.tla`, `Model<S, A>` with explore/conform, repeated differential runs, recorded `blood bench` results | M0, M6, M7 |

Detailed tasks and acceptance criteria are in [issues/](issues/README.md).

## 6. Verification strategy

### 6.1 Ported tests and fixtures

- Translate Go tests to Blood while preserving test intent, boundary conditions, and expected errors.
- Keep upstream `.txt` datadriven fixtures unchanged; parse them from Blood tests rather than converting them to a second format.
- Record the upstream revision and fixture checksums so test provenance is auditable.
- Prioritize core algorithm and datadriven suites. Use the differential oracle to cover portions of the roughly 11k-line upstream suite that are not translated one-for-one.
- A skipped or weakened test requires an explicit rationale and follow-up issue; it is not silently counted as passing coverage.

### 6.2 Go differential oracle

M0 defines a versioned scenario and canonical-output protocol. `scripts/` contains a small Go CLI wrapping the pinned upstream raft implementation and a Blood harness that runs the identical scenario.

The protocol supports the operations relevant to each milestone: construct/new, tick, step, propose, confchange, ready, advance/apply, and component-specific operations. Later issues extend the protocol without breaking earlier scenarios. M0's initial smoke test uses a synthetic spike scenario; real raft operations are added only when their Blood counterparts exist. Under revised D2, `scripts/oracle/wire/check.sh` separately proves exact proto2 encoding and bidirectional Go/Blood decoding with Go-generated fixtures; canonical behavioral output is not treated as wire evidence.

Some upstream internals, including raftLog and raft, are unexported in Go. M0 must establish an oracle adapter strategy for them, such as package-local Go test helpers in a separate oracle overlay. The pinned reference remains read-only and adapter code must not change reference behavior.

Canonical output includes, as applicable:

- HardState, SoftState, ConfState, and relevant Progress/raftLog state.
- Messages and entries in deterministic order with all semantically relevant fields.
- Ready values and post-Advance/apply state.
- Typed errors and relevant status/read/snapshot state.
- A schema version and fixed field ordering; unordered maps are emitted as sorted-key records.

Randomized differential tests use recorded fixed seeds and minimization/replay information for failures. A divergence is resolved by consulting the pinned Go source and tests, not by changing the oracle to match Blood.

### 6.3 TLA+ baseline and trace validation

Do not port the 926-line `etcdraft.tla` as the primary proof. Re-porting would create a second model that can drift and still would not prove implementation conformance.

1. **M0 baseline:** Run TLC on the pinned upstream `MCetcdraft.tla` using the preinstalled Java runtime, `tla2tools.jar`, and `CommunityModules-deps.jar`. Record tool versions, command, configuration, result, and logs. The toolchain is supplied through agent instructions; M0 records it rather than provisioning it.
2. **M8 Blood traces:** Implement TraceLogger events matching the pinned upstream `state_trace.go` schema exactly, including event names, fields, and ordering requirements. Add golden schema tests against Go-produced events.
3. **Trace validation:** Run upstream `Traceetcdraft.tla` over NDJSON traces generated by Blood tests. Investigate every violation against both the implementation and the pinned trace adapter/specification assumptions.
4. **Blood verify model:** After upstream trace validation, implement a small election/replication `Model<S, A>` in Blood's existing verify package with `explore`/`conform` coverage as a required supplemental fast-CI check.

### 6.4 Determinism checks

- Sorted-key iteration for all behaviorally relevant Map/Set traversal.
- Fixed seeds and explicit tick/input sequences; no wall-clock-driven consensus tests.
- Canonical oracle and trace output with stable ordering.
- Repeated test and differential runs compared byte-for-byte where the format is intended to be deterministic.
- Injectable time/logging/tracing dependencies where upstream semantics require them.

## 7. Multi-agent execution

Use the dependency waves in [the planning guide](README.md#dependency-waves). M2 and M4 are the main early parallel workstream; M5 can overlap M4 after M3. M6 remains single-owner or sequential-sub-PR because its state transitions are tightly coupled.

Each issue lists owned paths. Shared protocol or package changes require an explicit interface contract and integration review. Agents must not edit another milestone's files merely to make a local test pass.

Every issue ends with ported tests, differential evidence, determinism evidence, and documented divergences. M8 additionally requires TLA+ trace validation, the Blood verify model, and benchmark results.

## 8. Risk register

| Risk | Mitigation | Owner |
| --- | --- | --- |
| Blood 0.0.19 limitations: no dyn traits, map-of-Progress borrows, imports, closures, strings, verify-package packaging | D6 generic/service patterns and written M0 spike outcomes; reproducible verify dependency packaging remains an M8 integration task | M0; affected issues consume results |
| Large upstream test suite makes 1:1 translation slow | Prioritize core/datadriven tests and use differential coverage for the rest | M1–M8 |
| Node async API conflicts with Blood ownership | **D1 resolved:** Node deferred, out of scope | M0/M7 |
| Trace schema drift makes TLA+ validation meaningless | Pin `state_trace.go`, golden-test events, and use upstream Traceetcdraft.tla | M0/M8 |
| Map iteration or random seeds introduce nondeterminism | Sorted traversal, fixed seeds, canonical output, repeated-run checks | All issues |
| Internal struct or codec mapping drifts from upstream values | Ported raftpb tests, canonical behavioral differentials, exact-schema provenance checks, and bidirectional Go wire fixtures under revised D2 | M1 and later type consumers |
| Concurrent agents conflict or change shared semantics | Dependency waves, file ownership, small PRs, integrator-owned plan changes | All issues |
| Fixture/reference drift | Exact pins, checksums, unchanged upstream fixtures | M0 and all test authors |
| Premature optimization obscures correctness | Value vectors/clones first; optimize only after profiling in M8 | M1–M8 |

## 9. Final completion criteria

The v1 is complete only when:

- M0–M8 acceptance criteria pass against the same recorded upstream pin.
- Core and RawNode behavior matches Go in ported, datadriven, and differential tests.
- No known unexplained differential divergences remain.
- TLC baseline and Blood trace validation results are reproducible with recorded commands and tool versions.
- Trace events match the pinned upstream schema and `Traceetcdraft.tla` reports no validation violations on the generated suite.
- Blood verify model (`Model<S, A>` with explore/conform) passes and provides additional coverage (**D4: now required**).
- Benchmark and allocation numbers include environment, commands, and scenarios so later optimization can be compared fairly.
- Any deferred Node work or intentional divergence is explicit rather than implied.
- **D2 revised requirement:** exact proto2 wire-level persistence interoperability and bidirectional Go wire-format round-trip tests are required; canonical behavioral differential testing remains separately required.
