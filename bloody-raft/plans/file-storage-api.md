# File storage API

`raft/file_storage.blood` adds a single-file persistence adapter for the existing `MemoryStorage` semantics. It is separate from the pinned etcd/raft upstream, which provides no file-backed storage or on-disk format.

## Contract

- `FileStorage.open(path)` uses `open` and `read` syscalls through `std.os.Libc`. An empty or missing file starts with `MemoryStorage.new()`; a nonempty file must contain a complete valid generation.
- `FileStorage` implements `Storage` and `StorageWrite`, so its loaded state can back `RawNode<FileStorage>`, `Node<FileStorage>`, and the other static generic Raft APIs. Reads and mutations operate on the owned in-memory cache and do not hide I/O in consensus code.
- `set_hard_state`, `append`, `apply_snapshot`, `create_snapshot`, and `compact` change only that cache. Call `flush` to publish them. Opening another handle does not refresh an already-open handle, and concurrent writers are unsupported.
- `persist(hard_state, entries, snapshot, sync)` applies snapshot, HardState, then entries in the same order as the asynchronous Node persist path, and publishes them with one flush. This is the convenient Ready-persistence operation for caller-driven users.
- `flush(false)` atomically replaces the visible file without claiming crash durability. `flush(true)` calls `fsync` on the temporary file, renames it over the destination, and calls `fsync` on the parent directory.
- The implementation uses a fixed `<path>.tmp` sibling and therefore permits only one writer per path. A stale temporary file is removed before the next write. Failures before rename leave the previous destination intact; a parent-directory sync failure happens after rename, so the new file can be visible even though durability is uncertain.
- `StorageWrite.append_entries`, `write_hard_state`, and `write_snapshot` update the cache. `StorageWrite.sync_effect` purely encodes a `StorageSyncEffect`; `StorageSync.Libc` executes that effect with the same atomic write/rename/fsync path as `flush`. `StorageSync.Memory` is a no-op for memory storage and rejects file effects rather than falsely acknowledging them.
- `Node.persist(hard_state, entries, snapshot, sync)` applies all mutations, obtains one sync effect, and acknowledges only after `StorageSync.apply` succeeds. Callers pass `Ready.must_sync` as `sync`. `Node.run` requires `StorageSync`: memory-backed nodes provide `StorageSync.Memory`, while file-backed nodes provide `StorageSync.Libc` and `std.os.Libc`.

Direct syscall failures are returned as `FileStorageError.Io` with the operation and errno. Log mutation failures remain `LogError`; file failures crossing the Node/`StorageWrite` boundary are preserved as `LogError.StorageIo`. The package declares the minimal `ffi: Ffi {}` required for direct `std.os.Libc` access.

## Format version 1

All integers are little-endian. Protobuf payloads use the existing exact proto2 codecs, preserving field presence, present-empty bytes, and unknown fields.

| Field | Encoding |
| --- | --- |
| Magic | 8 bytes: `42 52 41 46 54 00 00 00` (`BRAFT` plus three NUL bytes) |
| Version | `u32`, currently `1` |
| HardState presence | `u8`: `0` for absent; `1` followed by a `u64` payload length and `HardState` protobuf |
| Snapshot | `u64` payload length and `Snapshot` protobuf; the raw cached snapshot is encoded even when empty |
| Entry count | `u64`, including the compaction dummy at vector index zero; count must be nonzero |
| Entries | For each entry, a `u64` payload length and `Entry` protobuf |
| Checksum | `u32` IEEE CRC32 of every preceding byte |

A nonempty input is limited to 1,073,741,824 bytes. The decoder rejects bad magic, unsupported versions, truncation, invalid flags and counts, malformed protobufs, checksum mismatches, and trailing bytes. CRC32 detects accidental corruption; it is not authentication or protection against a malicious writer.

## Example

```blood
let storage = FileStorage.open(path)?
storage.persist(ready.hard_state, ready.entries, ready.snapshot, ready.must_sync)?

node.persist(ready.hard_state, ready.entries, ready.snapshot, ready.must_sync)?
```

The caller remains responsible for message delivery, committed-entry application, and `advance`, as with `MemoryStorage`. The second form is used with `Node<FileStorage>` and a provided `StorageSync.Libc` layer.

## Verification

```sh
blood test raft/file_storage_tests.blood
blood test raft/file_storage_tests.blood --engine native
blood test raft/file_storage_tests.blood raft/file_storage_oracle_tests.blood
blood build raft.file_storage_oracle.main -o /tmp/blood-file-storage-oracle
/tmp/blood-file-storage-oracle
```

The nine focused tests cover exact proto2 state round trips, absent HardState, generic `Storage` reads, real `read`/`write`/`fsync` persistence and reopen, atomic replacement, temporary-file cleanup, syscall error mapping, bad magic, truncation, checksum corruption, unsupported versions, invalid flags, malformed protobufs, invalid entry counts, trailing bytes, direct `StorageWrite` sync effects, acknowledged `Node<FileStorage>` persistence, and deterministic production-oracle wiring. The oracle uses and removes its own temporary directory; repeated executions produce byte-identical output.
