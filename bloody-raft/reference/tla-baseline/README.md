# TLC baseline partial result

**Status: stopped incomplete by maintainer request. This is not a passing or exhaustive baseline.**

Command:

```sh
TLC_WORKERS=4 bash scripts/tla/run-baseline.sh
```

The run used the unchanged pinned `MCetcdraft.tla` and `MCetcdraft.cfg`, TLA+ Tools `v1.8.0`, and CommunityModules `202612160103`. Jar hashes and the exact command are recorded in [environment.txt](environment.txt).

Last progress record, at `2026-12-23 15:22:07`:

| Metric | Value |
| --- | ---: |
| Depth | 16 |
| States generated | 439,118,268 |
| Distinct states found | 80,404,246 |
| States left on queue | 57,224,076 |

No TLC error or invariant violation was reported before termination. The process was intentionally stopped with SIGTERM and recorded exit status `143` in [exit-status.txt](exit-status.txt). Because the queue was not empty, the total reachable-state count and completion time remain unknown.

Files:

- [environment.txt](environment.txt) — Java version, worker count, jar hashes, and exact command.
- [tlc.log](tlc.log) — TLC output through the final progress record.
- [driver.log](driver.log) — reference verification and driver output.
- [exit-status.txt](exit-status.txt) — intentional termination status `143`.

The approximately 9.6 GiB of TLC state and checkpoint data remains in ignored `reference/tla-baseline/states/` in the execution environment. It is preserved locally but intentionally not committed or uploaded.
