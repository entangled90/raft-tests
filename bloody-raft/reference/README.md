# Pinned reference and tool provenance

## Immutable upstream pin

| Item | Value |
| --- | --- |
| Repository | `https://github.com/etcd-io/raft` |
| Module | `go.etcd.io/raft/v3` |
| Tag | `v3.7.0` |
| Commit | `b867cf13f6bc0dae21204302df97bc2355c3af55` |
| Annotated tag object | `5b12b7a153e856cc09c711679b36a0997bf38204` |
| License | Apache License 2.0; copied to [LICENSE.etcd-raft](LICENSE.etcd-raft) |

The commit SHA, not a floating branch, defines behavior. The downloaded checkout at `reference/etcd-raft/` is ignored and must remain clean. [checksums.sha256](checksums.sha256) covers 56 files: the license and module files, trace/TLA sources and configs, validation scripts, the example trace, and all 41 upstream `.txt` fixtures.

Fetch and verify the exact pin:

```sh
bash reference/fetch.sh
bash reference/fetch.sh --verify-only
```

The fetch script requires the authenticated `gh` CLI, checks out the commit detached, verifies both the commit and annotated tag object, requires a clean checkout, and validates every checksum. `--verify-only` performs no network access and makes no changes.

## Trace and TLA+ sources

All paths below are relative to `reference/etcd-raft/` and are covered by the checksum manifest:

| Path | M0/M8 role |
| --- | --- |
| `state_trace.go` | Authoritative event names, fields, and trace-event construction for the `with_tla` build |
| `state_trace_nop.go` | Non-`with_tla` behavior |
| `tla/etcdraft.tla` | Upstream ground-truth specification; do not re-port it as the primary proof |
| `tla/MCetcdraft.tla` and `.cfg` | M0 model-checking baseline |
| `tla/Traceetcdraft.tla` and `.cfg` | M8 NDJSON trace validation |
| `tla/README.md` | Upstream TLC and trace-adapter requirements |
| `tla/validate-model.sh` and `validate.sh` | Upstream command reference; this repository does not run their download steps |
| `tla/example.ndjson` | Upstream trace envelope example |

## Actual tool inventory

Recorded in the M0 Linux x86_64 environment:

| Tool | Observed version/status |
| --- | --- |
| Blood | `0.0.22 (#22a8a91f, store vintage #97d9c993)` |
| Blood source used for the verify spike | tag `v0.0.22`, commit `0d07ddcf89721ce27cff19f8a346029fc0f28937` |
| Clang | Debian `19.1.7 (3+b1)` |
| LLD | Debian `19.1.7` |
| Go | `go1.27.4 linux/amd64` |
| Java | OpenJDK `21.0.13.1`; Debian package `openjdk-21-jre-headless 21.0.13.1+2-1~deb13u1 amd64` |
| `tla2tools.jar` | TLA+ Tools `v1.8.0`; TLC `2026.12.16.022133 (rev: 7c00e6c)`; SHA-256 `b6cd3c359d6b9f5ee8af6699fb8e0e87606cbbff644954fbe79fd8f4b68da6f7` |
| `CommunityModules-deps.jar` | Release `202612160103`; SHA-256 `60d010f11a2711cd9848d52add7cee0493e235e6b67f00b078c594626cf48eb8` |

Java was installed system-wide and the jars were downloaded only after explicit maintainer approval. The jars live in ignored `reference/tools/`. The runner verifies both hashes before starting; `TLA2TOOLS_SHA256` and `COMMUNITY_MODULES_SHA256` can be overridden together with the corresponding jar paths for a different explicitly selected toolchain.

## TLC baseline status

**Stopped incomplete at maintainer request; no passing result.** The four-worker run used:

```sh
TLC_WORKERS=4 bash scripts/tla/run-baseline.sh
```

Its last progress record was 439,118,268 generated states, 80,404,246 distinct states, and 57,224,076 states still queued at depth 16. It was intentionally terminated with SIGTERM (exit `143`); no TLC error or invariant violation was reported before stopping. See the [partial result and preserved logs](tla-baseline/README.md). The total reachable-state count remains unknown, and M0 is not complete.

`TLC_WORKERS` defaults to `1`. Optional `RESULT_DIR` overrides `reference/tla-baseline/`; `JAVA_BIN`, `TLA2TOOLS_JAR`, and `COMMUNITY_MODULES_JAR` override the tool paths. The runner exits `2` before model checking when Java or either jar is missing.

The script records Java and jar checksums, the worker count, the exact command, `tlc.log`, TLC state metadata, and the exit status. It uses the pinned `MCetcdraft.cfg` unchanged and the upstream options `-lncheck final -fpmem 0.9`. It never provisions tools itself. The approximately 9.6 GiB state/checkpoint directory remains ignored and preserved only in the execution environment.
