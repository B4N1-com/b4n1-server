package com.b4n1.server;

import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Duration;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.TimeUnit;

/**
 * Start and stop the application process that serves b4n1-server routes.
 *
 * <p>The jewel has no binary, so the process to run is the one the caller built
 * with it: this class spawns that command, waits for the port to accept, and
 * reports an early exit with its own output instead of a timeout guess.
 */
public final class ServerProcess implements AutoCloseable {
    /** Default budget for the port to start accepting. */
    public static final Duration READY_TIMEOUT = Duration.ofSeconds(10);

    private static final long POLL_MILLIS = 50;
    private static final int TAIL_BYTES = 4096;

    private final List<String> command;
    private final String host;
    private final int port;
    private final Map<String, String> env;
    private final Path cwd;
    private final Duration readyTimeout;
    private final String routesPath;
    private final List<String> staticSpecs;

    private Process process;
    private Path log;

    /** Runs the resolved engine binary: {@code b4n1-server serve --addr ...}. */
    public ServerProcess(int port) {
        this(null, port, null, null, READY_TIMEOUT, null, null);
    }

    public ServerProcess(List<String> command, int port) {
        this(command, port, null, null, READY_TIMEOUT, null, null);
    }

    public ServerProcess(List<String> command, int port, Map<String, String> env,
                         Path cwd, Duration readyTimeout) {
        this(command, port, env, cwd, readyTimeout, null, null);
    }

    public ServerProcess(List<String> command, int port, Map<String, String> env,
                         Path cwd, Duration readyTimeout, String routesPath,
                         List<String> staticSpecs) {
        if (command != null && command.isEmpty()) {
            throw new ServerError("bad-command", "empty command");
        }
        if (port <= 0) {
            throw new ServerError("bad-port", "a listening port is required, got " + port);
        }
        this.command = command == null ? null : new ArrayList<>(command);
        this.host = "127.0.0.1";
        this.port = port;
        this.env = env;
        this.cwd = cwd;
        this.readyTimeout = readyTimeout == null ? READY_TIMEOUT : readyTimeout;
        this.routesPath = routesPath;
        this.staticSpecs = staticSpecs == null ? new ArrayList<>() : new ArrayList<>(staticSpecs);
    }

    private List<String> resolvedCommand() {
        if (command != null) {
            return command;
        }
        Map<String, String> effective = new HashMap<>(System.getenv());
        if (env != null) {
            effective.putAll(env);
        }
        String binary = Resolver.resolve(Resolver.VERSION, effective);
        List<String> args = new ArrayList<>();
        args.add(binary);
        args.add("serve");
        args.add("--addr");
        args.add(host + ":" + port);
        if (routesPath != null) {
            args.add("--routes");
            args.add(routesPath);
        }
        for (String spec : staticSpecs) {
            args.add("--static");
            args.add(spec);
        }
        return args;
    }

    /** Where the app answers, e.g. {@code http://127.0.0.1:8600}. */
    public String baseUrl() {
        return "http://" + host + ":" + port;
    }

    /** A client already pointed at this process. */
    public Client client() {
        return new Client(baseUrl());
    }

    /** Spawn, then return only once the port accepts. */
    public ServerProcess start() {
        if (process != null) {
            throw new ServerError("already-started", "this ServerProcess is running");
        }
        List<String> launch = resolvedCommand();
        try {
            // The child's output goes to a file, never to a pipe: nobody drains
            // it while we poll, and a full pipe would block the app instead of us.
            log = Files.createTempFile("b4n1-server-", ".log");
            ProcessBuilder builder = new ProcessBuilder(launch);
            builder.redirectErrorStream(true);
            builder.redirectOutput(log.toFile());
            if (cwd != null) {
                builder.directory(cwd.toFile());
            }
            if (env != null) {
                builder.environment().putAll(env);
            }
            process = builder.start();
        } catch (IOException failure) {
            throw new ServerError("spawn-failed", launch.get(0) + ": " + failure.getMessage());
        }
        long deadline = System.nanoTime() + readyTimeout.toNanos();
        while (true) {
            if (!process.isAlive()) {
                String detail = "exit " + process.exitValue() + "; output: " + tail();
                stop();
                throw new ServerError("server-exited", detail);
            }
            if (accepting()) {
                return this;
            }
            if (System.nanoTime() >= deadline) {
                String detail = "no answer on " + baseUrl() + " after "
                        + readyTimeout.toMillis() + "ms; output: " + tail();
                stop();
                throw new ServerError("server-not-ready", detail);
            }
            try {
                Thread.sleep(POLL_MILLIS);
            } catch (InterruptedException interrupted) {
                Thread.currentThread().interrupt();
                stop();
                throw new ServerError("interrupted", "waiting for " + baseUrl());
            }
        }
    }

    private boolean accepting() {
        try (Socket socket = new Socket()) {
            socket.connect(new InetSocketAddress(host, port), 250);
            return true;
        } catch (IOException refused) {
            return false;
        }
    }

    /** The last bytes the app printed, stripped — the reason an exit happened. */
    public String tail() {
        if (log == null) {
            return "";
        }
        try {
            byte[] all = Files.readAllBytes(log);
            int from = Math.max(0, all.length - TAIL_BYTES);
            return new String(all, from, all.length - from, StandardCharsets.UTF_8).trim();
        } catch (IOException unreadable) {
            return "";
        }
    }

    /** Terminate, then kill if it ignores the signal. Safe to call twice. */
    public ServerProcess stop() {
        Process current = process;
        process = null;
        if (current != null && current.isAlive()) {
            current.descendants().forEach(ProcessHandle::destroy);
            current.destroy();
            try {
                if (!current.waitFor(5, TimeUnit.SECONDS)) {
                    current.destroyForcibly();
                    current.waitFor(5, TimeUnit.SECONDS);
                }
            } catch (InterruptedException interrupted) {
                Thread.currentThread().interrupt();
                current.destroyForcibly();
            }
        }
        if (log != null) {
            try {
                Files.deleteIfExists(log);
            } catch (IOException ignored) {
                // A leftover temp file is not a reason to fail a stop.
            }
            log = null;
        }
        return this;
    }

    /** The pid, or {@code null} when nothing is running. */
    public Long pid() {
        return process == null ? null : process.pid();
    }

    @Override
    public void close() {
        stop();
    }
}
