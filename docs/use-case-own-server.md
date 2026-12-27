# Caso de uso: el servidor web propio, con handlers en tu lenguaje

`b4n1-server` hace el papel de Django/FastAPI/Flask pero no te obliga a su
framework: escribes UNA función por ruta y el motor atiende el cable. El
contrato es el mismo en los siete lenguajes del SDK (python, node, php, go,
ruby, java, cs): una petición tipada entra, un mapa con `status`/`text` o
`json`/`headers` sale.

## Instalar

```bash
pip install b4n1-server
# dotnet add package B4n1.Server · gem install b4n1server ·
# composer require b4n1/b4n1-server · go get github.com/B4N1-com/b4n1-server/sdks/go
# npm y Maven Central aún no publican b4n1-server (ver el README)
```

## Una app mínima sirviendo una página

```python
from b4n1_server import HandlerApp

HandlerApp({
    "/": lambda req: {"json": {"ok": True}},
    "/hola/{nombre}": lambda req: {"text": "hola " + req.params["nombre"]},
}).run(port=8600)
```

```bash
curl -s http://127.0.0.1:8600/hola/ada
# hola ada
```

Los tres verbos de una ruta: patrón exacto, `{nombre}` capturado en
`req.params`, y la respuesta como dict (`text` o `json`, nunca ambos).

## Lo que `req` te da

`method`, `path`, `query`, `headers`, `body` y `json()` (cuerpo parseado, con
error tipado si no es JSON). Y la respuesta admite `status`, `headers` y
`redirect`.

## Los siete lenguajes, el mismo contrato

Cada SDK trae su `HandlerApp` con la misma semántica y su suite de contrato (58 tests en total: 17 python · 7 node · 8 php · 4 go · 7 ruby · 8 java · 7 cs):
un handler que revienta es un 500 (no un servidor muerto), una ruta
desconocida es 404, y un `text`+`json` a la vez se rechaza con nombre. Los
detalles por lenguaje están en el README del producto.

## Por qué un handler y no un framework

Porque el contrato viaja: la misma función se entiende y se prueba en los
siete lenguajes, y el motor (el cable, el parseo HTTP y la respuesta) es uno.
