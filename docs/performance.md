# Transporte: qué hace rápido a `b4n1-server` (medido, no argumentado)

Todo lo de abajo está medido en esta máquina con el generador de carga propio
del crate (`examples/loadgen.rs`), mismo cliente, handler trivial, `--release`.

```bash
cargo run --release --example loadgen -- --conns 16 --requests 2000
cargo run --release --example loadgen -- --addr 127.0.0.1:8472 --path /healthz --conns 16 --requests 2000
```

| Escenario | req/s |
|---|---|
| **Joya, 16 conexiones keep-alive** | **39 929** |
| Joya, 64 conexiones keep-alive | 41 293 |
| App con axum+tower en producción (`:8472/healthz`) | 9 416 |
| Joya **sin** keep-alive (socket nuevo por petición) | 3 475 |

Lectura honesta:

1. **El keep-alive vale ~11x** (39 929 vs 3 475). No es el lenguaje ni el runtime:
   es no pagar un handshake TCP por petición.
2. La app axum de producción hace más trabajo por petición (middleware, capas,
   telemetría), así que la comparación no es 1:1 — pero `/healthz` es un handler
   trivial y la diferencia refleja la pila que arrastra.
3. **No hay reactor.** Un hilo por conexión con stack de 128 KB. Miles de
   conexiones caben; 100 000 no. Para eso hace falta un reactor propio (epoll)
   o dejar nginx delante, y ese es el siguiente escalón si algún día hace falta.
   Decirlo es más útil que prometerlo.

Lo que aporta cada pieza:

| Pieza | Efecto |
|---|---|
| `connection.rs` keep-alive | 11x (arriba) |
| Buffer de cabecera reutilizado por conexión | 0 allocaciones del head en el camino caliente |
| `TCP_NODELAY` | sin espera de Nagle en respuestas pequeñas |
| Stack de 128 KB por hilo | ~64x menos memoria reservada que el default de 8 MB |
| Hilos por conexión (no pool fijo) | una conexión ociosa no deja sin worker a otra |
| Tope `max_connections` | el servidor no se convierte en amplificador de memoria |

## Routing: the cost is segments, not routes

The first dispatcher scanned a `Vec` of routes three times per request (exact,
patterns, allowed methods). Correct, and fine for ten routes; with a few thousand
every request walks the whole table.

`Router` now descends a tree: one node per path segment, static before capture
before wildcard. The suite pins the property that matters
(`the_lookup_cost_is_the_number_of_segments_not_the_number_of_routes`):
dispatching `/a/b/c` costs the same with **32 routes as with 1024** — the count
of registered routes never enters the lookup. The 405/404 answers still scan the
table, deliberately: they happen once per client mistake, not once per request.
