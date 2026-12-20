# Star API — the b4n1-server launch example

A complete catalog API written in B4N1Lang and served by **b4n1-server**:
b4n1-server is a jewel of B4N1Lang, linked into the application binary. There
is no SDK to install and no separate server process to supervise.

## What it answers

| Request | Status | What it proves |
|---|---|---|
| `GET /` | 200 | HTML page that links `/static/app.css` |
| `GET /healthz` | 200 | JSON liveness probe (`{"ok":"true"}`) |
| `GET /api/status` | 200 | JSON service description |
| `GET /api/items` | 200 | JSON list of two items |
| `GET /api/items/1` | 200 | Path capture (`{id}`) returns the item |
| `GET /api/items/99` | 404 | Unknown item answers a typed JSON 404 |
| `POST /api/items` `{"name":"cable"}` | 201 | JSON body field read by name |
| `POST /api/items` `{}` | 400 | Missing field answers `urn:b4n1:error:param-ausente` |
| `GET /static/app.css` | 200 | Static asset with `Cache-Control: immutable` |
| `HEAD /` | 200 | Headers with no body |
| `PUT /api/items/1` | 405 | Wrong verb answers `405` with `Allow` |
| `GET /nope` | 404 | Unknown path answers the same typed JSON 404 |
| `GET /static/../main.bl` | 404 | Path traversal is refused |

## Run

```bash
B4N1_HTTP_ENGINE=jewel b4n1-lang compile main.bl star-api
B4N1_PORT=8600 B4N1_BIND=127.0.0.1 B4N1_RUNTIME_STATIC_DIR=./static ./star-api
curl -s http://127.0.0.1:8600/api/status
```

## Live verification

```bash
bash verify.sh
```

`verify.sh` first asserts the runtime library exports the API the compiler
emits (`Response::add_header`), then compiles the example with the b4n1-server
transport, starts it on a free loopback port, asserts every answer in the table
above (four states: exists and correct, exists and incorrect, should exist, must
not exist), measures throughput with the server's own load client and prints
`METRIC` lines. Exit 0 only when every check passes.

## Files

- `main.bl` — the whole API (routes, write route, 404 entity).
- `static/app.css` — the static asset served under `/static/`.
- `verify.sh` — the live check and measurement.
