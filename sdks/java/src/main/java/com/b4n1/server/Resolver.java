package com.b4n1.server;

import java.io.IOException;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.Paths;
import java.nio.file.StandardCopyOption;
import java.security.MessageDigest;
import java.security.NoSuchAlgorithmException;
import java.time.Duration;
import java.util.Arrays;
import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * Resolver — locate the {@code b4n1-server} engine without embedding it.
 *
 * <p>{@code B4N1_SERVER_BIN} (explicit path) wins; else a verified cache
 * {@code <cache>/b4n1/b4n1-server/<version>/<platform>/<asset>} next to its
 * {@code SHA256SUMS}; else download both from the same release tag, verify
 * SHA-256 BEFORE executing, then cache.
 */
public final class Resolver {
    /** The SDK version. `sdk bump` rewrites it with the crate version. */
    public static final String VERSION = "0.1.0";
    public static final String BIN_ENV = "B4N1_SERVER_BIN";
    public static final String CACHE_ENV = "B4N1_SERVER_CACHE_DIR";
    public static final String BASE_ENV = "B4N1_SERVER_RELEASE_BASE_URL";
    public static final String CRATE = "b4n1-server";
    public static final String ASSET_PREFIX = "b4n1-server";
    public static final String DEFAULT_BASE =
            "https://github.com/B4N1-com/b4n1-server/releases/download";
    public static final List<String> PUBLISHED = Arrays.asList(
            "linux-amd64", "linux-arm64", "linux-ia32", "macos-x64", "macos-arm64",
            "windows-amd64", "windows-ia32");

    /** Typed resolution failure (the message prefix is the code). */
    public static final class ResolveError extends RuntimeException {
        public ResolveError(String message) {
            super(message);
        }
    }

    private Resolver() {
    }

    /** This machine as a published platform, or {@code null}. */
    public static String platformKey() {
        return platformKey(System.getProperty("os.name"), System.getProperty("os.arch"));
    }

    public static String platformKey(String osName, String arch) {
        String os = osName == null ? "" : osName.toLowerCase(Locale.ROOT);
        String mach = arch == null ? "" : arch.toLowerCase(Locale.ROOT);
        String mapped = null;
        if ("x86_64".equals(mach) || "amd64".equals(mach)) {
            mapped = "amd64";
        } else if ("aarch64".equals(mach) || "arm64".equals(mach)) {
            mapped = "arm64";
        } else if ("i386".equals(mach) || "i686".equals(mach) || "x86".equals(mach)) {
            mapped = "ia32";
        }
        if (mapped == null) {
            return null;
        }
        if (os.contains("linux")) {
            return "linux-" + mapped;
        }
        if (os.contains("mac") || os.contains("darwin")) {
            return "macos-" + ("arm64".equals(mapped) ? "arm64" : "x64");
        }
        if (os.contains("windows")) {
            return "windows-" + mapped;
        }
        return null;
    }

    public static String assetName(String plat) {
        return plat.startsWith("windows-")
                ? ASSET_PREFIX + "-" + plat + ".exe"
                : ASSET_PREFIX + "-" + plat;
    }

    public static String cacheRoot() {
        return cacheRoot(System.getenv());
    }

    static String cacheRoot(Map<String, String> env) {
        String override = env.getOrDefault(CACHE_ENV, "").trim();
        if (!override.isEmpty()) {
            return expandHome(override);
        }
        String home = env.getOrDefault("HOME", System.getProperty("user.home", "."));
        String os = System.getProperty("os.name", "").toLowerCase(Locale.ROOT);
        if (os.contains("windows")) {
            String local = env.get("LOCALAPPDATA");
            return local != null && !local.isEmpty() ? local : home + "/AppData/Local";
        }
        if (os.contains("mac") || os.contains("darwin")) {
            return home + "/Library/Caches";
        }
        String xdg = env.getOrDefault("XDG_CACHE_HOME", "");
        return xdg.isEmpty() ? home + "/.cache" : xdg;
    }

    private static String expandHome(String value) {
        if (value.startsWith("~")) {
            return System.getProperty("user.home", "") + value.substring(1);
        }
        return value;
    }

    public static String sha256Of(Path path) {
        try {
            MessageDigest digest = MessageDigest.getInstance("SHA-256");
            byte[] hash = digest.digest(Files.readAllBytes(path));
            StringBuilder hex = new StringBuilder(hash.length * 2);
            for (byte b : hash) {
                hex.append(String.format("%02x", b));
            }
            return hex.toString();
        } catch (IOException | NoSuchAlgorithmException failure) {
            throw new ResolveError("download-error: cannot read " + path + ": " + failure.getMessage());
        }
    }

    public static Map<String, String> parseSums(String text) {
        Map<String, String> out = new HashMap<>();
        for (String line : text.split("\\r?\\n")) {
            String trimmed = line.trim();
            String[] parts = trimmed.split("\\s+");
            if (parts.length != 2) {
                continue;
            }
            String name = parts[1].startsWith("*") ? parts[1].substring(1) : parts[1];
            out.put(name, parts[0].toLowerCase(Locale.ROOT));
        }
        return out;
    }

