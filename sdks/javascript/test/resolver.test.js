/**
 * SDK test: the Resolver contract (four states) and the default engine path.
 *
 * Offline: a local HTTP fixture serves a fake engine asset plus SHA256SUMS.
 */

"use strict";

const test = require("node:test");
const assert = require("node:assert");
const crypto = require("node:crypto");
const fs = require("node:fs");
const http = require("node:http");
const net = require("node:net");
const os = require("node:os");
const path = require("node:path");

const { ServerProcess } = require("../index.js");
const {
  VERSION,
  ResolveError,
  platformKey,
  assetName,
  parseSums,
  resolve,
} = require("../resolver.js");

const DOUBLE = path.join(__dirname, "double-server.js");
const KEYS = [
  "B4N1_SERVER_BIN",
  "B4N1_SERVER_CACHE_DIR",
  "B4N1_SERVER_RELEASE_BASE_URL",
  "B4N1_FIXTURE_MARKER",
  "NODE_FOR_ENGINE",
  "DOUBLE_FOR_ENGINE",
];
const FAKE_ENGINE = `#!/bin/sh
echo "engine $*" >> "$B4N1_FIXTURE_MARKER"
port=""
prev=""
for arg in "$@"; do
  if [ "$prev" = "--addr" ]; then port="\${arg##*:}"; fi
  prev="$arg"
done
if [ -n "$port" ]; then exec "$NODE_FOR_ENGINE" "$DOUBLE_FOR_ENGINE" "$port"; fi
echo "b4n1-server ${VERSION}"
`;

function freePort() {
  return new Promise((resolvePort, reject) => {
    const probe = net.createServer();
    probe.once("error", reject);
    probe.listen(0, "127.0.0.1", () => {
      const { port } = probe.address();
      probe.close(() => resolvePort(port));
    });
  });
}

async function withEnv(values, fn) {
  const saved = {};
  for (const key of KEYS) saved[key] = process.env[key];
  for (const key of KEYS) delete process.env[key];
  Object.assign(process.env, values);
  try {
    return await fn();
  } finally {
    for (const key of KEYS) {
      if (saved[key] === undefined) delete process.env[key];
      else process.env[key] = saved[key];
    }
  }
}

function sha256Of(file) {
  return crypto.createHash("sha256").update(fs.readFileSync(file)).digest("hex");
}

function makeFixture() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), "b4n1-server-fixture-"));
  const tag = path.join(root, `v${VERSION}`);
  fs.mkdirSync(tag);
  const plat = platformKey();
  const asset = assetName(plat);
  const engine = path.join(tag, asset);
  fs.writeFileSync(engine, FAKE_ENGINE, { mode: 0o755 });
  const sumsText = `${sha256Of(engine)}  ${asset}\n`;
  fs.writeFileSync(path.join(tag, "SHA256SUMS"), sumsText);
  return { root, plat, asset, engine, sumsText };
}

function serveFiles(root) {
  return new Promise((resolveServer) => {
    const server = http.createServer((req, res) => {
      const rel = decodeURIComponent((req.url || "/").split("?")[0]);
      const file = path.join(root, rel);
      if (!file.startsWith(root) || !fs.existsSync(file) || !fs.statSync(file).isFile()) {
        res.writeHead(404);
        res.end("missing");
        return;
      }
      res.writeHead(200, { "Content-Length": fs.statSync(file).size });
      fs.createReadStream(file).pipe(res);
    });
    server.listen(0, "127.0.0.1", () => {
      const base = `http://127.0.0.1:${server.address().port}`;
      resolveServer({ server, base });
    });
  });
}

function cacheDir() {
  return fs.mkdtempSync(path.join(os.tmpdir(), "b4n1-server-cache-"));
}

test("resolver helpers", () => {
  assert.deepStrictEqual(parseSums("abc123  one.bin\ndef456 *two.exe\nbad line here\n"), {
    "one.bin": "abc123",
    "two.exe": "def456",
  });
  assert.strictEqual(assetName("linux-amd64"), "b4n1-server-linux-amd64");
  assert.strictEqual(assetName("windows-amd64"), "b4n1-server-windows-amd64.exe");
  assert.strictEqual(platformKey("linux", "x86_64"), "linux-amd64");
  assert.strictEqual(platformKey("darwin", "arm64"), "macos-arm64");
  assert.strictEqual(platformKey("win32", "ia32"), "windows-ia32");
  assert.strictEqual(platformKey("plan9", "mips"), null);
});

