"use strict";
/**
 * Handler mode: a function per route, the SDK serves the wire.
 * Mirror of the python reference (python/HANDLER-MODE.md).
 */
const http = require("node:http");

const JSON_TYPE = "application/json; charset=utf-8";
const TEXT_TYPE = "text/plain; charset=utf-8";

class Request {
  constructor(method, path, query, headers, body) {
    this.method = method;
    this.path = path;
    this.query = query;
    this.headers = Object.fromEntries(
      Object.entries(headers || {}).map(([k, v]) => [k.toLowerCase(), v])
    );
    this.body = body;
    this.params = {};
  }
  json() {
    try {
      return JSON.parse(this.body.toString("utf8"));
    } catch (e) {
      throw new Error("body is not JSON: " + e.message);
    }
  }
  header(name, fallback = null) {
    return this.headers[name.toLowerCase()] ?? fallback;
  }
}

class Response {
  constructor(status = 200, body = Buffer.alloc(0), headers = {}) {
    this.status = status;
    this.body = Buffer.isBuffer(body) ? body : Buffer.from(String(body));
    this.headers = headers;
  }
}

/** The handler's answer into a Response; refusals are explicit. */
function adapt(answer) {
  if (answer === null || answer === undefined)
    throw new Error("handler returned nothing: it must return an object or a Response");
  if (answer instanceof Response) return answer;
  if (typeof answer !== "object")
    throw new Error("handler returned " + typeof answer + ": expected an object or a Response");
  const status = Number(answer.status ?? 200);
  const headers = { ...(answer.headers || {}) };
  if (answer.redirect !== undefined) {
    headers.Location = answer.redirect;
    return new Response(302, Buffer.alloc(0), headers);
  }
  const hasText = answer.text !== undefined;
  const hasJson = answer.json !== undefined;
  if (hasText && hasJson) throw new Error("handler answered text AND json: a response has one body");
  if (hasJson) {
    headers["Content-Type"] = headers["Content-Type"] || JSON_TYPE;
    return new Response(status, JSON.stringify(answer.json), headers);
  }
  if (hasText) {
    headers["Content-Type"] = headers["Content-Type"] || TEXT_TYPE;
    return new Response(status, String(answer.text), headers);
  }
  return new Response(status, Buffer.alloc(0), headers);
}

/** Route table: exact paths and {name} patterns, most specific first. */
class HandlerApp {
  constructor(routes = {}) {
    this.exact = new Map();
    this.patterns = [];
    for (const [path, fn] of Object.entries(routes)) this.add(path, fn);
  }
  add(path, fn) {
    if (path.includes("{")) {
      const names = [];
      let source = "";
      for (const part of path.split(/(\{[a-z_]+\})/)) {
        const m = /^\{([a-z_]+)\}$/.exec(part);
        if (m) {
          names.push(m[1]);
          source += "([^/]+)";
        } else {
          source += part.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
        }
      }
      this.patterns.push({ re: new RegExp("^" + source + "$"), names, fn });
      this.patterns.sort((a, b) => b.re.source.length - a.re.source.length);
    } else {
      this.exact.set(path, fn);
    }
    return this;
  }
  match(path) {
    if (this.exact.has(path)) return { fn: this.exact.get(path), params: {} };
    for (const { re, names, fn } of this.patterns) {
      const found = re.exec(path);
      if (found) {
        const params = {};
        names.forEach((n, i) => (params[n] = decodeURIComponent(found[i + 1])));
        return { fn, params };
      }
    }
    return { fn: null, params: {} };
  }
  handle(request) {
    const { fn, params } = this.match(request.path);
    if (!fn) return new Response(404, "not found");
    request.params = params;
    try {
      return adapt(fn(request));
    } catch (exc) {
      console.error(exc);
      return new Response(500, "handler failed: " + exc.message);
    }
  }
  serve(port = 8600, host = "127.0.0.1") {
    const app = this;
    return http.createServer((incoming, outgoing) => {
      const chunks = [];
      incoming.on("data", (c) => chunks.push(c));
      incoming.on("end", () => {
        const url = new URL(incoming.url, "http://" + (incoming.headers.host || "x"));
        const query = {};
        for (const [k, v] of url.searchParams) query[k] = v;
        const req = new Request(
          incoming.method,
          decodeURIComponent(url.pathname),
          query,
          incoming.headers,
          Buffer.concat(chunks)
        );
        const res = app.handle(req);
        outgoing.writeHead(res.status, res.headers);
        outgoing.end(incoming.method === "HEAD" ? undefined : res.body);
      });
    });
  }
  run(port = 8600, host = "127.0.0.1") {
    const server = this.serve(port, host);
    server.listen(port, host);
    return server;
  }
}

module.exports = { HandlerApp, Request, Response, adapt };
