package io.raftbench.camunda;

import io.atomix.raft.zeebe.ZeebeLogAppender;
import io.camunda.zeebe.journal.file.SegmentedJournal;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.ByteBuffer;
import java.util.Optional;
import java.util.concurrent.BlockingQueue;
import java.util.concurrent.LinkedBlockingQueue;

/**
 * Binary TCP echo server, mirroring Aeron's echo service: a client frame carries
 * a correlation id and payload; the leader appends the payload to the Raft log and
 * echoes the frame back once committed. Followers answer with a NOT_LEADER redirect
 * carrying the leader's client address.
 *
 * <p>Each connection is full-duplex: a reader loop appends incoming frames without
 * waiting for commits (so a single connection pipelines many outstanding requests,
 * like an Aeron session), and a separate writer thread performs all socket writes.
 * Commit callbacks run on the Raft thread and only enqueue to the connection's
 * outgoing queue, so the Raft thread never blocks on socket I/O.
 */
public final class EchoServer implements AutoCloseable {

    private static final long ASQN_IGNORE = SegmentedJournal.ASQN_IGNORE;
    private static final Protocol.Frame POISON = new Protocol.Frame(Long.MIN_VALUE, new byte[0]);

    /** Supplies the node state the server needs, owned by CamundaNode. */
    public interface Handler {
        boolean isLeader();

        /** Client address ({@code host:port}) of the current leader, or null if unknown. */
        String leaderClientAddress();

        Optional<ZeebeLogAppender> appender();

        String role();
    }

    private final String host;
    private final int port;
    private final Handler handler;
    private volatile boolean running = true;
    private ServerSocket serverSocket;
    private Thread acceptThread;

    public EchoServer(final String host, final int port, final Handler handler) {
        this.host = host;
        this.port = port;
        this.handler = handler;
    }

    public void start() throws IOException {
        serverSocket = new ServerSocket();
        serverSocket.bind(new InetSocketAddress(host, port));
        acceptThread = Thread.ofVirtual().name("echo-accept").start(this::acceptLoop);
    }

    public int port() {
        return serverSocket.getLocalPort();
    }

    private void acceptLoop() {
        while (running) {
            try {
                final Socket socket = serverSocket.accept();
                try {
                    // Disable Nagle: small echo frames must go out immediately,
                    // otherwise Nagle + delayed-ACK adds ~40ms per round trip.
                    socket.setTcpNoDelay(true);
                } catch (final java.net.SocketException e) {
                    // ignore; fall back to default
                }
                Thread.ofVirtual().start(() -> handleConnection(socket));
            } catch (final IOException e) {
                if (running) {
                    System.err.println("accept failed: " + e);
                }
            }
        }
    }

    private void handleConnection(final Socket socket) {
        final BlockingQueue<Protocol.Frame> outgoing = new LinkedBlockingQueue<>();
        final ConnectionState state = new ConnectionState(socket, outgoing);
        final Thread writer =
            Thread.ofVirtual().name("echo-writer").start(() -> writerLoop(state));
        try (socket;
            DataInputStream in = new DataInputStream(socket.getInputStream())) {
            while (running && state.open) {
                final Protocol.Frame frame = Protocol.readFrame(in);
                if (frame == null) {
                    break;
                }
                handleFrame(frame, state);
            }
        } catch (final IOException e) {
            // client disconnected or socket error; fall through to close
        } finally {
            state.open = false;
            outgoing.offer(POISON);
            try {
                writer.join(2000);
            } catch (final InterruptedException e) {
                Thread.currentThread().interrupt();
            }
        }
    }

    private void handleFrame(final Protocol.Frame frame, final ConnectionState state) {
        if (frame.correlationId() == Protocol.HEALTH) {
            final String leader = handler.leaderClientAddress();
            final String payload = handler.role() + " " + (leader != null ? leader : "unknown");
            state.enqueue(new Protocol.Frame(Protocol.HEALTH, payload.getBytes()));
            return;
        }

        if (!handler.isLeader()) {
            state.enqueue(redirectFrame());
            return;
        }

        final Optional<ZeebeLogAppender> appender = handler.appender();
        if (appender.isEmpty()) {
            state.enqueue(redirectFrame());
            return;
        }

        final long correlationId = frame.correlationId();
        final byte[] payload = frame.payload();
        appender
            .get()
            .appendEntry(
                ASQN_IGNORE,
                ASQN_IGNORE,
                ByteBuffer.wrap(payload),
                new ZeebeLogAppender.AppendListener() {
                    @Override
                    public void onCommit(final long index, final long highestPosition) {
                        state.enqueue(new Protocol.Frame(correlationId, payload));
                    }

                    @Override
                    public void onCommitError(final long index, final Throwable error) {
                        state.enqueue(redirectFrame());
                    }

                    @Override
                    public void onWriteError(final Throwable error) {
                        state.enqueue(redirectFrame());
                    }
                });
        // Do not block here: the reader loop keeps reading so the connection pipelines.
    }

    private Protocol.Frame redirectFrame() {
        final String leader = handler.leaderClientAddress();
        final byte[] payload =
            leader != null ? leader.getBytes() : "unknown".getBytes();
        return new Protocol.Frame(Protocol.NOT_LEADER, payload);
    }

    private void writerLoop(final ConnectionState state) {
        try (DataOutputStream out = new DataOutputStream(state.socket.getOutputStream())) {
            while (true) {
                final Protocol.Frame frame = state.outgoing.take();
                if (frame == POISON) {
                    return;
                }
                Protocol.writeFrame(out, frame.correlationId(), frame.payload());
            }
        } catch (final IOException e) {
            // socket closed; reader side will clean up
        } catch (final InterruptedException e) {
            Thread.currentThread().interrupt();
        } finally {
            state.open = false;
        }
    }

    @Override
    public void close() {
        running = false;
        try {
            if (serverSocket != null) {
                serverSocket.close();
            }
        } catch (final IOException e) {
            // ignore
        }
    }

    /** Per-connection state shared between the reader thread, writer thread, and Raft-thread commit callbacks. */
    private static final class ConnectionState {
        final Socket socket;
        final BlockingQueue<Protocol.Frame> outgoing;
        volatile boolean open = true;

        ConnectionState(final Socket socket, final BlockingQueue<Protocol.Frame> outgoing) {
            this.socket = socket;
            this.outgoing = outgoing;
        }

        void enqueue(final Protocol.Frame frame) {
            if (open) {
                outgoing.offer(frame);
            }
        }
    }
}
