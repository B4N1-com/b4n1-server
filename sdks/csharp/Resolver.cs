using System;
using System.Collections.Generic;
using System.IO;
using System.Net.Http;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text;

namespace B4n1.Server
{
    /// <summary>Typed resolution failure (the message prefix is the code).</summary>
    public sealed class ResolveError : Exception
    {
        public ResolveError(string message) : base(message)
        {
        }
    }

    /// <summary>
    /// Locate the <c>b4n1-server</c> engine without embedding it:
    /// <c>B4N1_SERVER_BIN</c> -> verified cache -> release asset + SHA256SUMS.
    /// </summary>
    public static class Resolver
    {
        public const string BinEnv = "B4N1_SERVER_BIN";
        public const string CacheEnv = "B4N1_SERVER_CACHE_DIR";
        public const string BaseEnv = "B4N1_SERVER_RELEASE_BASE_URL";
        public const string Crate = "b4n1-server";
        public const string AssetPrefix = "b4n1-server";
        public const string DefaultBase = "https://github.com/B4N1-com/b4n1-server/releases/download";

        public static readonly string[] Published =
        {
            "linux-amd64", "linux-arm64", "linux-ia32",
            "macos-x64", "macos-arm64",
            "windows-amd64", "windows-ia32",
        };

        public static string? PlatformKey()
        {
            string? arch = RuntimeInformation.ProcessArchitecture switch
            {
                Architecture.X64 => "amd64",
                Architecture.Arm64 => "arm64",
                Architecture.X86 => "ia32",
                _ => null,
            };
            if (arch == null)
            {
                return null;
            }

            if (RuntimeInformation.IsOSPlatform(OSPlatform.Linux))
            {
                return "linux-" + arch;
            }

            if (RuntimeInformation.IsOSPlatform(OSPlatform.OSX))
            {
                return "macos-" + (arch == "arm64" ? "arm64" : "x64");
            }

            if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
            {
                return "windows-" + arch;
            }

            return null;
        }

        public static string AssetName(string plat) =>
            plat.StartsWith("windows-", StringComparison.Ordinal)
                ? AssetPrefix + "-" + plat + ".exe"
                : AssetPrefix + "-" + plat;

        public static string CacheRoot()
        {
            var overrideValue = (Environment.GetEnvironmentVariable(CacheEnv) ?? "").Trim();
            if (overrideValue.Length > 0)
            {
                return ExpandHome(overrideValue);
            }

            var home = Environment.GetFolderPath(Environment.SpecialFolder.UserProfile);
            if (RuntimeInformation.IsOSPlatform(OSPlatform.Windows))
            {
                var local = Environment.GetEnvironmentVariable("LOCALAPPDATA");
                return string.IsNullOrEmpty(local) ? Path.Combine(home, "AppData", "Local") : local!;
            }

            if (RuntimeInformation.IsOSPlatform(OSPlatform.OSX))
            {
                return Path.Combine(home, "Library", "Caches");
            }

            var xdg = Environment.GetEnvironmentVariable("XDG_CACHE_HOME");
            return string.IsNullOrEmpty(xdg) ? Path.Combine(home, ".cache") : xdg!;
        }

        public static string Sha256Of(string path)
        {
            using var stream = File.OpenRead(path);
            return Convert.ToHexString(SHA256.HashData(stream)).ToLowerInvariant();
        }

        public static Dictionary<string, string> ParseSums(string text)
        {
            var result = new Dictionary<string, string>(StringComparer.Ordinal);
            foreach (var raw in text.Split('\n'))
            {
                var parts = raw.Trim().Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries);
                if (parts.Length != 2)
                {
                    continue;
                }

                var name = parts[1].StartsWith("*", StringComparison.Ordinal) ? parts[1].Substring(1) : parts[1];
                result[name] = parts[0].ToLowerInvariant();
            }

            return result;
        }

