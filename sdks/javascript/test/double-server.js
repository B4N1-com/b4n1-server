/**
 * HTTP double with the routes the SDK test needs.
 *
 * It stands in for the application the user builds with b4n1-server, so the
 * test runs offline and never needs a compiled artefact.
 */

"use strict";

const http = require("node:http");

function send(res, status, body, contentType, extra) {
  const payload = Buffer.isBuffer(body) ? body : Buffer.from(body || "", "utf8");
  res.writeHead(status, Object.assign({
    "Content-Type": contentType || "application/json",
    "Content-Length": payload.length,
  }, extra || {}));
  res.end(payload);
}

const server = http.createServer((req, res) => {
  const chunks = [];
  req.on("data", (chunk) => chunks.push(chunk));
  req.on("end", () => {
    if (req.method === "GET" && req.url === "/") {
      send(res, 200, JSON.stringify({ ok: true, server: "double" }));
    } else if (req.method === "GET" && req.url === "/text") {
      send(res, 200, "hola año", "text/plain; charset=utf-8");
    } else if (req.method === "GET" && req.url === "/redirect") {
      send(res, 302, "", "text/plain", { Location: "/text" });
    } else if (req.method === "POST" && req.url === "/echo") {
      send(res, 201, Buffer.concat(chunks));
    } else if (req.method === "HEAD") {
      send(res, 200, "");
    } else {
      send(res, 404, JSON.stringify({ error: "urn:b4n1:error:route-not-found" }));
    }
  });
});

server.listen(Number(process.argv[2]), "127.0.0.1");
