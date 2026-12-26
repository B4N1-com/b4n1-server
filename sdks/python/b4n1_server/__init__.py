"""Python SDK for b4n1-server: the web layer, from any language.

The package is a thin wrapper. The engine binary (``b4n1-server``) is resolved
on first use (`B4N1_SERVER_BIN`, a verified cache, or the release asset with its
SHA-256), started with `ServerProcess`, and queried with `Client`.
"""

from .client import Client, Response, ServerError
from .handler import HandlerApp
from .process import ServerProcess
from ._resolve import ResolveError, resolve as resolve_binary

__version__ = "0.1.2"
__all__ = [
    "Client",
    "Response",
    "ServerError",
    "ServerProcess",
    "ResolveError",
    "resolve_binary",
]
