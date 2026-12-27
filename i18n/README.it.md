<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**Il livello web, da qualsiasi lingua. SDK sottili in sette lingue (Python, JavaScript, Ruby, PHP, Java, C# E Go) su un motore precompilato.** La tua app definisce i percorsi come dati o avvia il motore con la sua app integrata e il server decide il HTTP contrarre.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **Manuale completo — [docs/index.md](../docs/index.md)**

</div>

## Installare

| Lingua | Installare |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` - non ancora pubblicato |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` - non ancora pubblicato |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

Ogni wrapper è sottile e utilizza solo la libreria standard del suo linguaggio. Al primo utilizzo il wrapper risolve il motore precompilato per la tua piattaforma, ne controlla SHA-256 contro le somme pubblicate e le memorizza nella cache.

## Avvio rapido (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## Cosa decide il server

- **Codici di stato** che appartengono al server, non a un proxy: `404`, `405` con `Allow`, senza corpo `HEAD`, memorizzazione nella cache statica e `robots.txt`.
- **Errori digitati**: un gestore non riuscito risponde a un typed `500` e il processo continua a funzionare.
- **Percorsi come dati**: punta il motore verso a JSON file di percorsi e cartelle statiche oppure utilizzare l'app di riferimento integrata.
- **Sette SDK sottili**: lo stesso HTTP contratto in Python, JavaScript, Ruby, PHP, Java, C# E Go.

## Documentazione

- [Manuale](../docs/index.md) - cos'è, il HTTP contratto e come avviarlo.
- [Guida alla migrazione](../docs/migration.md) - mappatura dei concetti di un framework web tradizionale, compreso ciò che non è qui.
- [Prestazione](../docs/performance.md) — produttività misurata con data e comando.
- [Esempi](../examples/star-api/README.md) - un piccolo catalogo API e i suoi controlli.

## Licenza

Licenza Business Source 1.1 (vedere [LICENZA](../LICENSE)) più la licenza per l'utente finale per il motore compilato (vedere [EULA.TXT](../EULA.txt)) e [AVVISI DI TERZE PARTI.txt](../THIRD-PARTY-NOTICES.txt).
