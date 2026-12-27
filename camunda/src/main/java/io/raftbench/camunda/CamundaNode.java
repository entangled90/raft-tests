package io.raftbench.camunda;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import io.atomix.cluster.AtomixCluster;
import io.atomix.cluster.MemberId;
import io.atomix.cluster.Node;
import io.atomix.cluster.discovery.BootstrapDiscoveryProvider;
import io.atomix.primitive.partition.PartitionManagementService;
import io.atomix.primitive.partition.PartitionMetadata;
import io.atomix.raft.RaftServer.Role;
import io.atomix.raft.cluster.RaftMember;
import io.atomix.raft.partition.RaftPartition;
import io.atomix.raft.partition.RaftPartitionConfig;
import io.atomix.raft.partition.RaftStorageConfig;
import io.atomix.raft.partition.impl.RaftPartitionServer;
import io.atomix.raft.zeebe.EntryValidator.NoopEntryValidator;
import io.atomix.raft.zeebe.ZeebeLogAppender;
import io.atomix.utils.net.Address;
import io.camunda.cluster.PartitionId;
import io.camunda.cluster.PhysicalTenantIds;
import io.micrometer.core.instrument.MeterRegistry;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.InetSocketAddress;
import java.nio.ByteBuffer;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.Set;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicLong;
import java.util.concurrent.atomic.AtomicReference;
import java.util.stream.Collectors;

/**
 * A Raft benchmark node using Camunda's zeebe-atomix-cluster.
 *
 * <p>Each node runs:
 * <ul>
 *   <li>An {@link AtomixCluster} for membership and messaging
 *   <li>A {@link RaftPartition} for Raft consensus
 *   <li>An HTTP server for client requests
 * </ul>
 *
 * <p>The benchmark is an echo service: a client POSTs a payload, the leader
 * appends it to the Raft log, and responds once the entry is committed. The
 * round-trip time therefore measures a full consensus round trip.
 */
public final class CamundaNode {

    private final Config config;
    private final MeterRegistry meterRegistry = new SimpleMeterRegistry();
    private final AtomicReference<Role> currentRole = new AtomicReference<>(Role.INACTIVE);
    private final AtomicReference<MemberId> currentLeader = new AtomicReference<>();
    private final AtomicLong nextPosition = new AtomicLong(1);

    private AtomixCluster cluster;
    private RaftPartition partition;
    private RaftPartitionServer partitionServer;
    private HttpServer httpServer;
    private ExecutorService appendExecutor;

    private CamundaNode(final Config config) {
        this.config = config;
    }

    private record Config(
        String memberId,
        String host,
        int clusterPort,
        int httpPort,
        List<String> peers,
        Path dataDir,
        Duration electionTimeout,
        Duration heartbeatInterval) {}

    public static void main(final String[] args) throws Exception {
        final Config config = parseArgs(args);
        final CamundaNode node = new CamundaNode(config);
        node.start();
        node.awaitShutdown();
    }

    private void start() throws Exception {
        Files.createDirectories(config.dataDir());

        appendExecutor = Executors.newSingleThreadExecutor(r -> {
            final Thread t = new Thread(r, "append-serialize");
            t.setDaemon(true);
            return t;
        });

        startCluster();
        startRaftPartition();
        startHttpServer();

        System.out.println("Node " + config.memberId() + " started: role=" + currentRole.get()
            + " leader=" + currentLeader.get());
    }

    private void startCluster() {
        final MemberId memberId = MemberId.from(config.memberId());
        final List<Node> nodes = new ArrayList<>();

        for (int i = 0; i < config.peers().size(); i++) {
            final String[] parts = config.peers().get(i).split(":");
            final String peerHost = parts[0];
            final int peerPort = Integer.parseInt(parts[1]);
            nodes.add(Node.builder()
                .withId(String.valueOf(i))
                .withAddress(Address.from(peerHost, peerPort))
                .build());
        }

        cluster = AtomixCluster.builder(meterRegistry)
            .withMemberId(memberId)
            .withAddress(Address.from(config.host(), config.clusterPort()))
            .withMembershipProvider(BootstrapDiscoveryProvider.builder()
                .withNodes(nodes)
                .build())
            .build();

        cluster.start().join();
        System.out.println("AtomixCluster started for member " + memberId);
    }

