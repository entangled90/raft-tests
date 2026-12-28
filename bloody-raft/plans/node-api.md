# Node API port (etcd/raft `node.go`) — design and mapping decisions

Status: **complete** (M8). Upstream reference: pinned `reference/etcd-raft` v3.7.0
(`node.go`, `node_test.go`, `node_util_test.go`, `bootstrap.go`), commit `b867cf13f6bc0dae21204302df97bc2355c3af55`.
This port resolves the deferred D1 item (asynchronous `Node`) on top of the M7 synchronous `RawNode`.

Files:

- `raft/node.blood` — the Node driver (actor run loop, client API, `start_node`/`restart_node`, `RawNode.bootstrap`).
- `raft/node_tests.blood` — the ported `node_test.go` suite (20 tests) + `node_util_test.go` harness helpers.
- `raft/node_oracle.blood` — end-to-end driver binary (`raft.node_oracle.main`) that wires every public
  Node function from a production `main` root and prints canonical transcripts.
- `raft/node_oracle_tests.blood` — determinism/content tests for the oracle scenarios (VM engine).

## What is ported

- `Node` — the asynchronous, channel-driven driver around `RawNode`, with `Tick`, `Campaign`,
  `Propose`, `ProposeConfChange`, `Step`, `Ready`, `Advance`, `ApplyConfChange`, `Status`,
  `TransferLeadership`, `ForgetLeader`, `ReadIndex`, `ReportUnreachable`, `ReportSnapshot`, `Stop`.
- `start_node` / `restart_node` (Go `StartNode` / `RestartNode`) and `RawNode.bootstrap`
  (Go `bootstrap.go`, previously missing from the Blood port).
- `Peer`, `NodeError` (`ErrStopped` → `NodeError.Stopped`, `context.Canceled` → `NodeError.Cancelled`).
- The `node_test.go` suite (22 tests) and the `node_util_test.go` harness, with the adaptations
  listed below.

## Architecture: unified command channel + plain recv

Go's `node.run()` is a goroutine selecting over nine channels, with `propc`/`readyc`/`advancec`
arms dynamically disabled by assigning `nil`. Blood v0.0.22 has no `select`. The first
implementation used `std.sync.wait_any` over ten `IoSlot.chan` registrations; **the VM engine
crashes whenever a fiber parked in `wait_any` shares the scheduler with timer waits**
(`gap cases=0: rt_alloc offset 128 outside allocation` — root-caused by bisection, reproduced
with a minimal probe). The final design avoids `wait_any` entirely:

- Every command travels through **one unbounded `NodeCmd` channel** (`Stop`, `Recv`, `Prop`,
  `Conf`, `Tick`, `Advance`, `Status`, `Persist`, `Debug`, `ReadyReq`); the run loop blocks in a
  plain `cmd_rx.recv()`, which is VM-safe.
- Disabled Go arms map to loop-top guards: the Ready is populated only when `!advance_pending`
  (Go: `advancec == nil && HasReady`); stashed Ready requests are answered at the loop top once a
  Ready exists (Go: blocked receiver on `readyc`); a stashed Advance is processed once
  `advance_pending` (Go: `advancec` armed after a delivered Ready); stashed proposals drain once
  `proposals_allowed` (Go: `propc = nil` blocks the sender until a leader is known or the node
  was re-added).
- Loop-top order per iteration: populate Ready → leader-change detection (re-arms proposals) →
  deliver stashed Ready requests → process one stashed Advance → drain stashed proposals →
  `recv()` the next command and dispatch.
- Deterministic ordering replaces Go's random `select` tie-breaking (documented divergence; no
  ported test depends on random tie-breaking).

## Mapping decisions

