# M0 foundation spike report

> **D2 update:** the original no-wire-codec scope recorded below was superseded during M1. The current decision requires exact proto2 wire compatibility using the pinned schema and Blood's `pkg/proto` runtime; see [DECISIONS.md](DECISIONS.md#d2-protobuf-compatibility).

## Status

M0 is **not complete**. The workspace, reference pin, Blood language spikes, verify-package spike, fixture parser, synthetic differential oracle, and unexported-Go adapter spike have passing evidence. D6 is resolved. Java and the pinned TLC jars were provisioned with explicit maintainer approval, but the upstream TLC baseline was **stopped incomplete at maintainer request**. No passing TLC result, production raft component, or real raft differential scenario is claimed.

## Verification evidence

| Check | Result |
| --- | --- |
| `blood test` | **Pass:** 13 listed, 13 passed, 0 failed/refused |
| `blood check` | **Pass:** `ok: check` |
| `blood lint` | **Pass:** `ok: 0 lint findings` |
| `bash scripts/spikes/check-dyn-refusal.sh` | **Pass:** expected `unsupported_type` refusal observed |
| `bash scripts/spikes/check-effect-refusal.sh` | **Pass:** expected `service_wiring` refusal observed |
| `bash scripts/spikes/check-verify.sh` | **Pass:** 2 verify tests passed with the tagged Blood source |
| `bash reference/fetch.sh --verify-only` | **Pass:** exact commit/tag and all 56 checksums verified |
| `bash scripts/oracle/check-synthetic.sh` | **Pass:** Go and Blood outputs match; both are repeatable byte-for-byte |
| `bash scripts/oracle/check-overlay.sh` | **Pass:** unexported `raftLog`/`raft` state observed; pinned reference remained clean |
| `(cd scripts/oracle/go && go test ./...)` | **Pass:** package builds; Go reports `[no test files]` (the differential scripts provide the smoke assertions) |
| Shell `bash -n` over all helper scripts | **Pass** |
| `TLC_WORKERS=4 bash scripts/tla/run-baseline.sh` | **Stopped incomplete:** 439,118,268 generated, 80,404,246 distinct, 57,224,076 queued; intentional SIGTERM exit `143`; no pass claimed |

`shellcheck` is not installed, so no shellcheck result is claimed.

## D6: polymorphism and effects

### Trait objects are unsupported

Blood 0.0.19 parses `dyn Shape` but refuses it during resolution:

```text
Blood has no trait objects yet: use a closed `enum` with one variant per case,
a generic parameter `<T: Trait>` (monomorphized, no vtable), or a `service`
with one `layer` per implementation
```

The expected-refusal script turns this into a repeatable check. The passing alternatives are:

- Generic `Storage` with static dispatch for interaction-free dependencies.
- Explicit `service`/`layer` wiring for randomness and other effects.
- Closed enums where a fixed runtime choice is necessary.

Accordingly, D6 now requires generic traits for static collaborators and services/layers at effectful driver/adapter boundaries. Later issues must not reintroduce `dyn`.

### Effect boundary

`raft/spikes.blood` demonstrates:

- Owned in-memory mutation of `SpikeCore`.
- A private unit-returning `record_add` helper.
- An inspectable `SpikeOutcome` containing the resulting value and ordered `Add`/`Snapshot` effects.
- An explicit `SpikeRandom` service provided only at the test root.

A separate function that calls `std.sys.Fs.exists` without authority is rejected with `service_wiring`; the compiler requires `needs { std.sys.Fs }` or root `provide` wiring. The oracle follows the same boundary: `run_scenario` is a deterministic text-to-text function, while `main` alone holds `std.sys.Host` for arguments, file input, and stdout.

This supports the agreed convention: in-memory mutation and private unit helpers are fine; hidden interaction with other systems is not.

## Language and ownership findings

| Area | Demonstrated pattern and constraint |
| --- | --- |
| Map/Set determinism | Blood `Map` preserves insertion order until removal; behavior never relies on it. `keys()` or `items_view()` is copied to a `Vec` and explicitly sorted. |
| Progress borrows | `get_view` reads are confined to expressions before `insert` replaces a value. The borrow/replacement spike passes. |
| Errors and options | Typed `fails` enums and `Option<T>` pass. Copy-only error enums use `@derive(Copy)` to satisfy lint. |
| Internal structs | Hand-written `Entry` values with canonical equality tests pass. No wire codec was added or evaluated under the original, since-superseded D2 scope. |
| Message/Ready ownership | Value `Vec<Entry>` clones at the message/Ready boundary pass; the source message remains usable. Correctness takes precedence over allocation optimization. |
| String ownership | Sliced fixture arguments initially caused `view_escapes`; cloning the slices into owned strings fixed the helpers. |
| Test-only helpers | Spike helpers are package-private unless a real driver calls them; this keeps `blood lint` at zero findings. |
| Binary entry and args | `blood build` uses the fully qualified `raft.oracle_spike.main` symbol. `std.os.args()[0]` is the first user argument, unlike Go's `os.Args[0]`. |

