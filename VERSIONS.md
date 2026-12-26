# Versions

## 0.1.2 — 2026-12-26

- Reference-app handlers (`HandlerApp`) across all seven SDKs.
- Engine rebuilt as a single b4n1lang binary (jewels linked) for all seven platforms; SDK wrappers bumped to 0.1.2.

## 0.1.1 — 2026-12-22

- Unified offline licensing (Ed25519 + ML-DSA ring) across SDK wrappers.
- Rebuilt engine binaries (with licensing feature) for all supported platforms.

## 0.1.0 — 2026-12-20

- First public release of the b4n1-server SDKs: Python, JavaScript, Ruby, PHP, Java, C# and Go.
- Precompiled engine for seven platforms, resolved on first use and verified by SHA-256.
- Built-in reference app and JSON route files, static files, cookies, typed errors and safe `HEAD`.
