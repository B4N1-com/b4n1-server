<div align="center">

<img src="../b4n1server_presentation.png" alt="b4n1-server — the web layer, from any language" width="100%">

# b4n1-server

[English](../README.md) · [Español](README.es.md) · [Deutsch](README.de.md) · [Français](README.fr.md) · [Italiano](README.it.md) · [Português (BR)](README.pt-BR.md) · [Русский](README.ru.md) · [العربية](README.ar.md) · [हिन्दी](README.hi.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [中文](README.zh-CN.md)

**वेब परत, किसी भी भाषा से। सात भाषाओं में पतले एसडीके (Python, JavaScript, Ruby, PHP, Java, C# और Go) एक पूर्व संकलित इंजन पर। ** आपका ऐप मार्गों को डेटा के रूप में परिभाषित करता है या अपने अंतर्निहित ऐप के साथ इंजन शुरू करता है, और सर्वर निर्णय लेता है HTTP अनुबंध।

[![License](https://img.shields.io/badge/license-BUSL--1.1-blue.svg)](../LICENSE)
[![PyPI](https://img.shields.io/pypi/v/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![PyPI downloads](https://img.shields.io/pypi/dm/b4n1-server.svg)](https://pypi.org/project/b4n1-server/)
[![NuGet](https://img.shields.io/nuget/v/B4n1.Server.svg)](https://www.nuget.org/packages/B4n1.Server)
[![RubyGems](https://img.shields.io/gem/v/b4n1server.svg)](https://rubygems.org/gems/b4n1server)
[![Packagist](https://img.shields.io/packagist/v/b4n1/b4n1-server.svg)](https://packagist.org/packages/b4n1/b4n1-server)
[![Go Reference](https://pkg.go.dev/badge/github.com/B4N1-com/b4n1-server/sdks/go.svg)](https://pkg.go.dev/github.com/B4N1-com/b4n1-server/sdks/go)

> **पूर्ण मैनुअल - [docs/index.md](../docs/index.md)**

</div>

## स्थापित करना

| भाषा | स्थापित करना |
|---|---|
| Python | `pip install b4n1-server` |
| JavaScript | `npm install b4n1-server` - अभी तक प्रकाशित नहीं हुआ |
| Ruby | `gem install b4n1server` |
| PHP | `composer require b4n1/b4n1-server` |
| Java | `com.b4n1:b4n1-server` - अभी तक प्रकाशित नहीं हुआ |
| C# | `dotnet add package B4n1.Server` |
| Go | `go get github.com/B4N1-com/b4n1-server/sdks/go` |

प्रत्येक रैपर पतला है और केवल अपनी भाषा की मानक लाइब्रेरी का उपयोग करता है। पहली बार उपयोग करने पर रैपर आपके प्लेटफ़ॉर्म के लिए पूर्व-संकलित इंजन का समाधान करता है, उसकी जाँच करता है SHA-256 प्रकाशित रकम के विरुद्ध और इसे कैश करता है।

## त्वरित शुरुआत (Python)

```python
from b4n1_server import ServerProcess

with ServerProcess(port=8600) as server:
    print(server.base_url)       # http://localhost:8600
    with server.client() as client:
        print(client.get("/api/items").json())
```

## सर्वर क्या निर्णय लेता है

- **स्थिति कोड** जो सर्वर से संबंधित हैं, प्रॉक्सी से नहीं: `404`, `405` साथ `Allow`, शरीर-रहित `HEAD`, स्थिर कैशिंग और `robots.txt`.
- **टाइप की गई त्रुटियां**: एक असफल हैंडलर टाइप किए गए उत्तर देता है `500` और यह प्रक्रिया सेवा प्रदान करती रहती है।
- **डेटा के रूप में रूट**: इंजन को ए पर इंगित करें JSON मार्गों और स्थिर फ़ोल्डरों की फ़ाइल, या अंतर्निहित संदर्भ ऐप का उपयोग करें।
- **सात पतले एसडीके**: वही HTTP में अनुबंध Python, JavaScript, Ruby, PHP, Java, C# और Go.

## प्रलेखन

- [नियमावली](../docs/index.md) - यह क्या है, HTTP अनुबंध और इसे कैसे शुरू करें।
- [माइग्रेशन गाइड](../docs/migration.md) - पारंपरिक वेब फ्रेमवर्क की अवधारणाओं को मैप किया गया, जिसमें वह भी शामिल है जो यहां नहीं है।
- [प्रदर्शन](../docs/performance.md) - इसकी तिथि और कमांड के साथ थ्रूपुट को मापा गया।
- [उदाहरण](../examples/star-api/README.md) - एक छोटी सूची API और इसकी जाँच।

## लाइसेंसिंग

व्यवसाय स्रोत लाइसेंस 1.1 (देखें [लाइसेंस)।](../LICENSE)) प्लस संकलित इंजन के लिए अंतिम-उपयोगकर्ता लाइसेंस (देखें [EULA।TXT](../EULA.txt)) और [तृतीय-पक्ष-नोटिस.txt](../THIRD-PARTY-NOTICES.txt).
