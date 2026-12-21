package com.b4n1.server;

/** A failed call, with the typed reason in {@link #code} ({@code urn:b4n1:error:*}).
 *
 * <p>Every refusal the SDK makes on its own (an unreachable server, a process
 * that exited before listening, a bad base URL) arrives as one of these. An
 * HTTP status is never an exception: 4xx and 5xx are answers.
 */
public final class ServerError extends RuntimeException {
    /** Prefix every code carries, so a caller can branch on the string alone. */
    public static final String PREFIX = "urn:b4n1:error:";

    private final String code;
    private final String detail;

    public ServerError(String code, String detail) {
        super(message(code, detail));
        this.code = code.startsWith(PREFIX) ? code : PREFIX + code;
        this.detail = detail == null ? "" : detail;
    }

    private static String message(String code, String detail) {
        String full = code.startsWith(PREFIX) ? code : PREFIX + code;
        return detail == null || detail.isEmpty() ? full : full + ": " + detail;
    }

    /** The typed reason, always prefixed with {@link #PREFIX}. */
    public String code() {
        return code;
    }

    /** The human-readable context (output tail, host, argument), never empty-only. */
    public String detail() {
        return detail;
    }
}
