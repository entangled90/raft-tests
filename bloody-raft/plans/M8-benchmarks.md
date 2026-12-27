# M8 performance checks

## Status

This is an initial **RawNode performance smoke test and profile**, not the complete M8 benchmark suite. It compares pinned Go `v3.7.0` with Blood `0.0.19` and the integrated `0.0.22` toolchain on the same host using equivalent caller-driven workloads. No production optimization has been made from these results.

## Workload and environment

Each implementation constructs a `RawNode` with `MemoryStorage`, campaigns, stabilizes, then repeatedly proposes `foo` and stabilizes through Ready, entry append, automatic vote/append responses, and Advance. Both use fixed seed `5489` and public caller-driven APIs. The workload excludes asynchronous `Node`, goroutines, network transport, disk sync, and the upstream asynchronous benchmark's artificial 1 ms sleep.

- CPU reported by Go: `INTEL(R) XEON(R) PLATINUM 8581C CPU @ 2.30GHz`
- Architecture: `x86_64` / `linux/amd64`
- Go: `go1.27.4`
- Blood baseline: `0.0.19 (#5e13f0cd, store vintage #c0ae8ad1)` for runs A–C and SIGPROF; current integrated runs use `0.0.22 (#22a8a91f, store vintage #97d9c993)`. Benchmark output marks `-O3`.
- Go command: 5,000 iterations per reported run, seven runs per voter count
- Blood command: nine samples, 100 ms warmup, 200 ms minimum per sample
- Correctness: the Blood helper applies eight proposals through index 9; the Go harness checks that every proposed index is applied

Reproduce the timing comparison with:

```sh
GO_COUNT=7 GO_BENCHTIME=5000x BLOOD_SAMPLES=9 BLOOD_WARMUP_MS=100 BLOOD_MIN_MS=200 \
  bash scripts/bench/check-rawnode.sh
```

## Timing results

Delta is `(Blood - Go) / Go`; negative means lower Blood time. Go values are the seven individual `ns/op` results in each run. Blood reports the median and p95 across its samples. Runs A–C use Blood 0.0.19; run D uses Blood 0.0.22 after PR #29 moved `main`.

### Single voter

| Run | Go values, ns/op | Go median | Blood median | Blood p95 | Delta at median |
| --- | --- | ---: | ---: | ---: | ---: |
| A | 1977, 1884, 1763, 1825, 1729, 1741, 1811 | 1811 | 1647.1 | 1736.3 | **-9.1%** |
| B | 1988, 1866, 1794, 2031, 1833, 1857, 1813 | 1857 | 1786.8 | 1877.9 | **-3.8%** |
| C | 1992, 1826, 1847, 1908, 2005, 1914, 1711 | 1908 | 1589.1 | 1990.7 | **-16.7%** |
| D, Blood 0.0.22 | 2013, 1938, 1678, 1814, 1783, 1774, 1846 | 1814 | 1639.1 | 1683.6 | **-9.6%** |

### Two voters

| Run | Go values, ns/op | Go median | Blood median | Blood p95 | Delta at median |
| --- | --- | ---: | ---: | ---: | ---: |
| A | 2678, 2750, 2833, 2773, 2715, 2844, 2947 | 2773 | 2781.1 | 2886.4 | **+0.3%** |
| B | 3091, 2819, 2789, 3002, 2719, 2772, 2767 | 2789 | 2860.1 | 3113.4 | **+2.5%** |
| C | 2808, 2777, 2715, 2953, 2580, 2565, 2724 | 2724 | 2737.0 | 3000.3 | **+0.5%** |
| D, Blood 0.0.22 | 2718, 2574, 2649, 2623, 2628, 2598, 2741 | 2628 | 2870.7 | 2987.5 | **+9.2%** |

## Matched-iteration allocation comparison

Blood's JSON benchmark report includes `total_iters`, `allocs_per_iter`, `heap_bytes_per_iter`, and `buffer_copies_per_iter`:

