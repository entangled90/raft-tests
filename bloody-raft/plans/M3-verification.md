# M3 verification and compatibility

## Scope and reference

M3 ports the pinned `etcd-io/raft` `v3.7.0` tracker package at commit `b867cf13f6bc0dae21204302df97bc2355c3af55`:

- `tracker/state.go`
- `tracker/inflights.go`
- `tracker/progress.go`
- `tracker/tracker.go`

The reference contains `progress_test.go` and `inflights_test.go`; it has no upstream `tracker_test.go`. ProgressTracker/Config tests in `raft/tracker_tracker_tests.blood` are therefore additional Blood tests, not a claim to have ported a nonexistent upstream file.

## Upstream test disposition

All applicable upstream test cases are represented in `raft/tracker_tests.blood`:

- `TestInflightsAdd`: physical buffer contents with and without rotation.
- `TestInflightFreeTo`: partial frees, wrapped frees, complete frees, byte accounting, and unchanged physical buffer contents.
- `TestInflightsFull`: all seven size/byte-limit boundaries and rejection of an add while full.
- `TestInflightsReset`: 100 reset/use epochs without byte leakage.
- `TestProgressString`, `TestProgressIsPaused`, and `TestProgressResume`.
- `TestProgressBecomeProbe`, `TestProgressBecomeReplicate`, and `TestProgressBecomeSnapshot`.
- `TestProgressUpdate` and every `TestProgressMaybeDecr` table entry.

Additional tests cover lazy ring growth, deep clones, sent entries, flow-control saturation, commit bumping, invalid states, sorted progress formatting, configuration presence, joint committed indexes, quorum activity, node views, first-vote-wins behavior, tallying, and canonical output independent of insertion order.

The focused M3 suite contains 27 tests: 15 Progress/Inflights tests, 9 ProgressTracker/Config tests, and 3 oracle replay tests. The complete workspace suite contains 75 passing tests.

## Blood mapping and intentional API adjustments

| Upstream | Blood | Reason/consequence |
| --- | --- | --- |
| `Progress.Match` | `Progress.r#match` | `match` is a Blood keyword; the raw identifier preserves the upstream name. |
| `map[uint64]*Progress` | `Map<u64, Progress>` | Progress values are owned. `visit` exposes sorted read views; `modify` mutates an existing value in place through `Map.modify`. |
| Public Progress fields plus private `sentCommit` | Public fields, private `sent_commit`, and `Progress.new(match, next, move inflights)` | Other namespaces can construct a zero-commit Progress without access to private state. The constructor takes ownership of the ring without cloning. |
| Nil versus non-nil learner maps | `Option<Set<u64>>` | Absent and present-empty configurations remain distinct. `learner_nodes` returns `.None` for either nil or empty learners, matching the upstream nil slice result. |
| Go panics for invalid operations | `TrackerError` with `InflightsFull`, `UnhandledState`, `UnexpectedState`, and `InvalidStateType` | Callers receive typed failures. Differentials compare stable error categories, not Go runtime panic/runtime-stack text. |
| Go `uint64` index arithmetic | Explicit wrapping operations at upstream wrap points | Boundary behavior does not depend on Blood's checked arithmetic defaults. |
| Go map iteration | Sorted IDs for visit, node views, tallying, and canonical output | No observable result depends on hash-map iteration order. |

`Config.clone_config` intentionally does **not** copy `auto_leave`, matching the pinned upstream `Config.Clone` implementation. This is upstream behavior, not a new Blood bug to fix.

The string helpers `config_string` and `progress_map_string` were package-private during M3 because Blood's `unwired_export` lint rejects public exports with no production consumer. M5 exposed them for datadriven and oracle output; their behavior remains covered by the M3 tests and the M5 Go differential.

## Differential design

`raft/tracker_oracle.blood` emits schema `bloody-raft-m3-v1`. Every operation record contains its one-based ordinal, kind, stable error category, and complete canonical state after the operation.

