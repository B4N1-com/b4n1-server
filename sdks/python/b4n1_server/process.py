"""Start and stop the b4n1-server engine (or an app built with the library).

With no `command`, `ServerProcess` resolves the `b4n1-server` engine binary
through `_resolve` and runs it as `b4n1-server serve --addr HOST:PORT`, adding
`--routes FILE` and `--static PREFIX=DIR` when given. A custom `command` is
still accepted for an application the caller linked with the library.
"""

import json
import os
import socket
import subprocess
import tempfile
import time

from .client import Client, ServerError

READY_TIMEOUT = 10.0
POLL_INTERVAL = 0.05
TAIL_BYTES = 4096


class ServerProcess:
    """One server process, ready on `host:port` before `start()` returns."""

    def __init__(self, command=None, host="127.0.0.1", port=0, env=None, cwd=None,
                 ready_timeout=READY_TIMEOUT, routes=None, static=None):
        if command is not None and len(list(command)) == 0:
            raise ServerError("bad-command", "empty command")
        if int(port) <= 0:
            raise ServerError("bad-port", "a listening port is required, got %r" % (port,))
        self.command = list(command) if command is not None else None
        self.host = host
        self.port = int(port)
        self.env = env
        self.cwd = cwd
        self.ready_timeout = float(ready_timeout)
        self.routes = routes
        self.static = list(static or [])
        self._proc = None
        self._log = None
        self._temp_files = []

    @property
    def base_url(self):
        return "http://%s:%d" % (self.host, self.port)

    def client(self, **kwargs):
        return Client(self.base_url, **kwargs)

    def _engine_command(self):
        """Explicit command, or `resolve_binary() serve ... --routes/--static`."""
        if self.command is not None:
            return self.command
        from . import __version__
        from ._resolve import resolve

        binary = resolve(__version__)
        args = [binary, "serve", "--addr", "%s:%d" % (self.host, self.port)]
        if self.routes is not None:
            if isinstance(self.routes, str):
                args += ["--routes", self.routes]
            else:
                handle = tempfile.NamedTemporaryFile("w", suffix=".json", delete=False)
                json.dump(self.routes, handle)
                handle.close()
                self._temp_files.append(handle.name)
                args += ["--routes", handle.name]
        for entry in self.static:
            args += ["--static", entry]
        return args

    def start(self):
        if self._proc is not None:
            raise ServerError("already-started", "this ServerProcess is running")
        command = self._engine_command()
        child_env = dict(os.environ)
        child_env.update(self.env or {})
        # The child's output goes to a file, never to a pipe: nobody drains it
        # while we poll, and a full pipe would block the app instead of us.
        self._log = tempfile.TemporaryFile()
        try:
            self._proc = subprocess.Popen(
                command, cwd=self.cwd, env=child_env,
                stdout=self._log, stderr=subprocess.STDOUT,
                start_new_session=True,
            )
        except OSError as exc:
            raise ServerError("spawn-failed", "%s: %s" % (command[0], exc))
        deadline = time.monotonic() + self.ready_timeout
        while True:
            code = self._proc.poll()
            if code is not None:
                detail = "exit %d; output: %s" % (code, self.output_tail())
                self.stop()
                raise ServerError("server-exited", detail)
            if self._accepting():
                return self
            if time.monotonic() >= deadline:
                detail = "no answer on %s after %.1fs" % (self.base_url, self.ready_timeout)
                self.stop()
                raise ServerError("server-not-ready", detail)
            time.sleep(POLL_INTERVAL)

    def _accepting(self):
        try:
            with socket.create_connection((self.host, self.port), timeout=0.25):
                return True
        except OSError:
            return False

    def output_tail(self):
        if self._log is None:
            return ""
        self._log.flush()
        self._log.seek(0, os.SEEK_END)
        size = self._log.tell()
        self._log.seek(max(0, size - TAIL_BYTES))
        return self._log.read().decode("utf-8", "replace").strip()

    def stop(self, grace=5.0):
        """Terminate, then kill if it ignores the signal. Safe to call twice."""
        proc, self._proc = self._proc, None
        if proc is not None and proc.poll() is None:
            proc.terminate()
            try:
                proc.wait(timeout=grace)
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()
        if self._log is not None:
            self._log.close()
            self._log = None
        for path in self._temp_files:
            try:
                os.unlink(path)
            except OSError:
                pass
        self._temp_files = []
        return self

    @property
    def pid(self):
        return self._proc.pid if self._proc is not None else None

    def __enter__(self):
        return self.start()

    def __exit__(self, *exc_info):
        self.stop()
        return False
