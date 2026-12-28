# M5 verification and compatibility

## Scope and reference

M5 ports membership changes from `etcd-io/raft` `v3.7.0` at commit `b867cf13f6bc0dae21204302df97bc2355c3af55`:

- `confchange/confchange.go`
- `confchange/restore.go`
- `confchange/datadriven_test.go`
- `confchange/quick_test.go`
- `confchange/restore_test.go`
- All nine `confchange/testdata/*.txt` fixtures

The implementation is in `raft/confchange.blood`, under `raft.confchange`. It provides `Changer.simple`, `Changer.enter_joint`, `Changer.leave_joint`, `restore`, and `describe`. As upstream, the changer consumes `ConfChangeSingle` values; M1's V1/V2 conversion and transition helpers remain the adapter for `ConfChange` and `ConfChangeV2`.

## Upstream test disposition

The focused M5 suite contains **19 tests**, bringing the workspace total to **141 passing tests**:

- Nine unchanged-fixture tests replay all **58 commands** in:
  - `joint_autoleave.txt` (4)
  - `joint_idempotency.txt` (3)
  - `joint_learners_next.txt` (3)
  - `joint_safety.txt` (15)
  - `simple_idempotency.txt` (11)
  - `simple_promote_demote.txt` (7)
  - `simple_safety.txt` (11)
  - `update.txt` (3)
  - `zero.txt` (1)
- Simple/joint validation tests cover exact errors, error precedence, copy-on-write behavior, initial Progress values, demotion, staged learners, auto-leave, unknown change types, and configuration invariants.
- The quick-test port calls `leave_joint` twice from the same joint state and compares both complete canonical results, matching the upstream copy-on-write assertion.
- Two shared-driver tests cover exact directive parsing and rejection of malformed, duplicate, and unknown arguments.
- Four upstream restore examples are ported: empty, simple voters, voters with learners, and joint voters with outgoing voters and staged learners.
- **1,000 fixed-seed restore cases** round-trip through `ProgressTracker.conf_state`, including exact sorted `ConfState` equality and bidirectional equivalence checks.
- **1,000 fixed-seed quick cases** compare sequential simple changes with enter/leave-joint changes, including the upstream auto-leave-equivalence branch.
- Two oracle replay tests lock deterministic seeded and fixture output into the native suite.

The randomized Blood tests use SplitMix64 seed **5489**. They test the same properties as upstream `testing/quick`; they do not claim to reproduce Go's `testing/quick` random stream. The Go differential separately uses the identical explicit SplitMix64 stream in both drivers.

## Blood mapping and intentional API adjustments

| Upstream | Blood | Consequence |
| --- | --- | --- |
| `Changer{Tracker, LastIndex}` | `Changer{tracker, last_index}` | The active tracker remains caller-owned and changes are committed only after success. `Changer.commit` is the canonical boundary that consumes and installs both returned values together. |
| `map[uint64]*Progress` | `Map<u64, Progress>` | Progress values are owned; lookups that require mutation use owned clones. |
| `checkAndReturn` | `check_and_return(move config, move progress)` | Validation borrows the owned copies and the return moves them, avoiding a second deep clone at both entry and exit. |
| Shallow Progress copies in `checkAndCopy` | Owned deep copies | Stronger isolation is intentional. Upstream only mutates `IsLearner` during a change, so canonical behavior is unchanged. |
| `Config.Clone()` | `Config.clone_config()` | The pinned upstream omission of `AutoLeave` is preserved exactly. |
| Nil/non-nil learner maps | `Option<Set<u64>>` | Absent and present-empty learner sets remain distinct. Deleting the final entry restores `.None`. |
| Go errors | `ConfChangeError.Message` | Errors are typed Blood failures and `std.Show` preserves the upstream text exactly. |
| Go map iteration | Sorted IDs | Canonical output and validation-error selection are deterministic. |
| `EnterJoint(autoLeave, ...)` | `enter_joint(auto_leave, ...)` | The flag is stored exactly as upstream. Automatically enacting the leave remains M6 core-raft behavior, not confchange policy. |

No filesystem, logging, clock, random, or other external effect is hidden in the implementation. Fixture and oracle drivers provide file I/O explicitly.

Shared M5 fixture execution, typed directive parsing, command dispatch, and random ConfState generation live in `raft.m5_driver`, so the unit tests and oracle cannot drift into different command semantics. `raft.deterministic` owns the Blood SplitMix64 and permutation helpers used by M2 through M5. The Go adapter independently implements the same strict directive contract; malformed values, duplicate arguments, and arguments on commands that accept none are rejected rather than detected by substring matching.

