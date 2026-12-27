<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**La capa web, desde cualquier idioma. SDK ligeros en siete idiomas (Python, JavaScript, Ruby, PHP, Java, C# y Go) en un motor precompilado.** Su aplicación define rutas como datos o inicia el motor con su aplicación integrada, y el servidor decide el HTTP contrato.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **Manual completo — [docs/index.md](../docs/index.md)**

</div>

## Instalar

| Idioma | Instalar |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` - aún no publicado |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` - aún no publicado |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

Cada contenedor es delgado y usa solo la biblioteca estándar de su idioma. En el primer uso, el contenedor resuelve el motor precompilado para su plataforma, verifica su SHA-256 contra las sumas publicadas y las guarda en caché.

## Inicio rápido (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## Lo que decide el servidor

- **Códigos de estado** que pertenecen al servidor, no a un proxy: `404`, `405` con `Allow`, sin cuerpo `HEAD`, almacenamiento en caché estático y `robots.txt`.
- **Errores escritos**: un controlador que falla responde a un mensaje escrito `500` y el proceso sigue sirviendo.
- **Rutas como datos**: apunta el motor a un JSON archivo de rutas y carpetas estáticas, o utilice la aplicación de referencia incorporada.
- **Siete SDK ligeros**: lo mismo HTTP contrato en Python, JavaScript, Ruby, PHP, Java, C# y Go.

## Documentación

- [Manual](../docs/index.md) — qué es, el HTTP contrato y cómo iniciarlo.
- [Guía de migración](../docs/migration.md) — Se mapean los conceptos de un marco web tradicional, incluido lo que no está aquí.
- [Actuación](../docs/performance.md) — rendimiento medido con su fecha y comando.
- [Ejemplos](../examples/star-api/README.md) — un pequeño catálogo API y sus controles.

## Licencias

Licencia Business Source 1.1 (ver [LICENCIA](../LICENSE)) más la licencia de usuario final para el motor compilado (ver [EULA.TXT](../EULA.txt)) y [AVISOS-DE-TERCEROS.txt](../THIRD-PARTY-NOTICES.txt).
