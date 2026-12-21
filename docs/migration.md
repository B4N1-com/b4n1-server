# Coming from a web framework

`b4n1-server` is not "another micro-framework": it is the layer a traditional
web framework occupies, shipped as one precompiled engine with thin SDKs in
seven languages. This page maps the concerns you know to what replaces them,
and says plainly what is **not** here.

## The map

| Concern | A traditional web framework | b4n1-server |
|---|---|---|
| Route table | decorators or a URL config | data: a JSON `routes` file or an SDK dict |
| Path capture | `/items/{id}` with a view parameter | `/items/{id}` in the route table |
| Wrong verb | `405` | `405` **with `Allow`**, decided by the engine |
| Unknown path | `404` page or JSON | typed `404` (`urn:b4n1:error:not-found`) |
| Status code ownership | app, but proxies rewrite | the engine, checked with `curl -D -` on its own port |
| `HEAD` | by hand | same headers, no body |
| Static files | a collection step plus a file server | `--static PREFIX=DIR`: traversal refused, cache headers set |
| Refusals | partial parse or a `500` | typed errors: chunked body `501`, large header `431` |
| Handler crash | worker may die | typed `500`, the process keeps serving |
| Delivery | framework + server + supervisor + proxy | one precompiled engine + a thin SDK |
| Dependencies | framework and its transitive tree | none added to your project |

## What you delete when you switch

- the application server and its supervisor: the engine is the server;
- proxy rules that exist only to fix status codes, `robots.txt` or `HEAD`;
- the framework pin that drags a transitive dependency tree.

## What is NOT here (say it before a client discovers it)

| Need | Where it lives |
|---|---|
| Data model, migrations, admin | **not here.** Persistence is a separate engine; an admin UI is your application |
| Authentication and users | your application or another B4N1 engine; this server carries the HTTP layer |
| TLS, HTTP/2 | an edge terminates TLS. The engine decides everything else about the response |
| Async handlers, WebSockets | not supported on purpose: thread per connection, no reactor |
| Streaming request bodies | a chunked request body is refused with `501`, never half-parsed |
| Background jobs, queues | a separate queue engine or your job runner |

## The honest shape of the trade

You gain: one precompiled engine with no dependency floor, a contract decided by
the server and asserted by tests, and the same behaviour from seven languages.

You give up: the framework ecosystem (admin, plugins, middleware) and async I/O.
When your application needs those, this is the wrong layer — and saying so is
cheaper than discovering it in production.
