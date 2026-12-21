<?php

declare(strict_types=1);

/**
 * Resolver contract (four states) and the default engine path for the PHP SDK.
 * Included from test/run.php so the suite has one entry point.
 */

require_once __DIR__ . '/../src/Resolver.php';

use B4n1\Server\ResolveError;
use B4n1\Server\Resolver;
use B4n1\Server\ServerProcess;

function withEnv(array $values, callable $fn): void
{
    $keys = ['B4N1_SERVER_BIN', 'B4N1_SERVER_CACHE_DIR', 'B4N1_SERVER_RELEASE_BASE_URL', 'B4N1_FIXTURE_MARKER'];
    $saved = [];
    foreach ($keys as $key) {
        $saved[$key] = getenv($key);
        putenv($key);
    }
    foreach ($values as $key => $value) {
        putenv($key . '=' . $value);
    }
    try {
        $fn();
    } finally {
        foreach ($keys as $key) {
            putenv($saved[$key] === false ? $key : $key . '=' . $saved[$key]);
        }
    }
}

function expectResolveError(callable $fn, string $code): ResolveError
{
    try {
        $fn();
    } catch (ResolveError $exc) {
        if (strpos($exc->getMessage(), $code) === false) {
            throw new \RuntimeException('expected ' . $code . ', got ' . $exc->getMessage());
        }
        return $exc;
    }
    throw new \RuntimeException('expected ResolveError ' . $code . ', nothing was thrown');
}

$fixtureRoot = sys_get_temp_dir() . '/b4n1-server-php-fixture-' . getmypid();
@mkdir($fixtureRoot . '/v' . Resolver::VERSION, 0777, true);
$fixturePort = freePort();
$fakeEngine = $fixtureRoot . '/v' . Resolver::VERSION . '/' . Resolver::assetName(Resolver::platformKey());
file_put_contents($fakeEngine, "#!/bin/sh\necho \"engine \$*\" >> \"\$B4N1_FIXTURE_MARKER\"\necho \"b4n1-server " . Resolver::VERSION . "\"\n");
chmod($fakeEngine, 0755);
$sumsText = hash_file('sha256', $fakeEngine) . '  ' . basename($fakeEngine) . "\n";
file_put_contents($fixtureRoot . '/v' . Resolver::VERSION . '/SHA256SUMS', $sumsText);
$http = new ServerProcess([PHP_BINARY, '-S', '127.0.0.1:' . $fixturePort, '-t', $fixtureRoot], ['port' => $fixturePort]);
$http->start();
$fixtureBase = 'http://127.0.0.1:' . $fixturePort;
$dead = 'http://127.0.0.1:1';

check('resolver helper: parseSums, assetName, platformKey', function (): void {
    same(['one.bin' => 'abc123', 'two.exe' => 'def456'], Resolver::parseSums("abc123  one.bin\ndef456 *two.exe\nbad line here\n"));
    same('b4n1-server-linux-amd64', Resolver::assetName('linux-amd64'));
    same('b4n1-server-windows-amd64.exe', Resolver::assetName('windows-amd64'));
    if (Resolver::platformKey() === null) {
        throw new \RuntimeException('this platform is not published: ' . PHP_OS_FAMILY);
    }
});

$cachePath = function (string $cache): string {
    return $cache . '/b4n1/b4n1-server/' . Resolver::VERSION . '/' . Resolver::platformKey() . '/' . Resolver::assetName(Resolver::platformKey());
};

check('a. empty cache downloads, verifies, caches and executes', function () use ($fixtureBase, $cachePath): void {
    $cache = sys_get_temp_dir() . '/b4n1-server-php-cache-' . getmypid() . '-a';
    $marker = $cache . '/marker';
    withEnv(['B4N1_SERVER_CACHE_DIR' => $cache, 'B4N1_SERVER_RELEASE_BASE_URL' => $fixtureBase, 'B4N1_FIXTURE_MARKER' => $marker], function () use ($cachePath, $cache): void {
        $found = Resolver::resolve(Resolver::VERSION);
        same($cachePath($cache), $found, 'path');
        if (!is_executable($found)) {
            throw new \RuntimeException('the cached engine is not executable');
        }
        exec(escapeshellarg($found) . ' --version', $out, $code);
        same(0, $code, 'exit');
    });
    if (strpos((string) @file_get_contents($marker), 'engine --version') === false) {
        throw new \RuntimeException('the engine did not run');
    }
});

check('b. full cache works with the release URL dead', function () use ($fixtureBase, $dead): void {
    $cache = sys_get_temp_dir() . '/b4n1-server-php-cache-' . getmypid() . '-b';
    $first = null;
    $second = null;
    withEnv(['B4N1_SERVER_CACHE_DIR' => $cache, 'B4N1_SERVER_RELEASE_BASE_URL' => $fixtureBase], function () use (&$first): void {
        $first = Resolver::resolve(Resolver::VERSION);
    });
    withEnv(['B4N1_SERVER_CACHE_DIR' => $cache, 'B4N1_SERVER_RELEASE_BASE_URL' => $dead], function () use (&$second): void {
        $second = Resolver::resolve(Resolver::VERSION);
    });
    same($first, $second, 'path');
});

