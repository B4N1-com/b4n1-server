<?php

declare(strict_types=1);

namespace B4n1\Server;

/**
 * HTTP client for an application served by b4n1-server.
 *
 * The server is a link-time library: it ships no binary, so what this client
 * talks to is the application the user built with it. It uses PHP's stream
 * wrapper, so a host without `curl` still works and no dependency is added.
 *
 * Redirects are NOT followed: the server decides status and `Location`, and a
 * client that hides them cannot report what the server actually answered.
 */
final class Client
{
    public const DEFAULT_TIMEOUT = 10.0;

    public string $baseUrl;
    public float $timeout;
    public ?string $token;

    /**
     * @param array{timeout?:float|int, token?:string|null} $options
     */
    public function __construct(string $baseUrl, array $options = [])
    {
        if ($baseUrl === '' || preg_match('#^https?://#', $baseUrl) !== 1) {
            throw new ServerError('bad-base-url', var_export($baseUrl, true));
        }
        $this->baseUrl = rtrim($baseUrl, '/');
        $this->timeout = (float) ($options['timeout'] ?? self::DEFAULT_TIMEOUT);
        $token = $options['token'] ?? null;
        $this->token = ($token === null || $token === '') ? null : (string) $token;
    }

    /**
     * @param mixed $body Array or string; anything else is encoded as JSON.
     * @param array<string,string> $headers
     */
    public function request(string $method, string $path, $body = null, array $headers = []): Response
    {
        if ($path === '' || $path[0] !== '/') {
            $path = '/' . $path;
        }
        $method = strtoupper($method);
        $sent = ['User-Agent' => 'b4n1-server-php/0.1.0'];
        if ($this->token !== null) {
            $sent['Authorization'] = 'Bearer ' . $this->token;
        }
        foreach ($headers as $name => $value) {
            $sent[(string) $name] = (string) $value;
        }
        $content = null;
        if ($body !== null) {
            if (is_string($body)) {
                $content = $body;
            } else {
                try {
                    $content = json_encode($body, JSON_THROW_ON_ERROR | JSON_UNESCAPED_UNICODE);
                } catch (\JsonException $exc) {
                    throw new ServerError('invalid-body', $exc->getMessage());
                }
            }
            if (!isset($sent['Content-Type'])) {
                $sent['Content-Type'] = 'application/json';
            }
        }
        $sent['Connection'] = 'close';
        $lines = [];
        foreach ($sent as $name => $value) {
            $lines[] = $name . ': ' . $value;
        }
        $context = stream_context_create([
            'http' => [
                'method' => $method,
                'header' => implode("\r\n", $lines),
                'content' => $content ?? '',
                'ignore_errors' => true,
                'follow_location' => 0,
                'max_redirects' => 1,
                'protocol_version' => 1.1,
                'timeout' => $this->timeout,
            ],
        ]);
        $target = $this->baseUrl . $path;
        $stream = @fopen($target, 'rb', false, $context);
        if ($stream === false) {
            $last = error_get_last();
            throw new ServerError('transport', $last['message'] ?? ('no answer from ' . $target));
        }
        $raw = $method === 'HEAD' ? '' : stream_get_contents($stream);
        fclose($stream);

        $status = 0;
        $headersOut = [];
        foreach ($http_response_header ?? [] as $line) {
            if (preg_match('#^HTTP/\S+\s+(\d{3})#', $line, $match) === 1) {
                $status = (int) $match[1];
                $headersOut = [];
                continue;
            }
            $pos = strpos($line, ':');
            if ($pos === false) {
                continue;
            }
            $headersOut[substr($line, 0, $pos)] = trim(substr($line, $pos + 1));
        }
        if ($status === 0) {
            throw new ServerError('transport', 'no HTTP status in the answer from ' . $target);
        }
        return new Response($status, $headersOut, $raw === false ? '' : $raw);
    }

    /** @param array<string,string> $headers */
    public function get(string $path, array $headers = []): Response
    {
        return $this->request('GET', $path, null, $headers);
    }

    /**
     * @param mixed $body
     * @param array<string,string> $headers
     */
    public function post(string $path, $body = null, array $headers = []): Response
    {
        return $this->request('POST', $path, $body, $headers);
    }

    /**
     * @param mixed $body
     * @param array<string,string> $headers
     */
    public function put(string $path, $body = null, array $headers = []): Response
    {
        return $this->request('PUT', $path, $body, $headers);
    }

    /** @param array<string,string> $headers */
    public function delete(string $path, array $headers = []): Response
    {
        return $this->request('DELETE', $path, null, $headers);
    }

    /** @param array<string,string> $headers */
    public function head(string $path, array $headers = []): Response
    {
        return $this->request('HEAD', $path, null, $headers);
    }
}
