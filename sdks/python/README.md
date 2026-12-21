# b4n1-server — Python SDK

Thin Python wrapper for the **b4n1-server** engine: start a web server from
Python and talk HTTP to it. It replaces the layer a traditional web framework
occupies for small, dependency-free services — the engine is a precompiled
binary, not a Python package.

- **Standard library only.** No dependency is added to your project.
- **No binary inside the wheel.** The engine is downloaded on first use from
  the release, verified with SHA-256, and cached.
- **Redirects are not followed.** A `3xx` is an answer: you get the status and
  the `Location` header.
- **Typed failures.** Every refusal is a `ServerError` or `ResolveError`
  carrying a `urn:b4n1:error:*` or `server-*` code.

## Install

```bash
pip install b4n1-server
```

## Use

Define routes as data; the wrapper writes the route table, starts the engine
and waits until the port accepts:

```python
from b4n1_server import ServerProcess

routes = {"routes": [
    {"method": "GET", "path": "/hello", "content_type": "application/json",
     "body": '{"ok":true}'},
    {"method": "GET", "path": "/text", "body": "hola"},
]}

with ServerProcess(port=8600, routes=routes) as server:
    answer = server.client().get("/hello")
    print(answer.status, answer.json())
```

Serve static files under a prefix with `static=["/assets=./public"]`. Start the
engine with its built-in reference app (no `routes`) to check the wire:

```python
with ServerProcess(port=8600) as server:
    print(server.client().get("/api/items").json())
```

`ServerProcess` waits for the port to accept before returning, so the first
request is never a race. If the process exits early you get
`urn:b4n1:error:server-exited` with the last lines it printed.

## Engine resolution

1. `B4N1_SERVER_BIN` — explicit binary path (the offline door; a missing file
   is a typed error, never a fallback).
2. Verified cache: `<cache>/b4n1/b4n1-server/<version>/<platform>/`.
3. Download from `https://github.com/B4N1-com/b4n1-server/releases/download/v<version>/`
   (`b4n1-server-<platform>[.exe]` + `SHA256SUMS`), SHA-256 checked before it
   runs.

Overrides: `B4N1_SERVER_CACHE_DIR`, `B4N1_SERVER_RELEASE_BASE_URL`.

## Test

```bash
python3 -m unittest discover -s tests -v
```

Licensed under Business Source License 1.1 — see `LICENSE`. Binary artefacts
carry their own EULA (`EULA.txt`).
