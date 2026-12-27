# M1 data-model and wire compatibility note

## Scope and reference

M1 covers hand-written `raftpb` values and helpers, exact proto2 wire codecs, root `entryID`/`logSlice`, and root `IsEmptyHardState`/`IsEmptySnap` behavior from `etcd-io/raft` at `b867cf13f6bc0dae21204302df97bc2355c3af55`.

**D2 was revised during M1:** etcd wire compatibility is required. `raft/raft.proto` is an exact copy of the pinned proto2 schema, SHA-256 `bd0fcbc7b76b85843c038af64bc6ea6ef0863d06335ecab79cb66144ad1aebd1`. Blood's `bproto` accepts only proto3, so the schema is not converted; explicit codecs call the vendored Blood `v0.0.19` `pkg/proto` runtime directly.

## Value mapping

| Upstream concept | Blood representation | Compatibility consequence |
| --- | --- | --- |
| Optional scalar or nested message | `Option<T>`, default `.None` | `.None` and `.Some(0)` remain distinct for terms, indexes, votes, commits, IDs, flags, enums, snapshots, and metadata. |
| Optional bytes | `Option<Vec<u8>>`, default `.None` | Absent, present-empty, and nonempty bytes remain distinct on the wire. |
| Repeated field | `Vec<T>`, default `[]` | Nil and empty slices collapse, which has no wire distinction. Iteration order is the vector order. |
| Protobuf enum | Enum with exact numeric values plus `Unknown { value: i32 }` | Unknown numeric values survive conversion and wire round trips. |
| Unknown protobuf fields | `proto.UnknownFields` on every message | Unrecognized fields and known fields with unexpected wire types are retained and re-emitted. |
| `ConfChangeI` | `V1(ConfChange)` / `V2(ConfChangeV2)` union | V1/V2 remain distinct. `AsV1` maps the Go `(value, bool)` result to `Option<ConfChange>`. This helper union is not itself a protobuf message. |
| Go pointers and shared slices | Owned values and explicit clones | Pointer identity, aliasing, and data-race behavior are not reproduced. Canonical value equality is preserved. |
| Go errors and panics | Typed `fails` enums | Callers can inspect error categories without hidden effects or process panics. |

`ConfChange.AsV2` materializes `type` and `node_id` as present values even when the V1 fields were absent, matching Go's getter-based conversion. `EnsureConfState`, `EnsureSnapshotMetadata`, and `EnsureSnapshot` return normalized owned values rather than mutating shared caller pointers.

## Proto2 wire behavior

`raft/raftpb_wire.blood` implements `write`, `encode`, `decode`, and `merge_reader` for all nine messages. The Go differential probes established and the fixtures verify:

- Fields emit in ascending field-number order, followed by retained unknown fields.
- Present default scalars, enums, flags, bytes, and nested messages emit their tags; absent fields emit nothing.
- Repeated numeric fields emit unpacked proto2 values, including zero. Decoders accept both packed and unpacked input.
- Singular scalar and bytes fields use the last decoded value. Singular nested messages merge repeated occurrences; repeated messages append in encounter order.
- A known field with an unexpected wire type is retained as unknown instead of rejected or allowed to erase an earlier valid value.
- Unknown enum numbers remain in their typed fields, matching the pinned Go runtime. Unknown fields retain their raw wire order relative to other unknown fields.
- Non-minimal varints are accepted and re-emitted minimally. Malformed keys, varints, lengths, wire types, and nested messages are rejected.
- Recursive `Message.responses` uses the same merge/decode rules at every depth, subject to `proto.Options` limits.

The runtime is an exact subset of Blood `pkg/proto` at tag `v0.0.19`, commit `2d107f137191b2c89b36998034017627a48fbf34`; see `vendor/blood-proto/PROVENANCE.md` and its MIT license. Normal builds use only the vendored workspace package, not a machine-specific source path.

## Helper behavior and remaining diagnostic limits

- `EnterJoint` preserves automatic, implicit, explicit, empty, single-change, and multiple-change decisions. An unknown transition produces `ConfChangeError.UnknownTransition` instead of a Go panic; the behavioral differential compares error occurrence, not panic formatting.
- `LeaveJoint` ignores context and requires automatic transition plus zero changes.
- `ConfChangesFromString` implements Go's base-10 `ParseUint` behavior: no sign, no underscores, leading zeroes allowed, overflow detection, and overflow-versus-syntax error ordering.
- Invalid-node-ID errors reproduce Go's message and ASCII quoting. Valid printable non-ASCII text is preserved. **Non-wire limitation:** Go's full versioned Unicode `IsPrint` tables are not ported, so non-printable Unicode error text can differ; the typed error category is unchanged.
- `ConfState.Equivalent` sorts copies, normalizes absent `auto_leave` to false, treats nil/empty vectors alike, and reports nil inputs with the upstream message. `NotEquivalent` uses a concise message rather than Go's full `%+#v` diagnostic dump.
- `entryID` and `logSlice` preserve defaults, contiguous-index and nondecreasing-term validation, final leader-term validation, last-index/last-ID behavior, error strings, and wrapping `uint64` arithmetic.
- `IsEmptyHardState` and `IsEmptySnap` live in the root `raft` namespace. Explicit zero scalars count as empty; snapshot data does not affect emptiness when metadata index is zero.

## Upstream test disposition

- `raftpb/confchange_test.go`: all `LeaveJoint` cases are ported. Reflection over Go struct field count is not applicable to Blood; conversion, transition, context, and change-count assertions are retained.
- `raftpb/confstate_test.go`: reordered IDs, nil/empty slices, voter/learner mismatches, and `AutoLeave` cases are ported, with additional nil-input and input-preservation checks.
- `raftpb/raft_test.go`: only `unsafe.Sizeof` assertions for Go runtime structs are present. They are not portable or meaningful for Blood's value layout and are intentionally not ported.
- Root `types_test.go`: the complete zero, boundary, valid, and invalid-ordering `entryID`/`logSlice` table is ported, with additional wrapping and exact-error cases.

## Verification evidence

### Behavioral differentials

`bash scripts/oracle/check-m1.sh` runs `core` (103 canonical lines) and `boundaries` (22 lines) twice per implementation and diffs both against Go-generated fixtures. These cover enums, helpers, presence, conversions, parsing, equivalence, and log slices. They are **not** wire evidence.

### Wire interoperability

`bash scripts/oracle/wire/check.sh` builds the pinned Go oracle and Blood driver, then repeatedly checks:

- **27 named cases:** empty, all-singular-fields-present-at-default, and fully populated values for every message. Go and Blood encodings match exactly, and each implementation decodes/re-encodes both outputs in both directions.
- **10 edge cases:** unknown fields/enums, wrong wire types, packed repeated fields, nested merging, last-value-wins, present-empty bytes, non-minimal varints, and negative unknown enums.
- **6 malformed inputs:** both implementations reject every case.

The same fixtures run in `blood test`. `BLOOD_SRC=<pinned Blood checkout> bash scripts/proto/check-vendor.sh` verifies the runtime sources, license, exact schema copy, and schema hash. The wire script also verifies that the etcd reference remains unchanged.
