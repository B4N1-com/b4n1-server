/**
 * Resolver — locate the `b4n1-server` engine without embedding it (§10m).
 *
 * 1. `B4N1_SERVER_BIN` explicit path WINS; a missing path is a typed error.
 * 2. Cache `<cache>/b4n1/b4n1-server/<version>/<platform>/<asset>` with its
 *    `SHA256SUMS`; second use re-verifies SHA-256 locally and needs no network.
 * 3. First use: download `<base>/v<version>/<asset>` + `SHA256SUMS` from the
 *    SAME tag, verify SHA-256 BEFORE executing, then cache.
 * 4. No network -> `server-download-failed` naming asset, cache and the
 *    `B4N1_SERVER_BIN` alternative.
 * 5. Unsupported platform -> `server-unsupported-platform` with the list.
 */

"use strict";

const crypto = require("node:crypto");
const fs = require("node:fs");
const http = require("node:http");
const https = require("node:https");
const os = require("node:os");
const path = require("node:path");

const VERSION = "0.1.0";
const BIN_ENV = "B4N1_SERVER_BIN";
const CACHE_ENV = "B4N1_SERVER_CACHE_DIR";
const BASE_ENV = "B4N1_SERVER_RELEASE_BASE_URL";
const CRATE = "b4n1-server";
const ASSET_PREFIX = "b4n1-server";
const DEFAULT_BASE = "https://github.com/B4N1-com/b4n1-server/releases/download";
const PUBLISHED = [
  "linux-amd64", "linux-arm64", "linux-ia32",
  "macos-x64", "macos-arm64",
  "windows-amd64", "windows-ia32",
];

class ResolveError extends Error {
  constructor(message) {
    super(message);
    this.name = "ResolveError";
  }
}

function expandHome(value) {
  return value.startsWith("~") ? path.join(os.homedir(), value.slice(1)) : value;
}

function platformKey(platform, arch) {
  const osName = platform || process.platform;
  const mach = String(arch || process.arch).toLowerCase();
  const mapped = {
    x86_64: "amd64", amd64: "amd64", x64: "amd64",
    aarch64: "arm64", arm64: "arm64",
    i386: "ia32", i686: "ia32", x86: "ia32", ia32: "ia32",
  }[mach];
  if (!mapped) return null;
  if (osName === "linux") return `linux-${mapped}`;
  if (osName === "darwin") return `macos-${mapped === "arm64" ? "arm64" : "x64"}`;
  if (osName === "win32") return `windows-${mapped}`;
  return null;
}

function assetName(plat) {
  return plat.startsWith("windows-")
    ? `${ASSET_PREFIX}-${plat}.exe`
    : `${ASSET_PREFIX}-${plat}`;
}

function cacheRoot() {
  const override = (process.env[CACHE_ENV] || "").trim();
  if (override) return expandHome(override);
  if (process.platform === "win32") {
    return process.env.LOCALAPPDATA || path.join(os.homedir(), "AppData", "Local");
  }
  if (process.platform === "darwin") {
    return path.join(os.homedir(), "Library", "Caches");
  }
  return process.env.XDG_CACHE_HOME || path.join(os.homedir(), ".cache");
}

function sha256Of(file) {
  return crypto.createHash("sha256").update(fs.readFileSync(file)).digest("hex");
}

function parseSums(text) {
  const out = {};
  for (const line of text.split(/\r?\n/)) {
    const parts = line.trim().split(/\s+/);
    if (parts.length !== 2) continue;
    out[parts[1].replace(/^\*/, "")] = parts[0].toLowerCase();
  }
  return out;
}

function download(url, dest) {
  return new Promise((resolve, reject) => {
    const request = (target, left) => {
      const lib = target.startsWith("https:") ? https : http;
      const req = lib.get(target, { timeout: 60000 }, (res) => {
        const status = res.statusCode || 0;
        if ([301, 302, 303, 307, 308].includes(status) && res.headers.location && left > 0) {
          res.resume();
          request(new URL(res.headers.location, target).toString(), left - 1);
          return;
        }
        if (status !== 200) {
          res.resume();
          reject(new Error(`http ${status}`));
          return;
        }
        const out = fs.createWriteStream(dest);
        res.pipe(out);
        out.on("finish", () => out.close(resolve));
        out.on("error", reject);
      });
      req.on("timeout", () => req.destroy(new Error("timeout")));
      req.on("error", reject);
    };
    request(url, 5);
  });
}

