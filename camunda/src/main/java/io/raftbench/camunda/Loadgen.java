package io.raftbench.camunda;

import org.HdrHistogram.Histogram;
import org.HdrHistogram.HistogramLogWriter;
import org.HdrHistogram.Recorder;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.Semaphore;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicBoolean;
import java.util.concurrent.atomic.AtomicLong;
import java.util.concurrent.locks.LockSupport;

/**
 * Load generator for the Camunda zeebe-atomix-cluster echo service.
 *
 * <p>Supports both load models, same as the other products in this repo:
 *
 * <ul>
 *   <li>closed loop: hold --thread_num requests outstanding, so offered load
 *       adapts to how fast the cluster answers
 *   <li>open loop: emit on a fixed schedule at --rate, measuring from the
 *       *scheduled* send time (immune to coordinated omission)
 * </ul>
 *
 * <p>HTTP binds each reply to its request, so the send timestamp is held in
 * the task that issued the request -- no server-side echo plumbing needed.
 *
 * <p>Leadership tracking: starts with the first peer, and on a 503 ("not
 * leader") response cycles to the next peer.
 */
public final class Loadgen {

    private static final long HIGHEST_TRACKABLE_NANOS = TimeUnit.MINUTES.toNanos(1);

    private final Config config;
    private final HttpClient httpClient;
    private final List<URI> peerUris;
    private final Recorder recorder;
    private final Histogram measured;
    private final Histogram scheduleLag;
    private final AtomicLong completed = new AtomicLong();
    private final AtomicLong droppedByRig = new AtomicLong();
    private final AtomicLong errors = new AtomicLong();
    private final AtomicBoolean running = new AtomicBoolean(true);
    private final AtomicLong inFlight = new AtomicLong();

    private final ThreadLocal<Integer> localPeerIndex = ThreadLocal.withInitial(() -> 0);
    private volatile long warmupEndNanos;
    private volatile long measureStartNanos;
    private volatile long measureEndNanos;
    private final Thread[] reporterHolder = new Thread[1];

    private Loadgen(final Config config) {
        this.config = config;
        this.httpClient = HttpClient.newBuilder()
            .connectTimeout(Duration.ofSeconds(5))
            .version(HttpClient.Version.HTTP_1_1)
            .build();
        this.peerUris = new ArrayList<>();
        for (final String peer : config.peers.split(",")) {
            this.peerUris.add(URI.create("http://" + peer.trim() + "/echo"));
        }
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

        final Loadgen loadgen = new Loadgen(c);
        loadgen.run();
    }

    private void run() throws Exception {
        final long startNanos = System.nanoTime();
        warmupEndNanos = startNanos + TimeUnit.SECONDS.toNanos(config.warmupSeconds);
        final long endNanos = warmupEndNanos + TimeUnit.SECONDS.toNanos(config.measureSeconds);

        startReporter();
        Runtime.getRuntime().addShutdownHook(new Thread(() -> running.set(false)));

        System.out.println("connected to " + config.peers);

        if (config.isOpen()) {
            runOpenLoop(startNanos, endNanos);
        } else {
            runClosedLoop(endNanos);
        }

        // Drain
        final long drainDeadline = System.nanoTime() + TimeUnit.SECONDS.toNanos(config.drainTimeoutSeconds);
        while (inFlight.get() > 0 && System.nanoTime() < drainDeadline) {
            Thread.sleep(10);
        }

        running.set(false);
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

    /**
     * Closed loop: N virtual threads, each sending synchronous requests and
     * immediately sending the next one when the reply arrives. This keeps
     * exactly N requests outstanding.
     */
    private void runClosedLoop(final long endNanos) throws InterruptedException {
        final CountDownLatch latch = new CountDownLatch(config.threadNum);
        final byte[] payload = makePayload();

        for (int i = 0; i < config.threadNum; i++) {
            Thread.ofVirtual().start(() -> {
                try {
                    while (running.get() && System.nanoTime() < endNanos) {
                        sendSync(payload, System.nanoTime());
                    }
                } finally {
                    latch.countDown();
                }
            });
        }

        latch.await();
    }

    /**
     * Open loop: a scheduler thread emits requests at the target rate. Each
     * request runs on its own virtual thread. Latency is measured from the
     * *scheduled* send time.
     */
    private void runOpenLoop(final long startNanos, final long endNanos) throws InterruptedException {
        final byte[] payload = makePayload();
        final double intervalNanos = 1_000_000_000.0d / config.rate;
        final Semaphore inflightSem = new Semaphore(config.maxInflight);
        long sequence = 0;
        long nextScheduledNanos = startNanos;

        while (running.get()) {
            final long now = System.nanoTime();
            if (nextScheduledNanos > endNanos) {
                break;
            }

            if (now >= nextScheduledNanos) {
                for (int i = 0; i < config.burst; i++) {
                    if (!inflightSem.tryAcquire()) {
                        droppedByRig.incrementAndGet();
                    } else {
                        scheduleLag.recordValue(
                            Math.max(1, Math.min(System.nanoTime() - nextScheduledNanos, HIGHEST_TRACKABLE_NANOS)));
                        final long scheduledNanos = nextScheduledNanos;
                        Thread.ofVirtual().start(() -> {
                            try {
                                sendSync(payload, scheduledNanos);
                            } finally {
                                inflightSem.release();
                            }
                        });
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

    /**
     * Sends one synchronous HTTP request. On 503 (not leader), cycles to the
     * next peer and retries. Records latency from the given timestamp.
     */
    private void sendSync(final byte[] payload, final long stampNanos) {
        inFlight.incrementAndGet();
        try {
            int attempts = 0;
            final int maxAttempts = peerUris.size() * 2;
            while (running.get() && attempts < maxAttempts) {
                final URI uri = peerUris.get(localPeerIndex.get());
                final HttpRequest request = HttpRequest.newBuilder(uri)
                    .POST(HttpRequest.BodyPublishers.ofByteArray(payload))
                    .timeout(Duration.ofSeconds(30))
                    .build();

                try {
                    final HttpResponse<byte[]> response =
                        httpClient.send(request, HttpResponse.BodyHandlers.ofByteArray());

                    if (response.statusCode() == 200) {
                        final long latencyNanos = System.nanoTime() - stampNanos;
                        completed.incrementAndGet();
                        recorder.recordValue(Math.max(1, Math.min(latencyNanos, HIGHEST_TRACKABLE_NANOS)));
                        if (config.logEachRequest) {
                            System.out.println("<<< latency_us=" + (latencyNanos / 1000));
                        }
                        return;
                    }

                    if (response.statusCode() == 503) {
                        tryNextPeer();
                        attempts++;
                        continue;
                    }

                    errors.incrementAndGet();
                    return;
                } catch (final IOException e) {
                    tryNextPeer();
                    attempts++;
                }
            }
            errors.incrementAndGet();
        } catch (final InterruptedException e) {
            Thread.currentThread().interrupt();
        } finally {
            inFlight.decrementAndGet();
        }
    }

    private void tryNextPeer() {
        localPeerIndex.set((localPeerIndex.get() + 1) % peerUris.size());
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
                    "Sending Request to Camunda Raft (" + config.peers + ") at qps=" + count +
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
        final long dropped = droppedByRig.get();

        System.out.println();
        System.out.println("=== summary ===");
        System.out.println("mode                 " + config.mode);
        System.out.println("peers                " + config.peers);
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
        System.out.println("dropped-by-rig       " + dropped);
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
            writer.outputComment("mode=" + config.mode + " peers=" + config.peers +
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
