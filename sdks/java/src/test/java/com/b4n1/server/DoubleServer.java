package com.b4n1.server;

import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.Executors;

/**
 * HTTP double with the routes the SDK test needs.
 *
 * <p>It stands in for the application the user builds with b4n1-server, so the
 * test runs offline and never needs a compiled artefact.
 */
public final class DoubleServer {
    private DoubleServer() {
    }

    public static void main(String[] args) throws IOException {
        int port = Integer.parseInt(args[0]);
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", port), 0);
        server.createContext("/", DoubleServer::handle);
        server.setExecutor(Executors.newFixedThreadPool(4));
        server.start();
    }

    private static void handle(HttpExchange exchange) throws IOException {
        String method = exchange.getRequestMethod();
        String path = exchange.getRequestURI().getPath();
        try (exchange) {
            if ("HEAD".equals(method)) {
                exchange.sendResponseHeaders(200, -1);
                return;
            }
            if ("GET".equals(method) && "/redirect".equals(path)) {
                exchange.getResponseHeaders().add("Location", "/text");
                exchange.sendResponseHeaders(302, -1);
                return;
            }
            if ("GET".equals(method) && "/whoami".equals(path)) {
                String auth = exchange.getRequestHeaders().getFirst("Authorization");
                send(exchange, 200, auth == null ? "anonymous" : auth, "text/plain; charset=utf-8");
                return;
            }
            if ("GET".equals(method) && "/".equals(path)) {
                send(exchange, 200, "{\"ok\":true,\"server\":\"double\"}", "application/json");
                return;
            }
            if ("GET".equals(method) && "/text".equals(path)) {
                send(exchange, 200, "hola año", "text/plain; charset=utf-8");
                return;
            }
            if ("POST".equals(method) && "/echo".equals(path)) {
                byte[] body = exchange.getRequestBody().readAllBytes();
                send(exchange, 201, body, "application/json");
                return;
            }
            send(exchange, 404, "{\"error\":\"urn:b4n1:error:route-not-found\"}", "application/json");
        }
    }

    private static void send(HttpExchange exchange, int status, String body, String type)
            throws IOException {
        send(exchange, status, body.getBytes(StandardCharsets.UTF_8), type);
    }

    private static void send(HttpExchange exchange, int status, byte[] body, String type)
            throws IOException {
        exchange.getResponseHeaders().add("Content-Type", type);
        exchange.sendResponseHeaders(status, body.length);
        exchange.getResponseBody().write(body);
    }
}
