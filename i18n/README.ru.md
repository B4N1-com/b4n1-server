<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**Веб-слой на любом языке. Тонкие SDK на семи языках (Python, JavaScript, Ruby, PHP, Java, C# и Go) по одному предварительно скомпилированному движку.** Ваше приложение определяет маршруты как данные или запускает движок с помощью встроенного приложения, а сервер решает, HTTP договор.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **Полное руководство — [docs/index.md](../docs/index.md)**

</div>

## Установить

| Язык | Установить |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` — еще не опубликовано |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` — еще не опубликовано |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

Каждая оболочка тонкая и использует только стандартную библиотеку своего языка. При первом использовании оболочка разрешает предварительно скомпилированный движок для вашей платформы, проверяет его SHA-256 против опубликованных сумм и кэширует их.

## Быстрый старт(Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## Что решает сервер

- **Коды состояния**, принадлежащие серверу, а не прокси: `404`, `405` с `Allow`, без тела `HEAD`, статическое кэширование и `robots.txt`.
- **Типизированные ошибки**: сбойный обработчик отвечает на типизированный запрос. `500` и процесс продолжает служить.
- **Маршруты как данные**: наведите двигатель на JSON файл маршрутов и статических папок или воспользуйтесь встроенным справочным приложением.
- **Семь тонких SDK**: то же самое HTTP контракт в Python, JavaScript, Ruby, PHP, Java, C# и Go.

## Документация

- [Руководство](../docs/index.md) - что это такое, HTTP договор и как его начать.
- [Руководство по миграции](../docs/migration.md) — отображены концепции традиционного веб-фреймворка, включая то, чего здесь нет.
- [Производительность](../docs/performance.md) — измеренная пропускная способность с указанием даты и команды.
- [Примеры](../examples/star-api/README.md) — небольшой каталог API и его проверки.

## Лицензирование

Лицензия Business Source 1.1 (см. [ЛИЦЕНЗИЯ](../LICENSE)) плюс лицензия конечного пользователя для скомпилированного движка (см. [EULA.текст](../EULA.txt)) и [THRED-PARTY-NOTICES.txt](../THIRD-PARTY-NOTICES.txt).