test("resolver contract", async (t) => {
  const fixture = makeFixture();
  const { server, base } = await serveFiles(fixture.root);
  t.after(() => {
    server.close();
    fs.rmSync(fixture.root, { recursive: true, force: true });
  });
  const dead = "http://127.0.0.1:1";
  const cached = (cache) =>
    path.join(cache, "b4n1", "b4n1-server", VERSION, fixture.plat, fixture.asset);

  await t.test("a. empty cache downloads, verifies, caches and executes", async () => {
    const cache = cacheDir();
    const marker = path.join(cache, "marker");
    await withEnv(
      {
        B4N1_SERVER_CACHE_DIR: cache,
        B4N1_SERVER_RELEASE_BASE_URL: base,
        B4N1_FIXTURE_MARKER: marker,
      },
      async () => {
        const found = await resolve(VERSION);
        assert.strictEqual(found, cached(cache));
        assert.ok(fs.statSync(found).mode & 0o100, "executable bit");
        const out = require("node:child_process").spawnSync(found, ["--version"], {
          env: Object.assign({}, process.env, { B4N1_FIXTURE_MARKER: marker }),
        });
        assert.strictEqual(out.status, 0);
      }
    );
    assert.match(fs.readFileSync(marker, "utf8"), /engine --version/);
  });

  await t.test("b. full cache works with the release URL dead", async () => {
    const cache = cacheDir();
    const first = await withEnv(
      { B4N1_SERVER_CACHE_DIR: cache, B4N1_SERVER_RELEASE_BASE_URL: base },
      () => resolve(VERSION)
    );
    const second = await withEnv(
      { B4N1_SERVER_CACHE_DIR: cache, B4N1_SERVER_RELEASE_BASE_URL: dead },
      () => resolve(VERSION)
    );
    assert.strictEqual(first, second);
  });

  await t.test("c. bad checksum fails typed and never executes", async () => {
    const cache = cacheDir();
    const marker = path.join(cache, "marker");
    const sums = path.join(fixture.root, `v${VERSION}`, "SHA256SUMS");
    fs.writeFileSync(sums, `${"0".repeat(64)}  ${fixture.asset}\n`);
    try {
      await assert.rejects(
        withEnv(
          {
            B4N1_SERVER_CACHE_DIR: cache,
            B4N1_SERVER_RELEASE_BASE_URL: base,
            B4N1_FIXTURE_MARKER: marker,
          },
          () => resolve(VERSION)
        ),
        (err) => err instanceof ResolveError && /server-checksum-mismatch/.test(err.message)
      );
    } finally {
      fs.writeFileSync(sums, fixture.sumsText);
    }
    assert.strictEqual(fs.existsSync(cached(cache)), false);
    assert.strictEqual(fs.existsSync(marker), false);
  });

  await t.test("c2. missing checksum entry fails typed", async () => {
    const cache = cacheDir();
    const sums = path.join(fixture.root, `v${VERSION}`, "SHA256SUMS");
    fs.writeFileSync(sums, "");
    try {
      await assert.rejects(
        withEnv(
          { B4N1_SERVER_CACHE_DIR: cache, B4N1_SERVER_RELEASE_BASE_URL: base },
          () => resolve(VERSION)
        ),
        (err) => err instanceof ResolveError && /server-checksum-missing/.test(err.message)
      );
    } finally {
      fs.writeFileSync(sums, fixture.sumsText);
    }
  });

  await t.test("d. explicit binary wins with empty cache and dead URL", async () => {
    const cache = cacheDir();
    const marker = path.join(cache, "marker");
    const explicit = path.join(fixture.root, "explicit-engine");
    fs.writeFileSync(explicit, FAKE_ENGINE, { mode: 0o755 });
    const found = await withEnv(
      {
        B4N1_SERVER_BIN: explicit,
        B4N1_SERVER_CACHE_DIR: cache,
        B4N1_SERVER_RELEASE_BASE_URL: dead,
        B4N1_FIXTURE_MARKER: marker,
      },
      () => resolve(VERSION)
    );
    assert.strictEqual(found, explicit);
    fs.rmSync(marker, { force: true });
    assert.deepStrictEqual(
      fs.readdirSync(cache).filter((name) => name !== "marker"),
      []
    );
  });

  await t.test("missing explicit binary is typed", async () => {
    await withEnv({ B4N1_SERVER_BIN: path.join(fixture.root, "does-not-exist") }, () =>
      assert.rejects(resolve(VERSION), (err) => /server-binary-not-found/.test(err.message))
    );
  });

  await t.test("offline with empty cache names the file", async () => {
    const cache = cacheDir();
    await withEnv(
      { B4N1_SERVER_CACHE_DIR: cache, B4N1_SERVER_RELEASE_BASE_URL: dead },
      () =>
        assert.rejects(resolve(VERSION), (err) => {
          assert.match(err.message, /server-download-failed/);
          assert.ok(err.message.includes(fixture.asset));
          return true;
        })
    );
  });

  await t.test("default engine: ServerProcess runs the resolved engine with serve verbs", async () => {
    const cache = cacheDir();
    const marker = path.join(cache, "marker");
    const explicit = path.join(fixture.root, "engine-for-process");
    fs.writeFileSync(explicit, FAKE_ENGINE, { mode: 0o755 });
    const port = await freePort();
    await withEnv({ B4N1_SERVER_BIN: explicit }, async () => {
      const proc = new ServerProcess(undefined, {
        port,
        env: {
          B4N1_FIXTURE_MARKER: marker,
          NODE_FOR_ENGINE: process.execPath,
          DOUBLE_FOR_ENGINE: DOUBLE,
        },
      });
      await proc.start();
      try {
        const answer = await proc.client({ timeout: 5000 }).get("/");
        assert.strictEqual(answer.status, 200);
        assert.strictEqual(answer.json().server, "double");
      } finally {
        await proc.stop();
      }
    });
    assert.match(fs.readFileSync(marker, "utf8"), /engine serve --addr/);
  });
});
