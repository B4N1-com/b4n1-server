<?php
// Handler mode in one runnable file: php examples/handler_app.php
declare(strict_types=1);

require __DIR__ . '/../src/HandlerApp.php';

use B4n1\Server\HandlerApp;
use B4n1\Server\Request;

$app = new HandlerApp([
    '/healthz' => fn (Request $req) => ['json' => ['ok' => true]],
    '/topic/{id}' => fn (Request $req) => ['text' => 'topic ' . $req->params['id']],
    '/echo' => function (Request $req) {
        if ($req->method !== 'POST') {
            return ['status' => 405, 'text' => 'POST only', 'headers' => ['Allow' => 'POST']];
        }
        try {
            return ['json' => $req->json(), 'status' => 201];
        } catch (ValueError $exc) {
            return ['status' => 400, 'json' => ['error' => $exc->getMessage()]];
        }
    },
]);

foreach ([['GET', '/healthz'], ['GET', '/topic/42'], ['POST', '/echo']] as [$method, $path]) {
    $res = $app->handle(new Request($method, $path, [], [], $method === 'POST' ? '{"n":7}' : ''));
    printf("%s %s -> %d %s\n", $method, $path, $res->status, $res->body);
}
