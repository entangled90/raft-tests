# bloody-raft

A faithful, deterministic Blood port of etcd/raft's core library. M1–M7 are complete, including exact proto2 wire codecs, quorum, tracker, log/storage, ConfChange, the core state machine, and caller-driven Ready/RawNode APIs. The asynchronous `Node` driver (etcd/raft `node.go`) is now ported as well — `raft/node.blood` with the `node_test.go` suite in `raft/node_tests.blood` and the end-to-end wiring oracle `raft/node_oracle.blood` (see [plans/node-api.md](plans/node-api.md)). The same `raft` package also has deterministic in-memory and loopback-only TCP smoke transports for three-node election/replication scenarios (see [plans/network-api.md](plans/network-api.md)). M8 is in progress with TraceLogger/NDJSON compatibility and execution traces, and still owns TLA+ validation, the supplemental Blood verify model, final cross-milestone coverage, and broader benchmarks.

Caller-driven applications can also use the checksummed, atomically replaced file backend in `raft/file_storage.blood`; its explicit `read`/`write`/`fsync` persistence contract and versioned format are documented in [plans/file-storage-api.md](plans/file-storage-api.md).

## Initialization

Run:

```sh
bash scripts/init.sh
```

This idempotent script fetches and verifies the pinned `reference/etcd-raft` checkout, then configures Blood `0.0.22` and checks Clang, LLD, and Java. It is safe to rerun.

## Multi-agent plan

Start with [the planning guide](plans/README.md). It links to the architecture and verification plan, resolved decisions, the [M0 spike report](plans/M0-spike-report.md), and issue-ready drafts for milestones M0 through M8. The [reference guide](reference/README.md) records the exact upstream pin, checksums, tool inventory, and TLC status. See [M7 public API notes](plans/M7-api.md) for the caller-driven RawNode persistence, Ready/Advance, async-storage, and error contracts, and [M7 verification](plans/M7-verification.md) for the complete M1–M7 evidence.

## Verification

After initialization, run:

```sh
blood test
blood check
blood lint
bash scripts/check-test-cwd.sh
bash scripts/spikes/check-dyn-refusal.sh
bash scripts/spikes/check-effect-refusal.sh
bash scripts/spikes/check-verify.sh
bash scripts/oracle/check-synthetic.sh
bash scripts/oracle/check-overlay.sh
bash scripts/oracle/check-m1.sh
bash scripts/oracle/check-m2.sh
bash scripts/oracle/check-m3.sh
bash scripts/oracle/check-m4.sh
bash scripts/oracle/check-m5.sh
bash scripts/oracle/check-m6.sh
bash scripts/oracle/check-m7.sh
bash scripts/oracle/check-m8-trace.sh
bash scripts/oracle/check-network.sh
bash scripts/oracle/wire/check.sh
bash scripts/bench/check-rawnode.sh
BLOOD_SRC=/path/to/blood bash scripts/bench/profile-rawnode.sh
```

The verify spike also requires a `v0.0.22` Blood source checkout. Set `BLOOD_SOURCE_ROOT` when it is not the default sibling `github__anomalyco__blood` checkout. To verify the vendored proto runtime and exact proto2 schema against that checkout, run `BLOOD_SRC=/path/to/blood bash scripts/proto/check-vendor.sh`. See [M1 compatibility](plans/M1-compatibility.md) for behavioral versus wire evidence and [schema provenance](raft/PROTO_PROVENANCE.md).

`TLC_WORKERS=4 bash scripts/tla/run-baseline.sh` was stopped incomplete at maintainer request. The runner verifies the pinned jar hashes and records the command and result; it does not provision tools itself. See the [partial TLC result](reference/tla-baseline/README.md).

## Blood session setup

Run:

```sh
bash scripts/setup.sh
```

The script installs or selects Blood `0.0.22`, checks Clang, LLD, and Java (required for TLC), configures the global `blood` command, and copies the version-matched skill into `.blood-setup/skill/`. It also installs an automatic hook in `~/.profile` and `~/.bashrc`, so subsequent login and interactive Bash sessions run the setup once per shell.

Generated state is kept in the ignored `.blood-setup/` directory. Agent processes that bypass shell startup should run the command above and read `.blood-setup/skill/SKILL.md` before Blood-related work.

To include a native hello-world test and build in the setup run:

```sh
BLOOD_SETUP_SMOKE=1 bash scripts/setup.sh
```
