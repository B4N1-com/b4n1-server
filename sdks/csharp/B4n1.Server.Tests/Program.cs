using System;
using System.Collections.Generic;
using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Reflection;
using System.Text.Json;
using System.Threading.Tasks;
using B4n1.Server;

internal static class Program
{
    private static int _pass;
    private static int _fail;

    private static async Task<int> Main(string[] args)
    {
        if (args.Length >= 2 && args[0] == "--double")
        {
            DoubleServer.Run(int.Parse(args[1]));
            return 0;
        }

        Console.WriteLine("== b4n1-server C# SDK ==");
        var port = FreePort();
        using var server = DoubleOn(port);
        server.Start();
        using var client = server.Client();
        client.Timeout = TimeSpan.FromSeconds(5);

        await Check("1. exists and is correct: GET / answers JSON", async () =>
        {
            var answer = await client.GetAsync("/");
            Equal(200, answer.Status, "status");
            var body = answer.Json();
            Equal("double", body.GetProperty("server").GetString(), "server");
            Equal(true, body.GetProperty("ok").GetBoolean(), "ok");
            Equal(answer.Length.ToString(), answer.Header("Content-Length"), "content-length");
        });

        await Check("POST /echo answers 201 with the same body", async () =>
        {
            var answer = await client.PostAsync("/echo", new Dictionary<string, object> { ["a"] = 1 });
            Equal(201, answer.Status, "status");
            Equal(1, answer.Json().GetProperty("a").GetInt32(), "a");
        });

        await Check("a text body decodes as utf8", async () =>
        {
            Equal("hola año", (await client.GetAsync("/text")).Text, "text");
        });

        await Check("HEAD keeps the status and has no body", async () =>
        {
            var answer = await client.HeadAsync("/");
            Equal(200, answer.Status, "status");
            Equal(0, answer.Length, "body length");
        });

        await Check("2. exists and is wrong: 404 is an answer, not a crash", async () =>
        {
            var answer = await client.GetAsync("/no-existe");
            Equal(404, answer.Status, "status");
            if (!answer.Text.Contains("urn:b4n1:error:route-not-found"))
            {
                throw new Exception("typed error missing from the body");
            }
        });

        await Check("4. must not exist and is correctly absent: a 3xx is not followed", async () =>
        {
            var answer = await client.GetAsync("/redirect");
            Equal(302, answer.Status, "status");
            Equal("/text", answer.Header("Location"), "location");
        });

        await Check("the bearer token reaches the server", async () =>
        {
            using var authenticated = server.Client();
            authenticated.Token = "secret";
            var body = (await authenticated.GetAsync("/auth")).Json();
            Equal("Bearer secret", body.GetProperty("authorization").GetString(), "authorization");
        });

        await Check("a non-JSON body is a typed invalid-json", async () =>
        {
            await Expect("invalid-json", async () =>
            {
                var answer = await client.GetAsync("/text");
                answer.Json();
            });
        });

        await Check("an early exit names the reason and leaves no process", () =>
        {
            var process = new ServerProcess(new[] { "sh", "-c", "exit 3" }, FreePort());
            var error = ExpectSync("server-exited", () => process.Start());
            if (!error.Detail.Contains("exit 3"))
            {
                throw new Exception("the exit code is missing from: " + error.Detail);
            }

            Equal(0, process.Pid, "pid");
            return Task.CompletedTask;
        });

        await Check("a port is required and a missing one is typed", () =>
        {
            ExpectSync("bad-port", () => new ServerProcess(new[] { "sh" }, 0));
            ExpectSync("bad-command", () => new ServerProcess(Array.Empty<string>(), 1234));
            ExpectSync("bad-base-url", () => new Client("nope"));
            return Task.CompletedTask;
        });

        await Check("a server that never listens is typed, not a guess", () =>
        {
            var process = new ServerProcess(
                new[] { "sh", "-c", "sleep 5" }, FreePort(),
                readyTimeout: TimeSpan.FromMilliseconds(600));
            ExpectSync("server-not-ready", () => process.Start());
            return Task.CompletedTask;
        });

        await Check("start twice is typed", () =>
        {
            ExpectSync("already-started", () => server.Start());
            return Task.CompletedTask;
        });

        await Check("stop is idempotent and the port stops answering", async () =>
        {
            var port = FreePort();
            var process = DoubleOn(port);
            process.Start();
            using (var probe = process.Client())
            {
                probe.Timeout = TimeSpan.FromSeconds(5);
                Equal(200, (await probe.GetAsync("/")).Status, "status");
            }

            process.Stop();
            Equal(0, process.Pid, "pid");
            process.Stop();
            using var closed = new Client("http://127.0.0.1:" + port);
            closed.Timeout = TimeSpan.FromSeconds(1);
            await Expect("transport", async () => await closed.GetAsync("/"));
        });

        foreach (var (name, body) in ResolverTests.Cases())
        {
            await Check(name, body);
        }

        server.Stop();
        Console.WriteLine(_pass + " passed, " + _fail + " failed");
        return _fail == 0 ? 0 : 1;
    }

    private static ServerProcess DoubleOn(int port)
    {
        var entry = Environment.ProcessPath ?? "dotnet";
        var command = new List<string> { entry };
        if (Path.GetFileNameWithoutExtension(entry).Equals("dotnet", StringComparison.OrdinalIgnoreCase))
        {
            command.Add(Assembly.GetEntryAssembly()!.Location);
        }

        command.Add("--double");
        command.Add(port.ToString());
        return new ServerProcess(command, port);
    }

    private static int FreePort()
    {
        var probe = new TcpListener(IPAddress.Loopback, 0);
        probe.Start();
        var port = ((IPEndPoint)probe.LocalEndpoint).Port;
        probe.Stop();
        return port;
    }

    private static async Task Check(string name, Func<Task> body)
    {
        try
        {
            await body();
            _pass++;
            Console.WriteLine("  ✅ " + name);
        }
        catch (Exception exc)
        {
            _fail++;
            Console.WriteLine("  ❌ " + name + " — " + exc.Message);
        }
    }

    private static void Equal(object? expected, object? actual, string what = "")
    {
        if (!Equals(expected, actual))
        {
            throw new Exception(what + ": expected " + expected + ", got " + actual);
        }
    }

    private static async Task Expect(string code, Func<Task> body)
    {
        try
        {
            await body();
        }
        catch (ServerError error)
        {
            Equal(ServerError.Prefix + code, error.Code, "code");
            return;
        }

        throw new Exception("expected ServerError " + code + ", nothing was raised");
    }

    private static ServerError ExpectSync(string code, Action body)
    {
        try
        {
            body();
        }
        catch (ServerError error)
        {
            Equal(ServerError.Prefix + code, error.Code, "code");
            return error;
        }

        throw new Exception("expected ServerError " + code + ", nothing was raised");
    }
}
