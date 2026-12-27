# M6 core verification

## Status and scope

The M6 core implementation and its in-scope file-by-file upstream test port are complete and merged in PR #14 at merge commit `a16c59dbfb647ed81f7e8465db0f4e138eb556a6`. The mechanically checked [coverage matrix](M6-test-coverage.md) maps all 159 in-scope upstream test functions to 152 Blood tests with no omissions.

The implementation ports the pinned `etcd-io/raft` `v3.7.0` behavior at commit `b867cf13f6bc0dae21204302df97bc2355c3af55` for:

- `Config` validation and defaults, initialization from storage, HardState/SoftState, and structural status copies
- Deterministic randomized election timeouts and follower/candidate/pre-candidate/leader transitions
- Election and heartbeat ticks, campaigns, voting, pre-voting, polling, term handling, and check-quorum leases
- Leader empty-entry append, proposal append/forwarding, uncommitted-payload limits, and self-acknowledgement
- Append/heartbeat handling, rejection hints, commit advancement, progress transitions, in-flight windows, and heartbeat recovery
- Safe and lease-based read-index operation, pending reads, heartbeat contexts, quorum acknowledgements, local read states, and remote responses
- Snapshot sending, receive/restore, stale-snapshot handling, applied snapshots, snapshot reports, and append-response recovery
- ConfChange wire proposal decoding, pending/joint validation, M5 application, removal/demotion handling, and automatic leave-joint
- Leader-transfer initiation, catch-up completion, duplicate/replacement/self/nonexistent targets, timeout, removal, and learner rejection
- Core `MsgStorageAppendResp` and `MsgStorageApplyResp` handling, including lower-term append responses and applied-payload accounting
- Ordered immediate/after-persistence message queues and per-call `StepOutcome` deltas
- Local/response message classification, entry description with default or custom formatters, and SoftState/HardState equality

No core path returns the former `RaftError.Unsupported` placeholder. RawNode/Ready/Advance/Bootstrap and async storage-message construction belong to M7; trace logging and TLA+ validation belong to M8; the asynchronous Node remains deferred.

## Blood mappings and intentional divergences

| Upstream | Blood | Consequence |
| --- | --- | --- |
| `Config.Storage` interface, including nil | `Option<S>` with `S: Storage` | Nil storage is validated explicitly; construction uses static generic dispatch. |
| Global crypto RNG | Per-node seed and byte stream | No hidden global randomness. Blood mirrors `crypto/rand.Int` masking and rejection exactly. |
| Logger and trace logger | No hidden logger in core | Ordered state, messages, and errors are inspectable; upstream log output is not reproduced and trace integration remains M8. |
| `Step` error only | Typed failures plus `StepOutcome` | Successful calls return newly emitted immediate/after-append messages. Public queues retain outstanding messages for the RawNode adapter. |
| Go panics for invalid transitions/send invariants | `RaftError` or the relevant typed log/tracker failure | Invalid callers receive typed failures rather than process traps. Returned Go errors and Blood error strings are compared in the `errors` differential. |
| Function fields for tick/step | Dispatch on `StateType` | The same role-specific behavior without closure/function-field ownership issues. |
| Go map iteration | Sorted progress/voter IDs | Campaigns, resets, broadcasts, membership changes, and canonical output are deterministic. |
| Shared protobuf pointers | Owned values with clones at message and Ready boundaries | State transitions have explicit ownership; wire encoding remains compatible with upstream. |

## Native test disposition

The M6 tests cover configuration, initialization, deterministic RNG, elections and pre-vote, terms and leases, proposals, append/rejection behavior, flow control, uncommitted-size limits, safe/lease reads, pending reads, snapshots, membership and auto-leave, leader transfer, storage responses, message utilities, state equality, and deterministic oracle replay.

The file-by-file port is complete for `raft_test.go`, `raft_paper_test.go`, `raft_snap_test.go`, `raft_flow_control_test.go`, `util_test.go`, and the directly applicable SoftState/HardState tests in `node_test.go`. [M6 test coverage](M6-test-coverage.md) records every upstream function and its Blood counterpart, plus the explicit M1–M4, M7, and deferred-Node disposition of the other root-level suites. Six role pairs share table-driven tests, and the empty-payload assertion shares the uncommitted-limit test; no cases are omitted.

