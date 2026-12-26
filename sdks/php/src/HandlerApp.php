<?php

declare(strict_types=1);

namespace B4n1\Server;

/**
 * Handler mode: one PHP callable per route, the SDK serves the wire.
 * Mirror of the python reference (python/HANDLER-MODE.md).
 */
final class Request
{
    public array $params = [];

    public function __construct(
        public readonly string $method,
        public readonly string $path,
        public readonly array $query,
        public readonly array $headers,
        public readonly string $body,
    ) {
    }

    public function json(): mixed
    {
        $decoded = json_decode($this->body, true);
        if (json_last_error() !== JSON_ERROR_NONE) {
            throw new \ValueError('body is not JSON: ' . json_last_error_msg());
        }
        return $decoded;
    }

    public function header(string $name, ?string $fallback = null): ?string
    {
        return $this->headers[strtolower($name)] ?? $fallback;
    }
}

final class HandlerResponse
{
    public function __construct(
        public readonly int $status = 200,
        public readonly string $body = '',
        public readonly array $headers = [],
    ) {
    }
}

final class HandlerApp
{
    /** @var array<string, callable> */
    private array $exact = [];

    /** @var list<array{regex: string, names: list<string>, fn: callable}> */
    private array $patterns = [];

    public function __construct(array $routes = [])
    {
        foreach ($routes as $path => $fn) {
            $this->add($path, $fn);
        }
    }

    public function add(string $path, callable $fn): self
    {
        if (str_contains($path, '{')) {
            $names = [];
            $regex = '';
            foreach (preg_split('/(\{[a-z_]+\})/', $path, -1, PREG_SPLIT_DELIM_CAPTURE) as $part) {
                if (preg_match('/^\{([a-z_]+)\}$/', $part, $m)) {
                    $names[] = $m[1];
                    $regex .= '([^/]+)';
                } else {
                    $regex .= preg_quote($part, '#');
                }
            }
            $this->patterns[] = ['regex' => '#^' . $regex . '$#', 'names' => $names, 'fn' => $fn];
            usort($this->patterns, fn ($a, $b) => strlen($b['regex']) <=> strlen($a['regex']));
        } else {
            $this->exact[$path] = $fn;
        }
        return $this;
    }

    public function match(string $path): array
    {
        if (isset($this->exact[$path])) {
            return [$this->exact[$path], []];
        }
        foreach ($this->patterns as $pattern) {
            if (preg_match($pattern['regex'], $path, $found)) {
                $params = [];
                foreach ($pattern['names'] as $i => $name) {
                    $params[$name] = rawurldecode($found[$i + 1]);
                }
                return [$pattern['fn'], $params];
            }
        }
        return [null, []];
    }

    public function handle(Request $request): HandlerResponse
    {
        [$fn, $params] = $this->match($request->path);
        if ($fn === null) {
            return new HandlerResponse(404, 'not found');
        }
        $request->params = $params;
        try {
            return $this->adapt($fn($request));
        } catch (\Throwable $exc) {
            error_log((string) $exc);
            return new HandlerResponse(500, 'handler failed: ' . $exc->getMessage());
        }
    }

    /** The handler's answer into a response; refusals are explicit. */
    public function adapt(mixed $answer): HandlerResponse
    {
        if ($answer === null) {
            throw new \ValueError('handler returned nothing: it must return an array or a HandlerResponse');
        }
        if ($answer instanceof HandlerResponse) {
            return $answer;
        }
        if (!is_array($answer)) {
            throw new \ValueError('handler returned ' . gettype($answer) . ': expected an array or a HandlerResponse');
        }
        $status = (int) ($answer['status'] ?? 200);
        $headers = $answer['headers'] ?? [];
        if (isset($answer['redirect'])) {
            $headers['Location'] = $answer['redirect'];
            return new HandlerResponse(302, '', $headers);
        }
        $hasText = array_key_exists('text', $answer);
        $hasJson = array_key_exists('json', $answer);
        if ($hasText && $hasJson) {
            throw new \ValueError('handler answered text AND json: a response has one body');
        }
        if ($hasJson) {
            $headers['Content-Type'] ??= 'application/json; charset=utf-8';
            return new HandlerResponse($status, json_encode($answer['json']), $headers);
        }
        if ($hasText) {
            $headers['Content-Type'] ??= 'text/plain; charset=utf-8';
            return new HandlerResponse($status, (string) $answer['text'], $headers);
        }
        return new HandlerResponse($status, '', $headers);
    }
}
