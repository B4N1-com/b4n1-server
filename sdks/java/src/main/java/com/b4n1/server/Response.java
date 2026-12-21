package com.b4n1.server;

import java.nio.charset.StandardCharsets;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/** One answer from the server: status, headers and the raw body.
 *
 * <p>The body is handed back as bytes, untouched. Parsing JSON is the
 * application's job — this SDK adds no JSON library to its classpath, which is
 * the whole point of a dependency-free client.
 */
public final class Response {
    private final int status;
    private final Map<String, List<String>> headers;
    private final byte[] body;

    Response(int status, Map<String, List<String>> headers, byte[] body) {
        this.status = status;
        this.body = body == null ? new byte[0] : body.clone();
        Map<String, List<String>> copy = new LinkedHashMap<>();
        if (headers != null) {
            for (Map.Entry<String, List<String>> entry : headers.entrySet()) {
                copy.put(entry.getKey().toLowerCase(Locale.ROOT), List.copyOf(entry.getValue()));
            }
        }
        this.headers = Collections.unmodifiableMap(copy);
    }

    /** The HTTP status the server actually answered (3xx included). */
    public int status() {
        return status;
    }

    /** Every header, with lowercase names, as the server sent them. */
    public Map<String, List<String>> headers() {
        return headers;
    }

    /** The raw body; empty for HEAD and for statuses without one. */
    public byte[] body() {
        return body.clone();
    }

    /** The body decoded as UTF-8, replacement characters included. */
    public String text() {
        return new String(body, StandardCharsets.UTF_8);
    }

    /** The first value of {@code name}, or {@code null} when the header is absent. */
    public String header(String name) {
        List<String> values = headers.get(String.valueOf(name).toLowerCase(Locale.ROOT));
        return values == null || values.isEmpty() ? null : values.get(0);
    }

    @Override
    public String toString() {
        return "<Response " + status + " " + body.length + " bytes>";
    }
}