check('c. bad checksum fails typed and never executes', function () use ($fixtureRoot, $fixtureBase, $cachePath): void {
    $cache = sys_get_temp_dir() . '/b4n1-server-php-cache-' . getmypid() . '-c';
    $marker = $cache . '/marker';
    $sums = $fixtureRoot . '/v' . Resolver::VERSION . '/SHA256SUMS';
    $good = (string) file_get_contents($sums);
    file_put_contents($sums, str_repeat('0', 64) . '  ' . basename(Resolver::assetName(Resolver::platformKey())) . "\n");
    try {
        withEnv(['B4N1_SERVER_CACHE_DIR' => $cache, 'B4N1_SERVER_RELEASE_BASE_URL' => $fixtureBase, 'B4N1_FIXTURE_MARKER' => $marker], function (): void {
            expectResolveError(function (): void {
                Resolver::resolve(Resolver::VERSION);
            }, 'server-checksum-mismatch');
        });
    } finally {
        file_put_contents($sums, $good);
    }
    same(false, is_file($cachePath($cache)), 'cached binary');
    same(false, is_file($marker), 'marker');
});

check('c2. missing checksum entry fails typed', function () use ($fixtureRoot, $fixtureBase): void {
    $cache = sys_get_temp_dir() . '/b4n1-server-php-cache-' . getmypid() . '-c2';
    $sums = $fixtureRoot . '/v' . Resolver::VERSION . '/SHA256SUMS';
    $good = (string) file_get_contents($sums);
    file_put_contents($sums, '');
    try {
        withEnv(['B4N1_SERVER_CACHE_DIR' => $cache, 'B4N1_SERVER_RELEASE_BASE_URL' => $fixtureBase], function (): void {
            expectResolveError(function (): void {
                Resolver::resolve(Resolver::VERSION);
            }, 'server-checksum-missing');
        });
    } finally {
        file_put_contents($sums, $good);
    }
});

check('d. explicit binary wins with empty cache and dead URL', function () use ($fixtureRoot, $dead): void {
    $cache = sys_get_temp_dir() . '/b4n1-server-php-cache-' . getmypid() . '-d';
    $explicit = $fixtureRoot . '/explicit-engine';
    file_put_contents($explicit, "#!/bin/sh\necho \"engine \$*\" >> \"\$B4N1_FIXTURE_MARKER\"\necho b4n1-server\n");
    chmod($explicit, 0755);
    $found = null;
    withEnv(['B4N1_SERVER_BIN' => $explicit, 'B4N1_SERVER_CACHE_DIR' => $cache, 'B4N1_SERVER_RELEASE_BASE_URL' => $dead], function () use (&$found): void {
        $found = Resolver::resolve(Resolver::VERSION);
    });
    same($explicit, $found, 'path');
});

check('missing explicit binary and offline empty cache are typed', function () use ($fixtureRoot, $dead): void {
    withEnv(['B4N1_SERVER_BIN' => $fixtureRoot . '/does-not-exist'], function (): void {
        expectResolveError(function (): void {
            Resolver::resolve(Resolver::VERSION);
        }, 'server-binary-not-found');
    });
    $cache = sys_get_temp_dir() . '/b4n1-server-php-cache-' . getmypid() . '-e';
    withEnv(['B4N1_SERVER_CACHE_DIR' => $cache, 'B4N1_SERVER_RELEASE_BASE_URL' => $dead], function (): void {
        $error = expectResolveError(function (): void {
            Resolver::resolve(Resolver::VERSION);
        }, 'server-download-failed');
        if (strpos($error->getMessage(), Resolver::assetName(Resolver::platformKey())) === false) {
            throw new \RuntimeException('the asset name is missing from: ' . $error->getMessage());
        }
    });
});

check('default engine: ServerProcess runs the resolved engine with serve verbs', function () use ($fixtureRoot, $double): void {
    $explicit = $fixtureRoot . '/engine-for-process';
    file_put_contents($explicit, "#!/bin/sh\nport=\"\"\nprev=\"\"\nfor arg in \"\$@\"; do if [ \"\$prev\" = \"--addr\" ]; then port=\"\${arg##*:}\"; fi; prev=\"\$arg\"; done\nif [ -n \"\$port\" ]; then exec " . escapeshellarg(PHP_BINARY) . ' ' . escapeshellarg($double) . " \"\$port\"; fi\necho b4n1-server\n");
    chmod($explicit, 0755);
    $port = freePort();
    withEnv(['B4N1_SERVER_BIN' => $explicit], function () use ($port): void {
        $server = new ServerProcess(null, ['port' => $port]);
        $server->start();
        try {
            $answer = $server->client(['timeout' => 5])->get('/');
            same(200, $answer->status, 'status');
            same('double', $answer->json()['server'], 'server');
        } finally {
            $server->stop();
        }
    });
});

$http->stop();
