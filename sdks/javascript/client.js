/**
 * HTTP client for an application served by b4n1-server.
 *
 * The server is a link-time library: it ships no binary, so what this client
 * talks to is the application the user built with it. Standard library only —
 * the wrapper adds no dependency to the caller.
 */

"use strict";

const http = require("node:http");

const DEFAULT_TIMEOUT = 10000;
const ERROR_PREFIX = "urn:b4n1:error:";

/** A failed call, with the typed reason in `code` (`urn:b4n1:error:*`). */
class ServerError extends Error {
  constructor(code, detail) {
    const full = code.startsWith(ERROR_PREFIX) ? code : ERROR_PREFIX + code;
    super(detail ? `${full}: ${detail}` : full);
    this.name = "ServerError";
    this.code = full;
    this.detail = detail || "";
  }
}

/** One answer from the server: status, headers and the raw body. */
class Response {
  constructor(status, headers, body) {
    this.status = status;
    this.headers = headers;
    this.body = body;
  }

  get text() {
    return this.body.toString("utf8");
  }

  json() {
    try {
      return JSON.parse(this.text);
    } catch (err) {
      throw new ServerError("invalid-json", err.message);
    }
  }

  header(name) {
    return this.headers[String(name).toLowerCase()];
  }
}

class Client {
  /**
   * Redirects are NOT followed: the server decides status and `Location`, and
   * a client that hides them cannot report what the server actually answered.
   */
  constructor(baseUrl, options) {
    const opts = options || {};
    if (!baseUrl || !/^https?:\/\//.test(baseUrl)) {
      throw new ServerError("bad-base-url", JSON.stringify(baseUrl));
    }
    this.baseUrl = baseUrl.replace(/\/+$/, "");
    this.timeout = opts.timeout === undefined ? DEFAULT_TIMEOUT : Number(opts.timeout);
    this.token = opts.token || null;
  }

  request(method, path, body, headers) {
    const target = new URL(this.baseUrl + (path.startsWith("/") ? path : "/" + path));
    const sent = Object.assign({ "User-Agent": "b4n1-server-node/0.1.1" }, headers || {});
    if (this.token) sent.Authorization = "Bearer " + this.token;
    let payload = null;
    if (body !== undefined && body !== null) {
      if (Buffer.isBuffer(body)) payload = body;
      else if (typeof body === "string") payload = Buffer.from(body, "utf8");
      else payload = Buffer.from(JSON.stringify(body), "utf8");
      if (!sent["Content-Type"]) sent["Content-Type"] = "application/json";
      sent["Content-Length"] = payload.length;
    }
    return new Promise((resolve, reject) => {
      const req = http.request(
        {
          host: target.hostname,
          port: target.port || 80,
          path: target.pathname + target.search,
          method: method.toUpperCase(),
          headers: sent,
          agent: false,
        },
        (res) => {
          const chunks = [];
          res.on("data", (chunk) => chunks.push(chunk));
          res.on("end", () => resolve(new Response(res.statusCode, res.headers, Buffer.concat(chunks))));
        }
      );
      req.setTimeout(this.timeout, () => {
        req.destroy(new ServerError("transport", `timeout after ${this.timeout}ms`));
      });
      req.on("error", (err) => {
        reject(err instanceof ServerError ? err : new ServerError("transport", err.message));
      });
      if (payload) req.write(payload);
      req.end();
    });
  }

  get(path, headers) {
    return this.request("GET", path, null, headers);
  }

  post(path, body, headers) {
    return this.request("POST", path, body, headers);
  }

  put(path, body, headers) {
    return this.request("PUT", path, body, headers);
  }

  delete(path, headers) {
    return this.request("DELETE", path, null, headers);
  }

  head(path, headers) {
    return this.request("HEAD", path, null, headers);
  }
}

module.exports = { Client, Response, ServerError, DEFAULT_TIMEOUT };
