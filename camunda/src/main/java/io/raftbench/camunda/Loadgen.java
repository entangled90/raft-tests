package io.raftbench.camunda;

import org.HdrHistogram.Histogram;
import org.HdrHistogram.HistogramLogWriter;
import org.HdrHistogram.Recorder;

import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.EOFException;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.atomic.AtomicLong;
import java.util.concurrent.locks.LockSupport;

/**
 * Load generator for the Camunda zeebe-atomix-cluster echo service, modeled on
 * the Aeron load generator: a single pipelined binary TCP connection to the
 * leader, a reader thread that matches replies to requests by correlation id,
 * and a send loop that keeps N requests outstanding (closed) or emits on a
 * fixed schedule (open).
 *
 * <p>Each reply carries its correlation id in the frame header, so the send (or
 * scheduled) timestamp is held client-side in a map keyed by correlation id --
 * no timestamp needs to travel in the payload.
 *
 * <p>Leader discovery: on connect the client sends a HEALTH probe; the node
 * replies with its role and the leader's client address, and the client
 * reconnects to the leader. A NOT_LEADER reply or a dropped connection triggers
 * re-discovery.
 */
public final class Loadgen {

    private static final long HIGHEST_TRACKABLE_NANOS = TimeUnit.MINUTES.toNanos(1);

    private final Config config;
    private final List<String> clientPeers;
    private final Recorder recorder;
    private final Histogram measured;
    private final Histogram scheduleLag;
    private final AtomicLong completed = new AtomicLong();
    private final AtomicLong droppedByRig = new AtomicLong();
    private final AtomicLong errors = new AtomicLong();
    private final AtomicBoolean running = new AtomicBoolean(true);

    /** correlation id -> send (or scheduled) time in nanos, for in-flight requests. */
    private final Map<Long, Long> sendTimes = new ConcurrentHashMap<>();
    private final AtomicInteger inFlight = new AtomicInteger();
    private final AtomicLong nextCorrelationId = new AtomicLong();

    private volatile Connection connection;
    private volatile String currentPeer;
    private final Object connectLock = new Object();

    private volatile long warmupEndNanos;
    private volatile long measureStartNanos;
    private volatile long measureEndNanos;
    private final Thread[] reporterHolder = new Thread[1];

    private Loadgen(final Config config) {
        this.config = config;
        this.clientPeers = List.of(config.peers.split(","));
        this.currentPeer = clientPeers.get(0);
        this.recorder = new Recorder(1, HIGHEST_TRACKABLE_NANOS, 3);
        this.measured = new Histogram(1, HIGHEST_TRACKABLE_NANOS, 3);
        this.scheduleLag = new Histogram(1, HIGHEST_TRACKABLE_NANOS, 3);
    }

    private static final class Config {
        String peers;
        String mode;
        int threadNum;
        long rate;
        int burst;
        int maxInflight;
        int valueSize;
        long warmupSeconds;
        long measureSeconds;
        long drainTimeoutSeconds;
        boolean paceSpin;
        boolean logEachRequest;
        String hdrOut;

        boolean isOpen() {
            return "open".equals(mode);
        }
    }

    /** One pipelined connection to a node, with its reader thread. */
    private final class Connection {
        final Socket socket;
        final DataInputStream in;
        final DataOutputStream out;
        volatile boolean dead;

        Connection(final Socket socket, final DataInputStream in, final DataOutputStream out) {
            this.socket = socket;
            this.in = in;
            this.out = out;
            Thread.ofVirtual().name("echo-reader").start(this::readerLoop);
        }

        void send(final long correlationId, final byte[] payload) throws IOException {
            Protocol.writeFrame(out, correlationId, payload);
        }

        void markDead() {
            dead = true;
            try {
                socket.close();
            } catch (final IOException e) {
                // ignore
            }
        }

        private void readerLoop() {
            try {
                while (running.get() && !dead) {
                    final Protocol.Frame frame = Protocol.readFrame(in);
                    if (frame == null) {
                        break;
                    }
                    handleResponse(frame);
                }
            } catch (final EOFException e) {
                // clean close by peer
            } catch (final IOException e) {
                // socket error; mark dead so the send loop reconnects
            } finally {
                markDead();
            }
        }

