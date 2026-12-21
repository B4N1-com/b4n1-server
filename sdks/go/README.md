# b4n1-server for Go

HTTP client and process control for an application served by `b4n1-server`.
Standard library only: the module has no dependencies, so `go get` adds nothing
else to your build.

## Install

```bash
go get github.com/B4N1-com/b4n1-server/sdks/go
```

```go
import server "github.com/B4N1-com/b4n1-server/sdks/go"

client, err := server.NewClient("http://127.0.0.1:8080")
if err != nil {
    log.Fatal(err)
}
answer, err := client.Get("/healthz")
if err != nil {
    log.Fatal(err)
}
if answer.Status != 200 {
    log.Fatalf("unhealthy: %d %s", answer.Status, answer.Text())
}
```

## What it does

`b4n1-server` is a link-time library: it ships no binary of its own, so what
this client talks to is the application you built with it.

- `Client.Get/Post/Put/Delete/Head` — one call, one `*Response`.
- `Response` carries `Status`, `Headers`, `Body`, plus `Text()`, `JSON(&v)` and
  `Header(name)`.
- A 3xx, 4xx or 5xx is a **real answer**, never an error: the client does not
  follow redirects, because the server decides status and `Location`.
- Only a failure to speak HTTP at all returns `*ServerError`, with the typed
  reason in `Code` (`urn:b4n1:error:transport`, `bad-base-url`, …).

## Starting the app for a test

```go
process, err := server.NewServerProcess(
    []string{"./myapp", "8080"},
    server.ProcessOptions{Port: 8080},
)
if err != nil {
    log.Fatal(err)
}
if err := process.Start(); err != nil { // returns when the port accepts
    log.Fatal(err)
}
defer process.Stop(5 * time.Second)

client, _ := process.Client()
```

`Start` reports an early exit with the child's own output
(`urn:b4n1:error:server-exited`) instead of a timeout guess, and a port that
never accepts is `server-not-ready`. `Stop` signals the process this object
started, never the Go process running it; a command that spawns children of its
own must manage them.

## Test

```bash
go test ./...
```

Offline: the "server" is the test binary re-executed as an HTTP double and
launched through `ServerProcess`, so the suite exercises the same code path a
caller uses.

## License

Business Source License 1.1 — see `LICENSE`. Binary use is covered by
`EULA.txt`.
