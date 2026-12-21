<?php

declare(strict_types=1);

namespace B4n1\Server;

/**
 * Two questions `ServerProcess` asks while a child boots: does the port accept,
 * and what did the child print. Kept apart so the process lifecycle stays
 * readable and each answer is testable on its own.
 */
final class ProcessProbe
{
    public const TAIL_BYTES = 4096;

    public static function accepting(string $host, int $port): bool
    {
        $errno = 0;
        $errstr = '';
        $socket = @fsockopen($host, $port, $errno, $errstr, 0.25);
        if ($socket === false) {
            return false;
        }
        fclose($socket);
        return true;
    }

    public static function tail(?string $path, int $bytes = self::TAIL_BYTES): string
    {
        if ($path === null || !is_file($path)) {
            return '';
        }
        $raw = @file_get_contents($path);
        if ($raw === false) {
            return '';
        }
        return trim(substr($raw, -$bytes));
    }
}
