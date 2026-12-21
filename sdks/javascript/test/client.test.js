/**
 * SDK test: start the server, make a request, read the answer.
 *
 * Offline and self-contained — the "server" is the stdlib double next to this
 * file, launched through `ServerProcess`, which is the code path under test.
 */

"use strict";

const test = require("node:test");
const assert = require("node:assert");
const net = require("node:net");
const path = require("node:path");

const { Client, ServerError, ServerProcess } = require("../index.js");

const DOUBLE = path.join(__dirname, "double-server.js");

function freePort() {
  return new Promise((resolve, reject) => {
    const probe = net.createServer();
    probe.once("error", reject);
    probe.listen(0, "127.0.0.1", () => {
      const { port } = probe.address();
      probe.close(() => resolve(port));
    });
  });
}

test("b4n1-server Node SDK", async (t) => {
  const port = await freePort();
  const server = new ServerProcess([process.execPath, DOUBLE, String(port)], { port });
  await server.start();
  const client = server.client({ timeout: 5000 });
  t.after(() => server.stop());

  await t.test("1. exists and is correct: GET / answers JSON", async () => {
    const answer = await client.get("/");
    assert.strictEqual(answer.status, 200);
    assert.deepStrictEqual(answer.json(), { ok: true, server: "double" });
    assert.strictEqual(answer.header("content-length"), String(answer.body.length));
  });

  await t.test("POST /echo answers 201 with the same body", async () => {
    const answer = await client.post("/echo", { a: 1 });
    assert.strictEqual(answer.status, 201);
    assert.deepStrictEqual(answer.json(), { a: 1 });
  });

  await t.test("a text body decodes as utf8", async () => {
    const answer = await client.get("/text");
    assert.strictEqual(answer.text, "hola año");
  });

  await t.test("HEAD keeps the status and has no body", async () => {
    const answer = await client.head("/");
    assert.strictEqual(answer.status, 200);
    assert.strictEqual(answer.body.length, 0);
  });

  await t.test("2. exists and is wrong: 404 is an answer, not a crash", async () => {
    const answer = await client.get("/no-existe");
    assert.strictEqual(answer.status, 404);
    assert.match(answer.text, /urn:b4n1:error:route-not-found/);
  });

  await t.test("4. must not exist and is correctly absent: a 3xx is not followed", async () => {
    const answer = await client.get("/redirect");
    assert.strictEqual(answer.status, 302);
    assert.strictEqual(answer.header("location"), "/text");
  });
});

test("an early exit names the reason and leaves no process", async () => {
  const server = new ServerProcess([process.execPath, "-e", "process.exit(3)"], {
    port: await freePort(),
  });
  await assert.rejects(server.start(), (err) => {
    assert.ok(err instanceof ServerError);
    assert.strictEqual(err.code, "urn:b4n1:error:server-exited");
    assert.match(err.detail, /exit 3/);
    return true;
  });
  assert.strictEqual(server.pid, null);
});

test("a port is required and a missing one is typed", () => {
  assert.throws(
    () => new ServerProcess([process.execPath], { port: 0 }),
    (err) => err.code === "urn:b4n1:error:bad-port"
  );
  assert.throws(
    () => new ServerProcess([], { port: 1234 }),
    (err) => err.code === "urn:b4n1:error:bad-command"
  );
});

test("stop is idempotent and the port stops answering", async () => {
  const port = await freePort();
  const server = await new ServerProcess([process.execPath, DOUBLE, String(port)], { port }).start();
  assert.strictEqual((await server.client({ timeout: 5000 }).get("/")).status, 200);
  await server.stop();
  assert.strictEqual(server.pid, null);
  await server.stop();
  await assert.rejects(new Client(`http://127.0.0.1:${port}`, { timeout: 1000 }).get("/"),
    (err) => err.code === "urn:b4n1:error:transport");
});
