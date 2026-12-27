<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**La couche Web, depuis n'importe quel langage. SDK légers en sept langues (Python, JavaScript, Ruby, PHP, Java, C# et Go) sur un moteur précompilé.** Votre application définit les itinéraires sous forme de données ou démarre le moteur avec son application intégrée, et le serveur décide du HTTP contracter.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **Manuel complet — [docs/index.md](../docs/index.md)**

</div>

## Installer

| Langue | Installer |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` — pas encore publié |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` — pas encore publié |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

Chaque wrapper est mince et utilise uniquement la bibliothèque standard de son langage. Lors de la première utilisation, le wrapper résout le moteur précompilé pour votre plate-forme, vérifie son SHA-256 contre les sommes publiées et les met en cache.

## Démarrage rapide (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## Ce que décide le serveur

- **Codes de statut** qui appartiennent au serveur, pas à un proxy : `404`, `405` avec `Allow`, sans corps `HEAD`, mise en cache statique et `robots.txt`.
- **Erreurs de frappe** : un gestionnaire défaillant répond à une erreur tapée `500` et le processus continue de servir.
- **Routes en tant que données** : pointez le moteur vers un JSON fichier d'itinéraires et de dossiers statiques, ou utilisez l'application de référence intégrée.
- **Sept SDK légers** : idem HTTP contrat dans Python, JavaScript, Ruby, PHP, Java, C# et Go.

## Documentation

- [Manuel](../docs/index.md) - qu'est-ce que c'est, le HTTP contrat et comment le démarrer.
- [Guide de migration](../docs/migration.md) — les concepts d'un framework Web traditionnel cartographiés, y compris ce qui n'est pas ici.
- [Performance](../docs/performance.md) — débit mesuré avec sa date et sa commande.
- [Exemples](../examples/star-api/README.md) — un petit catalogue API et ses chèques.

## Licence

Licence Business Source 1.1 (voir [LICENCE](../LICENSE)) plus la licence d'utilisateur final pour le moteur compilé (voir [EULA.SMS](../EULA.txt)) et [THIRD-PARTY-NOTICES.txt](../THIRD-PARTY-NOTICES.txt).
