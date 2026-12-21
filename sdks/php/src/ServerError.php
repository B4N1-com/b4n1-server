<?php

declare(strict_types=1);

namespace B4n1\Server;

/**
 * A failed call, with the typed reason in `$errorCode` (`urn:b4n1:error:*`).
 *
 * `Exception::$code` is an int and cannot be redeclared, so the typed reason
 * lives in `$errorCode`. The prefix is added once, so a caller can compare it
 * directly without knowing whether the raiser passed the short or full form.
 */
final class ServerError extends \RuntimeException
{
    public const PREFIX = 'urn:b4n1:error:';

    public string $errorCode;
    public string $detail;

    public function __construct(string $code, string $detail = '')
    {
        $this->errorCode = str_starts_with($code, self::PREFIX) ? $code : self::PREFIX . $code;
        $this->detail = $detail;
        parent::__construct($detail === '' ? $this->errorCode : $this->errorCode . ': ' . $detail);
    }
}