```sh
blood --db .blood --json bench -k rawnode --samples 9 --warmup-ms 100 --min-ms 200 \
  raft/rawnode_bench_tests.blood
```

The report used **147,456** single-voter iterations and **73,728** two-voter iterations under both Blood 0.0.19 and 0.0.22, with identical allocation counters. Go was run separately at those exact counts in the disposable reference overlay used by `check-rawnode.sh`:

```sh
go test . -run '^$' -bench 'BenchmarkCompareRawNode/voters=1$' -benchtime=147456x -benchmem -count=1
go test . -run '^$' -bench 'BenchmarkCompareRawNode/voters=2$' -benchtime=73728x -benchmem -count=1
```

| Workload | Iterations | Go B/op | Blood heap B/iter | Blood/Go bytes | Go allocs/op | Blood allocs/iter | Blood buffer copies/iter |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Single voter | 147,456 | 1,430 | 9,770.7 | **6.83×** | 34 | 29.0 | 12.0 |
| Two voters | 73,728 | 2,421 | 17,170.7 | **7.09×** | 56 | 56.0 | 30.0 |

The byte ratios compare reported cumulative allocation throughput, not peak RSS or live heap. Blood's byte average changes slightly with its calibrated iteration count, so the matched counts are necessary; allocation counts were stable across the JSON runs. Go has no corresponding Blood `buffer_copies` counter in this comparison. The roughly 1 GiB peak RSS in the 0.0.19 runner and the 33.9/17.9 MiB runner RSS in the paired 0.0.22 run are not workload memory usage and must not be compared with Go B/op.

## Function and allocation profiles

`raft.rawnode_profile.main` runs the same single-voter proposal/stabilize loop. Its optional iteration argument defaults to 1,000,000; longer runs use a fresh node per one-million-iteration chunk so retained `MemoryStorage` entries do not grow without bound. The default one-million-iteration allocation workload is unchanged. SIGPROF evidence below was collected with Blood 0.0.19; the allocation profile was repeated with Blood 0.0.22 and produced identical totals and leading sites.

Run both profiles sequentially with the pinned Blood source checkout:

```sh
BLOOD_SRC=/path/to/blood bash scripts/bench/profile-rawnode.sh
```

The script verifies the pinned Blood source through `scripts/proto/check-vendor.sh`, builds the shipped `SIGPROF` helper in a temporary directory, and runs function sampling followed by allocation profiling. `SIGPROF_ITERATIONS` and `ALLOC_ITERATIONS` control the two workloads independently. Allocation profiling retains Blood's default six runs plus one warmup.

### SIGPROF function self-time — Blood 0.0.19

`perf` is unavailable in the sandbox. The shipped `libprof.so` fallback works, but provides symbol-level self-time only: no call stacks or source-line attribution, and the kernel clamps its effective sampling rate. The longer sample used:

```sh
"$BLOOD_SRC/tools/prof/build.sh" /tmp/bloody-raft-prof
PROF_DIR=/tmp/bloody-raft-prof blood --db .blood profile raft.rawnode_profile.main \
  --release --sample --sampler=sigprof --runs 1 --warmup 0 --limit 30 -- 10000000
```

It completed with **4,702/4,702 mapped samples** and reported child wall time **18.587 s**:

| Function | Self-time |
| --- | ---: |
| `raft.stabilize_bench` | **20.4%** |
| `raft.is_hard_state_equal` | **10.9%** |
| `[libc.so.6]` | **10.3%** |
| `std.rt.buf_copy_val_aligned` | **4.8%** |
| `std.rt.buf_free_bytes` | **4.3%** |

These are self-time percentages, not inclusive call-tree costs; the remaining time is a long tail. `stabilize_bench` includes inlined Ready/Advance/storage work. Three shorter runs consistently ranked `stabilize_bench`, HardState comparison, and libc/buffer movement at the top, but their individual percentages were noisier.

### Allocation sites — Blood 0.0.19 and 0.0.22

