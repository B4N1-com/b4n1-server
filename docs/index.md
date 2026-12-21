# b4n1-server — manual

A web server you start from any of seven thin SDKs over one precompiled engine.
Every function and flag named here exists, and every limit is one the engine has.

Coming from a traditional web framework? [`migration.md`](migration.md) maps
the concerns one by one and lists what is **not** here.

## 1. Install

```bash
pip install b4n1-server
```

Python, JavaScript, Ruby, PHP, Java, C# and Go share the same resolver contract:

1. `B4N1_SERVER_BIN` — an engine binary you already have. A missing file is a
   typed error, never a silent fallback.
2. Verified cache — `<cache>/b4n1/b4n1-server/<version>/<platform>/`.
3. Download — `b4n1-server-<platform>` (plus `.exe` on Windows) and
   `SHA256SUMS` from the GitHub release `v<version>`. The SHA-256 is checked
   before the engine runs.

Overrides: `B4N1_SERVER_CACHE_DIR`, `B4N1_SERVER_RELEASE_BASE_URL`.

## 2. Quick start (Python)

The wrapper writes the route table, starts the engine and waits for the port:

```python
from b4n1_server import ServerProcess

routes = {"routes": [
    {"method": "GET", "path": "/hello", "content_type": "application/json",
     "body": '{"ok":true}'},
    {"method": "GET", "path": "/text", "body": "hola"},
]}

with ServerProcess(port=8600, routes=routes) as server:
    with server.client() as client:
        answer = client.get("/hello")
        print(answer.status, answer.json())
```

Serve static files under a prefix with `static=["/assets=./public"]`. Start the
engine with its built-in reference app (no `routes`) to check the wire:

```python
with ServerProcess(port=8600) as server:
    with server.client() as client:
        print(client.get("/api/items").json())
```

`ServerProcess` waits until the port accepts before returning. If the engine
exits early, the wrapper raises a typed error with the last lines it printed.

## 3. Routes as data

The route table is JSON: a `routes` array. Each entry declares `method`
(default `GET`), `path` (must start with `/`), `status` (default `200`),
`content_type`, `headers` (string values) and `body`.

Static folders are added to the same router with `--static PREFIX=DIR`:

```bash
b4n1-server serve --addr 127.0.0.1:8600 --routes routes.json --static /assets=./public
```

The engine reads `B4N1_BIND` (default `127.0.0.1`) and `B4N1_PORT` (default
`8600`) when `--addr` is absent. `b4n1-server --version` prints its version.

## 4. Built-in reference app

With no `--routes` the engine serves a small reference app:

| Request | Answer |
|---|---|
| `GET /` | HTML page |
| `GET /api/items` | JSON list |
| `GET /items/{id}` | JSON with the captured `id` |
| `POST /login` | `200`, sets a session cookie with secure defaults |
| anything else | typed `404` JSON body |

## 5. The HTTP contract

- A path that exists for another verb answers `405` with `Allow`, not `404`.
- An unknown path answers a typed JSON `404` (`urn:b4n1:error:not-found`).
- `HEAD` returns the same headers and no body.
- Static files answer with `Cache-Control` and immutable caching; path
  traversal is refused.
- A chunked request body is refused with `501`; an oversized header answers
  `431`.
- The engine decides status, headers and body — not a proxy.

## 6. Limits

- No reactor: one thread per connection. Thousands of connections are fine;
  hundreds of thousands are not.
- HTTP/1.1 keep-alive only. There is no TLS and no HTTP/2; an edge terminates
  TLS.
- No built-in data layer, no admin panel, no async handlers and no WebSockets.

Measured cost and method: [`performance.md`](performance.md).
