<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**Die Webebene, aus jeder Sprache. Thin SDKs in sieben Sprachen (Python, JavaScript, Ruby, PHP, Java, C# Und Go) über eine vorkompilierte Engine.** Ihre App definiert Routen als Daten oder startet die Engine mit ihrer integrierten App, und der Server entscheidet darüber HTTP Vertrag.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **Vollständiges Handbuch – [docs/index.md](../docs/index.md)**

</div>

## Installieren

| Sprache | Installieren |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` – noch nicht veröffentlicht |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` – noch nicht veröffentlicht |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

Jeder Wrapper ist dünn und verwendet nur die Standardbibliothek seiner Sprache. Bei der ersten Verwendung löst der Wrapper die vorkompilierte Engine für Ihre Plattform auf und überprüft sie SHA-256 gegen die veröffentlichten Beträge und speichert diese zwischen.

## Schnellstart (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## Was der Server entscheidet

- **Statuscodes**, die zum Server gehören, nicht zu einem Proxy: `404`, `405` mit `Allow`, körperlos `HEAD`, statisches Caching und `robots.txt`.
- **Fehler bei der Eingabe**: Ein fehlerhafter Handler antwortet auf eine Eingabe `500` und der Prozess dient weiterhin.
- **Routen als Daten**: Richten Sie die Engine auf a JSON Datei mit Routen und statischen Ordnern oder verwenden Sie die integrierte Referenz-App.
- **Sieben dünne SDKs**: das Gleiche HTTP Vertrag in Python, JavaScript, Ruby, PHP, Java, C# Und Go.

## Dokumentation

- [Handbuch](../docs/index.md) – was es ist, das HTTP Vertrag und wie man ihn startet.
- [Migrationsleitfaden](../docs/migration.md) – die Konzepte eines traditionellen Web-Frameworks abgebildet, einschließlich dessen, was hier nicht aufgeführt ist.
- [Leistung](../docs/performance.md) — gemessener Durchsatz mit Datum und Befehl.
- [Beispiele](../examples/star-api/README.md) — ein kleiner Katalog API und seine Schecks.

## Lizenzierung

Business Source License 1.1 (siehe [LIZENZ](../LICENSE)) plus die Endbenutzerlizenz für die kompilierte Engine (siehe [EULA.txt](../EULA.txt)) und [THIRD-PARTY-NOTICES.txt](../THIRD-PARTY-NOTICES.txt).