| Go | Blood | Rationale |
| --- | --- | --- |
| Unbuffered channels (`propc`, `recvc`, `confc`, `advancec`, `readyc`, `stop`, `status`) | Unbounded `std.sync.Channel` + per-command ack/reply `Sink` carried in the command payload; the sender blocks on the ack (raced against `done`/cancel) | Blood channels have no rendezvous mode (`Channel.new(0)` is unbounded — verified empirically). The ack reproduces Go's "send completes when the run loop receives" semantics exactly. |
| `tickc` buffered 128, non-blocking send, drop + warning on full | One unbounded command channel; `Node.tick` never drops | The unified channel is unbounded, so a tick is always queued. Go drops after 128 pending ticks and logs a warning via `Config.Logger`; Blood `Config` has no logger field (documented divergence). |
| `Ready() <-chan Ready` with the run loop's send arm `case readyc <- rd` | Request/reply: `Ready()` sends a `ReadyCmd { reply: Sink<Ready> }` and blocks on the reply; the run loop answers when a Ready is populated, otherwise stashes the request and answers at the top of a later iteration | Plain `recv` registers receivers only (no send-readiness arms). Observable behavior matches: the app blocks until a Ready is available; `acceptReady` happens when the Ready is delivered; `advancec` arms afterwards (sync mode). |
| `status chan chan Status` | `StatusCmd { reply: Sink<Status> }` | Same per-caller reply pattern Go itself uses. |
| Application persists to shared storage pointer (`s.Append(rd.Entries)`) | `Node.persist(hard_state, entries, snapshot, sync)` command executed by the run loop against the node-owned storage (`raw.raft.raft_log.storage`), acked with `Option<LogError>` only after sync succeeds | Blood `Storage` is a value type owned by `Raft<S>`. `StorageWrite` performs pure mutations and returns a `StorageSyncEffect`; the explicit `StorageSync` service executes it. `MemoryStorage` uses `StorageSync.Memory`, while `FileStorage` implements `StorageWrite` and uses `StorageSync.Libc`. Callers pass `Ready.must_sync` as `sync`. Unlike Go (which panics on storage errors), Blood transports the real `LogError`, including `LogError.StorageIo`, back to the `persist` caller. |
| `context.Context` on `Campaign/Propose/ProposeConfChange/Step/TransferLeadership/ForgetLeader/ReadIndex` | `cancel: Option<std.tasks.CancelToken>` parameter; blocking waits race the operation against `done` and the token | `CancelToken` is Blood's cancellation primitive. Methods without a Go ctx take no token. |
| `select { case ch <- m: ...; case <-ctx.Done(): ...; case <-n.done: ... }` | `race { send-or-ack arm, done arm, cancel arm }` | `race` cancels and joins siblings on first result — the same semantics as Go's select over a send and two receives. Race arms run as their own tasks (no `?` inside them). |
| Goroutine `go n.run()` inside `StartNode`/`RestartNode` | Caller spawns `fork { node.run() }` in their `scope` | Blood tasks are lexically scoped and joined at scope exit; a spawned task cannot outlive its spawning frame. |
| White-box test access (`r.electionElapsed`, `r.step = hook`, `len(n.tickc)`) | `priv` debug query command returning `NodeDebugInfo`; black-box observation via Ready contents where Go replaced `r.step` | Blood tasks own the `RawNode`; cross-task field access is impossible without synchronization. Closures cannot be stored in fields, so Go's function-variable hooks have no Blood equivalent. |
| `Config.Logger` warnings (tick missed, bootstrap error, leader changes) | Dropped | Blood `Config` has no logger field; tracing is opt-in via `trace_enabled`. |
| Go error returns / panics on storage failures | Blood failure rows + explicit handling: `??` defaults, single-type `try` + `match`, per-variant `catch` enumeration | Blood lint (`silent_catch`, `empty_catch_swallow`) refuses catch-alls that drop failures; see "Lint-clean error handling" below. |

## Lint-clean error handling (Blood 0.0.22 patterns, spike-verified)

Blood lint refuses catch-all arms that drop failures (`silent_catch`) and `catch` arms returning
`()` (`empty_catch_swallow`). The Node port uses these verified patterns instead:

- **Single failure type, want the value or a fallback**:
  `let result: std.Result<T, E> = try { expr? }; match move result { .Ok(v) => ..., .Err(_) => fallback }`.
- **Any failure type, same-type default**: `let value: T = call() ?? default_T` — `??` catches
  every failure type and evaluates the default block.
- **Unit-returning call, explicitly ignore**: `let _ = call() ?? {}`.
- **Unit-returning call, record whether it failed**:
  `let failed: bool = false; let _ = call() ?? { failed = true }; if failed { ... }`.
- **Non-unit call, record failure + default value**:
  `let cs: ConfState = raw.raft.apply_conf_change(change) ?? { apply_failed = true; raft.raftpb.ConfState {} }`.
- **Named single-variant catch returning a meaningful value** (e.g. channel close):
  `try { .Some(rx.recv()?) } catch { std.sync.ChannelClosed { .. } => .None }`.
- **Multi-type failure where the specific variant matters** (test forks cannot fail): enumerate
  every variant in `catch` (see `node_step_result` in `node.blood` and `node_propose_outcome` in
  `node_tests.blood`) — a fully enumerated `catch` has no catch-all arm and is lint-clean.
- `let _ = <non-unit value>` discards are clean; unit-typed `let` bindings that are never read are
  flagged `unused_local`.

`ReadyReply.Failed` was removed during the lint refactor: the run loop always sends the Ready
before `accept_ready`, so the variant was never constructed. `Node.ready`/`Node.ready_timeout`
therefore fail with `NodeError` only (single type), which enables the `try` + `match` pattern at
every call site.

## Production wiring: `raft/node_oracle.blood`

