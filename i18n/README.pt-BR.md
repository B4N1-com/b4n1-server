<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**A camada web, de qualquer idioma. Thin SDKs em sete idiomas (Python, JavaScript, Ruby, PHP, Java, C# e Go) em um mecanismo pré-compilado.** Seu aplicativo define rotas como dados ou inicia o mecanismo com seu aplicativo integrado, e o servidor decide o HTTP contrato.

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

| Linguagem | Instalar |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` - ainda não publicado |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` - ainda não publicado |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

Cada wrapper é fino e usa apenas a biblioteca padrão de sua linguagem. Na primeira utilização, o wrapper resolve o mecanismo pré-compilado para sua plataforma, verifica seu SHA-256 contra as somas publicadas e as armazena em cache.

## Início rápido (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## O que o servidor decide

- **Códigos de status** que pertencem ao servidor, não a um proxy: `404`, `405` com `Allow`, sem corpo `HEAD`, cache estático e `robots.txt`.
- **Erros digitados**: um manipulador com falha responde a um digitado `500` e o processo continua servindo.
- **Rotas como dados**: aponte o motor para um JSON arquivo de rotas e pastas estáticas ou use o aplicativo de referência integrado.
- **Sete SDKs finos**: o mesmo HTTP contrato em Python, JavaScript, Ruby, PHP, Java, C# e Go.

## Documentação

- [Manual](../docs/index.md) - o que é, o HTTP contrato e como iniciá-lo.
- [Guia de migração](../docs/migration.md) — os conceitos de um framework web tradicional mapeados, incluindo o que não está aqui.
- [Desempenho](../docs/performance.md) — rendimento medido com sua data e comando.
- [Exemplos](../examples/star-api/README.md) - um pequeno catálogo API e seus cheques.

## Licenciamento

Licença de Fonte Comercial 1.1 (ver [LICENÇA](../LICENSE)) mais a licença de usuário final para o mecanismo compilado (consulte [EULA.TXT](../EULA.txt)) e [NOTICES DE TERCEIROS.txt](../THIRD-PARTY-NOTICES.txt).
