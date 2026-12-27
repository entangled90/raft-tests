package io.raftbench.camunda;

import io.camunda.zeebe.scheduler.future.ActorFuture;
import io.camunda.zeebe.scheduler.future.CompletableActorFuture;
import io.camunda.zeebe.snapshots.PersistedSnapshot;
import io.camunda.zeebe.snapshots.PersistedSnapshotListener;
import io.camunda.zeebe.snapshots.ReceivedSnapshot;
import io.camunda.zeebe.snapshots.ReceivableSnapshotStore;
import java.nio.file.Path;
import java.util.Optional;
import java.util.Set;
import java.util.function.BiConsumer;

/**
 * No-op snapshot store. The benchmark never triggers snapshots (the log is small
 * and never compacted), so every method returns an empty/completed result.
 */
public final class NoopSnapshotStore implements ReceivableSnapshotStore {

    @Override
    public ActorFuture<? extends ReceivedSnapshot> newReceivedSnapshot(final String snapshotId) {
        return CompletableActorFuture.completedExceptionally(
            new UnsupportedOperationException("snapshots not supported"));
    }

    @Override
    public boolean hasSnapshotId(final String id) {
        return false;
    }

    @Override
    public Optional<PersistedSnapshot> getLatestSnapshot() {
        return Optional.empty();
    }

    @Override
    public ActorFuture<Set<PersistedSnapshot>> getAvailableSnapshots() {
        return CompletableActorFuture.completed(Set.of());
    }

    @Override
    public ActorFuture<Long> getCompactionBound() {
        return CompletableActorFuture.completed(0L);
    }

    @Override
    public ActorFuture<Optional<String>> reserveLatestSnapshot(final long checkpointId) {
        return CompletableActorFuture.completed(Optional.empty());
    }

    @Override
    public ActorFuture<Void> reserveSnapshot(final long checkpointId, final String snapshotId) {
        return CompletableActorFuture.completed();
    }

    @Override
    public ActorFuture<Optional<PersistedSnapshot>> getReservedSnapshot(
        final long checkpointId, final String snapshotId) {
        return CompletableActorFuture.completed(Optional.empty());
    }

    @Override
    public void releaseReservation(final long checkpointId, final String snapshotId) {}

    @Override
    public void releaseAllReservations() {}

    @Override
    public ActorFuture<Void> abortPendingSnapshots() {
        return CompletableActorFuture.completed();
    }

    @Override
    public ActorFuture<Boolean> addSnapshotListener(final PersistedSnapshotListener listener) {
        return CompletableActorFuture.completed(false);
    }

    @Override
    public ActorFuture<Boolean> removeSnapshotListener(final PersistedSnapshotListener listener) {
        return CompletableActorFuture.completed(false);
    }

    @Override
    public long getCurrentSnapshotIndex() {
        return 0L;
    }

    @Override
    public ActorFuture<Void> delete() {
        return CompletableActorFuture.completed();
    }

    @Override
    public Path getPath() {
        return Path.of("/tmp/noop-snapshots");
    }

    @Override
    public Optional<PersistedSnapshot> getBootstrapSnapshot() {
        return Optional.empty();
    }

    @Override
    public ActorFuture<PersistedSnapshot> copyForBootstrap(
        final PersistedSnapshot snapshot,
        final BiConsumer<Path, Path> pathTransformer) {
        return CompletableActorFuture.completedExceptionally(
            new UnsupportedOperationException("snapshots not supported"));
    }

    @Override
    public ActorFuture<Void> deleteBootstrapSnapshots() {
        return CompletableActorFuture.completed();
    }

    @Override
    public void close() {}
}
