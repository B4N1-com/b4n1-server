# Examples

One runnable example and one measured question, no dependencies.

| Example | Question it answers | Run |
|---|---|---|
| `star-api/` | What does a **complete catalog API** answer when served by b4n1-server? | `bash examples/star-api/verify.sh` (routes, path capture, JSON write, static, typed `404`) |

`star-api` is checked in the source repository, where the example program and
the load client are available. The answer contract it asserts is the one the
SDK serves: status codes, `HEAD`, `405` with `Allow`, static caching and the
typed `404` body.

Throughput is measured with the engine's own load client, in a different
process from the server, and counts only delivered responses. The numbers and
the exact command live in [`docs/performance.md`](../docs/performance.md).
