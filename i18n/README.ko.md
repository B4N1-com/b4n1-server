<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**모든 언어의 웹 레이어. 7개 언어로 제공되는 Thin SDK(Python, JavaScript, Ruby, PHP, Java, C# 그리고 Go) 하나의 사전 컴파일된 엔진에 대해.** 앱은 경로를 데이터로 정의하거나 내장 앱으로 엔진을 시작하고 서버가 HTTP 계약.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **전체 매뉴얼 — [docs/index.md](../docs/index.md)**

</div>

## 설치하다

| 언어 | 설치하다 |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` — 아직 출판되지 않았습니다 |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` — 아직 출판되지 않았습니다 |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

모든 래퍼는 얇으며 해당 언어의 표준 라이브러리만 사용합니다. 처음 사용할 때 래퍼는 플랫폼에 맞게 미리 컴파일된 엔진을 확인하고 해당 엔진을 확인합니다. SHA-256 게시된 합계에 대해 캐시합니다.

## 빠른 시작(Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## 서버가 결정하는 것

- 프록시가 아닌 서버에 속하는 **상태 코드**: `404`, `405` ~와 함께 `Allow`, 몸이 없는 `HEAD`, 정적 캐싱 및 `robots.txt`.
- **입력된 오류**: 실패한 핸들러는 입력된 오류에 응답합니다. `500` 프로세스가 계속 제공됩니다.
- **데이터로서의 경로**: 엔진을 다음 위치로 향하게 합니다. JSON 경로 및 정적 폴더 파일을 사용하거나 내장된 참조 앱을 사용하세요.
- **7개의 얇은 SDK**: 동일 HTTP 계약하다 Python, JavaScript, Ruby, PHP, Java, C# 그리고 Go.

## 선적 서류 비치

- [수동](../docs/index.md) — 그게 뭐야? HTTP 계약 및 시작 방법.
- [마이그레이션 가이드](../docs/migration.md) — 여기에 없는 것을 포함하여 매핑된 전통적인 웹 프레임워크의 개념.
- [성능](../docs/performance.md) — 날짜 및 명령을 사용하여 처리량을 측정했습니다.
- [예시](../examples/star-api/README.md) — 작은 카탈로그 API 그리고 그 수표.

## 라이선스

비즈니스 소스 라이선스 1.1([라이선스 참조)](../LICENSE)) 및 컴파일된 엔진에 대한 최종 사용자 라이센스([ 참조)EULA.txt](../EULA.txt)) 및 [THIRD-PARTY-NOTICES.txt](../THIRD-PARTY-NOTICES.txt).
