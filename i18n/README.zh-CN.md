<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**网络层，来自任何语言。七种语言的精简 SDK（Python, JavaScript, Ruby, PHP, Java, C# 和 Go）通过一个预编译引擎。**您的应用程序将路由定义为数据或使用其内置应用程序启动引擎，服务器决定 HTTP 合同。

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **完整手册 — [docs/index.md](../docs/index.md)**

</div>

## 安装

| 语言 | 安装 |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` ——尚未发表 |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` ——尚未发表 |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

每个包装器都很薄，并且仅使用其语言的标准库。首次使用时，包装器会解析您平台的预编译引擎，检查其 SHA-256 对照已发布的金额并将其缓存。

## 快速启动（Python）

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## 服务器决定什么

- **状态代码**属于服务器，而不是代理： `404`, `405` 和 `Allow`, 无体 `HEAD`、静态缓存和 `robots.txt`。
- **键入的错误**：失败的处理程序回答键入的错误 `500` 并且该进程继续服务。
- **路线作为数据**：将引擎指向 JSON 路线和静态文件夹的文件，或使用内置的参考应用程序。
- **七个瘦 SDK**：相同 HTTP 签订合同 Python, JavaScript, Ruby, PHP, Java, C# 和 Go。

## 文档

- [手动的](../docs/index.md) — 它是什么， HTTP 合同以及如何开始。
- [迁移指南](../docs/migration.md) — 映射的传统 Web 框架的概念，包括这里没有的内容。
- [表现](../docs/performance.md) — 测量吞吐量及其日期和命令。
- [例子](../examples/star-api/README.md) — 一个小目录 API 及其检查。

## 许可

商业源许可证 1.1（请参阅[许可证](../LICENSE)）加上编译引擎的最终用户许可证（请参阅[EULA。TXT](../EULA.txt)) 和 [第三方通知.txt](../THIRD-PARTY-NOTICES.txt)。
