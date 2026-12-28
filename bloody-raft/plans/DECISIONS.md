# Decision log

**Resolved** records a maintainer choice. **Open** means the maintainer has not confirmed the choice. **Spike decision** means M0 must supply evidence before the design is fixed.

## Summary

| ID | Decision | Choice | Status | Gates |
| --- | --- | --- | --- | --- |
| D1 | v1 API scope | Core library plus synchronous RawNode; defer asynchronous Node | **Resolved; revised — asynchronous Node ported** | M0 API spike, M7, Node port |
| D2 | Protobuf compatibility | Exact pinned proto2 schema and hand-written values/codecs over Blood `pkg/proto`; etcd wire compatibility required | **Resolved; revised during M1** | M1, M4, M8 |
| D3 | Package layout | One Blood package `raft` with namespaces mirroring Go packages | **Resolved** | M0 workspace, all implementation issues |
| D4 | TLA+ proof strategy | Upstream TLC and trace validation, then a required small model in Blood's existing verify package | **Resolved** | M0, M8 |
| D5 | Reference and tool pins | `etcd-io/raft` `v3.7.0` at `b867cf13f6bc0dae21204302df97bc2355c3af55`; record supplied tool versions | **Resolved** | M0; all later issues consume the pins |
| D6 | Storage/logger polymorphism | Generic traits for static dependencies; services/layers for explicit effects; no `dyn` | **Resolved by M0 spike** | M4, M6–M8 |
| D7 | Interaction fixture comparison | Execute unchanged commands and compare canonical behavior; exclude logger output until M8 | **Resolved** | M7, M8 |

## D1: v1 scope

**Resolved:** v1 contains the synchronous, caller-driven core and RawNode. Asynchronous Node goroutines/channels are deferred and out of scope.

**Reason:** RawNode provides the deterministic, caller-driven core needed by the ported and differential tests. Node's asynchronous ownership and channel behavior is the least natural fit for Blood and can be specified after the synchronous semantics are stable.

**Impact:** M7 focuses on synchronous RawNode only. A future Node proposal requires a separate design and verification scope.

**Revised (Node port):** At the maintainer's request the asynchronous `Node` was subsequently ported on top of M7 — `raft/node.blood` (actor run loop over one unified command channel), the `node_test.go` suite in `raft/node_tests.blood` (20 tests), and the production wiring oracle `raft/node_oracle.blood`. The design, mapping decisions, and intentional divergences are recorded in [node-api.md](node-api.md). This supersedes the deferral above; the original reasoning is kept for history.

## D2: Protobuf compatibility

**Resolved; revised during M1:** Use the exact pinned proto2 `raft.proto` as the schema authority and provide etcd-compatible wire codecs in v1. Hand-written Blood values remain, with explicit codecs calling Blood's `pkg/proto` runtime. This supersedes the earlier M0 decision to defer wire compatibility at the maintainer's request.

**Reason:** Two protobuf implementations can interoperate when they preserve the same schema and wire semantics; there is no technical blocker. The pinned schema is proto2, while Blood's `bproto` generator accepts only proto3. Converting the schema would risk presence and repeated-field packing changes, so the exact file is retained and the runtime is called directly.

**Impact:** Optional scalars, nested messages, and bytes preserve presence; every message retains unknown fields. Codecs emit in field-number order, accept packed and unpacked repeated numeric input while emitting proto2-unpacked values, merge singular submessages, and retain known fields with unexpected wire types as unknown data. M1 requires bidirectional Go wire tests; M4 and M8 must include persistence/final wire interoperability coverage. The runtime is vendored from Blood `v0.0.19` at `2d107f137191b2c89b36998034017627a48fbf34` for reproducible builds.

## D3: Package layout

**Resolved:** Use a single Blood package `raft` with namespaces mirroring the Go packages so in-package tests can inspect internals.

**Impact:** All raft implementation issues use the single `raft` package with namespaces. Vendored dependencies such as `proto` are separate workspace packages and do not change the implementation layout. M0 must reflect this in the workspace and file-ownership map.

## D4: TLA+ strategy

**Resolved:** Upstream TLC, Blood trace validation, and a small Blood verify-package model are required.

- Run TLC on the pinned upstream `MCetcdraft.tla` in M0.
- Emit Blood traces compatible with the pinned `state_trace.go` schema.
- Validate Blood traces with upstream `Traceetcdraft.tla` in M8.
- After upstream trace validation, implement a small election/replication model in **Blood's existing verify package** using `Model<S, A>` and `explore`/`conform` as a supplemental fast-CI check.

