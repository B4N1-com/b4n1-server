"""_resolve — locate the ``b4n1-server`` engine without embedding it (§10m).

One contract, repeated in all 7 wrappers:

1. ``B4N1_SERVER_BIN`` explicit path WINS. A missing path is a typed error
   (the offline door is not a suggestion).
2. Cache ``<cache>/b4n1/b4n1-server/<version>/<platform>/<asset>`` next to its
   ``SHA256SUMS``. Second use needs no network but re-verifies SHA-256 locally.
3. First use: download ``<base>/v<version>/<asset>`` and ``SHA256SUMS`` from the
   SAME tag, verify SHA-256 BEFORE executing and cache it.
4. No network -> typed error ``server-download-failed`` naming the exact file,
   its cache dir and the ``B4N1_SERVER_BIN`` alternative.
5. Unsupported platform -> ``server-unsupported-platform`` with the list.

``B4N1_SERVER_CACHE_DIR`` overrides the cache ROOT (like XDG_CACHE_HOME).
``B4N1_SERVER_RELEASE_BASE_URL`` overrides the release base (tests).
"""

from __future__ import annotations

import hashlib
import os
import platform
import sys
import urllib.error
import urllib.request
from pathlib import Path
from typing import Dict, Optional

BIN_ENV = "B4N1_SERVER_BIN"
CACHE_ENV = "B4N1_SERVER_CACHE_DIR"
BASE_ENV = "B4N1_SERVER_RELEASE_BASE_URL"
CRATE = "b4n1-server"
ASSET_PREFIX = "b4n1-server"
DEFAULT_BASE = "https://github.com/B4N1-com/b4n1-server/releases/download"
PUBLISHED = (
    "linux-amd64",
    "linux-arm64",
    "linux-ia32",
    "macos-x64",
    "macos-arm64",
    "windows-amd64",
    "windows-ia32",
)


class ResolveError(RuntimeError):
    """Typed resolution failure (the message prefix is the code)."""


def platform_key() -> Optional[str]:
    """(os, arch) -> published platform; None when unsupported."""
    so = sys.platform
    mach = platform.machine().lower()
    arch = {
        "x86_64": "amd64",
        "amd64": "amd64",
        "aarch64": "arm64",
        "arm64": "arm64",
        "i386": "ia32",
        "i686": "ia32",
        "x86": "ia32",
    }.get(mach)
    if arch is None:
        return None
    if so.startswith("linux"):
        return f"linux-{arch}"
    if so == "darwin":
        return f"macos-{'arm64' if arch == 'arm64' else 'x64'}"
    if so == "win32":
        return f"windows-{arch}"
    return None


def asset_name(plat: str) -> str:
    """Platform -> release asset name (Windows carries .exe)."""
    return f"{ASSET_PREFIX}-{plat}.exe" if plat.startswith("windows-") else f"{ASSET_PREFIX}-{plat}"


def cache_root() -> Path:
    """Cache root: env > XDG/OS default (never inside the package)."""
    override = os.environ.get(CACHE_ENV, "").strip()
    if override:
        return Path(override).expanduser()
    if sys.platform == "win32":
        base = os.environ.get("LOCALAPPDATA") or str(Path.home() / "AppData" / "Local")
    elif sys.platform == "darwin":
        base = str(Path.home() / "Library" / "Caches")
    else:
        base = os.environ.get("XDG_CACHE_HOME") or str(Path.home() / ".cache")
    return Path(base)


def sha256_of(path: Path) -> str:
    h = hashlib.sha256()
    with path.open("rb") as fh:
        for chunk in iter(lambda: fh.read(1 << 20), b""):
            h.update(chunk)
    return h.hexdigest()


def parse_sums(text: str) -> Dict[str, str]:
    """``sha256sum`` format -> {name: hex}. Odd lines are ignored."""
    out: Dict[str, str] = {}
    for line in text.splitlines():
        parts = line.strip().split()
        if len(parts) != 2:
            continue
        digest, name = parts
        out[name.lstrip("*")] = digest.lower()
    return out


