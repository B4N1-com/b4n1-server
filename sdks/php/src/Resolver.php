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
 * `B4N1_SERVER_BIN` -> verified cache -> release asset (embedded SHA-256).
 */
final class Resolver
{
    public const VERSION = '0.1.3';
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

    private const CHECKSUMS = [
        '0.1.3' => [
            'linux-amd64' => '3a727c2937482b1822431498d274ae3132788fca6096ae9457b2c96f41c82d11',
            'linux-arm64' => '527a00cd87b76fe811b16597ff7bdccc157ac84606cc1f7f99771c13e4f17fcd',
            'linux-ia32' => '25192bc79891601f1623a9b2f3a4bd6aa4d6456e4814859b614d5107e80b1c87',
            'macos-x64' => '92f06e6eff62a3021d7406b7dc191f0ee29a727275a4f15109570e85ee17fe54',
            'macos-arm64' => '850daca45aad8866ec1c13a8c2e5333859aea19fb87c8c51485d45b54da76d42',
            'windows-amd64' => 'c4d237ea77b1cdb60af900bf86cb3b5ba4ace4bfdc42b290d8dd6e3496c90b27',
            'windows-ia32' => 'b323be70f7e867fe54981ab6b1531510b944f6db0cd8d4b03bdcee707957af2d',
        ],
    ];

    private static function embeddedSha256(string $version, string $plat): ?string
    {
        return self::CHECKSUMS[$version][$plat] ?? null;
    }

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
        return 'download ' . $asset . ' from v' . $version
            . ' (' . self::DEFAULT_BASE . '/v' . $version . '/), put it in ' . $dir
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
        $expected = self::embeddedSha256($version, $plat);
        if ($expected === null) {
            throw new ResolveError(
                'server-checksum-missing: no embedded SHA-256 for ' . $asset
                . ' (v' . $version . ', ' . $plat . '). ' . self::instructions($plat, $version, $asset)
            );
        }

        if (is_file($binary)) {
            if (self::sha256Of($binary) === $expected) {
                @chmod($binary, 0755);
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
        try {
            self::download($tag . '/' . $asset, $tmpBin);
        } catch (\Throwable $exc) {
            @unlink($tmpBin);
            throw new ResolveError(
                'server-download-failed: cannot download ' . $asset . ' from ' . $tag
                . ' (no network or the release does not exist yet). ' . $hint
            );
        }

        $got = self::sha256Of($tmpBin);
        if ($got !== $expected) {
            @unlink($tmpBin);
            throw new ResolveError(
                'server-checksum-mismatch: ' . $asset . ' expected ' . $expected
                . ' and got ' . $got . '; it is NOT executed (download it again from the official release)'
            );
        }

        @chmod($tmpBin, 0755);
        @rename($tmpBin, $binary);
        return $binary;
    }
}
