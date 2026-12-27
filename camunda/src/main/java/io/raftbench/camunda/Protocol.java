package io.raftbench.camunda;

import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.EOFException;
import java.io.IOException;

/**
 * Binary frame codec for the echo protocol, mirroring Aeron's echo model:
 * a client message carries a correlation id and is echoed back verbatim on
 * commit, so the client matches each reply to its request by correlation id.
 *
 * <p>Frame layout (big-endian):
 * <pre>
 *   [frameLength:4][correlationId:8][payload:frameLength-8]
 * </pre>
 * frameLength counts everything after the 4-byte length field (the 8-byte
 * correlation id plus the payload).
 *
 * <p>Correlation id conventions:
 * <ul>
 *   <li>{@code >= 0}: echo request (client&rarr;server) / echo response
 *       (server&rarr;client, same id and payload echoed back)
 *   <li>{@link #NOT_LEADER}: server&rarr;client redirect; payload is the
 *       leader's {@code host:port} as UTF-8
 *   <li>{@link #HEALTH}: health request (empty payload) / response
 *       (payload is the role string)
 * </ul>
 */
public final class Protocol {

    public static final long NOT_LEADER = -1;
    public static final long HEALTH = -2;

    private Protocol() {}

    public record Frame(long correlationId, byte[] payload) {}

    public static void writeFrame(
        final DataOutputStream out, final long correlationId, final byte[] payload)
        throws IOException {
        out.writeInt(8 + payload.length);
        out.writeLong(correlationId);
        out.write(payload);
        out.flush();
    }

    /** Reads one frame; returns null on clean EOF before a new frame starts. */
    public static Frame readFrame(final DataInputStream in) throws IOException {
        final int frameLength;
        try {
            frameLength = in.readInt();
        } catch (final EOFException e) {
            return null;
        }
        if (frameLength < 8 || frameLength > 16 * 1024 * 1024) {
            throw new IOException("invalid frame length " + frameLength);
        }
        final long correlationId = in.readLong();
        final byte[] payload = new byte[frameLength - 8];
        in.readFully(payload);
        return new Frame(correlationId, payload);
    }
}
