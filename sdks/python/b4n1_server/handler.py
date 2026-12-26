"""Handler mode: a Python function per route, the engine serves the wire.

The function is the MENU (what is offered); this module is the COOK (route,
parse, answer). Standard library only, like the rest of the SDK. See
HANDLER-MODE.md for the contract.
"""

import json
import re
import traceback
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, unquote, urlsplit

JSON_TYPE = "application/json; charset=utf-8"
TEXT_TYPE = "text/plain; charset=utf-8"


class Request:
    """One request as the handler sees it."""

    def __init__(self, method, path, query, headers, body):
        self.method = method
        self.path = path
        self.query = query
        # One normalization, here: a directly-built Request behaves like a
        # served one.
        self.headers = {k.lower(): v for k, v in headers.items()}
        self.body = body
        self.params = {}

    def json(self):
        try:
            return json.loads(self.body.decode("utf-8"))
        except (ValueError, UnicodeDecodeError) as exc:
            raise ValueError("body is not JSON: %s" % exc)

    def header(self, name, default=None):
        return self.headers.get(name.lower(), default)

    def __repr__(self):
        return "<Request %s %s>" % (self.method, self.path)


class Response:
    """One answer: status, headers and the raw body."""

    def __init__(self, status=200, body=b"", headers=None):
        self.status = status
        self.body = body
        self.headers = dict(headers or {})


def adapt(answer):
    """The handler's answer into a Response; refusals are explicit."""
    if answer is None:
        raise ValueError("handler returned None: it must return a dict or a Response")
    if isinstance(answer, Response):
        return answer
    if not isinstance(answer, dict):
        raise ValueError(
            "handler returned %s: expected a dict or a Response" % type(answer).__name__
        )
    status = int(answer.get("status", 200))
    headers = dict(answer.get("headers") or {})
    if "redirect" in answer:
        headers["Location"] = answer["redirect"]
        return Response(302, b"", headers)
    has_text = "text" in answer
    has_json = "json" in answer
    if has_text and has_json:
        raise ValueError("handler answered text AND json: a response has one body")
    if has_json:
        headers.setdefault("Content-Type", JSON_TYPE)
        return Response(status, json.dumps(answer["json"]).encode("utf-8"), headers)
    if has_text:
        headers.setdefault("Content-Type", TEXT_TYPE)
        return Response(status, str(answer["text"]).encode("utf-8"), headers)
    return Response(status, b"", headers)


class HandlerApp:
    """Route table: exact paths and `{name}` patterns, longest pattern first."""

    def __init__(self, routes=None):
        self._exact = {}
        self._patterns = []
        for path, fn in (routes or {}).items():
            self.add(path, fn)

    def add(self, path, fn):
        if "{" in path:
            names = []
            regex = ""
            for part in re.split(r"(\{[a-z_]+\})", path):
                match = re.fullmatch(r"\{([a-z_]+)\}", part)
                if match:
                    names.append(match.group(1))
                    regex += r"([^/]+)"
                else:
                    regex += re.escape(part)
            self._patterns.append((re.compile("^" + regex + "$"), names, fn))
            self._patterns.sort(key=lambda item: -len(item[0].pattern))
        else:
            self._exact[path] = fn
        return self

    def match(self, path):
        if path in self._exact:
            return self._exact[path], {}
        for regex, names, fn in self._patterns:
            found = regex.match(path)
            if found:
                params = dict(zip(names, (unquote(g) for g in found.groups())))
                return fn, params
        return None, {}

    def handle(self, request):
        fn, params = self.match(request.path)
        if fn is None:
            return Response(404, b"not found")
        request.params = params
        try:
            return adapt(fn(request))
        except Exception as exc:  # a handler bug is a 500, never a dead server
            traceback.print_exc()
            return Response(500, ("handler failed: %s" % exc).encode("utf-8"))

    def serve(self, host="127.0.0.1", port=8600):
        app = self

        class _Handler(BaseHTTPRequestHandler):
            def _answer(self, method):
                parts = urlsplit(self.path)
                length = int(self.headers.get("Content-Length") or 0)
                body = self.rfile.read(length) if length else b""
                request = Request(
                    method,
                    unquote(parts.path),
                    {k: v[-1] for k, v in parse_qs(parts.query).items()},
                    {k.lower(): v for k, v in self.headers.items()},
                    body,
                )
                response = app.handle(request)
                self.send_response(response.status)
                for name, value in response.headers.items():
                    self.send_header(name, value)
                self.send_header("Content-Length", str(len(response.body)))
                self.end_headers()
                if method != "HEAD":
                    self.wfile.write(response.body)

            def do_GET(self):
                self._answer("GET")

            def do_POST(self):
                self._answer("POST")

            def do_PUT(self):
                self._answer("PUT")

            def do_DELETE(self):
                self._answer("DELETE")

            def do_PATCH(self):
                self._answer("PATCH")

            def do_HEAD(self):
                self._answer("HEAD")

            def log_message(self, fmt, *args):
                pass

        return ThreadingHTTPServer((host, port), _Handler)

    def run(self, host="127.0.0.1", port=8600):
        self.serve(host, port).serve_forever()
