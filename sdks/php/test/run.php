<?php

declare(strict_types=1);

/**
 * SDK test: start the server, make a request, read the answer.
 *
 * Offline and self-contained — the "server" is the stdlib double next to this
 * file, launched through `ServerProcess`, which is the code path under test.
 * No PHPUnit: a consumer installing the SDK does not get a test framework.
 */

require __DIR__ . '/../src/ServerError.php';
require __DIR__ . '/../src/Response.php';
require __DIR__ . '/../src/Client.php';
require __DIR__ . '/../src/ProcessProbe.php';
require __DIR__ . '/../src/ServerProcess.php';
require __DIR__ . '/../src/Resolver.php';

use B4n1\Server\Client;
use B4n1\Server\ServerError;
use B4n1\Server\ServerProcess;

$pass = 0;
$fail = 0;

function check(string $name, callable $fn): void
{
    global $pass, $fail;
    try {
        $fn();
        $pass++;
        echo '  ✅ ' . $name . PHP_EOL;
    } catch (\Throwable $exc) {
        $fail++;
        echo '  ❌ ' . $name . ' — ' . $exc->getMessage() . PHP_EOL;
    }
}

function same($expected, $actual, string $what = ''): void
{
    if ($expected !== $actual) {
        throw new \RuntimeException(
            ($what === '' ? '' : $what . ': ') . 'expected ' . var_export($expected, true)
            . ', got ' . var_export($actual, true)
        );
    }
}

function expectError(callable $fn, string $code): ServerError
{
    try {
        $fn();
    } catch (ServerError $exc) {
        if ($exc->errorCode !== ServerError::PREFIX . $code) {
            throw new \RuntimeException('expected ' . $code . ', got ' . $exc->errorCode);
        }
        return $exc;
    }
    throw new \RuntimeException('expected ServerError ' . $code . ', nothing was thrown');
}

function freePort(): int
{
    $probe = stream_socket_server('tcp://127.0.0.1:0', $errno, $errstr);
    if ($probe === false) {
        throw new \RuntimeException('cannot reserve a port: ' . $errstr);
    }
    $name = stream_socket_get_name($probe, false);
    fclose($probe);
    return (int) substr((string) $name, (int) strrpos((string) $name, ':') + 1);
}

$double = __DIR__ . '/double-server.php';
$port = freePort();
$server = new ServerProcess([PHP_BINARY, $double, (string) $port], ['port' => $port]);
$server->start();
$client = $server->client(['timeout' => 5]);

echo '== b4n1-server PHP SDK ==' . PHP_EOL;

check('1. exists and is correct: GET / answers JSON', function () use ($client): void {
    $answer = $client->get('/');
    same(200, $answer->status, 'status');
    same(['ok' => true, 'server' => 'double'], $answer->json(), 'body');
    same((string) $answer->length(), $answer->header('content-length'), 'content-length');
});

check('POST /echo answers 201 with the same body', function () use ($client): void {
    $answer = $client->post('/echo', ['a' => 1]);
    same(201, $answer->status, 'status');
    same(['a' => 1], $answer->json(), 'body');
});

check('a text body decodes as utf8', function () use ($client): void {
    same('hola año', $client->get('/text')->text());
});

check('HEAD keeps the status and has no body', function () use ($client): void {
    $answer = $client->head('/');
    same(200, $answer->status, 'status');
    same(0, $answer->length(), 'body length');
});

check('2. exists and is wrong: 404 is an answer, not a crash', function () use ($client): void {
    $answer = $client->get('/no-existe');
    same(404, $answer->status, 'status');
    if (strpos($answer->text(), 'urn:b4n1:error:route-not-found') === false) {
        throw new \RuntimeException('typed error missing from the body');
    }
});

check('4. must not exist and is correctly absent: a 3xx is not followed', function () use ($client): void {
    $answer = $client->get('/redirect');
    same(302, $answer->status, 'status');
    same('/text', $answer->header('location'), 'location');
});

check('the bearer token reaches the server', function () use ($server): void {
    $answer = $server->client(['timeout' => 5, 'token' => 'secret'])->get('/auth');
    same(['authorization' => 'Bearer secret'], $answer->json(), 'body');
});

check('a non-JSON body is a typed invalid-json', function () use ($client): void {
    expectError(function () use ($client): void {
        $client->get('/text')->json();
    }, 'invalid-json');
});

check('an early exit names the reason and leaves no process', function (): void {
    $server = new ServerProcess([PHP_BINARY, '-r', 'exit(3);'], ['port' => freePort()]);
    $error = expectError(function () use ($server): void {
        $server->start();
    }, 'server-exited');
    if (strpos($error->detail, 'exit 3') === false) {
        throw new \RuntimeException('the exit code is missing from: ' . $error->detail);
    }
    same(null, $server->pid(), 'pid');
});

check('a port is required and a missing one is typed', function (): void {
    expectError(function (): void {
        new ServerProcess([PHP_BINARY], ['port' => 0]);
    }, 'bad-port');
    expectError(function (): void {
        new ServerProcess([], ['port' => 1234]);
    }, 'bad-command');
});

check('a base URL that is not http(s) is typed', function (): void {
    expectError(function (): void {
        new Client('nope');
    }, 'bad-base-url');
});

check('a server that never listens is typed, not a guess', function (): void {
    $server = new ServerProcess([PHP_BINARY, '-r', 'sleep(5);'], [
        'port' => freePort(),
        'readyTimeout' => 0.6,
    ]);
    expectError(function () use ($server): void {
        $server->start();
    }, 'server-not-ready');
});

check('start twice is typed', function () use ($double): void {
    $port = freePort();
    $server = new ServerProcess([PHP_BINARY, $double, (string) $port], ['port' => $port]);
    $server->start();
    try {
        expectError(function () use ($server): void {
            $server->start();
        }, 'already-started');
    } finally {
        $server->stop();
    }
});

check('stop is idempotent and the port stops answering', function () use ($double): void {
    $port = freePort();
    $server = new ServerProcess([PHP_BINARY, $double, (string) $port], ['port' => $port]);
    $server->start();
    same(200, $server->client(['timeout' => 5])->get('/')->status, 'status');
    $server->stop();
    same(null, $server->pid(), 'pid');
    $server->stop();
    expectError(function () use ($port): void {
        (new Client('http://127.0.0.1:' . $port, ['timeout' => 1]))->get('/');
    }, 'transport');
});

require __DIR__ . '/resolver.php';

$server->stop();

echo sprintf('%d passed, %d failed', $pass, $fail) . PHP_EOL;
exit($fail === 0 ? 0 : 1);
