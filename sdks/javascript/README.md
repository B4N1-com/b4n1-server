# b4n1-server — Node.js SDK

HTTP client and process control for an application served by **b4n1-server**.

- **No dependency.** Node's own `http` and `child_process` do the work.
- **Redirects are not followed.** A `3xx` is an answer: you get the status and
  the `Location` header, not a page that decided to move.
- **Typed failures.** Every refusal is a `ServerError` carrying a
  `urn:b4n1:error:*` code (`transport`, `server-exited`, `server-not-ready`, …).

## Install

```bash
npm install b4n1-server
```

## Use

```js
const { Client } = require("b4n1-server");

const client = new Client("http://127.0.0.1:8600");
const answer = await client.get("/healthz");
console.log(answer.status, answer.json());
```

Start the application the server runs in, wait until it accepts, and talk to it:

```js
const { ServerProcess } = require("b4n1-server");

const server = await new ServerProcess(["./my-app"], { port: 8600 }).start();
try {
  const answer = await server.client().get("/");
  console.log(answer.status, answer.text);
} finally {
  await server.stop();
}
```

`start()` resolves only when the port accepts, so the first request is never a
race. If the process exits early you get `urn:b4n1:error:server-exited` with the
last lines it printed — never a timeout that hides the real reason.

## Handler mode

```js
const { HandlerApp } = require("b4n1-server");

new HandlerApp({
  "/healthz": (req) => ({ json: { ok: true } }),
  "/topic/{id}": (req) => ({ text: "topic " + req.params.id }),
}).run(8600);
```

`req` carries `method`, `path`, `query`, `headers`, `body` and `json()`; the
handler answers `{ status, text | json, headers, redirect }`.

## Test

```bash
npm test
```

Licensed under Business Source License 1.1 — see `LICENSE`. Distributed
artefacts carry their own EULA (`EULA.txt`).
