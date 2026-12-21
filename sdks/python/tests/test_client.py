"""SDK test: start the server, make a request, read the answer.

Offline and self-contained — the "server" is the stdlib double next to this
file, launched through `ServerProcess`, which is the code path under test.
"""

import os
import socket
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))

from b4n1_server import Client, ServerError, ServerProcess  # noqa: E402

DOUBLE = os.path.join(HERE, "double_server.py")


def free_port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


class ServedTest(unittest.TestCase):
    """One started server shared by the request tests."""

    @classmethod
    def setUpClass(cls):
        cls.port = free_port()
        cls.server = ServerProcess([sys.executable, DOUBLE, str(cls.port)], port=cls.port)
        cls.server.start()
        cls.client = cls.server.client(timeout=5.0)

    @classmethod
    def tearDownClass(cls):
        cls.client.close()
        cls.server.stop()

    # 1. existe y es correcto
    def test_get_root_returns_json(self):
        answer = self.client.get("/")
        self.assertEqual(200, answer.status)
        self.assertTrue(answer.json()["ok"])
        self.assertEqual("application/json", answer.header("content-type"))
        self.assertEqual(str(len(answer.body)), answer.header("content-length"))

    def test_post_echo_returns_created_and_body(self):
        answer = self.client.post("/echo", body='{"a":1}')
        self.assertEqual(201, answer.status)
        self.assertEqual({"a": 1}, answer.json())

    def test_text_body_is_decoded_as_utf8(self):
        answer = self.client.get("/text")
        self.assertEqual(200, answer.status)
        self.assertEqual("hola año", answer.text)

    def test_head_has_no_body_and_keeps_status(self):
        answer = self.client.head("/")
        self.assertEqual(200, answer.status)
        self.assertEqual(b"", answer.body)

    # 2. existe y es incorrecto (la respuesta es un dato, no una excepción)
    def test_missing_route_is_a_404_answer_not_a_crash(self):
        answer = self.client.get("/no-existe")
        self.assertEqual(404, answer.status)
        self.assertIn("urn:b4n1:error:route-not-found", answer.text)

    # 4. no debe existir y está correctamente ausente: un 3xx no se sigue
    def test_redirect_is_reported_not_followed(self):
        answer = self.client.get("/redirect")
        self.assertEqual(302, answer.status)
        self.assertEqual("/text", answer.header("location"))


class ProcessTest(unittest.TestCase):
    def test_an_early_exit_names_the_reason_and_leaves_no_process(self):
        server = ServerProcess([sys.executable, "-c", "raise SystemExit(3)"],
                               port=free_port())
        with self.assertRaises(ServerError) as caught:
            server.start()
        self.assertEqual("urn:b4n1:error:server-exited", caught.exception.code)
        self.assertIn("exit 3", caught.exception.detail)
        self.assertIsNone(server.pid)

    def test_a_port_is_required_and_missing_port_is_typed(self):
        with self.assertRaises(ServerError) as caught:
            ServerProcess([sys.executable], port=0)
        self.assertEqual("urn:b4n1:error:bad-port", caught.exception.code)

    def test_stop_is_idempotent_and_kills_the_process(self):
        port = free_port()
        server = ServerProcess([sys.executable, DOUBLE, str(port)], port=port).start()
        client = server.client(timeout=5.0)
        self.assertEqual(200, client.get("/").status)
        client.close()
        server.stop()
        self.assertIsNone(server.pid)
        server.stop()
        with self.assertRaises(ServerError) as caught:
            Client("http://127.0.0.1:%d" % port, timeout=1.0).get("/")
        self.assertEqual("urn:b4n1:error:transport", caught.exception.code)

    def test_base_url_and_client_wiring(self):
        port = free_port()
        server = ServerProcess([sys.executable, DOUBLE, str(port)], port=port)
        self.assertEqual("http://127.0.0.1:%d" % port, server.base_url)
        with server as running:
            self.assertIs(server, running)
            self.assertEqual(200, running.client().get("/text").status)
        self.assertIsNone(server.pid)


if __name__ == "__main__":
    unittest.main(verbosity=2)