Canonical state includes:

- The entire physical Inflights ring buffer, including stale entries, plus start/count/bytes/size/max-bytes.
- Every Progress field, including private `sent_commit`, numeric state, pending snapshot, recent-active/flow-paused flags, learner flag, and nested Inflights.
- Joint voters, auto-leave, learner-set presence and contents, every Progress, every vote, and tracker inflight limits.
- Sorted ConfState/node/visit views, committed index, quorum activity, vote tally, and configuration-clone results where applicable.

The Go adapter is installed only into a disposable copy of the pinned reference by `scripts/oracle/check-m3.sh`. Its package-local overlay can inspect `sentCommit`, `Inflights.reset`, and the physical ring buffer. The original reference is verified before and after the run and remains unchanged.

### `core`

The 44-operation core scenario covers:

- Inflights creation, adds, byte/count saturation, rejected adds, partial/complete frees, wrapping, cloning, and reset.
- Every Progress state transition, probe/replicate/snapshot sending, update/decrement acceptance and rejection, commit operations, string formatting, and invalid-state behavior.
- Tracker creation/configuration, ConfState, unsorted progress insertion, committed index, singleton/quorum/node views, sorted visit, in-place modification, first-vote-wins recording, learner/removed-node votes, tally/reset, and config cloning.

It produces 91 canonical lines and includes `InflightsFull`, `UnhandledState`, and `InvalidStateType` failures.

### `seeded`

The seeded scenario uses seed **5489** and the same SplitMix64 generator in Blood and Go. It runs 64 operations each for Inflights, Progress, and ProgressTracker (192 total), producing 387 canonical lines. Operations and all random inputs are derived only from the recorded seed. The scenario exercises successful operations, no-ops, state transitions, full-inflight rejections, snapshot-state rejections, vote recording/reset, modification, committed indexes, quorum activity, tallies, and ConfState views.

Each implementation runs each scenario twice. The script checks repeatability within each implementation and then diffs Go against Blood byte-for-byte. Total differential coverage is **236 operations and 478 lines**. An unknown scenario is also rejected deterministically by both drivers.

Replay directly with:

```sh
blood build raft.tracker_oracle.main -o /tmp/blood-tracker-oracle
/tmp/blood-tracker-oracle core
/tmp/blood-tracker-oracle seeded
bash scripts/oracle/check-m3.sh
```

## Exact verification results

- `blood test`: **75 passed, 0 failed**.
- `blood check`: passed.
- `blood lint`: **0 findings**.
- `bash scripts/check-test-cwd.sh`: **75/75 uncached tests passed** from the repository root, `raft/`, and `scripts/oracle/quorum/go`.
- `bash scripts/oracle/check-m3.sh`: **236 operations / 478 lines matched**, repeated runs were identical, and the pinned reference remained unchanged.
- `bash scripts/oracle/check-m2.sh`: **8,362 cases / 41,564 lines matched**; 9 malformed fixtures rejected by both.
- `bash scripts/oracle/check-m1.sh`: core **103 lines** and boundaries **22 lines** matched and repeated.
- `bash scripts/oracle/check-synthetic.sh` and `bash scripts/oracle/check-overlay.sh`: passed.
- `bash scripts/oracle/wire/check.sh`: **27 cases, 10 edge cases, and 6 malformed inputs** passed with repeated byte-for-byte compatibility.
- `bash scripts/spikes/check-dyn-refusal.sh`, `check-effect-refusal.sh`, and `check-verify.sh`: expected refusals observed; verify spike **2/2 passed**.
- `BLOOD_SRC=/workspace/github__anomalyco__blood bash scripts/proto/check-vendor.sh`: vendored runtime, license, schema copy, and schema hash verified.
- `(cd reference/etcd-raft && go test ./tracker ./quorum)`: both upstream packages passed; reference status remained clean.

The stopped M0 TLC baseline was not restarted; TLA/trace work remains outside M3.