    private static String instructions(String plat, String version, String asset, Map<String, String> env) {
        String shown = plat == null ? "<unsupported platform>" : plat;
        String dir = cacheRoot(env) + "/b4n1/" + CRATE + "/" + version + "/" + shown;
        return "download " + asset + " and SHA256SUMS from v" + version
                + " (" + DEFAULT_BASE + "/v" + version + "/), put them in " + dir
                + " or set " + BIN_ENV + " to the binary path";
    }

    private static byte[] download(String url) {
        try {
            HttpClient client = HttpClient.newBuilder()
                    .followRedirects(HttpClient.Redirect.NORMAL)
                    .connectTimeout(Duration.ofSeconds(60))
                    .build();
            HttpRequest request = HttpRequest.newBuilder(URI.create(url))
                    .timeout(Duration.ofSeconds(60))
                    .GET()
                    .build();
            HttpResponse<byte[]> response = client.send(request, HttpResponse.BodyHandlers.ofByteArray());
            if (response.statusCode() != 200) {
                throw new IOException("http " + response.statusCode());
            }
            return response.body();
        } catch (IOException failure) {
            throw new ResolveError("download-error: " + failure.getMessage());
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            throw new ResolveError("download-error: interrupted");
        }
    }

    public static String resolve(String version) {
        return resolve(version, System.getenv());
    }

    static String resolve(String version, Map<String, String> env) {
        String envBin = env.getOrDefault(BIN_ENV, "").trim();
        if (!envBin.isEmpty()) {
            Path path = Paths.get(expandHome(envBin));
            if (Files.isRegularFile(path)) {
                return path.toAbsolutePath().toString();
            }
            throw new ResolveError("server-binary-not-found: " + BIN_ENV + "=" + envBin
                    + " does not exist (this variable is the offline door and does not fall back)");
        }
        String plat = platformKey();
        if (plat == null) {
            throw new ResolveError("server-unsupported-platform: "
                    + System.getProperty("os.name") + "/" + System.getProperty("os.arch")
                    + " is not published; release platforms: " + String.join(", ", PUBLISHED));
        }
        String asset = assetName(plat);
        Path dir = Paths.get(cacheRoot(env), "b4n1", CRATE, version, plat);
        Path binary = dir.resolve(asset);
        Path sumsFile = dir.resolve("SHA256SUMS");
        if (Files.isRegularFile(binary) && Files.isRegularFile(sumsFile)) {
            try {
                Map<String, String> sums = parseSums(
                        new String(Files.readAllBytes(sumsFile), StandardCharsets.UTF_8));
                String expected = sums.get(asset);
                if (expected != null && sha256Of(binary).equals(expected)) {
                    return binary.toAbsolutePath().toString();
                }
            } catch (IOException ignored) {
                // Unreadable cache: fall through and download again.
            }
            deleteQuietly(binary);
        }
        String base = env.getOrDefault(BASE_ENV, DEFAULT_BASE).replaceAll("/+$", "");
        String tag = base + "/v" + version;
        String hint = instructions(plat, version, asset, env);
        try {
            Files.createDirectories(dir);
        } catch (IOException failure) {
            throw new ResolveError("server-download-failed: cannot create cache " + dir + ": "
                    + failure.getMessage() + ". " + hint);
        }
        Path tmpBin = dir.resolve("." + asset + ".part");
        Path tmpSums = dir.resolve(".SHA256SUMS.part");
        try {
            Files.write(tmpSums, download(tag + "/SHA256SUMS"));
            Files.write(tmpBin, download(tag + "/" + asset));
        } catch (IOException | ResolveError failure) {
            deleteQuietly(tmpBin);
            deleteQuietly(tmpSums);
            throw new ResolveError("server-download-failed: cannot download " + asset + " from " + tag
                    + " (no network or the release does not exist yet). " + hint);
        }
        String expected;
        try {
            expected = parseSums(new String(Files.readAllBytes(tmpSums), StandardCharsets.UTF_8)).get(asset);
        } catch (IOException failure) {
            deleteQuietly(tmpBin);
            deleteQuietly(tmpSums);
            throw new ResolveError("server-checksum-missing: cannot read SHA256SUMS. " + hint);
        }
        if (expected == null) {
            deleteQuietly(tmpBin);
            deleteQuietly(tmpSums);
            throw new ResolveError("server-checksum-missing: SHA256SUMS of v" + version
                    + " does not list " + asset + ". " + hint);
        }
        String got = sha256Of(tmpBin);
        if (!got.equals(expected)) {
            deleteQuietly(tmpBin);
            deleteQuietly(tmpSums);
            throw new ResolveError("server-checksum-mismatch: " + asset + " expected " + expected
                    + " and got " + got + "; it is NOT executed (download it again from the official release)");
        }
        tmpBin.toFile().setExecutable(true, false);
        try {
            Files.move(tmpSums, sumsFile, StandardCopyOption.REPLACE_EXISTING);
            Files.move(tmpBin, binary, StandardCopyOption.REPLACE_EXISTING);
        } catch (IOException failure) {
            throw new ResolveError("server-download-failed: cannot install " + binary
                    + ": " + failure.getMessage());
        }
        return binary.toAbsolutePath().toString();
    }

    private static void deleteQuietly(Path path) {
        try {
            Files.deleteIfExists(path);
        } catch (IOException ignored) {
            // Nothing to delete is not a failure.
        }
    }
}
