"""SDK test: the Resolver contract (four states) and the default engine path.

Offline: a local HTTP fixture serves a fake engine asset plus SHA256SUMS, and
the four mandatory states are checked — (a) empty cache downloads, verifies and
executes, (b) full cache works with the release URL dead, (c) a poisoned
SHA256SUMS fails typed and never executes, (d) B4N1_SERVER_BIN wins with an
empty cache and a dead URL.
"""

import functools
import http.server
import os
import shutil
import socket
import stat
import subprocess
import sys
import tempfile
import threading
import unittest
from pathlib import Path
from unittest import mock

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))

from b4n1_server import ServerProcess, _resolve  # noqa: E402
from b4n1_server._resolve import ResolveError, asset_name, parse_sums, resolve  # noqa: E402

VERSION = "0.1.1"
DEAD = "http://127.0.0.1:1"
FAKE_ENGINE = """#!/bin/sh
echo "engine $*" >> "$B4N1_FIXTURE_MARKER"
echo "b4n1-server 0.1.1"
"""


class _Quiet(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


def free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


def clean_env(**extra):
    env = {k: v for k, v in os.environ.items()
           if k not in ("B4N1_SERVER_BIN", "B4N1_SERVER_CACHE_DIR", "B4N1_SERVER_RELEASE_BASE_URL")}
    env.update(extra)
    return mock.patch.dict(os.environ, env, clear=True)


class ResolverContractTest(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.platform = _resolve.platform_key()
        if cls.platform is None:
            raise unittest.SkipTest("platform not published: " + sys.platform)
        cls.asset = asset_name(cls.platform)
        cls.root = Path(tempfile.mkdtemp(prefix="b4n1-server-fixture-"))
        cls.tag = cls.root / f"v{VERSION}"
        cls.tag.mkdir()
        engine = cls.tag / cls.asset
        engine.write_text(FAKE_ENGINE, encoding="utf-8")
        engine.chmod(0o755)
        cls.sums = f"{_resolve.sha256_of(engine)}  {cls.asset}\n"
        (cls.tag / "SHA256SUMS").write_text(cls.sums, encoding="utf-8")
        handler = functools.partial(_Quiet, directory=str(cls.root))
        cls.httpd = http.server.ThreadingHTTPServer(("127.0.0.1", 0), handler)
        cls.thread = threading.Thread(target=cls.httpd.serve_forever, daemon=True)
        cls.thread.start()
        cls.base = f"http://127.0.0.1:{cls.httpd.server_address[1]}"

    @classmethod
    def tearDownClass(cls):
        cls.httpd.shutdown()
        cls.httpd.server_close()
        shutil.rmtree(cls.root, ignore_errors=True)

    def cache_dir(self):
        path = Path(tempfile.mkdtemp(prefix="b4n1-server-cache-"))
        self.addCleanup(shutil.rmtree, path, True)
        return path

    def cached_binary(self, cache):
        return cache / "b4n1" / "b4n1-server" / VERSION / self.platform / self.asset

    def test_parse_sums_reads_sha256sum_format(self):
        sums = parse_sums("abc123  one.bin\ndef456 *two.exe\nbad line here\n")
        self.assertEqual({"one.bin": "abc123", "two.exe": "def456"}, sums)

    def test_asset_name_adds_exe_only_on_windows(self):
        self.assertEqual("b4n1-server-linux-amd64", asset_name("linux-amd64"))
        self.assertEqual("b4n1-server-windows-amd64.exe", asset_name("windows-amd64"))

    def test_a_empty_cache_downloads_verifies_caches_and_executes(self):
        cache = self.cache_dir()
        marker = cache / "marker"
        with clean_env(B4N1_SERVER_CACHE_DIR=str(cache),
                       B4N1_SERVER_RELEASE_BASE_URL=self.base,
                       B4N1_FIXTURE_MARKER=str(marker)):
            path = resolve(VERSION)
            self.assertEqual(str(self.cached_binary(cache)), path)
            self.assertTrue(os.access(path, os.X_OK))
            subprocess.run([path, "--version"], check=True, stdout=subprocess.DEVNULL)
        self.assertIn("engine --version", marker.read_text(encoding="utf-8"))

    def test_b_full_cache_works_without_touching_the_network(self):
        cache = self.cache_dir()
        with clean_env(B4N1_SERVER_CACHE_DIR=str(cache),
                       B4N1_SERVER_RELEASE_BASE_URL=self.base):
            first = resolve(VERSION)
        with clean_env(B4N1_SERVER_CACHE_DIR=str(cache),
                       B4N1_SERVER_RELEASE_BASE_URL=DEAD):
            second = resolve(VERSION)
        self.assertEqual(first, second)

    def test_c_bad_checksum_fails_typed_and_never_executes(self):
        cache = self.cache_dir()
        marker = cache / "marker"
        sums = self.tag / "SHA256SUMS"
        sums.write_text(f"{'0' * 64}  {self.asset}\n", encoding="utf-8")
        self.addCleanup(sums.write_text, self.sums, encoding="utf-8")
        with clean_env(B4N1_SERVER_CACHE_DIR=str(cache),
                       B4N1_SERVER_RELEASE_BASE_URL=self.base,
                       B4N1_FIXTURE_MARKER=str(marker)):
            with self.assertRaises(ResolveError) as caught:
                resolve(VERSION)
        self.assertIn("server-checksum-mismatch", str(caught.exception))
        self.assertFalse(self.cached_binary(cache).exists())
        self.assertFalse(marker.exists())

    def test_c2_missing_checksum_entry_fails_typed(self):
        cache = self.cache_dir()
        sums = self.tag / "SHA256SUMS"
        sums.write_text("", encoding="utf-8")
        self.addCleanup(sums.write_text, self.sums, encoding="utf-8")
        with clean_env(B4N1_SERVER_CACHE_DIR=str(cache),
                       B4N1_SERVER_RELEASE_BASE_URL=self.base):
            with self.assertRaises(ResolveError) as caught:
                resolve(VERSION)
        self.assertIn("server-checksum-missing", str(caught.exception))

    def test_d_explicit_binary_wins_with_empty_cache_and_dead_url(self):
        cache = self.cache_dir()
        marker = cache / "marker"
        explicit = self.root / "explicit-engine"
        explicit.write_text(FAKE_ENGINE, encoding="utf-8")
        explicit.chmod(0o755)
        with clean_env(B4N1_SERVER_BIN=str(explicit),
                       B4N1_SERVER_CACHE_DIR=str(cache),
                       B4N1_SERVER_RELEASE_BASE_URL=DEAD,
                       B4N1_FIXTURE_MARKER=str(marker)):
            path = resolve(VERSION)
            self.assertEqual(str(explicit), path)
            subprocess.run([path, "serve"], check=True, stdout=subprocess.DEVNULL)
        self.assertIn("engine serve", marker.read_text(encoding="utf-8"))
        self.assertEqual([], [p for p in cache.iterdir() if p.name != "marker"])

    def test_missing_explicit_binary_is_typed(self):
        with clean_env(B4N1_SERVER_BIN=str(self.root / "does-not-exist")):
            with self.assertRaises(ResolveError) as caught:
                resolve(VERSION)
        self.assertIn("server-binary-not-found", str(caught.exception))

    def test_offline_with_empty_cache_names_the_file(self):
        cache = self.cache_dir()
        with clean_env(B4N1_SERVER_CACHE_DIR=str(cache),
                       B4N1_SERVER_RELEASE_BASE_URL=DEAD):
            with self.assertRaises(ResolveError) as caught:
                resolve(VERSION)
        message = str(caught.exception)
        self.assertIn("server-download-failed", message)
        self.assertIn(self.asset, message)


class DefaultEngineTest(unittest.TestCase):
    def test_serverprocess_runs_the_resolved_engine_with_server_verbs(self):
        platform = _resolve.platform_key()
        if platform is None:
            self.skipTest("platform not published")
        tmp = Path(tempfile.mkdtemp(prefix="b4n1-server-fake-engine-"))
        self.addCleanup(shutil.rmtree, tmp, True)
        shutil.copy(os.path.join(HERE, "double_server.py"), tmp / "double_server.py")
        engine = tmp / asset_name(platform)
        engine.write_text(
            "#!/usr/bin/env python3\n"
            "import os, sys\n"
            "args = sys.argv[1:]\n"
            "port = args[args.index('--addr') + 1].rsplit(':', 1)[1]\n"
            "os.execv(sys.executable, [sys.executable, os.path.join(os.path.dirname(os.path.abspath(__file__)), 'double_server.py'), port])\n",
            encoding="utf-8",
        )
        engine.chmod(engine.stat().st_mode | stat.S_IEXEC)
        with clean_env(B4N1_SERVER_BIN=str(engine)):
            port = free_port()
            with ServerProcess(port=port) as server:
                answer = server.client(timeout=5.0).get("/")
                self.assertEqual(200, answer.status)
                self.assertEqual("double", answer.json()["server"])


if __name__ == "__main__":
    unittest.main(verbosity=2)
