using System;
using System.Collections.Generic;
using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Reflection;
using System.Text;
using System.Threading;
using System.Threading.Tasks;
using B4n1.Server;

/// <summary>
/// Resolver contract (four states) and the default engine path for the C# SDK.
/// </summary>
internal static class ResolverTests
{
    private const string FakeEngine = "#!/bin/sh\n" +
        "echo \"engine $*\" >> \"$B4N1_FIXTURE_MARKER\"\n" +
        "port=\"\"\nprev=\"\"\n" +
        "for arg in \"$@\"; do if [ \"$prev\" = \"--addr\" ]; then port=\"${arg##*:}\"; fi; prev=\"$arg\"; done\n" +
        "if [ -n \"$port\" ]; then exec \"$DOTNET_FOR_ENGINE\" --double \"$port\"; fi\n" +
        "echo \"b4n1-server " + SdkInfo.Version + "\"\n";

    public static IEnumerable<(string Name, Func<Task> Body)> Cases()
    {
        var root = Path.Combine(Path.GetTempPath(), "b4n1-server-cs-fixture-" + Guid.NewGuid().ToString("N"));
        var tag = Path.Combine(root, "v" + SdkInfo.Version);
        Directory.CreateDirectory(tag);
        var plat = Resolver.PlatformKey()!;
        var asset = Resolver.AssetName(plat);
        var engine = Path.Combine(tag, asset);
        File.WriteAllText(engine, FakeEngine);
        MakeExecutable(engine);

        var sumsText = Resolver.Sha256Of(engine) + "  " + asset + "\n";
        var sums = Path.Combine(tag, "SHA256SUMS");
        File.WriteAllText(sums, sumsText);
        var (baseUrl, stop) = ServeFixture(root);
        var dead = "http://127.0.0.1:1";

        yield return ("resolver helper: parseSums, assetName, platformKey", () =>
        {
            var parsed = Resolver.ParseSums("abc123  one.bin\ndef456 *two.exe\nbad line here\n");
            Equal("abc123", parsed["one.bin"], "one");
            Equal("def456", parsed["two.exe"], "two");
            Equal("b4n1-server-linux-amd64", Resolver.AssetName("linux-amd64"), "asset");
            Equal("b4n1-server-windows-amd64.exe", Resolver.AssetName("windows-amd64"), "win asset");
            if (Resolver.PlatformKey() == null)
            {
                throw new Exception("this platform is not published");
            }
            return Task.CompletedTask;
        });

        yield return ("a. empty cache downloads, verifies, caches and executes", async () =>
        {
            var cache = NewCache();
            var marker = Path.Combine(cache, "marker");
            var found = "";
            await WithEnv(new Dictionary<string, string?>
            {
                [Resolver.CacheEnv] = cache,
                [Resolver.BaseEnv] = baseUrl,
                ["B4N1_FIXTURE_MARKER"] = marker,
                ["DOTNET_FOR_ENGINE"] = Environment.ProcessPath ?? "dotnet",
            }, () =>
            {
                found = Resolver.Resolve(SdkInfo.Version);
                using var run = System.Diagnostics.Process.Start(new System.Diagnostics.ProcessStartInfo(found, "--version")
                {
                    RedirectStandardOutput = true,
                    RedirectStandardError = true,
                })!;
                run.WaitForExit();
                Equal(0, run.ExitCode, "engine exit");
                return Task.CompletedTask;
            });
            Equal(Path.Combine(cache, "b4n1", "b4n1-server", SdkInfo.Version, plat, asset), found, "path");
            if (!File.Exists(marker) || !File.ReadAllText(marker).Contains("engine --version"))
            {
                throw new Exception("the engine did not execute");
            }
        });

        yield return ("b. full cache works with the release URL dead", async () =>
        {
            var cache = NewCache();
            var first = "";
            var second = "";
            await WithEnv(new Dictionary<string, string?>
            {
                [Resolver.CacheEnv] = cache,
                [Resolver.BaseEnv] = baseUrl,
            }, () =>
            {
                first = Resolver.Resolve(SdkInfo.Version);
                return Task.CompletedTask;
            });
            await WithEnv(new Dictionary<string, string?>
            {
                [Resolver.CacheEnv] = cache,
                [Resolver.BaseEnv] = dead,
            }, () =>
            {
                second = Resolver.Resolve(SdkInfo.Version);
                return Task.CompletedTask;
            });
            Equal(first, second, "path");
        });

        yield return ("c. bad checksum fails typed and never executes", async () =>
        {
            var cache = NewCache();
            var marker = Path.Combine(cache, "marker");
            File.WriteAllText(sums, new string('0', 64) + "  " + asset + "\n");
            try
            {
                await WithEnv(new Dictionary<string, string?>
                {
                    [Resolver.CacheEnv] = cache,
                    [Resolver.BaseEnv] = baseUrl,
                    ["B4N1_FIXTURE_MARKER"] = marker,
                }, () =>
                {
                    ExpectResolve("server-checksum-mismatch", () => Resolver.Resolve(SdkInfo.Version));
                    return Task.CompletedTask;
                });
            }
            finally
            {
                File.WriteAllText(sums, sumsText);
            }

            if (File.Exists(Path.Combine(cache, "b4n1", "b4n1-server", SdkInfo.Version, plat, asset)) || File.Exists(marker))
            {
                throw new Exception("a bad checksum was cached or executed");
            }
        });

        yield return ("c2. missing checksum entry fails typed", async () =>
        {
            var cache = NewCache();
            File.WriteAllText(sums, "");
            try
            {
                await WithEnv(new Dictionary<string, string?>
                {
                    [Resolver.CacheEnv] = cache,
                    [Resolver.BaseEnv] = baseUrl,
                }, () =>
                {
                    ExpectResolve("server-checksum-missing", () => Resolver.Resolve(SdkInfo.Version));
                    return Task.CompletedTask;
                });
            }
            finally
            {
                File.WriteAllText(sums, sumsText);
            }
        });

        yield return ("d. explicit binary wins with empty cache and dead URL", async () =>
        {
            var cache = NewCache();
            var explicitPath = Path.Combine(root, "explicit-engine");
            File.WriteAllText(explicitPath, FakeEngine);
            MakeExecutable(explicitPath);
            var found = "";
            await WithEnv(new Dictionary<string, string?>
            {
                [Resolver.BinEnv] = explicitPath,
                [Resolver.CacheEnv] = cache,
                [Resolver.BaseEnv] = dead,
            }, () =>
            {
                found = Resolver.Resolve(SdkInfo.Version);
                return Task.CompletedTask;
            });
            Equal(Path.GetFullPath(explicitPath), found, "path");
        });

        yield return ("missing explicit binary and offline empty cache are typed", async () =>
        {
            await WithEnv(new Dictionary<string, string?>
            {
                [Resolver.BinEnv] = Path.Combine(root, "does-not-exist"),
            }, () =>
            {
                ExpectResolve("server-binary-not-found", () => Resolver.Resolve(SdkInfo.Version));
                return Task.CompletedTask;
            });
            var cache = NewCache();
            await WithEnv(new Dictionary<string, string?>
            {
                [Resolver.CacheEnv] = cache,
                [Resolver.BaseEnv] = dead,
            }, () =>
            {
                var error = ExpectResolve("server-download-failed", () => Resolver.Resolve(SdkInfo.Version));
                if (!error.Message.Contains(asset))
                {
                    throw new Exception("the asset name is missing from: " + error.Message);
                }
                return Task.CompletedTask;
            });
        });

        yield return ("default engine: ServerProcess runs the resolved engine with serve verbs", async () =>
        {
            var explicitPath = Path.Combine(root, "engine-for-process");
            File.WriteAllText(explicitPath, FakeEngine);
            MakeExecutable(explicitPath);
            var cache = NewCache();
            var marker = Path.Combine(cache, "marker");
            var port = FreePort();
            await WithEnv(new Dictionary<string, string?>
            {
                [Resolver.BinEnv] = explicitPath,
                ["B4N1_FIXTURE_MARKER"] = marker,
                ["DOTNET_FOR_ENGINE"] = Environment.ProcessPath ?? "dotnet",
            }, async () =>
            {
                using var server = ServerProcess.Engine(port);
                server.Start();
                using var client = server.Client();
                client.Timeout = TimeSpan.FromSeconds(5);
                var answer = await client.GetAsync("/");
                Equal(200, answer.Status, "status");
                Equal("double", answer.Json().GetProperty("server").GetString(), "server");
            });
            if (!File.ReadAllText(marker).Contains("engine serve --addr"))
            {
                throw new Exception("the engine did not run with serve verbs");
            }
        });

        yield return ("cleanup fixture", () =>
        {
            stop();
            try
            {
                Directory.Delete(root, true);
            }
            catch (IOException)
            {
                // Best effort cleanup.
            }
            return Task.CompletedTask;
        });
    }

