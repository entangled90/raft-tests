# M7 Ready and RawNode verification

## Status and scope

M7 is **complete and fully verified**. Slice 1 merged in PR #15 at `a4a7003`, slice 2 in PR #16 at `49f55fd`, slice 3 in PR #17 at `86dd7ff`, slice 4 in PR #18 at `0b8f273`, slice 5 in PR #19 at `f642dae`, slice 6 in PR #20 at `8cb2675`, and slice 7 in PR #21 at `3309021bf98da2ae7dd4a7d519b6fe80d0a830b9`. Slice 8 adds the [public API notes](M7-api.md) and the complete M1–M7 verification evidence below on `vibe/m7-final-verification-28ea62`.

Implemented against pinned etcd/raft `v3.7.0` commit `b867cf13f6bc0dae21204302df97bc2355c3af55`:

- `Ready` with SoftState, HardState, read states, unstable entries, snapshot, committed entries, messages, and MustSync
- `RawNode` construction with previous SoftState/HardState tracking
- Tick, quiesced tick, campaign, proposal, local-message/unknown-response-peer step validation, status, and basic status
- ConfChange proposal/application, read-index, leader transfer, forget-leader, snapshot/unreachable reporting, and sorted progress visitation
- Synchronous `readyWithoutAccept`, `Ready`, `HasReady`, Ready acceptance, and `Advance`
- Self-directed messages and storage append/apply responses deferred to Advance in upstream order
- Unstable acceptance, stable-entry notification, applying acceptance, and applied-cursor advancement
- Caller-owned persistence through `RawNode.raft.raft_log.storage`; no hidden transport, storage, clock, or logging I/O
- Async storage append/apply commands with ordered nested responses, stable-prefix commit gating, response-driven applied cursors, pipelined Ready calls, snapshots, and stale/mismatched-term ABA protection
- Canonical `raft.m7_oracle.main` scenarios covering the synchronous and async public APIs
- Unchanged interaction replay for all 28 upstream fixtures and 558 commands through `raft.interaction_oracle.main`, with canonical Ready/message/log/state/status/storage-work/error comparisons
- Shared text-driven Go/Blood differential scenarios for synchronous and asynchronous RawNode operations, with canonical state, Ready values, messages, ConfStates, and errors after every operation

## Upstream test mappings

| Pinned upstream test | Blood test |
| --- | --- |
| `TestRawNodeStep` | `RawNode.step rejects local messages and unknown response peers for every upstream message type` |
| `TestRawNodeProposeAndConfChange` | `RawNode.propose and apply ConfChange match all upstream V1 V2 and joint cases` |
| `TestRawNodeProposeAddDuplicateNode` | `RawNode.propose_conf_change preserves later changes after duplicate nodes` |
| `TestRawNodeReadIndex` | `RawNode.read_index emits and clears read states through Ready` |
| `TestRawNodeStart` | `RawNode.start matches upstream Ready and Advance cycles` |
| `TestRawNodeStatus` | `RawNode.status exposes leader progress and configuration` |
| `TestRawNodeConsumeReady` | `RawNode.consume Ready accepts messages and Advance preserves new messages` |
| `TestRawNodeJointAutoLeave` | `RawNode.joint auto leave waits for leadership and resumes after re-election` |
| `TestRawNodeRestart` | `RawNode.restart emits only committed stable entries` |
| `TestRawNodeRestartFromSnapshot` | `RawNode.restart from snapshot resumes after the snapshot index` |
| `TestRawNodeCommitPaginationAfterRestart` | `RawNode.commit pagination after restart never skips an entry` |
| `TestRawNodeBoundedLogGrowthWithPartition` | `RawNode.bounded log growth with partition matches upstream` |

