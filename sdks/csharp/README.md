# b4n1-server for C#

HTTP client and process control for an application served by `b4n1-server`.
Zero package references: `System.Text.Json` and `HttpClient` are part of the
.NET runtime, so installing this package adds no dependency of its own.

## Install

```bash
dotnet add package B4n1.Server
```

```csharp
using B4n1.Server;

using var client = new Client("http://127.0.0.1:8080");
var answer = await client.GetAsync("/healthz");
if (answer.Status != 200)
{
    throw new Exception("unhealthy: " + answer.Status + " " + answer.Text);
}
```

## What it does

`b4n1-server` is a link-time library: it ships no binary of its own, so what
this client talks to is the application you built with it.

- `Client.GetAsync/PostAsync/PutAsync/DeleteAsync/HeadAsync` — one call, one
  `Response`.
- `Response` carries `Status`, `Body`, `Length`, plus `Text`, `Header(name)`,
  `Json()` (a `JsonElement` tree) and `Json<T>()` (deserialized).
- A 3xx, 4xx or 5xx is a **real answer**, never an exception: the client does
  not follow redirects, because the server decides status and `Location`.
- Only a failure to speak HTTP at all raises `ServerError`, with the typed
  reason in `Code` (`urn:b4n1:error:transport`, `bad-base-url`, …).

## Starting the app for a test

```csharp
using var process = new ServerProcess(new[] { "./myapp", "8080" }, 8080);
process.Start();                 // returns when the port accepts
using var client = process.Client();
// …
process.Stop();                  // safe to call twice
```

`Start` reports an early exit with the child's own output
(`urn:b4n1:error:server-exited`) instead of a timeout guess, and a port that
never accepts is `server-not-ready`. On Unix `Stop` sends `SIGTERM` and kills
after the grace window; on Windows there is no `SIGTERM`, so the grace window
expires and the process tree is killed.

## Target

`net8.0`. That is what lets the SDK use the runtime's JSON support with zero
package references; a consumer below .NET 8 cannot use this package.

## Test

```bash
dotnet run --project B4n1.Server.Tests -c Release
```

Offline: the "server" is the test executable re-launched as a socket HTTP
double and started through `ServerProcess`, so the suite exercises the same
code path a caller uses.

## License

Business Source License 1.1 — see `LICENSE`. Binary use is covered by
`EULA.txt`.