### Representation limits and follow-ups

All upstream fixtures and valid tracker states are representable and pass unchanged. Two invalid-input details are documented in [M5 representation follow-ups](issues/M5-representation-followups.md):

1. `JointConfig.second` is always a value `MajorityConfig`, so Blood cannot distinguish Go's nil outgoing map from a present-empty outgoing map. Consequently, the invalid-only error `cfg.Voters[1] must be nil when not joint` has no constructible Blood input. This does not affect valid joint/non-joint transitions, restore, fixtures, or canonical output.
2. Upstream Go map iteration can choose different first errors when one malformed config violates several independent invariants. Blood deliberately checks sorted IDs. Single-fault errors and all upstream fixtures match exactly; multiply-invalid configs have deterministic Blood error selection rather than a claim to match Go's unspecified choice.

No upstream fixture was unparseable and no expected fixture output was changed.

## Differential design

`raft/m5_oracle.blood` emits schema `bloody-raft-m5-v1`. After every operation it records:

- Ordinal, directive, input, and exact error text
- Sorted `ConfState`, including auto-leave presence
- Full canonical tracker state: config presence, every Progress field, private sent-commit state, physical Inflights contents, votes, and inflight limits
- Joint quorum string and committed index
- Escaped datadriven output, including newlines

`bash scripts/oracle/check-m5.sh` verifies the pin and clean reference, copies it to a temporary directory, installs a tracker-only Go overlay for private canonical fields, builds both drivers, runs everything twice, checks repeatability within each implementation, and diffs Go against Blood byte-for-byte. The overlay does not alter upstream logic and the original reference remains unchanged.

### Fixtures: 58 operations / 326 lines

Every command in every unchanged upstream fixture is replayed directly against pinned Go. This compares intermediate state after errors as well as successful transitions, not only final membership.

### Invalid directives

Four checked-in fixtures cover a malformed boolean, an unknown argument, a duplicate auto-leave argument, and an argument on `simple`. Both drivers must reject each fixture twice with no standard output and deterministic diagnostics. These negative cases are not included in the 170-operation valid-output total.

### Seeded: 112 operations / 563 lines

SplitMix64 seed **5489** drives three lanes:

- 24 simple-change operations with zero IDs, additions, removals, updates, and learner changes
- 24 mixed simple/enter-joint/leave-joint operations with empty and multi-change inputs and both auto-leave settings
- 64 independent valid random `ConfState` restore operations with incoming/outgoing voters, learners, staged learners, and auto-leave

Total direct differential evidence: **170 operations / 889 lines**, plus four malformed-directive fixtures and an unknown scenario rejected deterministically by both drivers.

Replay with:

```sh
blood build raft.m5_oracle.main -o /tmp/blood-m5-oracle
/tmp/blood-m5-oracle seeded
/tmp/blood-m5-oracle fixture zero reference/etcd-raft/confchange/testdata/zero.txt
bash scripts/oracle/check-m5.sh
```

## Exact verification results

- `blood test`: **141 passed, 0 failed**.
- `blood check`: passed.
- `blood lint`: **0 findings**.
- `bash scripts/check-test-cwd.sh`: **141/141 uncached tests passed** from the repository root, `raft/`, and `scripts/oracle/quorum/go`.
- `bash scripts/oracle/check-m5.sh`: **170 operations / 889 lines matched**, four malformed-directive fixtures were rejected by both drivers, repeated runs were identical, and the reference remained unchanged.
- `bash scripts/oracle/check-m4.sh`: **141 operations / 306 lines matched**.
- `bash scripts/oracle/check-m3.sh`: **236 operations / 478 lines matched**.
- `bash scripts/oracle/check-m2.sh`: **8,362 cases / 41,564 lines matched**; 9 malformed fixtures rejected by both.
- `bash scripts/oracle/check-m1.sh`: core **103 lines** and boundaries **22 lines** matched.
- Synthetic and package-local overlay smoke checks passed.
- `bash scripts/oracle/wire/check.sh`: **27 cases, 10 edge cases, and 6 malformed inputs** passed with repeated byte-for-byte compatibility.
- Dynamic-trait and hidden-effect refusal spikes produced their expected diagnostics; the verify spike passed **2/2** tests.
- `BLOOD_SRC=/workspace/github__anomalyco__blood bash scripts/proto/check-vendor.sh`: runtime, license, schema copy, and schema hash verified.
- `(cd reference/etcd-raft && go test . ./confchange ./tracker ./quorum)`: all four upstream packages passed; reference status remained clean.

The stopped M0 TLC baseline was not restarted; TLA/trace work remains outside M5.