        private void handleResponse(final Protocol.Frame frame) {
            if (frame.correlationId() == Protocol.NOT_LEADER) {
                final String leader = new String(frame.payload(), StandardCharsets.UTF_8);
                currentPeer = leader.isEmpty() || leader.equals("unknown")
                    ? nextPeer(currentPeer) : leader;
                markDead();
                return;
            }
            if (frame.correlationId() == Protocol.HEALTH) {
                return;
            }
            final Long sendTime = sendTimes.remove(frame.correlationId());
            if (sendTime == null) {
                return;
            }
            inFlight.decrementAndGet();
            final long latencyNanos = System.nanoTime() - sendTime;
            completed.incrementAndGet();
            recorder.recordValue(Math.max(1, Math.min(latencyNanos, HIGHEST_TRACKABLE_NANOS)));
            if (config.logEachRequest) {
                System.out.println("<<< id=" + frame.correlationId() + " latency_us=" + (latencyNanos / 1000));
            }
        }
    }

    public static void main(final String[] args) throws Exception {
        final Config c = new Config();
        c.peers = required(args, "--peers");
        c.mode = arg(args, "--mode", "closed");
        c.threadNum = Integer.parseInt(arg(args, "--thread_num", "100"));
        c.rate = Long.parseLong(arg(args, "--rate", "0"));
        c.burst = Integer.parseInt(arg(args, "--burst", "1"));
        c.maxInflight = Integer.parseInt(arg(args, "--max_inflight", "0"));
        c.valueSize = Integer.parseInt(arg(args, "--value_size", "64"));
        c.warmupSeconds = Long.parseLong(arg(args, "--warmup", "10"));
        c.measureSeconds = Long.parseLong(arg(args, "--measure", "30"));
        c.drainTimeoutSeconds = Long.parseLong(arg(args, "--drain_timeout", "10"));
        c.paceSpin = !"park".equals(arg(args, "--pace", "spin"));
        c.logEachRequest = flag(args, "--log_each_request");
        c.hdrOut = arg(args, "--hdr_out", null);

        if (!"open".equals(c.mode) && !"closed".equals(c.mode)) {
            throw new IllegalArgumentException("--mode must be open or closed");
        }
        if (c.isOpen() && c.rate < 1) {
            throw new IllegalArgumentException("--rate is required and must be >= 1 in open mode");
        }
        if (c.isOpen() && c.maxInflight < 1) {
            c.maxInflight = (int) Math.max(1000, c.rate / 10);
        }

        new Loadgen(c).run();
    }

    private void run() throws Exception {
        final long startNanos = System.nanoTime();
        warmupEndNanos = startNanos + TimeUnit.SECONDS.toNanos(config.warmupSeconds);
        final long endNanos = warmupEndNanos + TimeUnit.SECONDS.toNanos(config.measureSeconds);

        startReporter();
        Runtime.getRuntime().addShutdownHook(new Thread(() -> running.set(false)));

        connectToLeader();
        System.out.println("connected to leader at " + currentPeer);

        if (config.isOpen()) {
            runOpenLoop(startNanos, endNanos);
        } else {
            runClosedLoop(endNanos);
        }

        final long drainDeadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(config.drainTimeoutSeconds);
        while (inFlight.get() > 0 && System.nanoTime() < drainDeadline) {
            Thread.sleep(10);
        }

        running.set(false);
        final Connection c = connection;
        if (c != null) {
            c.markDead();
        }
        final Thread reporter = reporterHolder[0];
        if (reporter != null) {
            reporter.interrupt();
            reporter.join(2000);
        }

        if (measureStartNanos > 0) {
            measured.add(recorder.getIntervalHistogram());
        }
        measureEndNanos = System.nanoTime();

        printSummary();
    }

    /** Closed loop: keep --thread_num requests outstanding on the one connection. */
    private void runClosedLoop(final long endNanos) throws Exception {
        final byte[] payload = makePayload();
        while (running.get() && System.nanoTime() < endNanos) {
            if (inFlight.get() >= config.threadNum) {
                Thread.onSpinWait();
                continue;
            }
            final Connection c = ensureConnected();
            final long correlationId = nextCorrelationId.incrementAndGet();
            sendTimes.put(correlationId, System.nanoTime());
            inFlight.incrementAndGet();
            try {
                c.send(correlationId, payload);
            } catch (final IOException e) {
                sendTimes.remove(correlationId);
                inFlight.decrementAndGet();
                c.markDead();
                errors.incrementAndGet();
            }
        }
    }