        private static string ExpandHome(string value) =>
            value.StartsWith("~", StringComparison.Ordinal)
                ? Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.UserProfile), value.Substring(1).TrimStart('/', '\\'))
                : value;

        private static string Instructions(string? plat, string version, string asset)
        {
            var shown = plat ?? "<unsupported platform>";
            var dir = Path.Combine(CacheRoot(), "b4n1", Crate, version, shown);
            return $"download {asset} and SHA256SUMS from v{version} ({DefaultBase}/v{version}/), " +
                   $"put them in {dir} or set {BinEnv} to the binary path";
        }

        private static byte[] Download(string url)
        {
            using var client = new HttpClient { Timeout = TimeSpan.FromSeconds(60) };
            using var response = client.GetAsync(url).GetAwaiter().GetResult();
            if (!response.IsSuccessStatusCode)
            {
                throw new IOException($"{url} answered {(int)response.StatusCode}");
            }

            return response.Content.ReadAsByteArrayAsync().GetAwaiter().GetResult();
        }

        public static string Resolve(string version)
        {
            var envBin = (Environment.GetEnvironmentVariable(BinEnv) ?? "").Trim();
            if (envBin.Length > 0)
            {
                var path = ExpandHome(envBin);
                if (File.Exists(path))
                {
                    return Path.GetFullPath(path);
                }

                throw new ResolveError(
                    $"server-binary-not-found: {BinEnv}={envBin} does not exist " +
                    "(this variable is the offline door and does not fall back)");
            }

            var plat = PlatformKey();
            if (plat == null)
            {
                throw new ResolveError(
                    $"server-unsupported-platform: {RuntimeInformation.OSDescription} is not published; " +
                    $"release platforms: {string.Join(", ", Published)}");
            }

            var asset = AssetName(plat);
            var dir = Path.Combine(CacheRoot(), "b4n1", Crate, version, plat);
            var binary = Path.Combine(dir, asset);
            var sumsFile = Path.Combine(dir, "SHA256SUMS");

            if (File.Exists(binary) && File.Exists(sumsFile))
            {
                var sums = ParseSums(File.ReadAllText(sumsFile));
                if (sums.TryGetValue(asset, out var expected) && Sha256Of(binary) == expected)
                {
                    return binary;
                }

                File.Delete(binary);
            }

            var baseUrl = (Environment.GetEnvironmentVariable(BaseEnv) ?? DefaultBase).TrimEnd('/');
            var tag = $"{baseUrl}/v{version}";
            var hint = Instructions(plat, version, asset);
            try
            {
                Directory.CreateDirectory(dir);
            }
            catch (Exception exc)
            {
                throw new ResolveError($"server-download-failed: cannot create cache {dir}: {exc.Message}. {hint}");
            }

            var tmpBin = Path.Combine(dir, $".{asset}.part");
            var tmpSums = Path.Combine(dir, ".SHA256SUMS.part");
            try
            {
                File.WriteAllBytes(tmpSums, Download($"{tag}/SHA256SUMS"));
                File.WriteAllBytes(tmpBin, Download($"{tag}/{asset}"));
            }
            catch (Exception)
            {
                TryDelete(tmpBin);
                TryDelete(tmpSums);
                throw new ResolveError(
                    $"server-download-failed: cannot download {asset} from {tag} " +
                    $"(no network or the release does not exist yet). {hint}");
            }

            var map = ParseSums(File.ReadAllText(tmpSums));
            if (!map.TryGetValue(asset, out var checksum))
            {
                TryDelete(tmpBin);
                TryDelete(tmpSums);
                throw new ResolveError($"server-checksum-missing: SHA256SUMS of v{version} does not list {asset}. {hint}");
            }

            var got = Sha256Of(tmpBin);
            if (got != checksum)
            {
                TryDelete(tmpBin);
                TryDelete(tmpSums);
                throw new ResolveError(
                    $"server-checksum-mismatch: {asset} expected {checksum} and got {got}; " +
                    "it is NOT executed (download it again from the official release)");
            }

            if (!OperatingSystem.IsWindows())
            {
                File.SetUnixFileMode(tmpBin,
                    UnixFileMode.UserRead | UnixFileMode.UserWrite | UnixFileMode.UserExecute |
                    UnixFileMode.GroupRead | UnixFileMode.GroupExecute |
                    UnixFileMode.OtherRead | UnixFileMode.OtherExecute);
            }

            File.Move(tmpSums, sumsFile, true);
            File.Move(tmpBin, binary, true);
            return binary;
        }

        private static void TryDelete(string path)
        {
            try
            {
                File.Delete(path);
            }
            catch (IOException)
            {
                // Nothing to delete is not a failure.
            }
        }
    }
}