The `raft` package is a **binary** package (it contains the M1–M7 oracle `main` functions), and
Blood lint flags public functions as `unwired_export` ("public and tested, but no production code
reaches it") when no `main` root reaches them — test-only reachability does not count. The Node
API is a library surface Go applications call from their own `main`, so the port ships
`raft/node_oracle.blood` (namespace `raft.node_oracle`) as the wiring root, mirroring
`m7_oracle.blood`:

- Three scenarios — `session`, `start`, `api` — drive real single-node sessions through **every**
  public Node function (`restart_node`, `start_node` → `RawNode.bootstrap`, `run`, `campaign`,
  `propose`, `propose_conf_change`, `ready`, `ready_timeout`, `persist`, `advance`,
  `apply_conf_change`, `status`, `debug_info`, `step`, `stop`, `tick`, `transfer_leadership`,
  `close`, `read_index`, `forget_leader`, `report_unreachable`, `report_snapshot`) and print
  canonical transcripts (`ready_canonical` lines, status/debug lines).
- `pub fn main() -> u8 needs { std.sys.Host }` dispatches on `std.os.args()` and provides
  `std.tasks.PoolTasks` and `StorageSync.Memory` inside the body (`Tasks` has no default layer;
  the root must not declare it in `needs`). `Node.run` explicitly requires `StorageSync`.
- `raft/node_oracle_tests.blood` (same namespace, m7 differential-test pattern) calls the priv
  scenario functions on the VM engine and asserts determinism (`first == second`) plus key
  transcript lines.
- Verified: `blood run raft.node_oracle.main -- session|start|api` exits 0 with byte-identical
  output across runs (native and VM agree on all asserted lines).

## Intentional divergences

1. **Task spawning**: Go's `StartNode` spawns the run goroutine internally; Blood's `start_node`
   returns a `Node` and the caller spawns `fork { node.run() }` in their scope (Blood has no
   detached tasks). `Node.stop()` signals and waits for run-loop exit exactly like Go's `Stop`.
2. **Ready after stop**: Go blocks forever receiving `Ready()` after the node stopped; Blood's
   `Node.ready` fails with `NodeError.Stopped` (raced against `done`) instead of hanging.
   `Node.ready_timeout` (test helper) fails the same way after the timeout — Go tests select on
   `time.After`.
3. **Select tie-breaking / command ordering**: the unified channel + loop-top guards process
   commands in FIFO order with fixed guard priority; Go's `select` chooses randomly among ready
   arms. No ported test depends on random tie-breaking.
4. **Ticks never drop**: Go's buffered `tickc` (128) drops ticks and logs a warning when full;
   the unbounded command channel queues every tick (no logger exists to warn through).
5. **Nil messages**: Go's `Step(ctx, nil)` returns an error; Blood `Message` is a value type and
   nil is unrepresentable.
6. **Tick warning / bootstrap warning / leader-change logs**: dropped (no logger in `Config`).
   Bootstrap errors are ignored explicitly (`let _ = raw.bootstrap(peers) ?? {}`), matching Go's
   log-and-continue.
7. **`r.step` hooks in tests**: replaced by black-box observation (see test mapping below).
8. **Storage errors**: Go panics; Blood transports the real `LogError`, including wrapped file
   failures in `LogError.StorageIo`, to the `persist` caller only after the sync effect finishes,
   and stops the run loop on Ready-population/`accept_ready` failures (Go's `run` returns after
   logging).
9. **`MsgForgetLeader` on a leader**: a no-op in Go (`raft.go` stepLeader: "noop on leader") and
   in the port — the oracle documents this rather than asserting a lead change.

## Test mapping (node_test.go → raft/node_tests.blood)

| Go test | Blood test | Adaptation |
| --- | --- | --- |
| `TestNodeStep` | routing test over every `MessageType` | Go inspects the internal channels of a hand-built `node`; Blood asserts the routing function (`MsgProp` → proposal path, local messages with non-local target → ignored, others → receive path). |
| `TestNodeStepUnblock` | same name | Direct port: blocked `Step` unblocked by `Stop` (`NodeError.Stopped`) or cancel token (`NodeError.Cancelled`); proposal outcomes mapped through `node_propose_outcome` (fork bodies cannot fail). |
| `TestNodePropose` | same name | Go replaces `r.step` with a capture hook; Blood asserts the proposal appears as an appended entry in the next Ready (black-box). |
| `TestDisableProposalForwarding` | — | Already ported in M6: "M6 follower proposal forwarding and dropping are explicit" (`raft_tests.blood`). |
| `TestNodeReadIndexToOldLeader` | same name | Raft-level test (no Node); ported against `Raft` directly like upstream. |
| `TestNodeProposeConfig` | same name | Black-box: conf-change entry with the marshaled bytes appears in Ready entries. |
| `TestNodeProposeAddDuplicateNode` | same name | Direct port with the ticker/apply fiber. |
| `TestBlockProposal` | same name | Direct port. |
| `TestNodeProposeWaitDropped` | same name | Go's drop hook → real drop condition: leader with an unapplied pending conf change drops proposals (`RaftError.ProposalDropped`, asserted via `node_propose_outcome`). |
| `TestNodeTick` | same name | Uses the `priv` debug query for `election_elapsed` (replaces same-package field access). |
| `TestNodeStop` | same name | Direct port. |
| `TestNodeStart` | same name | Direct port; Ready comparison via field asserts/`ready_canonical`; "no further Ready" checks via `node_ready_or_none`. |
| `TestNodeRestart` | same name | Direct port. |
| `TestNodeRestartFromSnapshot` | same name | Direct port. |
| `TestNodeAdvance` | same name | Direct port. |
| `TestSoftStateEqual` | — | Already ported in M6: "M6 core soft state equality" (`util_tests.blood`). |
| `TestIsHardStateEqual` | — | Already ported in M6: "M6 core hard state equality treats nil as empty" (`util_tests.blood`). |
| `TestNodeProposeAddLearnerNode` | same name | Direct port. |
| `TestAppendPagination` | same name | Go uses a network `msgHook`; the port added an `InspectAppSizes` hook variant to `TestNetwork` (`raft_test_network_tests.blood`, additive) that records MsgApp entry sizes after the drop check, matching Go's filter order (ignore → drop → hook). |
| `TestCommitPagination` | same name | Direct port. |
| `TestCommitPaginationWithAsyncStorageWrites` | same name | Direct port. |
| `TestNodeCommitPaginationAfterRestart` | same name | Direct port (reuses `IgnoreSizeHintMemStorage` from `rawnode_tests.blood`). |

## Verification

- Inner loop: `blood test raft/node_tests.blood` — 20/20 passing on the VM engine
  (`provide { StorageSync.Memory, std.tasks.Tasks.Deterministic, std.sys.Poll.Test }` hard-pinned per test).
- Oracle: `blood run raft.node_oracle.main -- session|start|api` — exit 0, deterministic across
  runs; `blood test raft/node_oracle_tests.blood` — 3/3 on VM.
- Finish gate: `blood check` ok; `blood lint` exit 0 with zero warnings (only the pre-existing
  M6 `needless_clone` advice at `raft/raft_membership_tests.blood:133`); full `blood test`
  regression green.
- A Go differential oracle for the Node driver remains follow-up work (the M0–M7 oracle protocol
  drives `RawNode` synchronously; a node-level oracle needs a Go `node.run` harness).

## Blood concurrency rules learned (v0.0.22, verified by spike)

- `Channel.new(0)` is unbounded; there is no rendezvous channel. Bounded caps work (`cap 1`
  rejects a second `try_send` with `.Full`).
- A channel closes when its last `Sink` **or** last `Receiver` is released — long-lived channels
  need keepalive handles on both sides; queued values are still delivered after close.
- **`std.sync.wait_any` + any timer wait on the VM engine crashes the runtime**
  (`gap cases=0: rt_alloc offset 128 outside allocation`) when a fiber parked in `wait_any`
  shares the scheduler with timer waits. Plain blocking `recv()` (plus `sleep`/`recv_timeout`/
  `race`-recv) is VM-safe — the Node run loop therefore uses one command channel + plain `recv`.
- `fork` must appear lexically inside a `scope` block; tasks are joined at scope exit; fork
  captures are borrows of `Shareable` locals (moves of non-Copy/linear locals are refused);
  `x.share()` inside the fork mints owned handles; fork bodies must be infallible or raise at
  most one error type.
- Linear values must be consumed on every exit path: no `?` early-exits past cleanup (use
  `defer`); `match move x` consumes linear scrutinees; `std.Vec.pop_linear` fails with
  `std.NotFound` (single type) and returns the last element.
- Race arms run as their own tasks: no `?` inside them.
- VM engine (`Tasks.Deterministic` + `Poll.Test`) refuses host effects (`dbg`, stdio).
- `CancelToken` is a view of its `CancelSource`; mint it inside the fork from a `share()`d source.
- `priv fn Type.method` is visible only in its own file; `priv` free functions are visible across
  files in the same namespace only (a different namespace such as `raft.node_oracle` cannot use
  `raft`'s priv helpers).
- Binary packages (any `pub fn main`) lint-flag public functions reachable only from tests as
  `unwired_export`; a production `main` that reaches them (directly or through priv helpers)
  clears the warning. `provides { std.tasks.PoolTasks }` inside `main`'s body satisfies `Tasks`
  needs of the whole call tree (`Tasks` has no default layer).
- `let mut` was removed in Blood 0.0.22 — write `let` (bindings are assignable).
