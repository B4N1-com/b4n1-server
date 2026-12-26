package com.b4n1.server;

import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.io.InputStream;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Handler mode: one function per route, the SDK serves the wire.
 * Mirror of the python reference (python/HANDLER-MODE.md). Zero dependencies:
 * the wire is the JDK's own com.sun.net.httpserver.
 */
public final class HandlerApp {

    /** One handler: a Map (status/text/json/headers/redirect) or a HandlerResponse. */
    public interface Handler {
        Object handle(Request req) throws Exception;
    }

    /** One request as the handler sees it. */
    public static final class Request {
        private final String method;
        private final String path;
        private final Map<String, String> query;
        private final Map<String, String> headers;
        private final byte[] body;
        private final Map<String, String> params = new LinkedHashMap<>();

        Request(String method, String path, Map<String, String> query,
                Map<String, String> headers, byte[] body) {
            this.method = method;
            this.path = path;
            this.query = query;
            Map<String, String> lower = new LinkedHashMap<>();
            headers.forEach((k, v) -> lower.put(k.toLowerCase(), v));
            this.headers = lower;
            this.body = body;
        }

        public String method() { return method; }

        public String path() { return path; }

        public Map<String, String> query() { return query; }

        public String header(String name) { return headers.get(name.toLowerCase()); }

        public String bodyText() { return new String(body, StandardCharsets.UTF_8); }

        public Map<String, String> params() { return params; }

        /** The body as JSON text; a named refusal when it is not JSON-shaped. */
        public String json() {
            String text = bodyText().trim();
            if (!(text.startsWith("{") || text.startsWith("["))) {
                throw new IllegalArgumentException("body is not JSON: " + text);
            }
            return text;
        }
    }

    /** One answer: status, body and headers. */
    public record HandlerResponse(int status, String body, Map<String, String> headers) {
        public HandlerResponse(int status, String body) {
            this(status, body, Map.of());
        }
    }

    private record PatternRoute(Pattern pattern, List<String> names, Handler fn) {}

    private final Map<String, Handler> exact = new LinkedHashMap<>();
    private final List<PatternRoute> patterns = new ArrayList<>();

    public HandlerApp(Map<String, Handler> routes) {
        routes.forEach(this::add);
    }

    public HandlerApp add(String path, Handler fn) {
        if (path.contains("{")) {
            List<String> names = new ArrayList<>();
            StringBuilder source = new StringBuilder();
            for (String part : path.split("(?=\\{)|(?<=\\})")) {
                Matcher m = Pattern.compile("^\\{([a-z_]+)\\}$").matcher(part);
                if (m.matches()) {
                    names.add(m.group(1));
                    source.append("([^/]+)");
                } else {
                    source.append(Pattern.quote(part));
                }
            }
            patterns.add(new PatternRoute(Pattern.compile("^" + source + "$"), names, fn));
            patterns.sort((a, b) -> b.pattern().pattern().length() - a.pattern().pattern().length());
        } else {
            exact.put(path, fn);
        }
        return this;
    }

    Object[] match(String path) {
        Handler fn = exact.get(path);
        if (fn != null) {
            return new Object[] {fn, Map.of()};
        }
        for (PatternRoute route : patterns) {
            Matcher m = route.pattern().matcher(path);
            if (m.matches()) {
                Map<String, String> params = new LinkedHashMap<>();
                for (int i = 0; i < route.names().size(); i++) {
                    params.put(route.names().get(i), m.group(i + 1));
                }
                return new Object[] {route.fn(), params};
            }
        }
        return new Object[] {null, Map.of()};
    }

    /** Runs one request; a handler bug is a 500, never a dead server. */
    public HandlerResponse handle(Request req) {
        Object[] found = match(req.path());
        Handler fn = (Handler) found[0];
        @SuppressWarnings("unchecked")
        Map<String, String> params = (Map<String, String>) found[1];
        if (fn == null) {
            return new HandlerResponse(404, "not found");
        }
        req.params.putAll(params);
        try {
            return adapt(fn.handle(req));
        } catch (Exception exc) {
            System.err.println(exc);
            return new HandlerResponse(500, "handler failed: " + exc.getMessage());
        }
    }

    /** The handler's answer into a response; refusals are explicit. */
    public static HandlerResponse adapt(Object answer) {
        if (answer instanceof HandlerResponse response) {
            return response;
        }
        if (answer == null) {
            throw new IllegalArgumentException(
                "handler returned nothing: it must return a Map or a HandlerResponse");
        }
        if (!(answer instanceof Map<?, ?> map)) {
            throw new IllegalArgumentException(
                "handler returned " + answer.getClass() + ": expected a Map or a HandlerResponse");
        }
        Map<String, String> headers = new LinkedHashMap<>();
        if (map.get("headers") instanceof Map<?, ?> given) {
            given.forEach((k, v) -> headers.put(k.toString(), v.toString()));
        }
        if (map.containsKey("redirect")) {
            headers.put("Location", map.get("redirect").toString());
            return new HandlerResponse(302, "", headers);
        }
        boolean hasText = map.containsKey("text");
        boolean hasJson = map.containsKey("json");
        if (hasText && hasJson) {
            throw new IllegalArgumentException("handler answered text AND json: a response has one body");
        }
        int status = map.get("status") instanceof Number n ? n.intValue() : 200;
        if (hasJson) {
            headers.putIfAbsent("Content-Type", "application/json; charset=utf-8");
            return new HandlerResponse(status, String.valueOf(map.get("json")), headers);
        }
        if (hasText) {
            headers.putIfAbsent("Content-Type", "text/plain; charset=utf-8");
            return new HandlerResponse(status, String.valueOf(map.get("text")), headers);
        }
        return new HandlerResponse(status, "", headers);
    }

    /** The wire: JDK HttpServer on {@code port} (0 = ephemeral). */
    public HttpServer serve(int port, String host) throws IOException {
        HttpServer server = HttpServer.create(new InetSocketAddress(host, port), 0);
        server.createContext("/", exchange -> {
            String path = exchange.getRequestURI().getPath();
            Map<String, String> query = new LinkedHashMap<>();
            String raw = exchange.getRequestURI().getRawQuery();
            if (raw != null) {
                for (String pair : raw.split("&")) {
                    String[] kv = pair.split("=", 2);
                    query.put(kv[0], kv.length > 1 ? kv[1] : "");
                }
            }
            Map<String, String> headers = new LinkedHashMap<>();
            exchange.getRequestHeaders().forEach((k, v) -> headers.put(k, v.get(0)));
            byte[] body;
            try (InputStream in = exchange.getRequestBody()) {
                body = in.readAllBytes();
            }
            Request req = new Request(
                exchange.getRequestMethod(), path, query, headers, body);
            HandlerResponse res = handle(req);
            byte[] out = res.body().getBytes(StandardCharsets.UTF_8);
            res.headers().forEach((k, v) -> exchange.getResponseHeaders().set(k, v));
            exchange.sendResponseHeaders(res.status(), out.length == 0 ? -1 : out.length);
            if (out.length > 0) {
                exchange.getResponseBody().write(out);
            }
            exchange.close();
        });
        server.start();
        return server;
    }
}
