<?php

declare(strict_types=1);

namespace B4n1\Server;

/**
 * One app process, ready on `host:port` before `start()` returns.
 *
 * The jewel has no binary, so the process to run is the one the caller built
 * with it. An early exit is reported with the child's own output instead of a
 * timeout guess, and `stop()` is safe to call twice.
 *
 * `stop()` signals the process this object started, never the PHP process
 * running it. A command that spawns children of its own must manage them: PHP
 * has no portable way to put `proc_open` in its own session.
 */
final class ServerProcess
{
    public const READY_TIMEOUT = 10.0;
    private const POLL_INTERVAL_US = 50_000;

    /** @var list<string>|null */
    public ?array $command;
    public string $host;
    public int $port;
    /** @var array<string,string> */
    public array $env;
    public ?string $cwd;
    public float $readyTimeout;

    /** @var resource|null */
    private $proc = null;
    private ?string $logPath = null;
    private ?int $exitCode = null;

    /**
     * @param list<string>|null $command
     */
    /** @var array{mixed} */
    public ?array $routes;
    /** @var list<string> */
    public array $static;
    /** @var list<string> */
    private array $tempFiles = [];

    /**
     * @param list<string>|null $command
     * @param array{host?:string, port?:int, env?:array<string,string>, cwd?:string, readyTimeout?:float|int, routes?:mixed, static?:list<string>} $options
     */
    public function __construct(?array $command = null, array $options = [])
    {
        if ($command !== null && $command === []) {
            throw new ServerError('bad-command', 'empty command');
        }
        $port = (int) ($options['port'] ?? 0);
        if ($port <= 0) {
            throw new ServerError('bad-port', 'a listening port is required, got ' . var_export($options['port'] ?? null, true));
        }
        $this->command = $command === null ? null : array_values(array_map('strval', $command));
        $this->host = (string) ($options['host'] ?? '127.0.0.1');
        $this->port = $port;
        $this->env = $options['env'] ?? [];
        $this->cwd = isset($options['cwd']) ? (string) $options['cwd'] : null;
        $this->readyTimeout = (float) ($options['readyTimeout'] ?? self::READY_TIMEOUT);
        $this->routes = $options['routes'] ?? null;
        $this->static = array_map('strval', $options['static'] ?? []);
    }

    /** @return list<string> */
    public function engineCommand(): array
    {
        require_once __DIR__ . '/Resolver.php';
        $binary = Resolver::resolve(Resolver::VERSION);
        $args = [$binary, 'serve', '--addr', $this->host . ':' . $this->port];
        if ($this->routes !== null) {
            if (is_string($this->routes)) {
                $args[] = '--routes';
                $args[] = $this->routes;
            } else {
                $file = tempnam(sys_get_temp_dir(), 'b4n1-routes-') . '.json';
                file_put_contents($file, json_encode($this->routes));
                $this->tempFiles[] = $file;
                $args[] = '--routes';
                $args[] = $file;
            }
        }
        foreach ($this->static as $entry) {
            $args[] = '--static';
            $args[] = $entry;
        }
        return $args;
    }

    public function baseUrl(): string
    {
        return 'http://' . $this->host . ':' . $this->port;
    }

    /** @param array{timeout?:float|int, token?:string|null} $options */
    public function client(array $options = []): Client
    {
        return new Client($this->baseUrl(), $options);
    }

    public function start(): self
    {
        if ($this->proc !== null) {
            throw new ServerError('already-started', 'this ServerProcess is running');
        }
        $logPath = tempnam(sys_get_temp_dir(), 'b4n1-server-');
        if ($logPath === false) {
            throw new ServerError('spawn-failed', 'cannot create the output file');
        }
        $this->logPath = $logPath;
        // The child's output goes to a file, never to a pipe: nobody drains it
        // while we poll, and a full pipe would block the app instead of us.
        $descriptors = [
            0 => ['file', '/dev/null', 'r'],
            1 => ['file', $logPath, 'a'],
            2 => ['file', $logPath, 'a'],
        ];
        $env = getenv();
        if (!is_array($env)) {
            $env = [];
        }
        foreach ($this->env as $name => $value) {
            $env[(string) $name] = (string) $value;
        }
        $launch = $this->command ?? $this->engineCommand();
        $pipes = [];
        $proc = @proc_open($launch, $descriptors, $pipes, $this->cwd, $env);
        if (!is_resource($proc)) {
            $this->removeLog();
            throw new ServerError('spawn-failed', $launch[0] . ': proc_open failed');
        }
        $this->proc = $proc;
        $this->exitCode = null;
        $deadline = microtime(true) + $this->readyTimeout;
        while (true) {
            $code = $this->pollExit();
            if ($code !== null) {
                $detail = 'exit ' . $code . '; output: ' . $this->outputTail();
                $this->stop();
                throw new ServerError('server-exited', $detail);
            }
            if (ProcessProbe::accepting($this->host, $this->port)) {
                return $this;
            }
            if (microtime(true) >= $deadline) {
                $detail = 'no answer on ' . $this->baseUrl() . ' after ' . $this->readyTimeout . 's';
                $this->stop();
                throw new ServerError('server-not-ready', $detail);
            }
            usleep(self::POLL_INTERVAL_US);
        }
    }

    private function pollExit(): ?int
    {
        if ($this->proc === null) {
            return $this->exitCode;
        }
        $status = proc_get_status($this->proc);
        if ($status['running']) {
            return null;
        }
        $code = (int) $status['exitcode'];
        if ($code < 0 && $this->exitCode !== null) {
            $code = $this->exitCode;
        }
        $this->exitCode = $code;
        return $code;
    }

    public function outputTail(): string
    {
        return ProcessProbe::tail($this->logPath);
    }

    /** Terminate, then kill if it ignores the signal. Safe to call twice. */
    public function stop(float $grace = 5.0): self
    {
        $proc = $this->proc;
        $this->proc = null;
        if (is_resource($proc)) {
            $status = proc_get_status($proc);
            if ($status['running']) {
                proc_terminate($proc, 15);
                $deadline = microtime(true) + $grace;
                while (microtime(true) < $deadline) {
                    $status = proc_get_status($proc);
                    if (!$status['running']) {
                        break;
                    }
                    usleep(self::POLL_INTERVAL_US);
                }
                $status = proc_get_status($proc);
                if ($status['running']) {
                    proc_terminate($proc, 9);
                }
            }
            proc_close($proc);
        }
        $this->removeLog();
        foreach ($this->tempFiles as $file) {
            if (is_file($file)) {
                @unlink($file);
            }
        }
        $this->tempFiles = [];
        return $this;
    }

    public function pid(): ?int
    {
        if ($this->proc === null) {
            return null;
        }
        $status = proc_get_status($this->proc);
        return $status['pid'] > 0 ? (int) $status['pid'] : null;
    }

    private function removeLog(): void
    {
        if ($this->logPath !== null && is_file($this->logPath)) {
            @unlink($this->logPath);
        }
        $this->logPath = null;
    }

    public function __destruct()
    {
        $this->stop();
    }
}