    private void startRaftPartition() {
        final Set<MemberId> memberIds = config.peers().stream()
            .map(p -> MemberId.from(String.valueOf(config.peers().indexOf(p))))
            .collect(Collectors.toSet());

        final PartitionId partitionId = new PartitionId(
            PhysicalTenantIds.DEFAULT_PHYSICAL_TENANT_ID, 1);
        final PartitionMetadata metadata = new PartitionMetadata(
            partitionId,
            memberIds,
            Map.of(),
            0,
            null);

        final RaftPartitionConfig partitionConfig = new RaftPartitionConfig();
        partitionConfig.setElectionTimeout(config.electionTimeout());
        partitionConfig.setHeartbeatInterval(config.heartbeatInterval());
        partitionConfig.setStorageConfig(new RaftStorageConfig());
        partitionConfig.setEntryValidator(new NoopEntryValidator());
        partitionConfig.setMaxAppendsPerFollower(16);
        partitionConfig.setMaxAppendBatchSize(1024);

        partition = new RaftPartition(
            metadata,
            partitionConfig,
            config.dataDir().toFile(),
            meterRegistry);

        final PartitionManagementService managementService = new PartitionManagementService() {
            @Override
            public io.atomix.cluster.ClusterMembershipService getMembershipService() {
                return cluster.getMembershipService();
            }

            @Override
            public io.atomix.cluster.messaging.ClusterCommunicationService getMessagingService() {
                return cluster.getCommunicationService();
            }
        };

        final NoopSnapshotStore snapshotStore = new NoopSnapshotStore();

        partition.bootstrap(managementService, snapshotStore)
            .thenAccept(p -> {
                partitionServer = p.getServer();
                partitionServer.addRoleChangeListener(this::onRoleChange);
                partitionServer.getServer().getContext().addLeaderElectionListener(this::onLeaderElected);
                initializePosition();
                System.out.println("Raft partition bootstrapped, role=" + partitionServer.getRole()
                    + " nextPosition=" + nextPosition.get());
            })
            .exceptionally(e -> {
                System.err.println("Failed to bootstrap partition: " + e);
                e.printStackTrace();
                return null;
            })
            .join();
    }

    /**
     * Reads the last entry from the Raft log to find the highest application
     * position used so far, then initializes the position counter above it.
     * The journal requires positions to be strictly monotonically increasing.
     */
    private void initializePosition() {
        long maxPosition = 0;
        try (final io.atomix.raft.storage.log.RaftLogReader reader = partitionServer.openReader()) {
            reader.seekToLast();
            while (reader.hasNext()) {
                final io.atomix.raft.storage.log.IndexedRaftLogEntry entry = reader.next();
                if (entry.isApplicationEntry()) {
                    final var appEntry = entry.getApplicationEntry();
                    maxPosition = Math.max(maxPosition, appEntry.highestPosition());
                }
            }
        } catch (final Exception e) {
            // Log might be empty on first startup; that's fine
        }
        nextPosition.set(maxPosition + 1);
    }

    private void onRoleChange(final Role role, final long term) {
        currentRole.set(role);
        System.out.println("Role changed to " + role + " (term " + term + ")");
    }

    private void onLeaderElected(final RaftMember leader) {
        if (leader != null) {
            currentLeader.set(leader.memberId());
            System.out.println("Leader elected: " + leader.memberId());
        }
    }

    private void startHttpServer() throws IOException {
        httpServer = HttpServer.create(
            new InetSocketAddress(config.host(), config.httpPort()), 0);
        httpServer.createContext("/echo", this::handleEcho);
        httpServer.createContext("/health", this::handleHealth);
        httpServer.setExecutor(Executors.newVirtualThreadPerTaskExecutor());
        httpServer.start();
        System.out.println("HTTP server started on port " + config.httpPort());
    }

    private void handleHealth(final HttpExchange exchange) throws IOException {
        final String response = "{\"role\":\"" + currentRole.get()
            + "\",\"leader\":\"" + currentLeader.get() + "\"}";
        exchange.getResponseHeaders().set("Content-Type", "application/json");
        exchange.sendResponseHeaders(200, response.length());
        try (OutputStream os = exchange.getResponseBody()) {
            os.write(response.getBytes());
        }
    }

