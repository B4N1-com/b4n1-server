package com.b4n1.server;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.LinkedHashMap;
import java.util.Map;

/**
 * HTTP client over one base URL.
 *
 * <p>Redirects are NOT followed: the server decides status and {@code Location},
 * and a client that hides them cannot report what the server actually answered.
 * A 4xx or 5xx is returned as a {@link Response}, never thrown.
 *
 * <p>Uses {@code java.net.http}, in the JDK since 11, so the SDK adds no
 * dependency to the application's classpath.
 */
public final class Client {
    /** Default wait for one request, matching the other language wrappers. */
    public static final Duration DEFAULT_TIMEOUT = Duration.ofSeconds(10);

    private final String baseUrl;
    private final Duration timeout;
    private final String token;
    private final HttpClient http;

    public Client(String baseUrl) {
        this(baseUrl, DEFAULT_TIMEOUT, null);
    }

    public Client(String baseUrl, Duration timeout) {
        this(baseUrl, timeout, null);
    }

    public Client(String baseUrl, Duration timeout, String token) {
        if (baseUrl == null
                || !(baseUrl.startsWith("http://") || baseUrl.startsWith("https://"))) {
            throw new ServerError("bad-base-url", String.valueOf(baseUrl));
        }
        this.baseUrl = baseUrl.replaceAll("/+$", "");
        this.timeout = timeout == null ? DEFAULT_TIMEOUT : timeout;
        this.token = token;
        this.http = HttpClient.newBuilder()
                .connectTimeout(this.timeout)
                .followRedirects(HttpClient.Redirect.NEVER)
                .build();
    }

    /** The base URL this client talks to, without a trailing slash. */
    public String baseUrl() {
        return baseUrl;
    }

    /** One request. {@code body} may be null; headers may be null. */
    public Response request(String method, String path, byte[] body, Map<String, String> headers) {
        String target = baseUrl + (path.startsWith("/") ? path : "/" + path);
        HttpRequest.Builder builder = HttpRequest.newBuilder(URI.create(target)).timeout(timeout);
        for (Map.Entry<String, String> header : headers(method, body, headers).entrySet()) {
            builder.header(header.getKey(), header.getValue());
        }
        HttpRequest.BodyPublisher publisher = body == null
                ? HttpRequest.BodyPublishers.noBody()
                : HttpRequest.BodyPublishers.ofByteArray(body);
        builder.method(method.toUpperCase(java.util.Locale.ROOT), publisher);
        try {
            HttpResponse<byte[]> answer =
                    http.send(builder.build(), HttpResponse.BodyHandlers.ofByteArray());
            return new Response(answer.statusCode(), answer.headers().map(), answer.body());
        } catch (IOException failure) {
            throw new ServerError("transport", failure.getClass().getSimpleName()
                    + ": " + failure.getMessage());
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new ServerError("transport", "interrupted while waiting for " + target);
        }
    }

    private Map<String, String> headers(String method, byte[] body, Map<String, String> extra) {
        Map<String, String> sent = new LinkedHashMap<>();
        sent.put("User-Agent", "b4n1-server-java/0.1.0");
        if (token != null) {
            sent.put("Authorization", "Bearer " + token);
        }
        if (body != null && !"HEAD".equalsIgnoreCase(method)) {
            sent.put("Content-Type", "application/json");
        }
        if (extra != null) {
            sent.putAll(extra);
        }
        return sent;
    }

    public Response get(String path) {
        return request("GET", path, null, null);
    }

    public Response get(String path, Map<String, String> headers) {
        return request("GET", path, null, headers);
    }

    public Response post(String path, String body) {
        return request("POST", path, body == null ? null : body.getBytes(StandardCharsets.UTF_8), null);
    }

    public Response post(String path, byte[] body) {
        return request("POST", path, body, null);
    }

    public Response put(String path, String body) {
        return request("PUT", path, body == null ? null : body.getBytes(StandardCharsets.UTF_8), null);
    }

    public Response delete(String path) {
        return request("DELETE", path, null, null);
    }

    public Response head(String path) {
        return request("HEAD", path, null, null);
    }
}
