# b4n1-server for PHP

HTTP client and process control for an application served by `b4n1-server`.
Standard library only: PHP's stream wrapper, so a host without `curl` still
works and the wrapper adds no dependency to your project.

## Install

```bash
composer require b4n1/b4n1-server
```

```php
use B4n1\Server\Client;

$client = new Client('http://127.0.0.1:8080', ['timeout' => 5]);
$answer = $client->get('/healthz');
if ($answer->status !== 200) {
    throw new \RuntimeException('unhealthy: ' . $answer->status);
}
```

## What it does

`b4n1-server` is a link-time library: it ships no binary of its own, so what
this client talks to is the application you built with it.

- `Client::get/post/put/delete/head` — one call, one `Response`.
- `Response` carries `status`, `headers` (lower-cased names), `body`, plus
  `text()`, `json()` and `header($name)`.
- A 3xx, 4xx or 5xx is a **real answer**, never an exception: the client does
  not follow redirects, because the server decides status and `Location`.
- Only a failure to speak HTTP at all raises `ServerError`, with the typed
  reason in `$errorCode` (`urn:b4n1:error:transport`, `bad-base-url`, …).
  It is not `$code`: `Exception::$code` is an int and cannot be redeclared.

## Starting the app for a test

```php
use B4n1\Server\ServerProcess;

$server = new ServerProcess([PHP_BINARY, __DIR__ . '/app.php', '8080'], ['port' => 8080]);
$server->start();          // returns only when the port accepts
$client = $server->client(['timeout' => 5]);
// …
$server->stop();           // safe to call twice
```

`start()` reports an early exit with the child's own output
(`urn:b4n1:error:server-exited`) instead of a timeout guess, and a port that
never accepts is `server-not-ready`. `stop()` signals the process this object
started, never the PHP process running it.

## Test

```bash
composer test        # or: php test/run.php
```

Offline: the "server" is a stdlib double launched through `ServerProcess`, so
the suite exercises the same code path a caller uses.

## License

Business Source License 1.1 — see `LICENSE`. Binary use is covered by
`EULA.txt`.
