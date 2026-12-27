package io.raftbench.camunda;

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
import io.atomix.raft.storage.log.DelayedFlusher;
import io.atomix.raft.storage.log.RaftLogFlusher;
import io.atomix.raft.zeebe.EntryValidator.NoopEntryValidator;
import io.atomix.raft.zeebe.ZeebeLogAppender;
import io.atomix.utils.net.Address;
import io.camunda.cluster.PartitionId;
import io.camunda.cluster.PhysicalTenantIds;
import io.micrometer.core.instrument.MeterRegistry;
import io.micrometer.core.instrument.simple.SimpleMeterRegistry;
import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.Set;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.atomic.AtomicReference;
import java.util.stream.Collectors;

/**
 * A Raft benchmark node using Camunda's zeebe-atomix-cluster.
 *
 * <p>Each node runs:
 * <ul>
 *   <li>An {@link AtomixCluster} for membership and messaging
 *   <li>A {@link RaftPartition} for Raft consensus
 *   <li>An {@link EchoServer} binary TCP endpoint for client requests
 * </ul>
 *
 * <p>The benchmark is an echo service: a client sends a payload, the leader
 * appends it to the Raft log, and echoes it back once the entry is committed.
 * The round-trip time therefore measures a full consensus round trip.
 */
public final class CamundaNode implements EchoServer.Handler {

    private final Config config;
    private final MeterRegistry meterRegistry = new SimpleMeterRegistry();
    private final AtomicReference<Role> currentRole = new AtomicReference<>(Role.INACTIVE);
    private final AtomicReference<MemberId> currentLeader = new AtomicReference<>();

    private AtomixCluster cluster;
    private RaftPartition partition;
    private RaftPartitionServer partitionServer;
    private EchoServer echoServer;

    private CamundaNode(final Config config) {
        this.config = config;
    }

    private record Config(
        String memberId,
        String host,
        int clusterPort,
        int clientPort,
        List<String> peers,
        List<String> clientPeers,
        Path dataDir,
        Duration electionTimeout,
        Duration heartbeatInterval,
        long segmentSizeBytes,
        long freeDiskSpaceBytes,
        String flusher,
        long flushDelayMs) {}

    public static void main(final String[] args) throws Exception {
        final Config config = parseArgs(args);
        final CamundaNode node = new CamundaNode(config);
        node.start();
        node.awaitShutdown();
    }

    private void start() throws Exception {
        Files.createDirectories(config.dataDir());

        startCluster();
        startRaftPartition();
        startEchoServer();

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
        final RaftStorageConfig storageConfig = new RaftStorageConfig();
        storageConfig.setSegmentSize(config.segmentSizeBytes());
        storageConfig.setFreeDiskSpace(config.freeDiskSpaceBytes());
        storageConfig.setFlusherFactory(switch (config.flusher()) {
            case "noop" -> RaftLogFlusher.Factory::noop;
            case "delayed" -> threadFactory -> new DelayedFlusher(
                threadFactory.createContext(), Duration.ofMillis(config.flushDelayMs()));
            default -> RaftLogFlusher.Factory::direct;
        });
        partitionConfig.setStorageConfig(storageConfig);
        System.out.println("Journal flusher='" + config.flusher() + "' factory="
            + storageConfig.flusherFactory().getClass().getName());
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
                System.out.println("Raft partition bootstrapped, role=" + partitionServer.getRole());
            })
            .exceptionally(e -> {
                System.err.println("Failed to bootstrap partition: " + e);
                e.printStackTrace();
                return null;
            })
            .join();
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

    private void startEchoServer() throws IOException {
        echoServer = new EchoServer(config.host(), config.clientPort(), this);
        echoServer.start();
        System.out.println("Echo server started on port " + echoServer.port());
    }

    // ----- EchoServer.Handler -----

    @Override
    public boolean isLeader() {
        return currentRole.get() == Role.LEADER;
    }

    @Override
    public String leaderClientAddress() {
        // If this node is the leader, its own client address.
        if (isLeader()) {
            return clientAddressOf(config.memberId());
        }
        // Otherwise ask the Raft context for the current leader directly, so we
        // don't depend on a listener that can miss the initial election.
        if (partitionServer != null) {
            final var leader = partitionServer.getServer().getContext().getLeader();
            if (leader != null) {
                return clientAddressOf(leader.memberId().id());
            }
        }
        return null;
    }

    private String clientAddressOf(final String memberId) {
        try {
            final int index = Integer.parseInt(memberId);
            if (index >= 0 && index < config.clientPeers().size()) {
                return config.clientPeers().get(index);
            }
        } catch (final NumberFormatException e) {
            // fall through
        }
        return null;
    }

    @Override
    public Optional<ZeebeLogAppender> appender() {
        return partitionServer != null ? partitionServer.getAppender() : Optional.empty();
    }

    @Override
    public String role() {
        return currentRole.get().name();
    }

    // ----- lifecycle -----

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
        if (echoServer != null) {
            echoServer.close();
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
        int clientPort = 8080;
        List<String> peers = List.of("localhost:26502", "localhost:26503", "localhost:26504");
        List<String> clientPeers = List.of("localhost:8080", "localhost:8081", "localhost:8082");
        Path dataDir = Path.of("/tmp/camunda-raft");
        Duration electionTimeout = Duration.ofMillis(2500);
        Duration heartbeatInterval = Duration.ofMillis(250);
        long segmentSizeBytes = 32 * 1024 * 1024;
        long freeDiskSpaceBytes = 1024 * 1024 * 1024;
        String flusher = "direct";
        long flushDelayMs = 5;

        for (int i = 0; i < args.length - 1; i++) {
            switch (args[i]) {
                case "--member-id" -> memberId = args[++i];
                case "--host" -> host = args[++i];
                case "--cluster-port" -> clusterPort = Integer.parseInt(args[++i]);
                case "--client-port" -> clientPort = Integer.parseInt(args[++i]);
                case "--peers" -> peers = List.of(args[++i].split(","));
                case "--client-peers" -> clientPeers = List.of(args[++i].split(","));
                case "--data-dir" -> dataDir = Path.of(args[++i]);
                case "--election-timeout-ms" -> electionTimeout =
                    Duration.ofMillis(Long.parseLong(args[++i]));
                case "--heartbeat-interval-ms" -> heartbeatInterval =
                    Duration.ofMillis(Long.parseLong(args[++i]));
                case "--segment-size-mb" -> segmentSizeBytes =
                    Long.parseLong(args[++i]) * 1024 * 1024;
                case "--free-disk-space-mb" -> freeDiskSpaceBytes =
                    Long.parseLong(args[++i]) * 1024 * 1024;
                case "--flusher" -> flusher = args[++i];
                case "--flush-delay-ms" -> flushDelayMs = Long.parseLong(args[++i]);
            }
        }

        return new Config(memberId, host, clusterPort, clientPort, peers, clientPeers, dataDir,
            electionTimeout, heartbeatInterval, segmentSizeBytes, freeDiskSpaceBytes, flusher,
            flushDelayMs);
    }
}
