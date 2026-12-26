/**
 * Node SDK for b4n1-server: the web layer, from any language.
 *
 * The package is a thin wrapper. The engine binary (`b4n1-server`) is resolved
 * on first use (`B4N1_SERVER_BIN`, a verified cache, or the release asset with
 * its SHA-256), started with `ServerProcess`, and queried with `Client`.
 */

"use strict";

const { Client, Response, ServerError } = require("./client.js");
const { ServerProcess } = require("./process.js");
const { HandlerApp } = require("./handler.js");
const resolver = require("./resolver.js");

const VERSION = resolver.VERSION;

module.exports = {
  Client,
  Response,
  ServerError,
  ServerProcess,
  HandlerApp,
  VERSION,
  resolveBinary: resolver.resolve,
  ResolveError: resolver.ResolveError,
  platformKey: resolver.platformKey,
  assetName: resolver.assetName,
  parseSums: resolver.parseSums,
};