def _download(url: str, dest: Path) -> None:
    """Full download into ``dest`` (the caller verifies before installing)."""
    try:
        with urllib.request.urlopen(url, timeout=60) as resp:
            with dest.open("wb") as fh:
                for chunk in iter(lambda: resp.read(1 << 20), b""):
                    fh.write(chunk)
    except (urllib.error.URLError, OSError) as exc:
        dest.unlink(missing_ok=True)
        raise ResolveError(f"download-error:{exc}") from exc


def _instructions(plat: Optional[str], version: str, asset: str) -> str:
    shown = plat or "<unsupported platform>"
    return (
        f"download {asset} and SHA256SUMS from v{version} "
        f"({DEFAULT_BASE}/v{version}/), put them in "
        f"{cache_root()}/b4n1/{CRATE}/{version}/{shown}/ "
        f"or set {BIN_ENV} to the binary path"
    )


def resolve(version: str) -> str:
    """Return the engine binary path, downloading it when needed."""
    env_bin = os.environ.get(BIN_ENV, "").strip()
    if env_bin:
        path = Path(env_bin).expanduser()
        if path.is_file():
            return str(path)
        raise ResolveError(
            f"server-binary-not-found: {BIN_ENV}={env_bin} does not exist "
            "(this variable is the offline door and does not fall back)"
        )

    plat = platform_key()
    if plat is None:
        raise ResolveError(
            "server-unsupported-platform: " + platform.platform()
            + " is not published; release platforms: " + ", ".join(PUBLISHED)
        )

    asset = asset_name(plat)
    target_dir = cache_root() / "b4n1" / CRATE / version / plat
    binary = target_dir / asset
    sums_file = target_dir / "SHA256SUMS"

    if binary.is_file() and sums_file.is_file():
        sums = parse_sums(sums_file.read_text(encoding="utf-8", errors="replace"))
        expected = sums.get(asset)
        if expected and sha256_of(binary) == expected:
            return str(binary)
        # Corrupt cache or missing fingerprint: discard and download again.
        binary.unlink(missing_ok=True)

    base = os.environ.get(BASE_ENV, DEFAULT_BASE).rstrip("/")
    tag = f"{base}/v{version}"
    try:
        target_dir.mkdir(parents=True, exist_ok=True)
    except OSError as exc:
        raise ResolveError(
            f"server-download-failed: cannot create cache {target_dir}: {exc}. "
            + _instructions(plat, version, asset)
        ) from exc

    tmp_bin = target_dir / f".{asset}.part"
    tmp_sums = target_dir / ".SHA256SUMS.part"
    try:
        _download(f"{tag}/SHA256SUMS", tmp_sums)
        _download(f"{tag}/{asset}", tmp_bin)
    except ResolveError:
        raise ResolveError(
            f"server-download-failed: cannot download {asset} from {tag} "
            "(no network or the release does not exist yet). "
            + _instructions(plat, version, asset)
        )

    sums = parse_sums(tmp_sums.read_text(encoding="utf-8", errors="replace"))
    expected = sums.get(asset)
    if not expected:
        tmp_bin.unlink(missing_ok=True)
        tmp_sums.unlink(missing_ok=True)
        raise ResolveError(
            f"server-checksum-missing: SHA256SUMS of v{version} does not list {asset}. "
            + _instructions(plat, version, asset)
        )
    got = sha256_of(tmp_bin)
    if got != expected:
        tmp_bin.unlink(missing_ok=True)
        tmp_sums.unlink(missing_ok=True)
        raise ResolveError(
            "server-checksum-mismatch: "
            f"{asset} expected {expected} and got {got}; it is NOT executed "
            "(download it again from the official release)"
        )

    os.chmod(tmp_bin, 0o755)
    tmp_sums.replace(sums_file)
    tmp_bin.replace(binary)
    return str(binary)
