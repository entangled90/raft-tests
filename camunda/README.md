# Camunda zeebe-atomix-cluster — echo service benchmark

Benchmarks [zeebe-atomix-cluster](https://github.com/camunda/camunda/tree/main/zeebe/atomix/cluster),
the Raft implementation behind Zeebe/Camunda 8, using an echo service built
directly on `RaftPartition` + `ZeebeLogAppender`. A client message is appended
to the replicated log, committed by the quorum, and echoed straight back, so a
round trip measures a full consensus round trip.

The AWS harness (terraform, topology, instance types, `.env` setup) is shared
across raft implementations and documented in the
[root README](../README.md) — this file only covers what's specific to this
product.

## Benchmark on EC2

Prerequisites: the shared fleet deployed from the repo root (`make deploy &&
make env`), and `make build` run locally — see [Development](#development).

```sh
make build      # build the node and loadgen, collect libs/ -- see Development
make provision  # one-time per fleet: install a JDK (the AMI ships none)
make push       # scp libs/ to all instances
make start      # one CamundaNode per node; membership is static
make client     # open loop at the default 100k msg/s
make logs       # tail the first node's std.log
make stop       # kill the nodes
```

`provision` installs the JDK over ssh rather than through `deploy/main.tf`'s
`user_data`, because changing `user_data` forces instance replacement and would
destroy a running fleet. It needs re-running whenever the fleet is recreated.

Config comes from the shared `../.env` (see root `.env.example`). Ten of the
`make client` flags (`MODE`, `RATE`, `THREADS`, `BURST`, `MAX_INFLIGHT`,
`WARMUP`, `MEASURE`, `DRAIN_TIMEOUT`, `PACE`, `HDR_OUT`) are named and behave
identically across all products in this repo and are documented once in the
root README's [Load modes](../README.md#load-modes); the table in
[Development](#make-flag-reference) below covers only what's specific to
camunda.

```sh
make client RATE=50000             # open loop at a specific rate
make client MODE=closed            # 100 outstanding requests instead
make client MODE=closed THREADS=32 # override
```

### Ports

Each node uses two TCP ports:

- **Cluster port** (default `26502`): AtomixCluster membership (SWIM) and
  Raft consensus RPCs, over Netty.
- **Client port** (default `8080`): the binary echo endpoint (see
  [Protocol](#protocol)). `ECHO` frames are appended to the Raft log and
  echoed back on commit; `HEALTH` frames return the node's role and the
  leader's client address.

Both are covered by the security-group rule that already permits all protocols
and ports between members of the group.

### Protocol

A length-prefixed binary frame over TCP, mirroring Aeron's echo model:

```
[frameLength:4][correlationId:8][payload:frameLength-8]   (big-endian)
```

- correlation id `>= 0`: echo request (client→server) / echo response
  (server→client, same id and payload echoed back on commit)
- `-1` (`NOT_LEADER`): server→client redirect; payload is the leader's
  `host:port`
- `-2` (`HEALTH`): health probe; response payload is `"<ROLE> <leaderHost:port>"`

The correlation id travels in the frame header (not the payload), so the client
holds each request's send timestamp client-side and matches replies by id —
no timestamp needs to be echoed. Both sides set `TCP_NODELAY`; without it,
Nagle + delayed-ACK adds ~40 ms to every small round trip.

### Load generator behaviour

`src/main/java/io/raftbench/camunda/Loadgen.java` is a binary TCP client modeled
on the Aeron load generator: a **single pipelined connection** to the leader, a
reader thread that matches replies to requests by correlation id, and a send
loop that keeps N requests outstanding (closed) or emits on a fixed schedule
(open). This is the same shape as Aeron's single-session client, rather than
one-connection-per-request.

**Leader discovery**: on connect the client sends a `HEALTH` probe; the node
replies with its role and the leader's client address, and the client reconnects
to the leader. A `NOT_LEADER` reply or a dropped connection mid-run triggers
re-discovery.

Reports once a second:
`Sending Request to Camunda Raft (<leader>) at qps=<X> latency=<Y>`, where
latency is the mean round trip in microseconds over that second (a rolling
window, not a cumulative average).

## Development

### Server code

`src/main/java/io/raftbench/camunda/CamundaNode.java` boots a complete
single-process node:

1. **`AtomixCluster`** — cluster membership (SWIM gossip) and Netty messaging,
   configured with static bootstrap peers.
2. **`RaftPartition`** — the Raft consensus layer, bootstrapped with all
   members as `ACTIVE` voters. Wraps a `RaftPartitionServer` which handles
   storage, protocol, and election configuration internally.
3. **`EchoServer`** — the binary TCP endpoint. Each connection is full-duplex:
   a reader loop appends incoming frames without waiting for commits (so one
   connection pipelines many outstanding requests), and a separate writer
   thread performs all socket writes. Commit callbacks run on the Raft thread
   and only enqueue to the connection's outgoing queue, so the Raft thread
   never blocks on socket I/O.

A `NoopSnapshotStore` is passed to the partition — the benchmark never
triggers snapshots (the log is small and never compacted).

### Do we provide the ASQN? No — it's opted out

`ZeebeLogAppender.appendEntry` takes `lowestPosition`/`highestPosition`, which
feed the journal's **ASQN** (application sequence number). This is easy to
conflate with the Raft log index, but they are different:

- The **Raft log index** is the consensus sequence number. The leader computes
  it on the Raft thread (`getNextIndex()`); it is always enforced.
- The **ASQN** is a Zeebe-specific application position used for binary-search
  lookup of records in the log stream. It is *not* the Raft index.

The journal's monotonicity check (`SegmentWriter.verifyAsqnIsIncreasing`)
skips entries whose ASQN equals `SegmentedJournal.ASQN_IGNORE` (`-1`), and the
leader's append path passes `lowestPosition` straight through. So this benchmark
passes `-1` for both positions and opts out entirely — a benchmark echo does not
need position-based seeks. `appendEntry` dispatches onto the single Raft thread
via `getThreadContext().execute()`, which serializes appends correctly on its
own, so no client-side position ordering is required.

### Non-obvious requirements

1. **JVM module flags.** The Zeebe journal reflects into `java.io` for file
   descriptor lookup (native fs). Without
   `--add-opens java.base/java.io=ALL-UNNAMED` it falls back to a slower path
   with a warning. Full set used by the Makefile:
   `--add-opens java.base/java.io=ALL-UNNAMED
   --add-opens java.base/java.util.zip=ALL-UNNAMED
   --add-opens java.base/jdk.internal.misc=ALL-UNNAMED`.

2. **`EntryValidator` must be set.** `RaftPartitionConfig` defaults it to null,
   and `LeaderRole.safeAppendEntry` calls it on every append — a null validator
   crashes the leader with an NPE and forces it to step down. The node sets a
   `NoopEntryValidator`.

3. **`StorageConfig` must be set.** `RaftPartitionConfig` defaults it to null,
   and `RaftPartitionServer.createRaftStorage` dereferences it at startup. The
   node sets a default `RaftStorageConfig`.

4. **`TCP_NODELAY` on both sides.** Small echo frames over a naive TCP socket
   incur Nagle + delayed-ACK stalls (~40 ms per round trip). Both the server
   (on accepted sockets) and the client set `TCP_NODELAY`.

### Storage is on the commit critical path (unlike Aeron)

Both systems put their durable-log write on the measured round-trip path; they
differ in defaults and magnitude, not in coupled-vs-decoupled. Zeebe appends to
segmented journal files *before* a quorum is reached, so commit latency includes
the file write. Aeron's archive records the log on the same path too — enabling
its fsync (`aeron.archive.file.sync.level=2`) slows its round-trip ~10× (see
[aeron/README.md](../aeron/README.md)).

The single biggest lever, though, is **whether the leader fsyncs on the commit
path**, controlled by `--flusher`. When the leader advances the commit index it
calls `RaftLog.flush()` synchronously on the Raft thread
(`RaftContext.setCommitIndex`), which delegates to the configured
`RaftLogFlusher`:

| `--flusher` | Class | fsync on commit path? | client mean (virtiofs) | throughput |
|---|---|---|---|---|
| `direct` (library default) | `DirectFlusher` | **yes** — `MappedByteBuffer.force()` every commit, on the Raft thread | ~8,547 µs | ~467 msg/s |
| `delayed` | `DelayedFlusher` | no — batches fsync async after `--flush-delay-ms` | ~1,861 µs | ~2,130 msg/s |
| `noop` | `NoopFlusher` | no — `flush()` is a no-op | ~1,417 µs | ~2,797 msg/s |

(Measured on a local 3-node cluster, 1 CPU per replica, closed loop, 4
outstanding, 64 B payload, journal on the container's virtiofs.)

The default is **`direct`**, *not* `DelayedFlusher` — in 8.10.15
`RaftStorageConfig.DEFAULT_FLUSHER_FACTORY` is `RaftLogFlusher.Factory::direct`.
So out of the box Camunda pays a synchronous fsync per commit that Aeron
(`aeron.archive.file.sync.level=0`) and braft (`-raft_sync=false`) do not. That
fsync, not the raw file write, is what made the first Camunda numbers look
~20× slower than Aeron: flipping to `noop` on the *same* storage recovers ~6×
(8,547 → 1,417 µs).

**To compare fairly against this repo's no-fsync baseline, run Camunda with
`--flusher noop`** (e.g. `make start FLUSHER=noop`). The residual gap to Aeron
after that (~3.8×) is the inherent architectural difference — TCP/Netty vs UDP,
batching, thread model — not fsync.

**For the durable-write comparison, match fsync on both sides:**

| Durable config | client mean (virtiofs) | throughput |
|---|---|---|
| Aeron `SYNC_LEVEL=2` | ~4,000 µs | ~1,000 msg/s |
| Camunda `direct` (default) | ~8,547 µs | ~467 msg/s |

With fsync on both, Aeron is ~2.1× faster — far smaller than the ~20× the
mismatched defaults (Camunda fsync vs Aeron no-fsync) suggested. Both durable
numbers are inflated by virtiofs's slow fsync; on local NVMe both drop
substantially.

Storage still matters once fsync is off the path, but far less: with `noop`
the journal on virtiofs (~1,417 µs) is essentially the same as on tmpfs
(~1,432 µs), because the page-cache write is cheap either way. On EC2, still
prefer instance storage (local NVMe) over a networked filesystem, and set
`--segment-size-mb` / `--free-disk-space-mb` to match the instance.

### Building

```sh
make build          # or: ./gradlew build
```

Requires a JDK 25 toolchain (pinned in `build.gradle`). Gradle 9.2+ is
required — earlier versions do not support Java 25 class files. `build` also
collects every runtime jar into `libs/`, which is what gets pushed. Nodes and
client receive the same directory, so no remote host needs Maven Central
access.

The Camunda dependencies are pinned to `8.10.15` (see `build.gradle`).

### Running locally

Three nodes on one host work unmodified. From the `camunda/` directory:

```sh
OPENS="--add-opens java.base/java.io=ALL-UNNAMED --add-opens java.base/java.util.zip=ALL-UNNAMED --add-opens java.base/jdk.internal.misc=ALL-UNNAMED"
CLUSTER_PEERS='localhost:26502,localhost:26503,localhost:26504'
CLIENT_PEERS='localhost:8080,localhost:8081,localhost:8082'
for i in 0 1 2; do
  java -cp 'libs/*' $OPENS \
    io.raftbench.camunda.CamundaNode \
    --member-id $i --cluster-port $((26502 + i)) --client-port $((8080 + i)) \
    --peers "$CLUSTER_PEERS" --client-peers "$CLIENT_PEERS" \
    --data-dir /tmp/camunda-raft/node$i > /tmp/camunda-raft/node$i.log 2>&1 &
done
```

Each log should report `Raft partition bootstrapped` and a role change to
`LEADER` or `FOLLOWER`. Then:

```sh
java -cp 'libs/*' io.raftbench.camunda.Loadgen \
  --peers "$CLIENT_PEERS" \
  --mode closed --thread_num 4 --warmup 3 --measure 5
```

Local 3-node runs are a functional smoke test only — all three nodes plus the
client compete for the same cores, so latencies are far higher than on
dedicated hardware.

### `make` flag reference

Every flag this harness's Makefile exposes that's specific to camunda. Ten
more — `MODE`, `RATE`, `THREADS`, `BURST`, `MAX_INFLIGHT`, `WARMUP`,
`MEASURE`, `DRAIN_TIMEOUT`, `PACE`, `HDR_OUT` — are shared verbatim across
all products and documented once in the root README's
[Load modes](../README.md#load-modes).

| Flag | Target | Default | Effect |
|---|---|---|---|
| `CLUSTER_PORT` | `start` | `26502` | AtomixCluster membership + Raft RPC port |
| `CLIENT_PORT` | `start`, `client` | `8080` | Binary echo endpoint port |
| `VALUE_SIZE` | `client` | `64` | loadgen `--value_size`; payload bytes |
| `LOG_EACH_REQUEST` | `client` | `false` | set to `true` to pass `--log_each_request` |
| `JVM_OPTS` | `start` | `-Xms1G -Xmx1G -XX:+AlwaysPreTouch` | node heap |
| `ELECTION_TIMEOUT_MS` | `start` | `2500` | Raft election timeout (matches library default) |
| `HEARTBEAT_INTERVAL_MS` | `start` | `250` | Raft heartbeat interval (matches library default) |
| `FLUSHER` | `start` | `direct` | journal flusher: `direct` (fsync every commit), `noop` (no fsync — matches repo baseline), `delayed` (async batched fsync) |
| `FLUSH_DELAY_MS` | `start` | `5` | flush delay when `FLUSHER=delayed` |
| `SEGMENT_SIZE_MB` | `start` | `32` | journal segment size |
| `FREE_DISK_SPACE_MB` | `start` | `1024` | min free disk space the journal requires |