## Differential evidence

`bash scripts/oracle/check-m6.sh` builds a disposable pinned Go copy with the M4 log/storage canonical adapter, M5 tracker canonical adapter, and M6 root-package adapter. It runs every scenario twice per implementation, checks repeatability, diffs Go against Blood byte-for-byte, rejects an unknown scenario in both, and verifies that the reference remains unchanged.

Canonical records include core configuration and role state, read states, read-only acknowledgements and pending requests, tracker/progress/in-flight state, log/unstable/storage state, RNG state, timeout state, wire-encoded outgoing messages, and returned error strings.

| Scenario | Operations | Lines | Coverage |
| --- | ---: | ---: | --- |
| `single` | 4 | 11 | Election, leader transition, self-vote, self-append acknowledgement, commit |
| `prevote` | 4 | 11 | Pre-campaign, pre-vote response, election, leader transition |
| `cluster` | 8 | 19 | Sorted campaign, quorum, initial append, heartbeat/response, follower append |
| `errors` | 6 | 18 | Leader/follower proposal dropping and nil-message errors |
| `multi` | 20 | 43 | Actual three-node vote, append, response, commit, and proposal messages |
| `flow` | 9 | 21 | Full in-flight window, acknowledgement advancement, stale response, heartbeat probe |
| `transfer` | 14 | 31 | Immediate/slow transfer, duplicate, timeout, removal, learner, catch-up |
| `membership` | 12 | 27 | ConfChange proposal/validation/application, joint commit, auto-leave |
| `snapshot` | 11 | 25 | Restore, applied/stale snapshot, report success/failure, append-response abort |
| `read` | 10 | 23 | Pending read, current-term release, local/remote quorum-confirmed reads |
| `terms` | 7 | 17 | Future/stale votes, check-quorum lease, transfer-context override |
| `random` | 33 | 69 | Initial timeout plus 32 exact randomized timeout resets |
| **Total** | **138** | **315** | Repeated deterministic Go/Blood equality |

Replay with:

```sh
blood build raft.m6_oracle.main -o /tmp/blood-m6-oracle
/tmp/blood-m6-oracle single
/tmp/blood-m6-oracle prevote
/tmp/blood-m6-oracle cluster
/tmp/blood-m6-oracle errors
/tmp/blood-m6-oracle multi
/tmp/blood-m6-oracle flow
/tmp/blood-m6-oracle transfer
/tmp/blood-m6-oracle membership
/tmp/blood-m6-oracle snapshot
/tmp/blood-m6-oracle read
/tmp/blood-m6-oracle terms
/tmp/blood-m6-oracle random
bash scripts/oracle/check-m6.sh
```

## Exact verification results

- `blood test`: **329 passed, 0 failed**, uncached.
- `blood check`: passed.
- `blood lint`: **0 findings**.
- `bash scripts/check-test-cwd.sh`: **329/329 uncached tests passed** from each of the repository root, `raft/`, and `scripts/oracle/quorum/go`.
- All eight Blood binary targets built successfully.
- `bash scripts/oracle/check-m6.sh`: **138 operations / 315 lines matched**, repeated runs were identical, and the reference remained unchanged.
- M1–M5 differential suites passed: M1 103 + 22 lines; M2 8,362 cases / 41,564 lines; M3 236 operations / 478 lines; M4 141 operations / 306 lines; M5 170 operations / 889 lines, with four malformed directives rejected by both drivers.
- Wire compatibility passed: 27 cases, 10 edge cases, and 6 malformed inputs. Overlay, synthetic, spike, and vendored proto checks passed.
- `(cd reference/etcd-raft && go test . ./confchange ./tracker ./quorum)`: all four upstream packages passed; reference status remained clean.

All in-scope M6 implementation and coverage tasks are checked. PR #14 merged at `a16c59dbfb647ed81f7e8465db0f4e138eb556a6`; M7 consumes the synchronous core without embedding Ready policy in the state machine.
