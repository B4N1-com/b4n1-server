package com.b4n1.server;

import com.sun.net.httpserver.HttpServer;
import java.io.IOException;
import java.io.OutputStream;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.net.ServerSocket;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Resolver contract (four states) and the default engine path for the Java SDK.
 * Run from {@link SdkTest}.
 */
final class ResolverTest {
    private static int failures;

    private ResolverTest() {
    }

    private static void check(String label, boolean condition, String detail) {
        if (condition) {
            System.out.println("  ok   " + label);
            return;
        }
        failures++;
        System.out.println("  FAIL " + label + (detail.isEmpty() ? "" : " — " + detail));
    }

    private static int freePort() throws IOException {
        try (ServerSocket probe = new ServerSocket(0, 1, InetAddress.getLoopbackAddress())) {
            return probe.getLocalPort();
        }
    }

    private static Resolver.ResolveError resolveError(String version, Map<String, String> env, String code) {
        try {
            Resolver.resolve(version, env);
        } catch (Resolver.ResolveError failure) {
            if (!failure.getMessage().contains(code)) {
                check("typed error " + code, false, failure.getMessage());
            }
            return failure;
        }
        check("typed error " + code, false, "nothing was thrown");
        return null;
    }

    static int run() throws Exception {
        failures = 0;
        String plat = Resolver.platformKey();
        String asset = Resolver.assetName(plat);
        Path root = Files.createTempDirectory("b4n1-server-java-fixture-");
        Path tag = root.resolve("v" + Resolver.VERSION);
        Files.createDirectories(tag);
        String fake = "#!/bin/sh\n"
                + "echo \"engine $*\" >> \"$B4N1_FIXTURE_MARKER\"\n"
                + "port=\"\"\nprev=\"\"\n"
                + "for arg in \"$@\"; do if [ \"$prev\" = \"--addr\" ]; then port=\"${arg##*:}\"; fi; prev=\"$arg\"; done\n"
                + "if [ -n \"$port\" ]; then exec \"$JAVA_FOR_ENGINE\" -cp \"$CP_FOR_ENGINE\" com.b4n1.server.DoubleServer \"$port\"; fi\n"
                + "echo \"b4n1-server " + Resolver.VERSION + "\"\n";
        Path engine = tag.resolve(asset);
        Files.write(engine, fake.getBytes(StandardCharsets.UTF_8));
        engine.toFile().setExecutable(true, false);
        String sumsText = Resolver.sha256Of(engine) + "  " + asset + "\n";
        Path sums = tag.resolve("SHA256SUMS");
        Files.write(sums, sumsText.getBytes(StandardCharsets.UTF_8));
        HttpServer server = HttpServer.create(new InetSocketAddress("127.0.0.1", 0), 0);
        server.createContext("/", exchange -> {
            String path = exchange.getRequestURI().getPath();
            Path file = root.resolve(path.substring(1));
            if (Files.isRegularFile(file)) {
                byte[] body = Files.readAllBytes(file);
                exchange.sendResponseHeaders(200, body.length);
                try (OutputStream out = exchange.getResponseBody()) {
                    out.write(body);
                }
            } else {
                exchange.sendResponseHeaders(404, -1);
                exchange.close();
            }
        });
        server.start();
        String base = "http://127.0.0.1:" + server.getAddress().getPort();
        String dead = "http://127.0.0.1:1";
        try {
            check("resolver helper: parseSums, assetName, platformKey",
                    Resolver.parseSums("abc123  one.bin\ndef456 *two.exe\nbad line here\n")
                            .equals(Map.of("one.bin", "abc123", "two.exe", "def456"))
                            && Resolver.assetName("linux-amd64").equals("b4n1-server-linux-amd64")
                            && Resolver.assetName("windows-amd64").equals("b4n1-server-windows-amd64.exe")
                            && "linux-amd64".equals(Resolver.platformKey("Linux", "amd64"))
                            && "macos-arm64".equals(Resolver.platformKey("Mac OS X", "aarch64"))
                            && Resolver.platformKey("Plan 9", "mips") == null, "");

            // a. empty cache downloads, verifies, caches and executes
            Path cacheA = Files.createTempDirectory("b4n1-server-java-cache-");
            Path markerA = cacheA.resolve("marker");
            Map<String, String> envA = new HashMap<>();
            envA.put(Resolver.CACHE_ENV, cacheA.toString());
            envA.put(Resolver.BASE_ENV, base);
            envA.put("B4N1_FIXTURE_MARKER", markerA.toString());
            envA.put("JAVA_FOR_ENGINE", System.getProperty("java.home") + "/bin/java");
            String found = Resolver.resolve(Resolver.VERSION, envA);
            Path cached = cacheA.resolve("b4n1").resolve("b4n1-server")
                    .resolve(Resolver.VERSION).resolve(plat).resolve(asset);
            check("a. empty cache downloads, verifies and caches",
                    Path.of(found).equals(cached.toAbsolutePath()) && Files.isExecutable(Path.of(found)),
                    found);
            ProcessBuilder runner = new ProcessBuilder(found, "--version");
            runner.environment().putAll(envA);
            runner.redirectOutput(ProcessBuilder.Redirect.DISCARD);
            runner.redirectError(ProcessBuilder.Redirect.DISCARD);
            check("a2. the cached engine executes", runner.start().waitFor() == 0, "");
            check("a3. the engine ran", Files.readString(markerA).contains("engine --version"), "");

            // b. full cache works with the release URL dead
            Map<String, String> envB = new HashMap<>();
            envB.put(Resolver.CACHE_ENV, cacheA.toString());
            envB.put(Resolver.BASE_ENV, dead);
            check("b. full cache works with the release URL dead",
                    Resolver.resolve(Resolver.VERSION, envB).equals(found), "");

            // c. bad checksum fails typed and never executes
            Files.write(sums, ("0".repeat(64) + "  " + asset + "\n").getBytes(StandardCharsets.UTF_8));
            try {
                Path cacheC = Files.createTempDirectory("b4n1-server-java-cache-");
                Path markerC = cacheC.resolve("marker");
                Map<String, String> envC = new HashMap<>();
                envC.put(Resolver.CACHE_ENV, cacheC.toString());
                envC.put(Resolver.BASE_ENV, base);
                envC.put("B4N1_FIXTURE_MARKER", markerC.toString());
                resolveError(Resolver.VERSION, envC, "server-checksum-mismatch");
                Path cachedC = cacheC.resolve("b4n1").resolve("b4n1-server")
                        .resolve(Resolver.VERSION).resolve(plat).resolve(asset);
                check("c. bad checksum never executes",
                        !Files.exists(cachedC) && !Files.exists(markerC), "");
            } finally {
                Files.write(sums, sumsText.getBytes(StandardCharsets.UTF_8));
            }

            // c2. missing checksum entry fails typed
            Files.write(sums, new byte[0]);
            try {
                Path cacheC2 = Files.createTempDirectory("b4n1-server-java-cache-");
                Map<String, String> envC2 = new HashMap<>();
                envC2.put(Resolver.CACHE_ENV, cacheC2.toString());
                envC2.put(Resolver.BASE_ENV, base);
                resolveError(Resolver.VERSION, envC2, "server-checksum-missing");
            } finally {
                Files.write(sums, sumsText.getBytes(StandardCharsets.UTF_8));
            }

            // d. explicit binary wins with empty cache and dead URL
            Path explicit = root.resolve("explicit-engine");
            Files.write(explicit, fake.getBytes(StandardCharsets.UTF_8));
            explicit.toFile().setExecutable(true, false);
            Map<String, String> envD = new HashMap<>();
            envD.put(Resolver.BIN_ENV, explicit.toString());
            envD.put(Resolver.CACHE_ENV, Files.createTempDirectory("b4n1-server-java-cache-").toString());
            envD.put(Resolver.BASE_ENV, dead);
            check("d. explicit binary wins with empty cache and dead URL",
                    Resolver.resolve(Resolver.VERSION, envD).equals(explicit.toAbsolutePath().toString()), "");

            // missing explicit binary and offline empty cache
            Map<String, String> envE = new HashMap<>();
            envE.put(Resolver.BIN_ENV, root.resolve("does-not-exist").toString());
            resolveError(Resolver.VERSION, envE, "server-binary-not-found");
            Map<String, String> envF = new HashMap<>();
            envF.put(Resolver.CACHE_ENV, Files.createTempDirectory("b4n1-server-java-cache-").toString());
            envF.put(Resolver.BASE_ENV, dead);
            Resolver.ResolveError offline = resolveError(Resolver.VERSION, envF, "server-download-failed");
            check("offline names the file", offline != null && offline.getMessage().contains(asset), "");

            // default engine: ServerProcess runs the resolved engine with serve verbs
            Path processEngine = root.resolve("engine-for-process");
            Files.write(processEngine, fake.getBytes(StandardCharsets.UTF_8));
            processEngine.toFile().setExecutable(true, false);
            Path markerP = root.resolve("process-marker");
            Map<String, String> envP = new HashMap<>();
            envP.put(Resolver.BIN_ENV, processEngine.toString());
            envP.put("B4N1_FIXTURE_MARKER", markerP.toString());
            envP.put("JAVA_FOR_ENGINE", System.getProperty("java.home") + "/bin/java");
            envP.put("CP_FOR_ENGINE", System.getProperty("java.class.path"));
            int port = freePort();
            ServerProcess process = new ServerProcess(
                    (List<String>) null, port, envP, null, ServerProcess.READY_TIMEOUT, null, null);
            process.start();
            try {
                Response answer = process.client().get("/");
                check("default engine: ServerProcess serves through the resolved engine",
                        answer.status() == 200 && answer.text().contains("\"double\""),
                        answer.status() + " " + answer.text());
            } finally {
                process.stop();
            }
            check("default engine: the engine ran with serve verbs",
                    Files.readString(markerP).contains("engine serve --addr"), "");
        } finally {
            server.stop(0);
        }
        return failures;
    }
}
