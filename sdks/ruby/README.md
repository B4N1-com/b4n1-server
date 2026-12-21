# b4n1-server for Ruby

HTTP client and process control for an application served by `b4n1-server`.
Standard library only: the gem has no dependencies.

## Install

```bash
gem install b4n1server
```

```ruby
require "b4n1_server"

client = B4n1::Server::Client.new("http://127.0.0.1:8080", timeout: 5)
answer = client.get("/healthz")
raise "unhealthy: #{answer.status}" unless answer.status == 200
```

## What it does

`b4n1-server` is a link-time library: it ships no binary of its own, so what
this client talks to is the application you built with it.

- `Client#get/post/put/delete/head` — one call, one `Response`.
- `Response` carries `status`, `headers` (lower-cased names), `body`, plus
  `text`, `json` and `header(name)`.
- A 3xx, 4xx or 5xx is a **real answer**, never an exception: the client does
  not follow redirects, because the server decides status and `Location`.
- Only a failure to speak HTTP at all raises `ServerError`, with the typed
  reason in `code` (`urn:b4n1:error:transport`, `bad-base-url`, …).

## Starting the app for a test

```ruby
process = B4n1::Server::ServerProcess.new(["./myapp", "8080"], port: 8080)
process.start                      # returns when the port accepts
client = process.client(timeout: 5)
# …
process.stop                       # safe to call twice
```

`start` reports an early exit with the child's own output
(`urn:b4n1:error:server-exited`) instead of a timeout guess, and a port that
never accepts is `server-not-ready`. The child runs in its own process group,
so `stop` never signals the Ruby process running it.

## Test

```bash
ruby -Ilib test/run.rb
```

Offline: the "server" is a stdlib socket double launched through
`ServerProcess`, so the suite exercises the same code path a caller uses.

## License

Business Source License 1.1 — see `LICENSE`. Binary use is covered by
`EULA.txt`.