    private static void MakeExecutable(string path)
    {
        if (!OperatingSystem.IsWindows())
        {
            File.SetUnixFileMode(path, UnixFileMode.UserRead | UnixFileMode.UserWrite | UnixFileMode.UserExecute |
                UnixFileMode.GroupRead | UnixFileMode.GroupExecute | UnixFileMode.OtherRead | UnixFileMode.OtherExecute);
        }
    }

    private static string NewCache()
    {
        var path = Path.Combine(Path.GetTempPath(), "b4n1-server-cs-cache-" + Guid.NewGuid().ToString("N"));
        Directory.CreateDirectory(path);
        return path;
    }

    private static async Task WithEnv(Dictionary<string, string?> values, Func<Task> body)
    {
        var keys = new HashSet<string> { Resolver.BinEnv, Resolver.CacheEnv, Resolver.BaseEnv, "B4N1_FIXTURE_MARKER" };
        foreach (var key in values.Keys)
        {
            keys.Add(key);
        }

        var saved = new Dictionary<string, string?>();
        foreach (var key in keys)
        {
            saved[key] = Environment.GetEnvironmentVariable(key);
            Environment.SetEnvironmentVariable(key, null);
        }

        foreach (var pair in values)
        {
            Environment.SetEnvironmentVariable(pair.Key, pair.Value);
        }

        try
        {
            await body();
        }
        finally
        {
            foreach (var key in keys)
            {
                Environment.SetEnvironmentVariable(key, saved[key]);
            }
        }
    }