    /**
     * Open loop: emit on a fixed schedule at --rate, measuring from each
     * request's *scheduled* send time. A request that would exceed
     * --max_inflight is counted as dropped-by-rig rather than delaying the
     * schedule.
     */
    private void runOpenLoop(final long startNanos, final long endNanos) throws Exception {
        final byte[] payload = makePayload();
        final double intervalNanos = 1_000_000_000.0d / config.rate;
        long sequence = 0;
        long nextScheduledNanos = startNanos;

        while (running.get()) {
            final long now = System.nanoTime();
            if (nextScheduledNanos > endNanos) {
                break;
            }
            if (now >= nextScheduledNanos) {
                for (int i = 0; i < config.burst; i++) {
                    if (inFlight.get() >= config.maxInflight) {
                        droppedByRig.incrementAndGet();
                    } else {
                        scheduleLag.recordValue(
                            Math.max(1, Math.min(System.nanoTime() - nextScheduledNanos, HIGHEST_TRACKABLE_NANOS)));
                        final long correlationId = nextCorrelationId.incrementAndGet();
                        sendTimes.put(correlationId, nextScheduledNanos);
                        inFlight.incrementAndGet();
                        try {
                            ensureConnected().send(correlationId, payload);
                        } catch (final IOException e) {
                            sendTimes.remove(correlationId);
                            inFlight.decrementAndGet();
                            errors.incrementAndGet();
                        }
                    }
                    sequence++;
                }
                nextScheduledNanos = startNanos + (long) (sequence * intervalNanos);
                continue;
            }
            if (config.paceSpin) {
                Thread.onSpinWait();
            } else if (nextScheduledNanos - System.nanoTime() > 150_000) {
                LockSupport.parkNanos(50_000);
            } else {
                Thread.onSpinWait();
            }
        }
    }

    /** Returns a live connection to the leader, reconnecting if the current one is dead. */
    private Connection ensureConnected() throws IOException {
        final Connection c = connection;
        if (c != null && !c.dead) {
            return c;
        }
        synchronized (connectLock) {
            if (connection != null && !connection.dead) {
                return connection;
            }
            connectToLeader();
            return connection;
        }
    }

    /**
     * Connects to the current peer and probes with HEALTH to find the leader,
     * following redirects until a leader answers. The probed socket is reused
     * as the connection when the peer is the leader.
     */
    private void connectToLeader() throws IOException {
        synchronized (connectLock) {
            final Connection old = connection;
            if (old != null) {
                old.markDead();
            }
            // Requests in flight on a dead connection will never be answered.
            sendTimes.clear();
            inFlight.set(0);

            final int maxAttempts = clientPeers.size() * 2;
            for (int attempt = 0; attempt < maxAttempts; attempt++) {
                final String peer = currentPeer;
                try {
                    final String[] parts = peer.split(":");
                    final Socket socket = new Socket();
                    socket.connect(new InetSocketAddress(parts[0], Integer.parseInt(parts[1])), 5000);
                    socket.setTcpNoDelay(true);
                    final DataInputStream in = new DataInputStream(socket.getInputStream());
                    final DataOutputStream out = new DataOutputStream(socket.getOutputStream());

                    Protocol.writeFrame(out, Protocol.HEALTH, new byte[0]);
                    final Protocol.Frame response = Protocol.readFrame(in);
                    if (response == null) {
                        socket.close();
                        currentPeer = nextPeer(peer);
                        continue;
                    }
                    // payload = "<ROLE> <leaderHost:port>"
                    final String[] tokens =
                        new String(response.payload(), StandardCharsets.UTF_8).split(" ");
                    final String role = tokens.length > 0 ? tokens[0] : "";
                    final String leaderAddr = tokens.length > 1 ? tokens[1] : "unknown";
                    if ("LEADER".equals(role)) {
                        connection = new Connection(socket, in, out);
                        currentPeer = peer;
                        return;
                    }
                    socket.close();
                    currentPeer = leaderAddr.equals("unknown") ? nextPeer(peer) : leaderAddr;
                } catch (final IOException e) {
                    currentPeer = nextPeer(peer);
                }
            }
            throw new IOException("could not find a leader among " + clientPeers);
        }
    }

    private String nextPeer(final String current) {
        final int index = clientPeers.indexOf(current);
        return clientPeers.get((index + 1) % clientPeers.size());
    }

    private byte[] makePayload() {
        final byte[] payload = new byte[config.valueSize];
        for (int i = 0; i < config.valueSize; i++) {
            payload[i] = (byte) (i & 0xFF);
        }
        return payload;
    }

