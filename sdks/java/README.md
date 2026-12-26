# b4n1-server — Java SDK

HTTP client and process control for an application served by **b4n1-server**.

- **No dependency.** The JDK's own HTTP client does the work; nothing is added
  to your classpath.
- **Redirects are not followed.** A `3xx` is an answer: you get the status and
  the `Location` header, not a page that decided to move.
- **Typed failures.** Every refusal is a `ServerError` carrying a
  `urn:b4n1:error:*` code (`transport`, `server-exited`, `server-not-ready`, …).
- **A status is data.** `404` and `500` come back as a `Response`; the SDK never
  turns an HTTP answer into an exception.

Requires **Java 11** or newer.

## Install

```xml
<dependency>
  <groupId>com.b4n1</groupId>
  <artifactId>b4n1-server</artifactId>
  <version>0.1.0</version>
</dependency>
```

## Use

```java
import com.b4n1.server.Client;
import com.b4n1.server.Response;

Client client = new Client("http://127.0.0.1:8600");
Response answer = client.get("/healthz");
System.out.println(answer.status() + " " + answer.text());
```

Start the application the server runs in, wait until it accepts, and talk to it:

```java
import com.b4n1.server.ServerProcess;
import java.util.List;

ServerProcess server = new ServerProcess(List.of("./my-app"), 8600).start();
try {
    Response answer = server.client().get("/");
    System.out.println(answer.status() + " " + answer.text());
} finally {
    server.stop();
}
```

`start()` returns only when the port accepts, so the first request is never a
race. If the process exits early you get `urn:b4n1:error:server-exited` with the
last lines it printed — never a timeout that hides the real reason.

## API

| Call | What it does |
|---|---|
| `new Client(baseUrl)` | one client per base URL; optional timeout and bearer token |
| `get` / `post` / `put` / `delete` / `head` | one request, returning a `Response` |
| `request(method, path, body, headers)` | the same, for any verb |
| `Response.status()` | the status the server answered, `3xx` included |
| `Response.header(name)` | first value of one header, `null` when absent |
| `Response.text()` / `body()` | the payload as UTF-8 text or raw bytes |
| `ServerProcess.start()` / `stop()` | run the app and wait for its port; stop is idempotent |

The body is handed back untouched: parsing JSON is your application's choice,
so the SDK never forces a JSON library into it.

## Test

```bash
bash run-tests.sh
```

The suite is a plain `main()`: a real local HTTP server, a real spawned
process, no network and no test framework.

## License

BUSL-1.1 for the SDK surface; distributed artefacts carry their own EULA. See
`LICENSE` and `EULA.txt`.
