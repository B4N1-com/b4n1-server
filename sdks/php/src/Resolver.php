<?php

declare(strict_types=1);

namespace B4n1\Server;

/**
 * Typed resolution failure (the message prefix is the code).
 */
final class ResolveError extends \RuntimeException
{
}

/**
 * Locate the `b4n1-server` engine without embedding it (§10m):
 * `B4N1_SERVER_BIN` -> verified cache -> release asset + SHA256SUMS.
 */
final class Resolver
{
    public const VERSION = '0.1.0';
    public const BIN_ENV = 'B4N1_SERVER_BIN';
    public const CACHE_ENV = 'B4N1_SERVER_CACHE_DIR';
    public const BASE_ENV = 'B4N1_SERVER_RELEASE_BASE_URL';
    public const CRATE = 'b4n1-server';
    public const ASSET_PREFIX = 'b4n1-server';
    public const DEFAULT_BASE = 'https://github.com/B4N1-com/b4n1-server/releases/download';
    public const PUBLISHED = [
        'linux-amd64', 'linux-arm64', 'linux-ia32',
        'macos-x64', 'macos-arm64',
        'windows-amd64', 'windows-ia32',
    ];

    public static function platformKey(): ?string
    {
        $mach = strtolower(php_uname('m'));
        $map = [
            'x86_64' => 'amd64', 'amd64' => 'amd64',
            'aarch64' => 'arm64', 'arm64' => 'arm64',
            'i386' => 'ia32', 'i686' => 'ia32', 'x86' => 'ia32',
        ];
        $arch = $map[$mach] ?? null;
        if ($arch === null) {
            return null;
        }
        $family = PHP_OS_FAMILY;
        if ($family === 'Linux') {
            return 'linux-' . $arch;
        }
        if ($family === 'Darwin') {
            return 'macos-' . ($arch === 'arm64' ? 'arm64' : 'x64');
        }
        if ($family === 'Windows') {
            return 'windows-' . $arch;
        }
        return null;
    }

    public static function assetName(string $plat): string
    {
        return strpos($plat, 'windows-') === 0
            ? self::ASSET_PREFIX . '-' . $plat . '.exe'
            : self::ASSET_PREFIX . '-' . $plat;
    }

    public static function cacheRoot(): string
    {
        $override = trim((string) getenv(self::CACHE_ENV));
        if ($override !== '') {
            return self::expandHome($override);
        }
        $home = (string) getenv('HOME');
        if (PHP_OS_FAMILY === 'Windows') {
            $local = getenv('LOCALAPPDATA');
            return $local !== false && $local !== '' ? $local : $home . '/AppData/Local';
        }
        if (PHP_OS_FAMILY === 'Darwin') {
            return $home . '/Library/Caches';
        }
        $xdg = getenv('XDG_CACHE_HOME');
        return $xdg !== false && $xdg !== '' ? $xdg : $home . '/.cache';
    }

    public static function sha256Of(string $path): string
    {
        $digest = hash_file('sha256', $path);
        if ($digest === false) {
            throw new ResolveError('download-error: cannot read ' . $path);
        }
        return strtolower($digest);
    }

    /** @return array<string,string> */
    public static function parseSums(string $text): array
    {
        $out = [];
        foreach (preg_split('/\r?\n/', $text) ?: [] as $line) {
            $parts = preg_split('/\s+/', trim($line));
            if ($parts === false || count($parts) !== 2) {
                continue;
            }
            $out[ltrim($parts[1], '*')] = strtolower($parts[0]);
        }
        return $out;
    }

    private static function expandHome(string $value): string
    {
        if (strpos($value, '~') === 0) {
            return (string) getenv('HOME') . substr($value, 1);
        }
        return $value;
    }

