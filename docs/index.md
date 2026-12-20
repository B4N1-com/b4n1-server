# b4n1-server — manual

A web server that compiles into your application. This manual is written against
the code that ships: every function named here exists, and every limit is one the
crate actually has.

Coming from Django, FastAPI or Flask? [`migration.md`](migration.md) maps every
concern one by one, and lists what is **not** here. To see the whole surface
answer over a real socket in one command: `bash scripts/demo.sh`.

## 1. Getting started

```rust
use b4n1_server::http::{Method, Response};
use b4n1_server::router::Router;
use b4n1_server::server::{bind, Config};

let app = Router::new().add(Method::Get, "/", |_| Response::text("hello"));
bind(app, &Config::new("127.0.0.1:8080".parse()?))?.serve()?;
```

There is no runtime to start and no daemon to supervise: the server lives inside
your binary. `Config` carries the address, the connection ceiling and the thread
stack size.

## 2. Routing

- `Router::new().add(Method, path, handler)` — exact paths first, then `{name}`,
  then `{*name}` (the rest of the path).
- A path that exists for another verb answers `405` with `Allow`, not `404`.
- An unknown path answers your fallback, or a body-less `404`.
- `Router::inventory()` lists every route, which is what the app's inventory test
  walks (§4c).
- Lookup cost is the number of **segments**, not the number of routes.

## 3. Responses

`Response::{text, html, json, error}`, plus `with_status`, `with_header` and
`with_body`. `HEAD` returns the same headers and no body. A handler that panics
answers a typed `500` (`urn:b4n1:error:handler-panicked`) and the process keeps
serving — the alternative is one bug taking the whole site down.

## 4. Reading a request

Extraction is explicit and typed; there is no `FromRequest` and no generics:

| Function | Contract |
|---|---|
| `extract::query(&req, "name")` | decoded; `%` invalid → typed error |
| `extract::query_all` | keeps duplicates (`?role=user&role=admin` is not collapsed) |
| `extract::path(&req, "id")` | the captured segment, decoded |
| `extract::header(&req, "x")` | case-insensitive lookup |
| `extract::json_body(&req)` | requires a JSON `Content-Type` → otherwise `415` |
| `extract::form_body(&req)` | last value wins, as a browser sends it |

Per-request state lives in `extensions::Extensions` (by `TypeId`): a missing type
is `None`, never a default.

## 5. Templates

`template::render(source, &Value)` supports `{{ name }}` (escaped),
`{{{ raw }}}`, `{% if %}…{% else %}…{% endif %}` and `{% for x in items %}`.
A missing value is an error, never an empty string: a page that silently loses a
field is worse than a page that fails.

## 6. Static files, cookies, CSRF, sessions

- `StaticFiles::new(dir).under("/assets").into_router()` — canonicalised paths,
  so `..` cannot escape the directory; `index.html` served for a directory;
  HTML `no-cache`, assets `immutable`.
- `Cookie::session(...)` defaults to `HttpOnly` + `Secure` + `SameSite=Lax`.
- `csrf::issue` / `csrf::try_issue` / `csrf::verify` implement double-submit with a constant-time
  comparison.
- `SessionStore` has a hard ceiling and a TTL checked on read; a full store
  answers `session-store-full` instead of growing without bound.

## 7. Transport

`bind` fails before listening when the configuration is impossible. Then:

- one thread per connection, **8 MB of stack by default**
  (`B4N1_SERVER_STACK_KB` overrides it). That number is measured, not chosen
  for comfort: a generated route function keeps hundreds of small string
  temporaries on the stack, and 128 KB, 1 MB, 2 MB and 4 MB all aborted with
  "thread has overflowed its stack" on a real 25 KB page. A smaller default
  here is a crash under load;
- HTTP/1.1 keep-alive, `Connection: close` honoured, a ceiling on requests per
  connection and a timeout between them;
- pipelined requests are answered in order;
- a chunked request body answers `501` — refused, never half-parsed;
- at the connection ceiling the answer is a typed `503`, not a silent drop.

## 8. What it costs

Three files, all measured and dated: `COVERAGE.md` (the current line/function
figure and the uncovered list, regenerated with `bash cli.sh sdk coverage render
b4n1-server`), and:

- [performance.md](performance.md) — what makes the transport fast, and the
  numbers behind each claim.
- `benches/RESULTS.md` — throughput per use case (text, JSON, rendered page),
  with the machine, the client, the method and the date. Regenerate with
  `bash scripts/bench.sh`.

## 9. Limits

- No reactor: thread per connection. Thousands of connections, not hundreds of
  thousands.
- No TLS and no HTTP/2: an edge terminates TLS; the binary decides everything
  else about the response.
- No async handlers: that is the reason the dependency list is empty.