All 12 tests in pinned `rawnode_test.go` now have Blood counterparts. The step test iterates all 24 upstream message-type numbers. The ConfChange table covers all eight upstream V1/V2, learner, explicit-joint, implicit-joint, and automatic/manual-leave cases. The duplicate-node test also locks the pinned behavior where the duplicate is rewritten to an empty normal entry while the later ConfChange succeeds. Additional tests cover reporting, transfer, forget-leader, and sorted peer/learner progress visitation. Async tests cover vote/append/apply response ordering, the committed-but-not-stable application gate, repeated Ready pipelining without Advance, snapshot acknowledgement, and stale-term plus mismatched-term ABA stabilization rejection.

All 28 pinned `testdata/*.txt` interaction fixtures also have Blood counterparts. Their 558 commands replay unchanged and compare 3,979 non-logger expected lines. This includes both async-storage fixtures, the append ABA race, joint/auto/explicit confchanges, elections/pre-vote/check-quorum, replication/probing/flow control, snapshots/compaction, leadership transfer/removal/forget-leader, and status/log/state assertions. The replay excludes 605 logger records under D7; no fixture contains a ReadState pointer-format line.

Five additional invalid-operation tests in `raft/rawnode_invalid_tests.blood` cover repeated empty Ready/Advance calls, the conditional `two accepted Ready structs without call to Advance` failure, actual/empty/stale Advance parameters, repeated Advance, reversed stable/acknowledgement responses, duplicate stable/apply responses, early apply rejection, and async Advance rejection. The tests prove that repeated acceptance fails only when `stepsOnAdvance` is nonempty and that reversed async responses converge to identical canonical state. No production change was needed.

## Go differential Ready/Advance scenarios

Slice 7 adds `raft.m7_differential`, its focused tests, four shared scenario files, and a disposable package-local Go adapter. Both drivers parse the same `bloody-raft-m7-differential-v1` text and emit the same canonical records. Saved Ready values and nested responses can be reused for stale and duplicate operations. The Go adapter recovers panics into canonical error records; Blood uses narrow typed catches and still propagates unexpected failures.

| Scenario | Operations | Lines | Coverage |
| --- | ---: | ---: | --- |
| `sync` | 26 | 66 | Construction, ticks, campaign, proposals, dropped proposals, Ready acceptance, caller persistence/apply, repeated and stale Advance, and local-step errors |
| `messages` | 22 | 55 | Three-node election, vote/append messages and responses, commit/apply, unknown peers, and stale terms |
| `confchange` | 33 | 81 | Joint configuration, both ConfState applications, outgoing-majority acknowledgement, and automatic final leave |
| `async` | 20 | 53 | Async Advance rejection, storage append/apply commands and responses, reversed/duplicate responses, pipelining, and early apply |
| **Total** | **101** | **255** | Go and Blood outputs are byte-identical and repeatable |

The comparison includes seven expected error records and both joint/auto-leave ConfState records. `bash scripts/oracle/check-m7.sh` runs every scenario twice per implementation, checks the operation/line totals, diffs Go against Blood, reruns the earlier M7 scenarios and all interaction fixtures, runs pinned Go `TestInteraction`, and verifies the reference remains unchanged.

## Blood mappings and intentional divergences

| Upstream | Blood | Consequence |
| --- | --- | --- |
| `Ready` pointer fields | `Option<T>` and owned vectors | Absent updates are explicit; entries and messages are cloned at the API boundary. |
| Go panics for invalid Ready/Advance calls | `RawNodeError` | Invalid calls return typed failures rather than trapping the process. |
| Error-only Tick/Campaign/Propose/Step | Typed failures plus `StepOutcome` | Callers can inspect each call's ordered message delta while outstanding queues remain Ready-driven. |
| Read/report/transfer methods that discard errors | `Option<StepOutcome>` | `None` records a discarded error; `Some` exposes the ordered outcome. ForgetLeader retains its upstream error return through typed failures. |
| `WithProgress` visitor receives a Progress copy with nil Inflights | Visitor receives `view Progress` | Progress is read-only, so no defensive copy or Inflights clearing is needed. |
| ReadIndex test replaces the Raft step function | Drive the real singleton read and inspect Ready read states | Blood uses role dispatch rather than function fields; the test verifies actual read-index behavior and clearing. |
| Application persists through a shared Go Storage interface | Caller mutates `RawNode.raft.raft_log.storage` | Owned `MemoryStorage` clones are independent, so persistence must use the storage actually owned by the Raft log, consistent with the M4 mapping. |
| Async storage writes | `MsgStorageAppend`/`MsgStorageApply` with nested responses | The caller executes storage work and steps responses into RawNode. Advance remains forbidden, and committed entries wait for the stable prefix. |
| Interaction logger output | Canonical behavioral comparison under D7 | DEBUG/INFO/WARN/ERROR records are excluded until M8; all non-logger expectations are compared and fixtures remain unchanged. |
| Interaction storage snapshot override | `InteractionStorage` delegates log state to `MemoryStorage` and returns the latest appender-history snapshot | Matches the upstream harness without hidden I/O or changes to the core Storage trait. |
| Interaction command errors | Expected proposal-drop and unknown-peer/local-step errors become output at the command boundary | Unexpected errors still propagate as test failures rather than being silently flattened. |

