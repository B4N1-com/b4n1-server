<?php

declare(strict_types=1);

/**
 * HTTP double with the routes the SDK test needs.
 *
 * It stands in for the application the user builds with b4n1-server, so the
 * test runs offline and never needs a compiled artefact. Written against
 * stream sockets so HEAD, 302 and a bare port probe behave exactly as the
 * client expects.
 */

$port = (int) ($argv[1] ?? 0);
$errno = 0;
$errstr = '';
$server = @stream_socket_server('tcp://127.0.0.1:' . $port, $errno, $errstr);
if ($server === false) {
    fwrite(STDERR, 'listen failed: ' . $errstr . PHP_EOL);
    exit(1);
}

/**
 * @param array<string,string> $extra
 */
function respond($conn, int $status, string $body, string $contentType = 'application/json', array $extra = []): void
{
    $reason = [200 => 'OK', 201 => 'Created', 302 => 'Found', 404 => 'Not Found'][$status] ?? 'OK';
    $head = 'HTTP/1.1 ' . $status . ' ' . $reason . "\r\n"
        . 'Content-Type: ' . $contentType . "\r\n"
        . 'Content-Length: ' . strlen($body) . "\r\n"
        . 'Connection: close' . "\r\n";
    foreach ($extra as $name => $value) {
        $head .= $name . ': ' . $value . "\r\n";
    }
    fwrite($conn, $head . "\r\n" . $body);
}

while (true) {
    $conn = @stream_socket_accept($server, -1);
    if ($conn === false) {
        continue;
    }
    stream_set_timeout($conn, 5);
    $head = '';
    while (strpos($head, "\r\n\r\n") === false) {
        $chunk = fread($conn, 1024);
        if ($chunk === '' || $chunk === false) {
            break;
        }
        $head .= $chunk;
        if (strlen($head) > 65536) {
            break;
        }
    }
    if (strpos($head, "\r\n\r\n") === false) {
        // A bare port probe (the readiness poll): accept and close, no answer.
        fclose($conn);
        continue;
    }
    $parts = explode("\r\n\r\n", $head, 2);
    $lines = explode("\r\n", $parts[0]);
    $requestLine = (string) array_shift($lines);
    $fields = explode(' ', $requestLine);
    $method = $fields[0] ?? '';
    $path = $fields[1] ?? '/';
    $headers = [];
    foreach ($lines as $line) {
        $pos = strpos($line, ':');
        if ($pos === false) {
            continue;
        }
        $headers[strtolower(substr($line, 0, $pos))] = trim(substr($line, $pos + 1));
    }
    $length = (int) ($headers['content-length'] ?? 0);
    $body = $parts[1];
    while (strlen($body) < $length) {
        $chunk = fread($conn, $length - strlen($body));
        if ($chunk === '' || $chunk === false) {
            break;
        }
        $body .= $chunk;
    }

    if ($method === 'HEAD') {
        respond($conn, 200, '');
    } elseif ($method === 'GET' && $path === '/') {
        respond($conn, 200, json_encode(['ok' => true, 'server' => 'double']));
    } elseif ($method === 'GET' && $path === '/text') {
        respond($conn, 200, 'hola año', 'text/plain; charset=utf-8');
    } elseif ($method === 'GET' && $path === '/redirect') {
        respond($conn, 302, '', 'text/plain', ['Location' => '/text']);
    } elseif ($method === 'GET' && $path === '/auth') {
        respond($conn, 200, json_encode(['authorization' => $headers['authorization'] ?? null]));
    } elseif ($method === 'POST' && $path === '/echo') {
        respond($conn, 201, $body);
    } else {
        respond($conn, 404, json_encode(['error' => 'urn:b4n1:error:route-not-found']));
    }
    fclose($conn);
}
