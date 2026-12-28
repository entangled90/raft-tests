# Network and runtime smoke layer

Status: **implemented on `vibe/raft-network-28ea62`**. This layer uses the asynchronous `Node` driver from PR #31; it does not add a second actor or change the caller-driven `RawNode` API. It stays in the existing `raft` package under D3, with `raft/transport.blood` and `raft/runtime.blood` in namespace `raft` and the production wiring root in namespace `raft.network_oracle`.

## Files and entry points

- `raft/transport.blood` — proto2 framing, incremental decoding, directed in-memory channels, the `Network` trait, and loopback-only TCP adapters.
- `raft/runtime.blood` — `poll_node`, which drains incoming messages, obtains a Ready, persists through `Node.persist`, forwards Ready messages through `Network.send`, and calls `Node.advance`.
- `raft/network_oracle.blood` — production `raft.network_oracle.main` with `memory` and `tcp` scenarios. Each scenario starts three real Node drivers, campaigns node 1, proposes `foo`, and requires all three nodes to observe the committed entry (`seen=7`).
- `raft/transport_tests.blood` — seven framing and loopback socket tests.
- `raft/network_oracle_tests.blood` — deterministic memory coverage and a native three-node TCP test.
- `scripts/oracle/check-network.sh` — builds the production binary and runs two memory and two bounded TCP smoke runs.

Run the scenarios with:

```sh
blood --db .blood run raft.network_oracle.main -- memory
timeout 60s blood --db .blood run raft.network_oracle.main -- tcp
bash scripts/oracle/check-network.sh
```

The memory scenario is repeatable with fixed seed `5489` and sorted peer IDs. Its canonical output is:

```text
leader=1 term=1 election_rounds=2 replication_rounds=2 seen=7
```

TCP uses real sockets and real task scheduling, so election and replication round counts are timing-dependent. The smoke test asserts leader 1, term 1, and `seen=7`, not identical round counts across runs.

## Framing and validation

Each TCP connection carries exactly one message: a four-byte unsigned big-endian payload length followed by the existing proto2 `raft.raftpb.Message.encode` payload. The maximum payload is **4,194,304 bytes** (`MAX_FRAME_BYTES`). `FrameDecoder` accepts fragmented and coalesced input and retains incomplete trailing input for the next call.

Validation rejects empty and oversized payloads, truncated headers and payloads, trailing bytes, multiple messages on a connection, missing message types, and malformed protobuf. `read_frame` and `write_frame` are the blocking socket boundary; the consensus core remains I/O-free. `TcpNetwork.send` only queues outgoing messages. Separate sender fibers perform socket writes, and listener fibers accept, decode, and deliver incoming messages to directed channels.

The TCP helpers accept a port, never an address, and use `std.sys.SocketAddr.localhost`; listeners in the smoke scenario bind ephemeral `127.0.0.1:0` ports. No public listener, tunnel, relay, or external address is created.

## Scope and limitations

This is a deterministic test transport and a trusted-loopback smoke adapter, not a production network stack.

- TCP is **connection-per-message**. There is no persistent connection pool, TLS, authentication, reconnect/backoff policy, or production backpressure policy.
- An accepted client is switched back to blocking mode for `read_frame`. A trusted client that connects but never completes a frame can stall its listener fiber and delay cancellation; the smoke scenario only uses well-behaved loopback clients. This is not suitable for untrusted peers.
- The scenario uses `MemoryStorage` and observes committed entries from Ready. It does not provide disk persistence, snapshot transport, a state-machine application, or a production ready-loop implementation.
- The in-memory scenario proves repeatability for identical inputs, storage, message order, and seeds. Real TCP timing and arbitrary caller schedules are outside that determinism proof.
- Asynchronous `Node` is reused as implemented in PR #31. No asynchronous `RawNode` replacement or implicit additional runtime is introduced.

## Verification

Focused checks:

```text
blood --db .blood test raft/transport_tests.blood --engine native --timeout 60
blood --db .blood test raft/network_oracle_tests.blood --engine vm -k memory --timeout 60
blood --db .blood test raft/network_oracle_tests.blood --engine native -k TCP --timeout 60
blood --db .blood check raft/transport.blood raft/runtime.blood raft/network_oracle.blood raft/transport_tests.blood raft/network_oracle_tests.blood
blood --db .blood lint raft/transport.blood raft/runtime.blood raft/network_oracle.blood raft/transport_tests.blood raft/network_oracle_tests.blood
```

The default engine selection runs both network oracle tests together; explicitly selecting VM refuses the host-socket test, and explicitly selecting native refuses the deterministic-fiber memory test. Final workspace test, check, lint, build, smoke, and diff-audit results are recorded in the PR.
