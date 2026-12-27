<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**任意の言語の Web レイヤー。 7 つの言語の Thin SDK (Python、 JavaScript、 Ruby、 PHP、 Java、 C# そして Go** アプリはルートをデータとして定義するか、組み込みアプリでエンジンを起動し、サーバーが HTTP 契約。

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **完全なマニュアル — [docs/index.md]](../docs/index.md)**

</div>

## インストール

| 言語 | インストール |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` — まだ公開されていません |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` — まだ公開されていません |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

すべてのラッパーは薄く、その言語の標準ライブラリのみを使用します。最初の使用時に、ラッパーはプラットフォーム用にプリコンパイルされたエンジンを解決し、そのエンジンをチェックします。 SHA-256 公開された合計と照合してキャッシュします。

## クイックスタート (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## サーバーが決めること

- プロキシではなくサーバーに属する **ステータス コード**: `404`、 `405` と `Allow`、体なし `HEAD`、静的キャッシュ、および `robots.txt`。
- **入力されたエラー**: 失敗したハンドラーは入力されたエラーに応答します `500` そしてプロセスは引き続き機能します。
- **データとしてルーティング**: エンジンをポイントします。 JSON ルートと静的フォルダーのファイルを保存するか、組み込みのリファレンス アプリを使用します。
- **7 つのシン SDK**: 同じ HTTP で契約する Python、 JavaScript、 Ruby、 PHP、 Java、 C# そして Go。

## ドキュメント

- [マニュアル]](../docs/index.md) — それは何ですか、 HTTP 契約とその開始方法。
- [移行ガイド]](../docs/migration.md) — ここには存在しないものも含めて、従来の Web フレームワークの概念がマッピングされています。
- [パフォーマンス](../docs/performance.md) — 日付とコマンドを使用してスループットを測定します。
- [例](../examples/star-api/README.md) — 小さなカタログ API とその小切手。

## ライセンス

ビジネス ソース ライセンス 1.1 ([ライセンス] を参照)](../LICENSE)) に加えて、コンパイルされたエンジンのエンドユーザー ライセンス ([ を参照)EULA。TXT](../EULA.txt)) および [サードパーティ通知.txt]](../THIRD-PARTY-NOTICES.txt)。
