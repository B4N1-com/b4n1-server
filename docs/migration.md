# Coming from a web framework

`b4n1-server` is not "another micro-framework": it is the layer those frameworks
occupy, compiled into the application. This page maps each concern you already
know to the thing that replaces it, and says plainly what is **not** here.

Everything below is exercised by `scripts/demo.sh` (one command, offline) and by
the crate's test suite.

## The map

| Concern | Django | FastAPI / Starlette | Flask | b4n1-server |
|---|---|---|---|---|
| App object | `urls.py` + views | `FastAPI()` + decorators | `Flask(__name__)` | `Router::new().get(path, handler)` |
| Path parameter | `<int:id>` | `/items/{id}` | `/items/<id>` | `/items/{id}` + `extract::path` |
| Catch-all | `<path:rest>` | `{rest:path}` | `<path:rest>` | `/files/{*rest}` |
| Wrong verb | `405` from the view layer | `405` from the route | `405` | `405` **with `Allow`**, decided here |
| Unknown path | `404` page | `404` JSON | `404` handler | your fallback, or a typed `404` |
| JSON body | DRF serializers | Pydantic model | `request.get_json()` | `extract::json_body` (wrong type → `415`) |
| Form body | `request.POST` | `Form(...)` | `request.form` | `extract::form_body` |
| Query string | `request.GET` | `Query(...)` | `request.args` | `extract::query` / `query_all` |
| Templates | Django templates + autoescape | Jinja2 | Jinja2 | `template::render`: `{{ }}` escaped, `{{{ }}}` raw, `if`, `for` |
| Missing template value | silent empty string | `Undefined` | silent empty string | **typed error** — a page never loses a field silently |
| Sessions | `django.contrib.sessions` | `SessionMiddleware` | `session` (signed cookie) | `SessionStore`: hard ceiling + TTL on read |
| CSRF | middleware + `{% csrf_token %}` | `CSRFMiddleware` | Flask-WTF | `csrf::issue` / `csrf::verify` (double-submit, constant-time) |
| Cookies | `response.set_cookie` | `response.set_cookie` | `response.set_cookie` | `Cookie::session` → `HttpOnly` + `Secure` + `SameSite=Lax` by default |
| Static files | `collectstatic` + WhiteNoise/CDN | `StaticFiles` mount | `static_folder` | `StaticFiles::new(dir).under("/assets")`: traversal-proof, `index.html`, cache headers |
| Redirects | `HttpResponseRedirect` | `RedirectResponse` | `redirect()` | `redirect::see_other` / `temporary`: **relative only**, `//host` and `..` refused |
| Panic / uncaught error | 500 page, worker may die | `500` from the ASGI server | `500`, worker may die | `middleware::catch_panic`: typed `500`, process keeps serving |
| Server process | `manage.py runserver`, gunicorn | uvicorn | `flask run`, gunicorn | **none** — the server is inside your binary |
| Dependency surface | Django + plugins | FastAPI + Starlette + Pydantic | Flask + plugins | **zero** |
| Status code ownership | app, but proxies rewrite | app, but proxies rewrite | app, but proxies rewrite | the binary, verifiable with `curl -D -` on its own port |

## What you delete when you switch

- `wsgi.py` / `asgi.py`, gunicorn/uvicorn, supervisor units for the app server.
- The requirements file that pins a framework and its transitive tree.
- Proxy rules that exist only to fix status codes, `robots.txt` or `HEAD`.
- The "which Python is the server running" class of incident: there is no
  interpreter to mismatch.

## What is NOT here (say it before a client discovers it)

| Need | Where it lives |
|---|---|
| ORM, migrations, admin | **not in this jewel.** Persistence is `b4n1-db`; an admin UI is an application, not the server |
| Authentication / users | `b4n1-identity` (passwords, sessions); this jewel only carries the cookie and CSRF primitives |
| TLS, HTTP/2 | an edge terminates TLS. The binary decides everything else about the response |
| Async handlers, WebSockets | not supported on purpose: no reactor, no `async`, zero dependencies. Thread per connection |
| Streaming responses | bodies are built in memory; a `chunked` request body is refused with `501` |
| Background jobs, queues | `b4n1-queue` / `b4n1-db` queue verbs |

## The honest shape of the trade

You gain: one binary, zero dependencies, a testable HTTP contract, no runtime
skew, and a server small enough to audit line by line.

You give up: the ecosystem (admin, DRF, third-party middleware), async I/O, and
the "just pip install it" reflex. If the application needs those, this is the
wrong layer — and saying so is cheaper than discovering it in production.

## See it run

```bash
bash scripts/demo.sh
```

Eight checks over a real socket: rendered page, JSON API, route capture, static
asset with `immutable`, session cookie with secure defaults, `HEAD` without a
body, `405` with `Allow`, typed `404`. The demo fails if the binary disagrees
with this page.
