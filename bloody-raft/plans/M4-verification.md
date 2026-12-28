# M4 verification and compatibility

## Scope and reference

M4 ports the log and storage subsystem from `etcd-io/raft` `v3.7.0` at commit `b867cf13f6bc0dae21204302df97bc2355c3af55`:

- `log_unstable.go` and `log_unstable_test.go`
- `log.go` and `log_test.go`
- `storage.go` and `storage_test.go`
- The `entryEncodingSize`, `entsSize`, and `limitSize` behavior used by those files

The implementation lives in the root `raft` namespace, matching upstream: `raft/log.blood` and `raft/storage.blood`.

## Upstream test disposition

The M4 suite contains **47 tests**, bringing the workspace total to **122 passing tests**:

- 10 MemoryStorage and size-limit groups
- 10 Unstable groups
- 11 core RaftLog groups
- 6 application-flow groups
- 7 term/bounds/slice/scan groups
- 3 oracle replay groups

All applicable upstream tables are represented:

- Every `storage_test.go` case for term, entries, first/last index, compaction, snapshot creation, append/truncation, and snapshot application
- Every `log_unstable_test.go` case for optional indexes/terms, restore, next entries/snapshot, in-progress acceptance, stabilization, truncation, and append
- Every `log_test.go` case for conflicts, append/maybe-append, compaction, committed entries, applying/applied accounting, unstable entries, commit/stability, restore, bounds, terms, slices, and scanning
- The upstream `limitSize` prefix and at-least-one-entry cases

Upstream cases with independent initial states use independent Blood setups. Nil and empty Go slices both map to an empty Blood `Vec`; assertions compare contents rather than Go slice-header identity.

## Storage and ownership mapping

| Upstream | Blood | Consequence |
| --- | --- | --- |
| `Storage` interface | `Storage` trait and `RaftLog<S: Storage>` | Static generic dispatch; no `dyn` or vtable |
| `MemoryStorage` mutex | Owned synchronous values | No mutex is needed in the caller-driven model |
| Storage call statistics | Not ported | Metrics-only state has no consensus behavior |
| Go entry/snapshot pointers | Owned values and clones at API boundaries | Callers cannot mutate stored values through returned aliases |
| `(index, bool)` / `(term, bool)` lookups | `Option<T>` | Missing snapshot, index, and term information remains explicit |
| Optional protobuf bytes | `Option<Vec<u8>>` | Absent and present-empty payloads remain distinct |
| Go panics on invalid operations | Typed `LogError` failures | Invalid ranges, committed conflicts, missing appends, and application violations do not trap the process |
| `ErrCompacted`, `ErrUnavailable`, `ErrSnapOutOfDate`, `ErrSnapshotTemporarilyUnavailable` | Corresponding `LogError` variants | Storage categories and public error messages are preserved |

`RaftLog.storage` is readable and mutable by the caller so the application can persist accepted entries and compact storage explicitly, as upstream callers do. `MemoryStorage.stored_entries` provides an owned snapshot for persistence adapters; it does not replace the bounded `entries(lo, hi, maxSize)` query.

`Unstable.shrinkEntriesArray` capacity optimization is not reproduced. Blood vectors own their values and returned entries are clones, so retaining spare capacity does not keep caller-owned entry aliases alive. Logical offsets, entries, and in-progress markers are unchanged.

`MemoryStorage.Snapshot()` stores its normalized snapshot, and `InitialState()` preserves the upstream nested `ConfState.AutoLeave` normalization side effect. Canonical differentials compare the raw stored snapshot after these operations, not merely a normalized view.

## Canonical and error evidence

Canonical entry, snapshot, and hard-state records use their actual proto2 wire bytes in hexadecimal. This preserves scalar presence, present-empty data, entry types, and unknown fields instead of reducing values to indexes and terms. Canonical log state also includes:

- Every physical unstable entry and snapshot
- Offset and in-progress offset
- Snapshot-in-progress and application-paused flags
- Committed, applying, and applied indexes
- Outstanding application byte counts and limits
- Raw MemoryStorage hard state, snapshot, and entries

