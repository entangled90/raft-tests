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
make client RATE=50000            # open loop at a specific rate
make client MODE=closed           # 100 outstanding requests instead
make client MODE=closed THREADS=32 # override
```

### Ports

Each node uses two ports:

- **Cluster port** (default `26502`): AtomixCluster membership (SWIM) and
  Raft consensus RPCs, over TCP via Netty.
- **HTTP port** (default `8080`): client-facing echo endpoint. `POST /echo`
  appends the request body to the Raft log and responds once committed.
  `GET /health` returns the node's current role.

Both need no security-group changes: the rule that permits all protocols and
ports between members of the group already covers both node↔node and
client↔node traffic.

### Load generator behaviour

`src/main/java/io/raftbench/camunda/Loadgen.java` is a small HTTP client using
the JDK's `HttpClient` with virtual threads (Java 25). HTTP binds each reply
to its request, so the send timestamp is held in the task that issued the
request — no server-side echo plumbing needed.

**Leader tracking**: each sending thread starts with the first peer, and on a
503 ("not leader") response cycles to the next peer until one accepts the
write. Once a thread finds the leader it stays on it; only a failure or 503
moves it to the next peer.

Reports once a second:
`Sending Request to Camunda Raft (<peers>) at qps=<X> latency=<Y>`, where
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
3. **HTTP server** — JDK built-in `HttpServer` on virtual threads. `POST
   /echo` reads the request body, appends it to the Raft log via
   `ZeebeLogAppender`, and responds once the `AppendListener.onCommit`
   callback fires.

Appends are serialized through a single-threaded executor so that application
positions (the `lowestPosition`/`highestPosition` passed to `appendEntry`)
are allocated in the same order as writes. The Zeebe journal requires
strictly monotonically increasing positions; concurrent allocation from
multiple HTTP threads would allocate positions out of order and fail with
`InvalidAsqn`.

A `NoopSnapshotStore` is passed to the partition — the benchmark never
triggers snapshots (the log is small and never compacted).

### Non-obvious requirements

1. **JVM module flags.** The Zeebe journal reflects into `java.io` for file
   descriptor lookup (native fs). Without
   `--add-opens java.base/java.io=ALL-UNNAMED` it falls back to a slower
   path with a warning. The full set used by the Makefile:
   `--add-opens java.base/java.io=ALL-UNNAMED
   --add-opens java.base/java.util.zip=ALL-UNNAMED
   --add-opens java.base/jdk.internal.misc=ALL-UNNAMED`.

2. **EntryValidator must be set.** `RaftPartitionConfig`'s default
   `EntryValidator` is null, and `LeaderRole.safeAppendEntry` calls it on
   every append — a null validator crashes the leader with an NPE and forces
   it to step down. The node sets a `NoopEntryValidator`.

3. **StorageConfig must be set.** `RaftPartitionConfig`'s default
   `StorageConfig` is null, and `RaftPartitionServer.createRaftStorage`
   dereferences it during startup — a null config fails with an NPE. The
   node sets a default `RaftStorageConfig`.

4. **Application positions must be monotonic.** The `lowestPosition` /
   `highestPosition` arguments to `ZeebeLogAppender.appendEntry` are
   application-level sequence numbers that the journal requires to be
   strictly increasing. The node reads the last entry from the log on
   startup to find the highest position used so far, then allocates new
   positions from a single-threaded executor to preserve ordering.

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
for i in 0 1 2; do
  java -cp 'libs/*' $OPENS \
    io.raftbench.camunda.CamundaNode \
    --member-id $i --cluster-port $((26502 + i)) --http-port $((8080 + i)) \
    --peers 'localhost:26502,localhost:26503,localhost:26504' \
    --data-dir /tmp/camunda-raft/node$i > /tmp/camunda-raft/node$i.log 2>&1 &
done
```

Each log should report `Raft partition bootstrapped` and a role change to
`LEADER` or `FOLLOWER`. Then:

```sh
java -cp 'libs/*' io.raftbench.camunda.Loadgen \
  --peers 'localhost:8080,localhost:8081,localhost:8082' \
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
| `HTTP_PORT` | `start`, `client` | `8080` | Client-facing HTTP port |
| `VALUE_SIZE` | `client` | `64` | loadgen `--value_size`; payload bytes |
| `LOG_EACH_REQUEST` | `client` | `false` | set to `true` to pass `--log_each_request` |
| `JVM_OPTS` | `start` | `-Xms1G -Xmx1G -XX:+AlwaysPreTouch` | node heap |
| `ELECTION_TIMEOUT_MS` | `start` | `2500` | Raft election timeout (matches library default) |
| `HEARTBEAT_INTERVAL_MS` | `start` | `250` | Raft heartbeat interval (matches library default) |