The default one-million-iteration `blood profile --alloc` run reported **29.00M allocations**, **9,347.3 MiB**, and **12.00M buffer copies** (median of six runs plus one warmup). The largest sites were:

| Site | Reported bytes | Share | Operation |
| --- | ---: | ---: | --- |
| `raft/raft.blood:442` | 1,960.8 MiB | 21.0% | Append-response message vector growth in `Raft.send` |
| `raft/rawnode.blood:304` | 1,960.8 MiB | 21.0% | Saved Advance message vector growth in `accept_ready` |
| `raft/rawnode.blood:312` | 1,960.8 MiB | 21.0% | Storage-apply response vector growth in `accept_ready` |
| `raft/rawnode.blood:301` | 495.9 MiB | 5.3% | `msgs_after_append` buffer clone |
| `raft/log.blood:122` | 373.8 MiB | 4.0% | Entry clone during unstable append |
| `raft/raft.blood:459` | 373.8 MiB | 4.0% | Entry vector growth in `append_entry` |
| `raft/rawnode.blood:78` | 373.8 MiB | 4.0% | Proposal entry vector growth |

The first three message-vector sites account for **62.9%** of reported allocation bytes. Together with the explicit message clone, this makes Ready/Advance message ownership the firm allocation hotspot; entry cloning is the next group. These are allocation-site attributions, not proof that removing any particular clone is semantics-preserving.

## Interpretation and limits

- Blood had lower single-voter median time in all four paired runs: **3.8–16.7%** across the 0.0.19 runs and **9.6%** in the 0.0.22 run. The spread across identical commands shows substantial noise; this is not a stable general performance claim.
- Two-voter Blood was **0.3–2.5% slower** in the 0.0.19 runs and **9.2% slower** in the 0.0.22 run. The earlier approximate parity does not establish parity across compiler versions.
- Under both Blood versions, Blood reports fewer allocation operations single-voter (**29 versus 34**) and the same count two-voter (**56 versus 56**), but approximately **6.83× and 7.09×** the reported allocated bytes at matched iteration counts. Byte accounting and object layout differ, so this is a baseline for investigation rather than a direct live-memory comparison.
- Measured candidates for a separate reviewed optimization are Ready/Advance message cloning/vector growth, entry cloning, HardState comparison, and buffer movement. No optimization is included in this slice.
- Go's testing harness and Blood's `Bencher` are different, and timing runs were not interleaved within one process. CPU noise remains visible in the raw values.
- `MemoryStorage` means these numbers say nothing about network, disk, fsync, or asynchronous `Node` performance.
- Election, replication, snapshot, and broader Ready benchmarks remain M8 work.

## Verification

- Focused workload correctness test: **1/1 passed** under Blood 0.0.19 and 0.0.22.
- Final full uncached suite under Blood 0.0.22: **394 picked, 394 executed, 394 passed, 0 failed, 0 skipped, 0 refused**. The 0.0.19 suite also passed 394/394.
- The default SIGPROF/allocation profile commands passed under Blood 0.0.19; the longer SIGPROF command passed with **4,702 mapped samples**. Direct allocation profiling and JSON benchmarks passed again under 0.0.22 with identical counters.
- The source-verifying `scripts/bench/profile-rawnode.sh` wrapper requires the repository's pinned Blood source checkout. A 0.0.22 source checkout was not available locally after PR #29, so no 0.0.22 wrapper pass is claimed; the earlier source refusal was not bypassed.
- Both matched-iteration Go allocation commands passed. Blood JSON counters were identical under 0.0.19 and 0.0.22.
- Blood 0.0.22 `blood --db .blood check`: passed. `blood --db .blood lint`: **0 errors, one pre-existing advice** at `raft/raft_membership_tests.blood:133:37` (`needless_clone`), also reported by PR #29. All thirteen binary targets built, including `raft.rawnode_profile.main`.
- The Go benchmarks run in a disposable copy; the pinned reference remained unchanged at `b867cf13f6bc0dae21204302df97bc2355c3af55`.
