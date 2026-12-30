<?php
// Handler mode contract tests (no PHPUnit: the SDK ships no test framework).
declare(strict_types=1);

require __DIR__ . '/../src/HandlerApp.php';

use B4n1\Server\HandlerApp;
use B4n1\Server\Request;

$pass = 0;
$fail = 0;
function check(string $name, bool $ok): void
{
    global $pass, $fail;
    if ($ok) { $pass++; echo "  ok   $name\n"; }
    else { $fail++; echo "  FAIL $name\n"; }
}

$app = new HandlerApp([
    '/healthz' => fn (Request $r) => ['json' => ['ok' => true]],
    '/topic/{id}' => fn (Request $r) => ['text' => $r->params['id']],
    '/boom' => fn () => throw new RuntimeException('boom'),
]);

check('exact route', $app->handle(new Request('GET', '/healthz', [], [], ''))->status === 200);
check('pattern captures', $app->handle(new Request('GET', '/topic/42', [], [], ''))->body === '42');
check('unknown is 404', $app->handle(new Request('GET', '/nope', [], [], ''))->status === 404);
check('handler bug is 500', $app->handle(new Request('GET', '/boom', [], [], ''))->status === 500);
check('text+json refused', (function () use ($app) {
    try { $app->adapt(['text' => 'a', 'json' => ['b' => 1]]); return false; }
    catch (ValueError) { return true; }
})());
check('json refuses a bad body', (function () {
    try { (new Request('POST', '/', [], [], 'nope'))->json(); return false; }
    catch (ValueError) { return true; }
})());
check('redirect', $app->adapt(['redirect' => '/login'])->headers['Location'] === '/login');
check('headers travel', $app->adapt(['text' => 'x', 'headers' => ['X-One' => '1']])->headers['X-One'] === '1');

echo "\n$pass passed, $fail failed\n";
exit($fail === 0 ? 0 : 1);