    private void handleEcho(final HttpExchange exchange) throws IOException {
        if (!exchange.getRequestMethod().equals("POST")) {
            exchange.sendResponseHeaders(405, -1);
            exchange.close();
            return;
        }

        if (currentRole.get() != Role.LEADER) {
            final MemberId leader = currentLeader.get();
            final String leaderHint = leader != null ? leader.id() : "unknown";
            respond(exchange, 503, "not leader, try member " + leaderHint);
            return;
        }

        final Optional<ZeebeLogAppender> appender = partitionServer.getAppender();
        if (appender.isEmpty()) {
            respond(exchange, 503, "leader but no appender available");
            return;
        }

        final byte[] payload;
        try (InputStream is = exchange.getRequestBody()) {
            payload = is.readAllBytes();
        }

        // Serialize only the (position-allocate + appendEntry) pair through a
        // single thread so positions are allocated in submission order -- the
        // journal requires strictly monotonically increasing positions. The
        // commit wait happens here on the handler's virtual thread, not on the
        // executor, so appends pipeline instead of fully serializing.
        final CompletableFuture<Void> commitFuture = new CompletableFuture<>();
        appendExecutor.submit(() -> {
            final long position = nextPosition.getAndIncrement();

            appender.get().appendEntry(
                position,
                position,
                ByteBuffer.wrap(payload),
                new ZeebeLogAppender.AppendListener() {
                    @Override
                    public void onCommit(final long index, final long highestPosition) {
                        commitFuture.complete(null);
                    }

                    @Override
                    public void onCommitError(final long index, final Throwable error) {
                        commitFuture.completeExceptionally(error);
                    }

                    @Override
                    public void onWriteError(final Throwable error) {
                        commitFuture.completeExceptionally(error);
                    }
                });
        });

        try {
            commitFuture.get(30, TimeUnit.SECONDS);
            respond(exchange, 200, payload);
        } catch (final Exception e) {
            respond(exchange, 500, e.getMessage() != null ? e.getMessage() : "commit failed");
        }
    }

    private void respond(final HttpExchange exchange, final int status, final String body) {
        respond(exchange, status, body.getBytes());
    }

    private void respond(final HttpExchange exchange, final int status, final byte[] body) {
        try {
            exchange.sendResponseHeaders(status, body.length);
            try (OutputStream os = exchange.getResponseBody()) {
                os.write(body);
            }
        } catch (final IOException e) {
            System.err.println("Failed to respond: " + e);
        }
    }

    private void awaitShutdown() throws InterruptedException {
        final CountDownLatch latch = new CountDownLatch(1);
        Runtime.getRuntime().addShutdownHook(new Thread(() -> {
            stop();
            latch.countDown();
        }));
        latch.await();
    }

    private void stop() {
        System.out.println("Shutting down node " + config.memberId());
        if (httpServer != null) {
            httpServer.stop(0);
        }
        if (appendExecutor != null) {
            appendExecutor.shutdown();
        }
        if (partition != null) {
            partition.close().join();
        }
        if (cluster != null) {
            cluster.stop().join();
        }
    }

    private static Config parseArgs(final String[] args) {
        String memberId = "0";
        String host = "localhost";
        int clusterPort = 26502;
        int httpPort = 8080;
        List<String> peers = List.of("localhost:26502", "localhost:26503", "localhost:26504");
        Path dataDir = Path.of("/tmp/camunda-raft");
        Duration electionTimeout = Duration.ofMillis(2500);
        Duration heartbeatInterval = Duration.ofMillis(250);

        for (int i = 0; i < args.length - 1; i++) {
            switch (args[i]) {
                case "--member-id" -> memberId = args[++i];
                case "--host" -> host = args[++i];
                case "--cluster-port" -> clusterPort = Integer.parseInt(args[++i]);
                case "--http-port" -> httpPort = Integer.parseInt(args[++i]);
                case "--peers" -> peers = List.of(args[++i].split(","));
                case "--data-dir" -> dataDir = Path.of(args[++i]);
                case "--election-timeout-ms" -> electionTimeout =
                    Duration.ofMillis(Long.parseLong(args[++i]));
                case "--heartbeat-interval-ms" -> heartbeatInterval =
                    Duration.ofMillis(Long.parseLong(args[++i]));
            }
        }

        return new Config(memberId, host, clusterPort, httpPort, peers, dataDir,
            electionTimeout, heartbeatInterval);
    }
}