    private static ResolveError ExpectResolve(string code, Func<string> body)
    {
        try
        {
            body();
        }
        catch (ResolveError error)
        {
            if (!error.Message.Contains(code))
            {
                throw new Exception("expected " + code + ", got " + error.Message);
            }
            return error;
        }

        throw new Exception("expected ResolveError " + code + ", nothing was raised");
    }

    private static void Equal(object? expected, object? actual, string what)
    {
        if (!Equals(expected, actual))
        {
            throw new Exception(what + ": expected " + expected + ", got " + actual);
        }
    }

    private static int FreePort()
    {
        var probe = new TcpListener(IPAddress.Loopback, 0);
        probe.Start();
        var port = ((IPEndPoint)probe.LocalEndpoint).Port;
        probe.Stop();
        return port;
    }

    private static (string BaseUrl, Action Stop) ServeFixture(string root)
    {
        var listener = new TcpListener(IPAddress.Loopback, 0);
        listener.Start();
        var port = ((IPEndPoint)listener.LocalEndpoint).Port;
        var thread = new Thread(() =>
        {
            while (true)
            {
                try
                {
                    using var client = listener.AcceptTcpClient();
                    using var stream = client.GetStream();
                    var buffer = new byte[8192];
                    var read = stream.Read(buffer, 0, buffer.Length);
                    var request = Encoding.ASCII.GetString(buffer, 0, read);
                    var parts = request.Split(' ');
                    var path = parts.Length > 1 ? parts[1].TrimStart('/') : "";
                    var file = Path.Combine(root, path);
                    string status = "404 Not Found";
                    var body = Array.Empty<byte>();
                    if (file.StartsWith(root) && File.Exists(file))
                    {
                        status = "200 OK";
                        body = File.ReadAllBytes(file);
                    }

                    var head = Encoding.ASCII.GetBytes(
                        "HTTP/1.1 " + status + "\r\nContent-Length: " + body.Length +
                        "\r\nConnection: close\r\n\r\n");
                    stream.Write(head, 0, head.Length);
                    stream.Write(body, 0, body.Length);
                }
                catch (Exception)
                {
                    if (!listener.Server.IsBound)
                    {
                        return;
                    }
                }
            }
        }) { IsBackground = true };
        thread.Start();
        return ("http://127.0.0.1:" + port, () => listener.Stop());
    }
}
