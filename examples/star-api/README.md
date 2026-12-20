# Star API — the b4n1-server example

A complete catalog API served by **b4n1-server**: routes, a path capture, a JSON
write, a static asset served under `/static/` and a typed `404` for everything
else. In the source repository the example is written in B4N1Lang and started
with the engine; the answer contract is the same one the seven SDKs serve.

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

## Live verification

```bash
bash examples/star-api/verify.sh
```

`verify.sh` runs in the source repository. It starts the example on a free
loopback port, asserts every answer in the table above (four states: exists and
correct, exists and incorrect, should exist, must not exist), measures
throughput with the engine's own load client and prints `METRIC` lines. Exit 0
only when every check passes.

## Files

- `main.bl` — the whole API (routes, write route, `404` entity).
- `static/app.css` — the static asset served under `/static/`.
- `verify.sh` — the live check and measurement.
