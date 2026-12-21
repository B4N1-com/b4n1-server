<div align="center">

<img src="b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](README.md) · [Español](i18n/README.es.md) · [Deutsch](i18n/README.de.md) · [Français](i18n/README.fr.md) · [Italiano](i18n/README.it.md) · [Português (BR)](i18n/README.pt-BR.md) · [Русский](i18n/README.ru.md) · [العربية](i18n/README.ar.md) · [हिन्दी](i18n/README.hi.md) · [日本語](i18n/README.ja.md) · [한국어](i18n/README.ko.md) · [中文](i18n/README.zh-CN.md)

**The web layer, from any language. Thin SDKs in seven languages (Python, JavaScript, Ruby, PHP, Java, C# and Go) over one precompiled engine.** Your app defines routes as data or starts the engine with its built-in app, and the server decides the HTTP contract.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![npm](https://img.shields.io/npm/v/b4n1-server.svg)](https://www.npmjs.com/package/b4n1-server)
[![npm downloads](https://img.shields.io/npm/dm/b4n1-server.svg)](https://www.npmjs.com/package/b4n1-server)
[![NuGet](https://img.shields.io/nuget/v/B4n1Server.svg)](https://www.nuget.org/packages/B4n1Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Maven Central](https://img.shields.io/maven-central/v/com.b4n1/b4n1-server.svg)](https://central.sonatype.com/artifact/com.b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **Full manual — [docs/index.md](docs/index.md)**

</div>

## Install

| Language | Install |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` |
| C# | `dotnet add package B4n1Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

Every wrapper is thin and uses only the standard library of its language. On first use the wrapper resolves the precompiled engine for your platform, checks its SHA-256 against the published sums and caches it.

## Quick start (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## What the server decides

- **Status codes** that belong to the server, not to a proxy: `404`, `405` with `Allow`, body-less `HEAD`, static caching and `robots.txt`.
- **Typed errors**: a failing handler answers a typed `500` and the process keeps serving.
- **Routes as data**: point the engine at a JSON file of routes and static folders, or use the built-in reference app.
- **Seven thin SDKs**: the same HTTP contract in Python, JavaScript, Ruby, PHP, Java, C# and Go.

## Documentation

- [Manual](docs/index.md) — what it is, the HTTP contract and how to start it.
- [Migration guide](docs/migration.md) — the concepts of a traditional web framework mapped, including what is not here.
- [Performance](docs/performance.md) — measured throughput with its date and command.
- [Examples](examples/star-api/README.md) — a small catalog API and its checks.

## Licensing

Business Source License 1.1 (see [LICENSE](LICENSE)) plus the end-user license for the compiled engine (see [EULA.txt](EULA.txt)) and [THIRD-PARTY-NOTICES.txt](THIRD-PARTY-NOTICES.txt).