Synchronous `Advance` ignores errors from its recorded internal steps, matching upstream. Its Ready parameter is borrowed and otherwise unused, also matching the pinned implementation; async mode rejects Advance and uses storage responses instead.

## Exact verification results

- Focused native RawNode tests: **18 passed, 0 failed** (12 upstream ports plus six additional boundary/wrapper/async tests).
- Slice 4 final uncached workspace suite:
  ```sh
  BLOOD_NO_VERDICT_CACHE=1 blood --db .blood test --engine native
  ```
  Result: **347 picked, 347 executed, 347 passed, 0 failed, 0 skipped, 0 refused**.
- `blood --db .blood check`: passed.
- `blood --db .blood lint`: **0 findings**.
- All nine binary targets built: oracle spike, M1, quorum, tracker, M4, M5, M6, M7, and wire oracle.
- `raft.m7_oracle.main` built successfully. Two executions each of `sync-start`, `sync-api`, and `async-storage` were byte-identical under `diff -u`.
- `sync-start` covers tick, empty Ready, MustSync, campaign, proposal, commit/apply, status, and step errors. `sync-api` covers ConfChange application, read states, transfer/reporting, sorted progress, and forget-leader. `async-storage` emits wire-level append/apply commands and nested responses for vote, append, commit gating, and apply stages.
- Both pinned Go async interaction fixtures passed with `go test . -run 'TestInteraction/async_storage_writes' -v`.
- Slice 5 focused native suite: **29 picked, 29 executed, 29 passed, 0 failed** (28 unchanged fixtures plus parser/canonicalization coverage).
- Slice 5 final uncached workspace suite: **376 picked, 376 executed, 376 passed, 0 failed, 0 skipped, 0 refused**. `blood --db .blood check` passed, `blood --db .blood lint` reported zero findings, and all ten binary targets built, including the new interaction oracle.
- `bash scripts/oracle/check-m7.sh`: built `raft.interaction_oracle.main`, ran all 28 fixtures twice with byte-identical output, verified **558 commands, 3,979 behavioral lines, 605 excluded logger lines, and 0 ReadState lines**, and passed the pinned Go `TestInteraction` with `-count=1`.
- The interaction oracle builds in production mode. Moving the unchanged `read_repository_text` helper from `test_paths_tests.blood` to `test_paths.blood` fixed its previous test-only visibility; the file contains no tests.
- Slice 6 focused native suite: **5 picked, 5 executed, 5 passed, 0 failed**. Final uncached workspace suite: **381 picked, 381 executed, 381 passed, 0 failed, 0 skipped, 0 refused**. Check and lint are clean, and all ten binary targets built.
- Pinned Go `go test . -run '^TestRawNode' -count=1` passed and the reference remained unchanged.
- Slice 7 final uncached workspace suite: **383 picked, 383 executed, 383 passed, 0 failed, 0 skipped, 0 refused**. `blood --db .blood check` passed, `blood --db .blood lint` reported zero findings, and all ten binary targets built.
- Slice 7 `bash scripts/oracle/check-m7.sh` passed all four shared scenarios twice per implementation: **101 operations and 255 lines**, byte-identical between Go and Blood and across repeated runs. The same gate rechecked all earlier M7 scenarios, all 28 interaction fixtures and 558 commands, pinned Go `TestInteraction`, and reference cleanliness.
- Pinned Go tests passed for both prior slices and the five final cases:
  ```sh
  go test . -run '^(TestRawNodeStep|TestRawNodeProposeAndConfChange|TestRawNodeProposeAddDuplicateNode|TestRawNodeReadIndex|TestRawNodeStart|TestRawNodeStatus|TestRawNodeConsumeReady)$'
  go test . -run '^(TestRawNodeJointAutoLeave|TestRawNodeRestart|TestRawNodeRestartFromSnapshot|TestRawNodeCommitPaginationAfterRestart|TestRawNodeBoundedLogGrowthWithPartition)$'
  ```