    private void startReporter() {
        final Thread reporter = new Thread(() -> {
            while (running.get()) {
                try {
                    Thread.sleep(1000);
                } catch (final InterruptedException ignore) {
                    return;
                }
                final Histogram interval = recorder.getIntervalHistogram();
                final long now = System.nanoTime();
                final boolean measuring = measureStartNanos > 0;
                if (measuring) {
                    measured.add(interval);
                } else if (now >= warmupEndNanos) {
                    measureStartNanos = now;
                }
                final long count = interval.getTotalCount();
                final long meanMicros = count > 0 ? (long) (interval.getMean() / 1000) : 0;
                System.out.println(
                    "Sending Request to Camunda Raft (" + currentPeer + ") at qps=" + count +
                    " latency=" + meanMicros + (measuring ? "" : " [warmup]"));
            }
        }, "reporter");
        reporter.setDaemon(true);
        reporterHolder[0] = reporter;
        reporter.start();
    }

    private void printSummary() {
        final double windowSeconds =
            measureStartNanos > 0 ? (measureEndNanos - measureStartNanos) / 1e9d : 0;
        final long count = measured.getTotalCount();
        final double achieved = windowSeconds > 0 ? count / windowSeconds : 0;

        System.out.println();
        System.out.println("=== summary ===");
        System.out.println("mode                 " + config.mode);
        System.out.println("leader               " + currentPeer);
        if (config.isOpen()) {
            System.out.println("offered rate         " + config.rate + " msg/s (burst " + config.burst + ")");
            System.out.println("max inflight         " + config.maxInflight);
        } else {
            System.out.println("outstanding          " + config.threadNum);
        }
        System.out.println("request payload      " + config.valueSize + " bytes");
        System.out.println("measure window       " + String.format("%.1f", windowSeconds) + " s");
        System.out.println("completed            " + count);
        System.out.println("achieved rate        " + String.format("%.0f", achieved) + " msg/s");
        System.out.println("dropped-by-rig       " + droppedByRig.get());
        System.out.println("errors               " + errors.get());
        System.out.println("unanswered           " + inFlight.get());
        System.out.println("latency us   p50      " + measured.getValueAtPercentile(50.0) / 1000);
        System.out.println("             p90      " + measured.getValueAtPercentile(90.0) / 1000);
        System.out.println("             p99      " + measured.getValueAtPercentile(99.0) / 1000);
        System.out.println("             p99.9    " + measured.getValueAtPercentile(99.9) / 1000);
        System.out.println("             p99.99   " + measured.getValueAtPercentile(99.99) / 1000);
        System.out.println("             max      " + measured.getMaxValue() / 1000);
        System.out.println("             mean     " + (long) (measured.getMean() / 1000));

        if (config.isOpen() && scheduleLag.getTotalCount() > 0) {
            System.out.println("schedule lag us       p50 " + scheduleLag.getValueAtPercentile(50.0) / 1000 +
                "  p99 " + scheduleLag.getValueAtPercentile(99.0) / 1000 +
                "  max " + scheduleLag.getMaxValue() / 1000);
        }

        if (!config.isOpen() && count > 0) {
            final double implied = achieved * (measured.getMean() / 1e9d);
            final double ratio = implied / config.threadNum;
            System.out.println("little's law ratio   " + String.format("%.2f", ratio) +
                (Math.abs(ratio - 1.0) > 0.10 ? "   WARNING: >10% off, suspect a rig bug" : ""));
        }

        writeHdrLog();
    }

    private void writeHdrLog() {
        if (config.hdrOut == null) {
            return;
        }
        try (FileOutputStream out = new FileOutputStream(new File(config.hdrOut))) {
            final HistogramLogWriter writer = new HistogramLogWriter(out);
            writer.outputComment("mode=" + config.mode + " leader=" + currentPeer +
                " payload=" + config.valueSize);
            writer.outputLogFormatVersion();
            writer.outputLegend();
            writer.outputIntervalHistogram(measured);
            System.out.println("hdr log              " + config.hdrOut);
        } catch (final IOException e) {
            System.err.println("failed to write " + config.hdrOut + ": " + e);
        }
    }

    private static String required(final String[] args, final String name) {
        final String value = arg(args, name, null);
        if (value == null) {
            throw new IllegalArgumentException(name + " is required");
        }
        return value;
    }

    private static String arg(final String[] args, final String name, final String defaultValue) {
        for (int i = 0; i < args.length - 1; i++) {
            if (name.equals(args[i])) {
                return args[i + 1];
            }
        }
        return defaultValue;
    }

    private static boolean flag(final String[] args, final String name) {
        for (final String arg : args) {
            if (name.equals(arg)) {
                return true;
            }
        }
        return false;
    }
}
