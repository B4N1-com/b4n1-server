<?php

declare(strict_types=1);

namespace B4n1\Server;

/**
 * One answer from the server: status, headers and the raw body.
 *
 * A 4xx/5xx/3xx is a real answer, not an exception: the caller decides what it
 * means. Only a failure to speak HTTP at all raises `ServerError`.
 */
final class Response
{
    public int $status;

    /** @var array<string,string> */
    public array $headers;

    public string $body;

    /**
     * @param array<string,string> $headers
     */
    public function __construct(int $status, array $headers, string $body)
    {
        $this->status = $status;
        $this->headers = [];
        foreach ($headers as $name => $value) {
            $this->headers[strtolower((string) $name)] = (string) $value;
        }
        $this->body = $body;
    }

    public function text(): string
    {
        return $this->body;
    }

    /**
     * @return mixed
     */
    public function json()
    {
        try {
            return json_decode($this->body, true, 512, JSON_THROW_ON_ERROR);
        } catch (\JsonException $exc) {
            throw new ServerError('invalid-json', $exc->getMessage());
        }
    }

    public function header(string $name, ?string $default = null): ?string
    {
        return $this->headers[strtolower($name)] ?? $default;
    }

    public function length(): int
    {
        return strlen($this->body);
    }
}