## Unchanged datadriven fixtures

`raft/fixture_spike.blood` parses the pinned files directly; no fixture was converted or edited.

- All **22** directives in `quorum/testdata/majority_vote.txt` execute in the spike-only majority-vote interpreter and match the fixture's own expected output.
- `confchange/testdata/zero.txt` verifies directive, input-line, and expected-output parsing.

This is a parser/executor viability spike, not M2 or M5 completion. The parser currently covers the fixture conventions exercised here; production commands, joint quorums, confchange semantics, and the full datadriven grammar remain with their milestone owners. The reference manifest covers all 41 upstream `.txt` fixtures.

## Blood verify package

`scripts/spikes/check-verify.sh` uses the exact `v0.0.19` Blood source, copies `pkg/verify` into a disposable declared workspace, runs `blood pkg lock --offline`, and executes a finite three-state counter through:

- `verify.spec<M, S, A>` and `Model<S, A>`;
- `try_explore` with `max_states: .Some(8)` and deadlock checking;
- `try_conform` with a `Sut` implementation and `Proof.assert_proved()`.

Both tests pass. This is only a counter tooling spike; the required election/replication model remains M8 work after upstream trace validation.

Packaging constraints discovered by the spike:

- Path dependencies and the app must belong to a declared workspace at their common ancestor.
- Blood rejects a symlinked package directory; the script uses a real copied directory.
- Direct `.Blood` dependency fetch was refused by the environment's GitHub tunnel (`403`), so the main `raft` package remains dependency-free and no machine-specific path was added.

M8 must choose reproducible verify dependency packaging, such as the normal package fetch in an environment that permits it or a reviewed, version-pinned vendored source drop. The spike's sibling-checkout default is evidence of API viability, not a portable production dependency.

## Reference and oracle

The pinned checkout matches:

- commit `b867cf13f6bc0dae21204302df97bc2355c3af55`;
- tag `v3.7.0`;
- annotated tag object `5b12b7a153e856cc09c711679b36a0997bf38204`.

`reference/README.md` records the Apache 2.0 license, actual tool inventory, reproduction commands, trace-schema sources, and TLC status. `reference/checksums.sha256` covers 56 files, including all 41 fixtures and the required `state_trace.go`, `etcdraft.tla`, `MCetcdraft.tla`, and `Traceetcdraft.tla` sources and configs.

The versioned oracle protocol is documented in `scripts/oracle/README.md`. Its only end-to-end scenario is synthetic: two appends and one commit with fixed seed metadata. Go and Blood independently emit the same ordered canonical records. This validates the harness, not raft behavior.

The disposable Go overlay adds a `package raft` adapter to a temporary copy of the pinned module. It successfully reads unexported `raftLog` and `raft` fields and confirms that the original checkout remains unchanged. M4/M6 can extend this mechanism for real canonical scenarios without modifying upstream source.

## TLC baseline and M0 exit

The actual environment has Blood `0.0.19 (#5e13f0cd, store vintage #c0ae8ad1)`, Go `1.27.4`, Debian Clang/LLD `19.1.7`, and OpenJDK `21.0.13.1`. After explicit maintainer approval, Java was installed system-wide and the pinned jars were downloaded into ignored `reference/tools/`.

The tools are TLA+ Tools `v1.8.0` (TLC `2026.12.16.022133`, revision `7c00e6c`) and CommunityModules `202612160103`; exact SHA-256 hashes are recorded in `reference/README.md` and enforced by `scripts/tla/run-baseline.sh`.

The four-worker run of the pinned `MCetcdraft.tla`/`MCetcdraft.cfg` was intentionally stopped at maintainer request. Its last progress record was 439,118,268 generated states, 80,404,246 distinct states, and 57,224,076 states queued at depth 16. No TLC error or invariant violation was reported before SIGTERM (exit `143`), but the run was not exhaustive and no baseline pass is claimed. The [partial result and logs](../reference/tla-baseline/README.md) are preserved; the approximately 9.6 GiB state/checkpoint data remains ignored locally.

Therefore:

- the total reachable-state count and completion time remain unknown;
- the TLC checklist item remains open;
- M0 cannot be marked complete until a successful exhaustive run or an explicitly approved change to the acceptance criteria is recorded.