## Final M1–M7 verification

The final slice reran every milestone oracle sequentially with Blood `0.0.19` (`#5e13f0cd`, store vintage `#c0ae8ad1`). Every Go/Blood comparison was byte-identical and repeatable, and every script verified that the pinned reference remained unchanged.

| Check | Result |
| --- | --- |
| `bash scripts/oracle/check-m1.sh` | Core 103 lines and boundaries 22 lines matched |
| `bash scripts/oracle/check-m2.sh` | **8,362 cases, 41,564 lines**; nine invalid inputs rejected by both; generator verified |
| `bash scripts/oracle/check-m3.sh` | **236 operations, 478 lines** matched |
| `bash scripts/oracle/check-m4.sh` | **141 operations, 306 lines**, including persistence payloads, matched |
| `bash scripts/oracle/check-m5.sh` | **170 operations, 889 lines** matched; four malformed directive cases rejected by both |
| `bash scripts/oracle/check-m6.sh` | **138 operations, 315 lines** matched across all 12 scenarios |
| `bash scripts/oracle/check-m7.sh` | **101 operations, 255 lines** matched; all **28 fixtures, 558 commands, 3,979 behavioral lines** replayed; 605 logger lines excluded and 0 ReadState pointer lines under D7 |
| `bash scripts/oracle/wire/check.sh` | **27 cases, 10 edge cases, 6 malformed inputs** passed bidirectionally and repeatably |

The final Blood gate passed:

```sh
BLOOD_NO_VERDICT_CACHE=1 blood --db .blood test --engine native
blood --db .blood check
blood --db .blood lint
```

Result: **383 picked, 383 executed, 383 passed, 0 failed, 0 skipped, 0 refused**; check passed; lint reported **0 findings**. All ten binary targets built: oracle spike, M1, quorum, tracker, M4, M5, M6, M7, interaction, and wire oracles.

The pinned upstream baseline also passed in full:

```sh
cd reference/etcd-raft
go test ./... -count=1
```

All six packages passed: root `raft`, `confchange`, `quorum`, `raftpb`, `rafttest`, and `tracker`. The reference remained at `b867cf13f6bc0dae21204302df97bc2355c3af55` with a clean status.

Additional regression checks passed: `scripts/check-test-cwd.sh` ran 383/383 tests from each of three working directories; both dyn/effect refusal spikes and the two-test verify spike passed; synthetic and package-local overlay oracles matched repeatably; and `BLOOD_SRC=/workspace/github__anomalyco__blood bash scripts/proto/check-vendor.sh` verified the vendored runtime and exact proto2 schema against their pinned sources.

## Handoff to M8

No M7 implementation or verification chunks remain. Asynchronous `Node` is still deferred under D1 and is not implemented or claimed. M8 starts with TraceLogger/NDJSON matching `state_trace.go`, Blood trace validation with `Traceetcdraft.tla`, the required small Blood verify-package model under D4, final cross-milestone combinations, and benchmarks. Exact logger-output comparison remains M8 work under D7.
