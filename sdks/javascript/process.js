/**
 * Start and stop the b4n1-server engine (or an app built with the library).
 *
 * With no `command`, `ServerProcess` resolves the `b4n1-server` engine binary
 * through `resolver.js` and runs it as `b4n1-server serve --addr HOST:PORT`,
 * adding `--routes FILE` and `--static PREFIX=DIR` when given. A custom
 * `command` is still accepted for an application the caller linked with the
 * library.
 */

"use strict";

const fs = require("node:fs");
const net = require("node:net");
const os = require("node:os");
const path = require("node:path");
const { spawn } = require("node:child_process");

const { Client, ServerError } = require("./client.js");
const { resolve, VERSION } = require("./resolver.js");

const READY_TIMEOUT = 10000;
const POLL_INTERVAL = 50;
const TAIL_BYTES = 4096;

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

class ServerProcess {
  constructor(command, options) {
    const opts = options || {};
    if (command !== undefined && command !== null) {
      if (!Array.isArray(command) || command.length === 0) {
        throw new ServerError("bad-command", "empty command");
      }
    }
    if (!opts.port || Number(opts.port) <= 0) {
      throw new ServerError("bad-port", `a listening port is required, got ${opts.port}`);
    }
    this.command = command ? command.slice() : null;
    this.host = opts.host || "127.0.0.1";
    this.port = Number(opts.port);
    this.env = opts.env || {};
    this.cwd = opts.cwd || process.cwd();
    this.readyTimeout = Number(opts.readyTimeout || READY_TIMEOUT);
    this.routes = opts.routes === undefined ? null : opts.routes;
    this.static = Array.isArray(opts.static) ? opts.static.slice() : [];
    this.tempFiles = [];
    this.child = null;
    this.output = "";
    this.exitCode = undefined;
  }

  get baseUrl() {
    return `http://${this.host}:${this.port}`;
  }

  client(options) {
    return new Client(this.baseUrl, options);
  }

  tail() {
    return this.output.slice(-TAIL_BYTES).trim();
  }

  async engineCommand() {
    const binary = await resolve(VERSION);
    const args = [binary, "serve", "--addr", `${this.host}:${this.port}`];
    if (this.routes !== null) {
      if (typeof this.routes === "string") {
        args.push("--routes", this.routes);
      } else {
        const file = path.join(
          os.tmpdir(),
          `b4n1-routes-${process.pid}-${Date.now()}-${Math.floor(Math.random() * 1e9)}.json`
        );
        fs.writeFileSync(file, JSON.stringify(this.routes));
        this.tempFiles.push(file);
        args.push("--routes", file);
      }
    }
    for (const entry of this.static) args.push("--static", entry);
    return args;
  }

  async start() {
    if (this.child) throw new ServerError("already-started", "this ServerProcess is running");
    const command = this.command || (await this.engineCommand());
    this.output = "";
    this.exitCode = undefined;
    // Its own process group: stopping it never signals the test runner, and a
    // child that must outlive the run is a decision, not an accident.
    this.child = spawn(command[0], command.slice(1), {
      cwd: this.cwd,
      env: Object.assign({}, process.env, this.env),
      stdio: ["ignore", "pipe", "pipe"],
      detached: true,
    });
    const capture = (chunk) => {
      this.output = (this.output + chunk.toString("utf8")).slice(-4 * TAIL_BYTES);
    };
    this.child.stdout.on("data", capture);
    this.child.stderr.on("data", capture);
    this.child.on("error", (err) => {
      this.exitCode = this.exitCode === undefined ? -1 : this.exitCode;
      this.output += `\nspawn error: ${err.message}`;
    });
    this.child.on("exit", (code, signal) => {
      this.exitCode = code === null ? `signal ${signal}` : code;
    });

    const deadline = Date.now() + this.readyTimeout;
    for (;;) {
      if (this.exitCode !== undefined) {
        const detail = `exit ${this.exitCode}; output: ${this.tail()}`;
        const stopped = this.stop();
        await stopped;
        throw new ServerError("server-exited", detail);
      }
      if (await this.accepting()) return this;
      if (Date.now() >= deadline) {
        const detail = `no answer on ${this.baseUrl} after ${this.readyTimeout}ms`;
        this.stop();
        throw new ServerError("server-not-ready", detail);
      }
      await sleep(POLL_INTERVAL);
    }
  }

  accepting() {
    return new Promise((resolve) => {
      const socket = net.connect({ host: this.host, port: this.port });
      const done = (value) => {
        socket.removeAllListeners();
        socket.destroy();
        resolve(value);
      };
      socket.setTimeout(250);
      socket.once("connect", () => done(true));
      socket.once("timeout", () => done(false));
      socket.once("error", () => done(false));
    });
  }

  /** Terminate, then kill if it ignores the signal. Safe to call twice. */
  stop(grace) {
    const child = this.child;
    this.child = null;
    for (const file of this.tempFiles) {
      try {
        fs.rmSync(file, { force: true });
      } catch (err) {
        /* already gone */
      }
    }
    this.tempFiles = [];
    if (!child || child.exitCode !== null || child.signalCode !== null) return Promise.resolve(this);
    return new Promise((resolve) => {
      const limit = Number(grace || 5000);
      const timer = setTimeout(() => {
        try {
          child.kill("SIGKILL");
        } catch (err) {
          /* already gone */
        }
        resolve(this);
      }, limit);
      child.once("exit", () => {
        clearTimeout(timer);
        resolve(this);
      });
      try {
        child.kill("SIGTERM");
      } catch (err) {
        clearTimeout(timer);
        resolve(this);
      }
    });
  }

  get pid() {
    return this.child ? this.child.pid : null;
  }
}

module.exports = { ServerProcess };
