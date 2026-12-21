"""HTTP client for a server started from the b4n1-server engine.

The client is a thin wrapper over the engine binary: what it talks to is the
process `ServerProcess` started (or any application built with the library).
Standard library only — the wrapper adds no dependency to the caller.
"""

import json
import urllib.error
import urllib.request

DEFAULT_TIMEOUT = 10.0
ERROR_PREFIX = "urn:b4n1:error:"


class ServerError(RuntimeError):
    """A failed call, with the typed reason in `code` (`urn:b4n1:error:*`)."""

    def __init__(self, code, detail=""):
        self.code = code if code.startswith(ERROR_PREFIX) else ERROR_PREFIX + code
        self.detail = detail
        message = "%s: %s" % (self.code, detail) if detail else self.code
        super().__init__(message)


class Response:
    """One answer from the server: status, headers and the raw body."""

    def __init__(self, status, headers, body):
        self.status = status
        self.headers = dict((k.lower(), v) for k, v in headers.items())
        self.body = body

    @property
    def text(self):
        return self.body.decode("utf-8", "replace")

    def json(self):
        try:
            return json.loads(self.text)
        except ValueError as exc:
            raise ServerError("invalid-json", str(exc))

    def header(self, name, default=None):
        return self.headers.get(name.lower(), default)

    def __repr__(self):
        return "<Response %d %d bytes>" % (self.status, len(self.body))


class _NoRedirect(urllib.request.HTTPRedirectHandler):
    """A 3xx is the server's own contract, not something to follow silently."""

    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class Client:
    """Thin HTTP client over one base URL.

    Redirects are NOT followed: the server decides status and `Location`, and a
    client that hides them cannot report what the server actually answered.
    """

    def __init__(self, base_url, timeout=DEFAULT_TIMEOUT, token=None):
        if not base_url or not base_url.startswith(("http://", "https://")):
            raise ServerError("bad-base-url", repr(base_url))
        self.base_url = base_url.rstrip("/")
        self.timeout = float(timeout)
        self.token = token
        self._opener = urllib.request.build_opener(_NoRedirect)

    def request(self, method, path, body=None, headers=None):
        if not path.startswith("/"):
            path = "/" + path
        if isinstance(body, str):
            body = body.encode("utf-8")
        sent = {"User-Agent": "b4n1-server-python/0.1.0"}
        if self.token:
            sent["Authorization"] = "Bearer " + self.token
        if body is not None:
            sent.setdefault("Content-Type", "application/json")
        sent.update(headers or {})
        req = urllib.request.Request(
            self.base_url + path, data=body, headers=sent, method=method.upper()
        )
        try:
            with self._opener.open(req, timeout=self.timeout) as answer:
                return Response(answer.status, answer.headers, answer.read())
        except urllib.error.HTTPError as exc:
            # 4xx/5xx (and any 3xx, since redirects are not followed) is a real
            # answer: the caller decides, the client does not invent an error.
            return Response(exc.code, exc.headers, exc.read())
        except urllib.error.URLError as exc:
            raise ServerError("transport", str(exc.reason))
        except OSError as exc:
            raise ServerError("transport", str(exc))

    def get(self, path, **kwargs):
        return self.request("GET", path, **kwargs)

    def post(self, path, body=None, **kwargs):
        return self.request("POST", path, body=body, **kwargs)

    def put(self, path, body=None, **kwargs):
        return self.request("PUT", path, body=body, **kwargs)

    def delete(self, path, **kwargs):
        return self.request("DELETE", path, **kwargs)

    def head(self, path, **kwargs):
        return self.request("HEAD", path, **kwargs)

    def close(self):
        self._opener = None

    def __enter__(self):
        return self

    def __exit__(self, *exc_info):
        self.close()
        return False