function instructions(plat, version, asset) {
  const shown = plat || "<unsupported platform>";
  const dir = path.join(cacheRoot(), "b4n1", CRATE, version, shown);
  return (
    `download ${asset} and SHA256SUMS from v${version} ` +
    `(${DEFAULT_BASE}/v${version}/), put them in ${dir} ` +
    `or set ${BIN_ENV} to the binary path`
  );
}

async function resolve(version) {
  const envBin = (process.env[BIN_ENV] || "").trim();
  if (envBin) {
    const candidate = expandHome(envBin);
    if (fs.existsSync(candidate) && fs.statSync(candidate).isFile()) {
      return path.resolve(candidate);
    }
    throw new ResolveError(
      `server-binary-not-found: ${BIN_ENV}=${envBin} does not exist ` +
        "(this variable is the offline door and does not fall back)"
    );
  }
  const plat = platformKey();
  if (!plat) {
    throw new ResolveError(
      `server-unsupported-platform: ${process.platform}/${process.arch} is not ` +
        `published; release platforms: ${PUBLISHED.join(", ")}`
    );
  }
  const asset = assetName(plat);
  const dir = path.join(cacheRoot(), "b4n1", CRATE, version, plat);
  const binary = path.join(dir, asset);
  const sumsFile = path.join(dir, "SHA256SUMS");

  if (fs.existsSync(binary) && fs.existsSync(sumsFile)) {
    const expected = parseSums(fs.readFileSync(sumsFile, "utf8"))[asset];
    if (expected && sha256Of(binary) === expected) return binary;
    fs.rmSync(binary, { force: true });
  }

  const base = (process.env[BASE_ENV] || DEFAULT_BASE).replace(/\/+$/, "");
  const tag = `${base}/v${version}`;
  const hint = instructions(plat, version, asset);
  try {
    fs.mkdirSync(dir, { recursive: true });
  } catch (err) {
    throw new ResolveError(`server-download-failed: cannot create cache ${dir}: ${err.message}. ${hint}`);
  }
  const tmpBin = path.join(dir, `.${asset}.part`);
  const tmpSums = path.join(dir, ".SHA256SUMS.part");
  const cleanup = () => {
    fs.rmSync(tmpBin, { force: true });
    fs.rmSync(tmpSums, { force: true });
  };
  try {
    await download(`${tag}/SHA256SUMS`, tmpSums);
    await download(`${tag}/${asset}`, tmpBin);
  } catch (err) {
    cleanup();
    throw new ResolveError(
      `server-download-failed: cannot download ${asset} from ${tag} ` +
        `(no network or the release does not exist yet). ${hint}`
    );
  }
  const sums = parseSums(fs.readFileSync(tmpSums, "utf8"));
  const expected = sums[asset];
  if (!expected) {
    cleanup();
    throw new ResolveError(`server-checksum-missing: SHA256SUMS of v${version} does not list ${asset}. ${hint}`);
  }
  const got = sha256Of(tmpBin);
  if (got !== expected) {
    cleanup();
    throw new ResolveError(
      `server-checksum-mismatch: ${asset} expected ${expected} and got ${got}; ` +
        "it is NOT executed (download it again from the official release)"
    );
  }
  fs.chmodSync(tmpBin, 0o755);
  fs.renameSync(tmpSums, sumsFile);
  fs.renameSync(tmpBin, binary);
  return binary;
}

module.exports = {
  VERSION,
  BIN_ENV,
  CACHE_ENV,
  BASE_ENV,
  DEFAULT_BASE,
  PUBLISHED,
  ResolveError,
  platformKey,
  assetName,
  cacheRoot,
  sha256Of,
  parseSums,
  resolve,
};
