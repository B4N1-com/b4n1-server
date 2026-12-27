<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**طبقة الويب، من أي لغة. مجموعات SDK رفيعة بسبع لغات (Python, JavaScript, Ruby, PHP, Java, C# و Go) عبر محرك واحد مُترجم مسبقًا. ** يحدد تطبيقك المسارات كبيانات أو يبدأ تشغيل المحرك باستخدام تطبيقه المدمج، ويقرر الخادم HTTP عقد.

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> ** الدليل الكامل — [docs/index.md](../docs/index.md)**

</div>

## ثَبَّتَ

| لغة | ثَبَّتَ |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` — لم تنشر بعد |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` — لم تنشر بعد |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

كل غلاف رقيق ويستخدم فقط المكتبة القياسية للغته. عند الاستخدام لأول مرة، يقوم المجمع بتحليل المحرك المترجم مسبقًا لنظامك الأساسي، والتحقق منه SHA-256 ضد المبالغ المنشورة ومخابئ ذلك.

## بداية سريعة (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## ما يقرره الخادم

- **رموز الحالة** التي تخص الخادم وليس الوكيل: `404`, `405` مع `Allow`، بلا جسد `HEAD`والتخزين المؤقت الثابت و `robots.txt`.
- **الأخطاء المكتوبة**: معالج فاشل يجيب على رسالة مكتوبة `500` وتستمر العملية في الخدمة.
- **المسارات كبيانات**: قم بتوجيه المحرك نحو أ JSON ملف المسارات والمجلدات الثابتة، أو استخدم التطبيق المرجعي المدمج.
- **سبع حزم SDK رفيعة**: نفس الشيء HTTP العقد في Python, JavaScript, Ruby, PHP, Java, C# و Go.

## التوثيق

- [يدوي](../docs/index.md) - ما هو، HTTP العقد وكيفية البدء به.
- [دليل الهجرة](../docs/migration.md) — تم تعيين مفاهيم إطار عمل الويب التقليدي، بما في ذلك ما هو غير موجود هنا.
- [أداء](../docs/performance.md) — الإنتاجية المقاسة بتاريخها وأمرها.
- [أمثلة](../examples/star-api/README.md) - كتالوج صغير API والفحوصات الخاصة به.

## الترخيص

ترخيص مصدر الأعمال 1.1 (راجع [LICENSE](../LICENSE)) بالإضافة إلى ترخيص المستخدم النهائي للمحرك المترجم (راجع [EULA.رسالة قصيرة](../EULA.txt)) و[إشعارات الطرف الثالث.txt](../THIRD-PARTY-NOTICES.txt).
