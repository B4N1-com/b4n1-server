# Performance — measured, with the command

Every number here was produced by the engine's load client over a real socket,
with the server in a different process. The client counts only responses it
actually read and reports `100% delivered` alongside the throughput.

## Star API example (2026-12-20, 4-core laptop)

Measured with `bash examples/star-api/verify.sh`. Loopback, keep-alive, 32
connections, 4,000 requests per connection, no TLS, 100% delivered:

| Probe | req/s | verify.sh probe |
|---|---|---|
| `GET /healthz` | **60,000** | `loadgen --path /healthz --conns 32 --requests 4000` |
| `GET /` | **42,000** | `loadgen --path / --conns 32 --requests 4000` |
| `GET /api/status` | **34,000** | `loadgen --path /api/status --conns 32 --requests 4000` |

`verify.sh` starts the example on a free loopback port and runs the three probes; the `loadgen` line is the same client call.

## What makes the transport fast

| Piece | Effect |
|---|---|
| keep-alive | an order of magnitude over a new socket per request |
| reused per-connection header buffer | no allocation of the header path in the hot loop |
| `TCP_NODELAY` | no Nagle wait on small answers |
| one thread per connection | an idle connection does not starve a busy one |
| connection ceiling | the server cannot become a memory amplifier |

## Routing: the cost is the number of segments, not of routes

The router descends a segment tree: static segment first, then capture, then
wildcard. Dispatching `/a/b/c` costs the same with 32 routes as with 1,024 —
the number of registered routes never enters the lookup. The `405`/`404`
answers scan the table on purpose: they happen once per client mistake, not
once per request.

## Honest limits

Thread per connection, no reactor. A rendered template page costs much more
than a small JSON answer; the page is the number an application cares about.
A throughput number without a machine, a date and a client is a slide; this
page carries all three.
