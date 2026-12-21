"""Live contract test: the wrapper against the REAL b4n1-server app.

The real server is the local projects app (127.0.0.1:8402, built on
b4n1-server) or whatever `B4N1_LIVE_URL` names. The rest of the suite uses
the stdlib double; this one is deliberately on the real wire. (It reads its
own env var on purpose: the offline suite sets B4N1_SERVER_URL to its double.)

Contract as implemented: a 4xx/5xx is a `Response` with its status (the caller
decides), and only a transport failure raises `ServerError`.

    python3 -m pytest private-repos/b4n1-server/python/tests/test_live.py -q
"""
import os
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from b4n1_server import Client, ServerError  # noqa: E402


def base():
    return os.environ.get("B4N1_LIVE_URL", "https://projects.b4n1.com")


def test_health_answers_ok():
    with Client(base()) as c:
        r = c.get("/api/health")
    assert r.status == 200
    body = r.json()
    # El engine real responde {"engine":"b4n1lang","ok":"true","store":"b4n1-db"}.
    assert body.get("ok") in ("true", True), body
    assert body.get("engine"), body


def test_unknown_route_is_a_real_status():
    with Client(base()) as c:
        r = c.get("/api/no-existe-jamas")
    # El gate de auth corre antes que el routing: sin credencial es 401.
    assert r.status in (401, 404), r.status
    assert r.text.strip(), "un error siempre dice algo"


def test_the_auth_gate_is_visible():
    # Sin credenciales el app responde 401 en lo privado (no 200 vacio).
    with Client(base()) as c:
        r = c.get("/api/projects")
    assert r.status == 401, r.status
    assert "unauthorized" in r.text, r.text


def test_a_dead_port_is_a_transport_error():
    # Estado 4: no hay nadie -> ServerError de transporte, no un Response falso.
    with pytest.raises(ServerError) as e:
        Client("http://127.0.0.1:9").get("/")
    assert "transport" in str(e.value) or e.value.code == "transport", e.value
