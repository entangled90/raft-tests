# M7 public API notes

## Scope

M7 exposes the pinned etcd/raft `v3.7.0` Ready/RawNode contract at commit `b867cf13f6bc0dae21204302df97bc2355c3af55`. `RawNode<S: Storage>` is caller-driven and uses static generic storage dispatch. Asynchronous `Node` goroutines/channels remain deferred under D1; async storage messages in `RawNode` are a separate, implemented caller-driven mode.

## Driving a synchronous node

Call `tick`, `tick_quiesced`, `campaign`, `propose`, `propose_conf_change`, `step`, and the read/report/transfer methods explicitly. These methods return typed failures and, where applicable, a `StepOutcome` containing the ordered immediate message delta. Outstanding messages remain Ready-driven.

`has_ready` reports whether output is pending. `ready_without_accept` inspects a Ready without accepting it; `ready` constructs and accepts one. A synchronous caller must:

1. Persist a non-empty `hard_state`, unstable `entries`, and `snapshot` to stable storage, honoring `must_sync`.
2. Deliver ordinary outgoing `messages` and expose `read_states` to the application.
3. Apply `committed_entries` to the application state machine. Decode ConfChange entries and call `apply_conf_change` to obtain the resulting ConfState.
4. Call `advance` after the caller-driven work. Advance performs the recorded internal append/apply steps and advances the applied cursor.

Persistence must use the storage actually owned by the node. For `MemoryStorage`, the required path is:

```blood
raw.raft.raft_log.storage.append(ready.entries)?
```

An old cloned `MemoryStorage` handle is independent and must not be used. Equivalent caller code must also handle HardState and snapshots through `raw.raft.raft_log.storage`; the append line alone is not a complete persistence routine.

The synchronous `advance` Ready parameter is intentionally ignored, matching the pinned Go implementation. Actual, empty, and stale values therefore have the same effect. Repeated empty Ready/Advance calls are valid; a second accepted Ready fails only when internal `steps_on_advance` work is pending. Repeated Advance after that queue drains is a no-op.

## Async storage writes

With `Config.async_storage_writes` enabled, Ready contains `MsgStorageAppend` and `MsgStorageApply` work messages. The caller executes their snapshot/HardState/entry/apply work and steps the appropriate nested responses back through `RawNode.step`. Ordinary network messages still require caller transport.

Do not call `advance` in this mode; it fails with `RawNodeError.AdvanceWithAsyncStorageWrites`. Storage responses drive stabilization and application instead. Committed entries wait for the stable prefix, Ready calls may pipeline while work is outstanding, and stale or mismatched-term responses cannot stabilize newer entries. Reversed valid responses converge to the same canonical state; duplicate stable responses are ignored, and duplicate apply responses at the same applied index are accepted. Early apply remains a typed error.

## Errors and intentional mappings

Invalid operations return typed Blood errors instead of triggering Go panics. `RawNodeError` covers local-message stepping, unknown response peers, Ready accepted twice with pending Advance work, and Advance with async storage writes. Proposal, log, tracker, ConfChange, and protobuf failures retain their respective typed error families.

Ready pointer fields map to `Option<T>` and owned vectors. Methods whose upstream versions discard errors return `Option<StepOutcome>`: `None` records the discarded error and `Some` exposes the ordered outcome. `with_progress` visits sorted peer/learner IDs with read-only Progress views.

## I/O and verification boundaries

Transport, persistence, clocks, logging, and tracing stay outside hidden consensus behavior. Drivers and adapters execute those interactions explicitly. Interaction fixtures compare unchanged commands and canonical non-logger behavior under D7; exact logger and TraceLogger/NDJSON matching is M8 work, not an M7 claim.

See [M7 verification](M7-verification.md) for test mappings and exact evidence, and [the oracle guide](../scripts/oracle/README.md) for reproducible differential and interaction commands.