    private static function download(string $url, string $dest): void
    {
        $context = stream_context_create([
            'http' => [
                'timeout' => 60,
                'follow_location' => 1,
                'ignore_errors' => true,
            ],
        ]);
        $data = @file_get_contents($url, false, $context);
        $headers = function_exists('http_get_last_response_headers')
            ? (http_get_last_response_headers() ?? [])
            : ($http_response_header ?? []);
        $status = 0;
        foreach ($headers as $header) {
            if (preg_match('#^HTTP/\S+\s+(\d+)#', (string) $header, $match) === 1) {
                $status = (int) $match[1];
            }
        }
        if ($data === false || $status !== 200) {
            throw new ResolveError('download-error: ' . $url . ' did not answer 200');
        }
        if (@file_put_contents($dest, $data) === false) {
            throw new ResolveError('download-error: cannot write ' . $dest);
        }
    }

    private static function instructions(?string $plat, string $version, string $asset): string
    {
        $shown = $plat ?? '<unsupported platform>';
        $dir = self::cacheRoot() . '/b4n1/' . self::CRATE . '/' . $version . '/' . $shown;
        return 'download ' . $asset . ' and SHA256SUMS from v' . $version
            . ' (' . self::DEFAULT_BASE . '/v' . $version . '/), put them in ' . $dir
            . ' or set ' . self::BIN_ENV . ' to the binary path';
    }

    public static function resolve(string $version): string
    {
        $envBin = trim((string) getenv(self::BIN_ENV));
        if ($envBin !== '') {
            $path = self::expandHome($envBin);
            if (is_file($path)) {
                return $path;
            }
            throw new ResolveError(
                'server-binary-not-found: ' . self::BIN_ENV . '=' . $envBin . ' does not exist '
                . '(this variable is the offline door and does not fall back)'
            );
        }

        $plat = self::platformKey();
        if ($plat === null) {
            throw new ResolveError(
                'server-unsupported-platform: ' . PHP_OS_FAMILY . '/' . php_uname('m')
                . ' is not published; release platforms: ' . implode(', ', self::PUBLISHED)
            );
        }

        $asset = self::assetName($plat);
        $dir = self::cacheRoot() . '/b4n1/' . self::CRATE . '/' . $version . '/' . $plat;
        $binary = $dir . '/' . $asset;
        $sumsFile = $dir . '/SHA256SUMS';

        if (is_file($binary) && is_file($sumsFile)) {
            $sums = self::parseSums((string) file_get_contents($sumsFile));
            $expected = $sums[$asset] ?? null;
            if ($expected !== null && self::sha256Of($binary) === $expected) {
                return $binary;
            }
            @unlink($binary);
        }

        $base = rtrim((string) getenv(self::BASE_ENV) ?: self::DEFAULT_BASE, '/');
        $tag = $base . '/v' . $version;
        $hint = self::instructions($plat, $version, $asset);
        if (!is_dir($dir) && !@mkdir($dir, 0777, true) && !is_dir($dir)) {
            throw new ResolveError('server-download-failed: cannot create cache ' . $dir . '. ' . $hint);
        }

        $tmpBin = $dir . '/.' . $asset . '.part';
        $tmpSums = $dir . '/.SHA256SUMS.part';
        try {
            self::download($tag . '/SHA256SUMS', $tmpSums);
            self::download($tag . '/' . $asset, $tmpBin);
        } catch (\Throwable $exc) {
            @unlink($tmpBin);
            @unlink($tmpSums);
            throw new ResolveError(
                'server-download-failed: cannot download ' . $asset . ' from ' . $tag
                . ' (no network or the release does not exist yet). ' . $hint
            );
        }

        $expected = self::parseSums((string) file_get_contents($tmpSums))[$asset] ?? null;
        if ($expected === null) {
            @unlink($tmpBin);
            @unlink($tmpSums);
            throw new ResolveError(
                'server-checksum-missing: SHA256SUMS of v' . $version
                . ' does not list ' . $asset . '. ' . $hint
            );
        }
        $got = self::sha256Of($tmpBin);
        if ($got !== $expected) {
            @unlink($tmpBin);
            @unlink($tmpSums);
            throw new ResolveError(
                'server-checksum-mismatch: ' . $asset . ' expected ' . $expected
                . ' and got ' . $got . '; it is NOT executed (download it again from the official release)'
            );
        }

        @chmod($tmpBin, 0755);
        @rename($tmpSums, $sumsFile);
        @rename($tmpBin, $binary);
        return $binary;
    }
}
