# M2 quorum verification

## Source and compatibility

- Upstream: `etcd-io/raft` `v3.7.0`, commit `b867cf13f6bc0dae21204302df97bc2355c3af55`.
- Blood: `0.0.19 (#5e13f0cd, store vintage #c0ae8ad1)`.
- `MajorityConfig`, `JointConfig`, `AckedIndexer`, committed indexes, votes, sorted IDs, config strings, index strings, and `Describe` follow the pinned Go source.
- Raft indexes use Blood `u64`; `std.u64.MAX` maps Go's `math.MaxUint64` and formats as `∞` where upstream does.
- No quorum semantic or output divergences are known. The oracle-only `committed-any` directive accepts explicit zero acknowledgements for differential coverage; upstream `committed` retains the datadriven harness's zero rejection. This does not change the quorum API.
- The pinned quorum API has no error return for duplicate or zero IDs; they are valid set inputs. Nine shared malformed fixtures verify deterministic rejection behavior in both harnesses.

## Ported and generated coverage

- All 127 unchanged upstream datadriven cases pass:
  - `majority_commit.txt`: 16 cases, SHA-256 `ed758fe8d1c97a27239d0496abe8cd723fd8009d36e6c47ba1e4cb65079a9434`.
  - `majority_vote.txt`: 22 cases, SHA-256 `f6c81808892de2ce21f39cafce10bc60b9df799fbaaf465c34453668a8d0543b`.
  - `joint_commit.txt`: 50 cases, SHA-256 `3b70b68b2da1853ac9b58bfe07f6f623fc7b20a6570640c11d51c6ec69137c89`.
  - `joint_vote.txt`: 39 cases, SHA-256 `70d50c324fa0fc1ab5dc544b29d774e51269daf115c06af9165f784fbd55acf1`.
- The `quick_test.go` equivalent runs 50,000 fixed-seed cases with seed `5489` and SplitMix64. It compares the sorted committed-index implementation with the alternative quorum-count computation and includes missing and zero acknowledgements.
- Go/Blood differential verification covers 8,362 cases and 41,564 canonical output lines:
  - the 127 upstream cases;
  - 6,735 exhaustive small majority/joint cases;
  - 1,500 cases generated from 500 fixed-seed configurations, using seed `123456789` and SplitMix64.
- Generated coverage includes empty and overlapping configs, duplicate and zero IDs, configs larger than seven voters, missing versus present-zero acknowledgements, maximum indexes, joint symmetry, and deterministic formatting.
- Nine additional malformed fixtures are rejected by both Go and Blood without canonical output; each implementation's diagnostics are identical across repeated runs.

## Commands and results

- `blood test`: 48 passed, 0 failed/refused.
- `blood check`: passed.
- `blood lint`: 0 findings.
- `bash scripts/init.sh`: passed as an idempotent rerun and from a clean checkout with no reference directory; the clean initialization was followed by an uncached 48/48 test run.
- `bash scripts/check-test-cwd.sh`: 48/48 passed uncached from the repository root, `raft/`, and `scripts/oracle/quorum/go`; file-backed tests resolve fixtures through `workspace.blood` rather than assuming the caller's directory.
- `bash scripts/oracle/check-m2.sh`: all 8,362 valid cases matched Go byte-for-byte and were repeatable across two runs; both implementations rejected all nine invalid fixtures deterministically, regenerated corpora matched the checked-in files, and the pinned reference remained clean.
- `bash scripts/oracle/check-synthetic.sh`: passed.
- `bash scripts/oracle/check-overlay.sh`: passed.
- `bash scripts/oracle/check-m1.sh`: passed.
- `bash scripts/oracle/wire/check.sh`: passed.
- `bash scripts/spikes/check-dyn-refusal.sh`: expected refusal observed.
- `bash scripts/spikes/check-effect-refusal.sh`: expected refusal observed.
- `bash scripts/spikes/check-verify.sh`: 2 passed.
- `BLOOD_SRC=/workspace/github__anomalyco__blood bash scripts/proto/check-vendor.sh`: passed.
- Go package builds/tests, `gofmt`, shell `bash -n`, and diff whitespace checks: passed.

## Working-directory regression

The first M2 patch used caller-relative fixture paths. Uncached runs outside the repository root exposed `std.sys.IoError` in nine file-backed tests: four M2 quorum tests and five pre-existing fixture/oracle/wire tests. `raft/test_paths_tests.blood` now locates `workspace.blood` in ancestor directories and reads every fixture relative to that root. `scripts/check-test-cwd.sh` runs the complete suite without verdict caching from the root, `raft/`, and `scripts/oracle/quorum/go`; all three runs pass 48/48.

A separate clean-checkout reproduction produced the exact 42-passed/6-failed result when `reference/etcd-raft` was absent: two pre-existing fixture-spike tests and four M2 quorum tests require that ignored checkout, while tracked `scripts/...` fixtures pass. This is a provisioning failure, not a flake or quorum divergence. `reference/fetch.sh` now uses an explicit tag refspec and reports a missing checkout clearly; the test-path helper also names the required fetch command, and the multi-directory script verifies the reference before running.

## Replay and minimization

Each differential case is an independent directive in fixture format. To replay a divergence, reduce it to one directive, place it in a file followed by `----` and an optional expected block, then run:

```sh
(cd scripts/oracle/quorum/go && go run . /absolute/path/to/replay.txt)
blood build raft.quorum_oracle.main -o /tmp/blood-quorum-oracle
/tmp/blood-quorum-oracle /absolute/path/to/replay.txt
```

The generated files are reproducible with:

```sh
go run scripts/oracle/quorum/generator/main.go scripts/oracle/quorum/testdata
```

The M0 TLC baseline remains stopped incomplete at maintainer request; M2 does not claim or alter that baseline.