The small model does not replace upstream trace validation. Do not re-port the full `etcdraft.tla` as the primary proof.

## D5: Reference and tool pins

**Resolved:** Pin `etcd-io/raft` tag `v3.7.0` to commit `b867cf13f6bc0dae21204302df97bc2355c3af55`. The annotated tag object is `5b12b7a153e856cc09c711679b36a0997bf38204`.

**Required record:**

- Upstream commit SHA: `b867cf13f6bc0dae21204302df97bc2355c3af55`
- Upstream tag: `v3.7.0`
- Annotated tag object: `5b12b7a153e856cc09c711679b36a0997bf38204`
- Actual supplied Blood, Go, Java, TLC/tla2tools, and CommunityModules versions
- Fixture checksums and reproduction commands

**Environment:** Blood and Go were supplied, but Java and the TLC jars were initially absent. Their installation/download received explicit maintainer approval; M0 records the actual versions and hashes. Milestone issues must not add toolchain installation or provisioning work without explicit maintainer approval.

**Constraint:** Use the commit SHA as the immutable source revision. Do not use floating references.

## D6: Storage/logger polymorphism

**Resolved by M0 spike:** Blood 0.0.19 parses `dyn Trait` but refuses it during resolution with `unsupported_type`: “Blood has no trait objects yet.” Use the compiler-supported alternatives instead:

- Storage and other static, interaction-free collaborators use generic traits, such as `Raft<S: Storage>`, with monomorphized static dispatch.
- Effectful logging, tracing, randomness, time, and I/O use explicit `service`/`layer` wiring at driver or adapter boundaries. Core operations return inspectable outcomes and ordered event/effect data rather than hiding those interactions.
- A closed enum remains an option when a fixed set of runtime implementations is required. No open trait-object API is available.

**Public API consequences:** storage type changes are static generic type changes, not vtable dispatch. Effects appear in `needs` signatures and are wired with `provide` at roots. M4, M6, M7, and M8 must consume these patterns rather than reintroducing `dyn`.

**Evidence:** [M0 spike report](M0-spike-report.md), `raft/spikes.blood`, `scripts/spikes/check-dyn-refusal.sh`, and `scripts/spikes/check-effect-refusal.sh`. The same report covers ownership at message/Ready boundaries, map-of-Progress borrows, sorted Map/Set iteration, error enums, Option mapping, internal structs, fixture parsing, verify-package execution, and effect-tracked core/adapter boundaries.

## D7: Interaction fixture comparison

**Resolved:** M7 executes the unchanged upstream interaction fixture commands and compares deterministic consensus state, Ready values, messages, storage work, and errors after each observable operation. Logger lines are excluded from textual expected-output comparison because M6 intentionally does not reproduce upstream's logger instrumentation. The fixtures contain DEBUG, INFO, WARN, and ERROR records, so the exclusion applies to logger records at every level rather than INFO alone; this is an explicit comparison rule, not a claim of byte-for-byte output equality. Non-logger expectations, including `raft-log`, `raft-state`, `status`, and Ready descriptions, remain behavioral assertions wherever the canonical harness can represent them.

**Reason:** Exact logger reproduction would require core logging and trace instrumentation coordinated with M8 and would obscure the consensus behavior this chunk verifies. Canonical comparison tests the same interactions without introducing a second logging implementation into the core.

**Impact:** M7 records command and assertion counts plus any unrepresentable expectations. M8 owns exact TraceLogger/NDJSON schema compatibility and may add logger-output comparisons then. Fixture files remain unchanged.

## Working conventions already specified by the charter

These are planning constraints rather than open API questions; M0 should validate that Blood can express them and record any necessary adjustment:

- Go `(T, bool)` returns map to `Option<T>` where that preserves semantics.
- Errors use typed failure enums such as `StorageError` and `RaftError`; variants include `Compacted`, `Unavailable`, `SnapshotTemporarilyUnavailable`, and `ProposalDropped` as applicable upstream.
- Shared `*pb.Entry` slices begin as value `Vec<Entry>` with clones at message/Ready boundaries. Optimize only after correctness and allocation profiling justify it.
- RawNode is synchronous first. Node is deferred under D1.
- Owned in-memory mutation and private `void`/unit-returning helpers are allowed. Public operations return inspectable outcomes and ordered effect data; external I/O stays in drivers or explicit adapters and remains visible to Blood's effect tracking.
- Protobuf structs are hand-written internal types with no generated getter boilerplate. Exact proto2 wire codecs over `pkg/proto` and Go interoperability tests are required under the revised D2.
- All externally observable ordering is deterministic and explicitly specified.
