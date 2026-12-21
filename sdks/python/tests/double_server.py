"""HTTP double with the routes the SDK test needs.

It stands in for the application the user builds with b4n1-server, so the test
runs offline and never needs a compiled artefact.
"""

import json
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Handler(BaseHTTPRequestHandler):
    protocol_version = "HTTP/1.1"

    def _send(self, status, body, content_type="application/json", extra=None):
        self.send_response(status)
        self.send_header("Content-Type", content_type)
        self.send_header("Content-Length", str(len(body)))
        for name, value in (extra or {}).items():
            self.send_header(name, value)
        self.end_headers()
        if self.command != "HEAD":
            self.wfile.write(body)

    def do_GET(self):
        if self.path == "/":
            body = json.dumps({"ok": True, "server": "double"}).encode()
            self._send(200, body)
        elif self.path == "/text":
            self._send(200, "hola año".encode("utf-8"), "text/plain; charset=utf-8")
        elif self.path == "/redirect":
            self._send(302, b"", "text/plain", {"Location": "/text"})
        else:
            self._send(404, json.dumps({"error": "urn:b4n1:error:route-not-found"}).encode())

    def do_POST(self):
        length = int(self.headers.get("Content-Length") or 0)
        body = self.rfile.read(length)
        if self.path == "/echo":
            self._send(201, body)
        else:
            self._send(404, b'{"error":"urn:b4n1:error:route-not-found"}')

    def do_HEAD(self):
        self._send(200, b"{}")

    def log_message(self, *args):
        pass


if __name__ == "__main__":
    ThreadingHTTPServer(("127.0.0.1", int(sys.argv[1])), Handler).serve_forever()