Error differentials compare stable `LogError` categories. Go runtime panic text and logger timestamps are not used as canonical output. The four public storage error messages are available through `std.Show` with their upstream text.

## Differential scenarios

`bash scripts/oracle/check-m4.sh` copies the pinned reference to a temporary directory, installs a package-local Go overlay, builds both drivers, runs every scenario twice, and diffs Go against Blood byte-for-byte. The original reference is verified before and after and remains unchanged.

### `core`: 69 operations / 141 lines

Covers deterministic MemoryStorage, Unstable, and RaftLog boundaries:

- Append, overlap, compaction, term/entries queries, stale snapshots, hard state, and initial state
- Unstable append, optional lookups, in-progress acceptance, stabilization, restore, and invalid slices
- Log conflict detection, commit, persistence, stability, slicing, committed application, maybe-append, restore, and snapshot gaps
- Every public RaftLog query/helper, including conflict-by-term, all entries, snapshot access, scanning, and zero-term normalization

### `seeded`: 72 operations / 147 lines

Uses SplitMix64 seed **5489**, with 24 operations each for MemoryStorage, Unstable, and RaftLog. Every random choice and input is derived from that seed. The sequence includes consecutive and overlapping appends, terms, bounded entries/slices, compaction, snapshot creation/application, stabilization, conflict checks, commits, in-progress acceptance, and application accounting. Full canonical state and error categories are emitted after every operation.

### `persistence`: 18 lines

Compares exact protobuf payloads and decode/re-encode results for:

- `HardState`
- `ConfState`
- `Snapshot`
- Every stored `Entry`, including the compaction dummy and absent/present-empty data

**MemoryStorage has no native on-disk file format.** This scenario verifies the bytes an application would persist, not a nonexistent MemoryStorage file layout. Blood uses the M1 codecs; Go uses `proto.Marshal` and `proto.Unmarshal`. Original and round-trip hex must match byte-for-byte. `raft/m4_oracle_tests.blood` also locks the Go-verified hex into the native test suite. The pinned upstream has no `FileStorage`; adding one would be separate scope with a new format specification.

Replay with:

```sh
blood build raft.m4_oracle.main -o /tmp/blood-m4-oracle
/tmp/blood-m4-oracle core
/tmp/blood-m4-oracle seeded
/tmp/blood-m4-oracle persistence
bash scripts/oracle/check-m4.sh
```

Total differential evidence: **141 operations and 306 lines**, plus deterministic rejection of an unknown scenario by both drivers.

## Exact verification results

- `blood test`: **122 passed, 0 failed**.
- `blood check`: passed.
- `blood lint`: **0 findings**.
- `bash scripts/check-test-cwd.sh`: **122/122 uncached tests passed** from the repository root, `raft/`, and `scripts/oracle/quorum/go`.
- `bash scripts/oracle/check-m4.sh`: **141 operations / 306 lines matched**, repeated runs were identical, and the reference remained unchanged.
- `bash scripts/oracle/check-m3.sh`: **236 operations / 478 lines matched**.
- `bash scripts/oracle/check-m2.sh`: **8,362 cases / 41,564 lines matched**; 9 malformed fixtures rejected by both.
- `bash scripts/oracle/check-m1.sh`: core **103 lines** and boundaries **22 lines** matched.
- Synthetic and package-local overlay smoke checks passed.
- `bash scripts/oracle/wire/check.sh`: **27 cases, 10 edge cases, and 6 malformed inputs** passed with repeated byte-for-byte compatibility.
- Dynamic-trait and hidden-effect refusal spikes produced their expected diagnostics; the verify spike passed **2/2** tests.
- `BLOOD_SRC=/workspace/github__anomalyco__blood bash scripts/proto/check-vendor.sh`: runtime, license, schema copy, and schema hash verified.
- `(cd reference/etcd-raft && go test . ./tracker ./quorum)`: all three upstream packages passed; reference status remained clean.
