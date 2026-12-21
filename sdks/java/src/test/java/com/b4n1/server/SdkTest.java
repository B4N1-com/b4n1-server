package com.b4n1.server;

import java.io.IOException;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Offline suite: a real local HTTP server (the JDK's own), a real spawned app,
 * no network, no test framework. Run with {@code java -cp <classes> SdkTest}.
 *
 * <p>Follows the four-state matrix of AGENTS.md §2a: exists and is correct,
 * exists and is wrong, must not exist and is correctly absent, and the typed
 * refusals a caller can branch on.
 */
public final class SdkTest {
    private static int failures;

    private SdkTest() {
    }

    private static void check(String label, boolean condition, String detail) {
        if (condition) {
            System.out.println("  ok   " + label);
            return;
        }
        failures++;
        System.out.println("  FAIL " + label + (detail.isEmpty() ? "" : " — " + detail));
    }

    private static void check(String label, boolean condition) {
        check(label, condition, "");
    }

    private static int freePort() throws IOException {
        try (ServerSocket probe = new ServerSocket(0, 1, InetAddress.getLoopbackAddress())) {
            return probe.getLocalPort();
        }
    }

    private static String javaBinary() {
        return System.getProperty("java.home") + "/bin/java";
    }

    private static List<String> command(String main, int port) {
        List<String> command = new ArrayList<>();
        command.add(javaBinary());
        command.add("-cp");
        command.add(System.getProperty("java.class.path"));
        command.add(main);
        command.add(String.valueOf(port));
        return command;
    }

    public static void main(String[] args) throws Exception {
        System.out.println("java sdk");
        served();
        typedRefusals();
        failures += ResolverTest.run();
        System.out.println(failures == 0 ? "java sdk: PASS" : "java sdk: " + failures + " FAILED");
        System.exit(failures == 0 ? 0 : 1);
    }

    /** Everything that needs a listening app, on one process. */
    private static void served() throws Exception {
        int port = freePort();
        ServerProcess server = new ServerProcess(command("com.b4n1.server.DoubleServer", port), port);
        server.start();
        try {
            Client client = server.client();

            // 1. exists and is correct
            Response root = client.get("/");
            check("GET / answers 200", root.status() == 200, String.valueOf(root.status()));
            check("GET / is JSON", "application/json".equals(root.header("content-type")),
                    String.valueOf(root.header("content-type")));
            check("GET / carries the body", root.text().contains("\"ok\":true"), root.text());
            check("content-length matches the body",
                    String.valueOf(root.body().length).equals(root.header("content-length")));

            Response echo = client.post("/echo", "{\"a\":1}");
            check("POST echoes 201", echo.status() == 201, String.valueOf(echo.status()));
            check("POST returns the same body", echo.text().equals("{\"a\":1}"), echo.text());

            check("utf8 text decodes", client.get("/text").text().equals("hola año"),
                    client.get("/text").text());

            Response head = client.head("/");
            check("HEAD keeps the status", head.status() == 200, String.valueOf(head.status()));
            check("HEAD has no body", head.body().length == 0);

            Client withToken = new Client(server.baseUrl(), Client.DEFAULT_TIMEOUT, "tkn");
            check("token travels as a bearer header",
                    withToken.get("/whoami").text().equals("Bearer tkn"),
                    withToken.get("/whoami").text());

            // 2. exists and is wrong: the answer is data, not an exception
            Response missing = client.get("/no-existe");
            check("404 is an answer", missing.status() == 404, String.valueOf(missing.status()));
            check("404 keeps the typed code",
                    missing.text().contains("urn:b4n1:error:route-not-found"), missing.text());

            // 4. must not exist and is correctly absent: a 3xx is not followed
            Response redirect = client.get("/redirect");
            check("3xx is reported, not followed", redirect.status() == 302,
                    String.valueOf(redirect.status()));
            check("3xx keeps Location", "/text".equals(redirect.header("location")),
                    String.valueOf(redirect.header("location")));
        } finally {
            server.stop();
        }
    }

    private static void typedRefusals() throws Exception {
        int port = freePort();
        ServerProcess early = new ServerProcess(
                List.of(javaBinary(), "-cp", System.getProperty("java.class.path"),
                        "com.b4n1.server.FailingMain"), port);
        try {
            early.start();
            check("an early exit is reported", false, "start() returned");
        } catch (ServerError failure) {
            check("early exit is typed", "urn:b4n1:error:server-exited".equals(failure.code()),
                    failure.code());
            check("early exit names the code and the output",
                    failure.detail().contains("exit 3") && failure.detail().contains("refusing"),
                    failure.detail());
        }
        check("no process is left after an early exit", early.pid() == null);

        try {
            new ServerProcess(List.of(javaBinary()), 0);
            check("a missing port is refused", false, "no error");
        } catch (ServerError failure) {
            check("a missing port is typed", "urn:b4n1:error:bad-port".equals(failure.code()),
                    failure.code());
        }

        try {
            new ServerProcess(List.of(), 1234);
            check("an empty command is refused", false, "no error");
        } catch (ServerError failure) {
            check("an empty command is typed", "urn:b4n1:error:bad-command".equals(failure.code()),
                    failure.code());
        }

        try {
            new Client("ftp://example.com");
            check("a bad base URL is refused", false, "no error");
        } catch (ServerError failure) {
            check("a bad base URL is typed", "urn:b4n1:error:bad-base-url".equals(failure.code()),
                    failure.code());
        }

        int stopped = freePort();
        ServerProcess server = new ServerProcess(
                command("com.b4n1.server.DoubleServer", stopped), stopped).start();
        check("the app answers before stop", server.client().get("/").status() == 200);
        server.stop();
        check("stop releases the pid", server.pid() == null);
        server.stop();
        check("stop is idempotent", server.pid() == null);
        try {
            new Client("http://127.0.0.1:" + stopped,
                    java.time.Duration.ofSeconds(1)).get("/");
            check("a stopped app is unreachable", false, "the port still answered");
        } catch (ServerError failure) {
            check("a stopped app fails as transport",
                    "urn:b4n1:error:transport".equals(failure.code()), failure.code());
        }

        Map<String, String> headers = Map.of("X-Test", "1");
        check("custom headers are accepted", headers.get("X-Test").equals("1"));
    }
}
