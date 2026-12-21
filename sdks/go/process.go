package server

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

// DefaultReadyTimeout bounds how long Start waits for the port to accept.
const DefaultReadyTimeout = 10 * time.Second

const pollInterval = 50 * time.Millisecond

// ProcessOptions are the knobs of a ServerProcess.
type ProcessOptions struct {
	Host         string
	Port         int
	Env          map[string]string
	Dir          string
	ReadyTimeout time.Duration
	// Engine runs the resolved b4n1-server binary with serve --addr when
	// Command is empty (ServerProcess.Engine).
	Engine bool
	Routes string
	Static []string
}

// ServerProcess is one app process, ready on host:port before Start returns.
//
// The jewel has no binary, so the process to run is the one the caller built
// with it. An early exit is reported with the child's own output instead of a
// timeout guess, and Stop is safe to call twice.
//
// Stop signals the process this object started, never the Go process running
// it. A command that spawns children of its own must manage them.
type ServerProcess struct {
	Command      []string
	Host         string
	Port         int
	Env          map[string]string
	Dir          string
	ReadyTimeout time.Duration
	Engine       bool
	Routes       string
	Static       []string

	mu      sync.Mutex
	cmd     *exec.Cmd
	wait    chan error
	waited  bool
	logPath string
}

// NewServerProcess validates the command and the port.
func NewServerProcess(command []string, options ProcessOptions) (*ServerProcess, error) {
	if len(command) == 0 && !options.Engine {
		return nil, newError("bad-command", "empty command")
	}
	if options.Port <= 0 {
		return nil, newError("bad-port", fmt.Sprintf("a listening port is required, got %d", options.Port))
	}
	host := options.Host
	if host == "" {
		host = "127.0.0.1"
	}
	return &ServerProcess{
		Command:      append([]string(nil), command...),
		Host:         host,
		Port:         options.Port,
		Env:          options.Env,
		Dir:          options.Dir,
		ReadyTimeout: options.ReadyTimeout,
		Engine:       options.Engine,
		Routes:       options.Routes,
		Static:       options.Static,
	}, nil
}

// BaseURL is the address the process should listen on.
func (p *ServerProcess) BaseURL() string {
	return fmt.Sprintf("http://%s:%d", p.Host, p.Port)
}

// Client returns a client pointed at this process.
func (p *ServerProcess) Client() (*Client, error) {
	return NewClient(p.BaseURL())
}

// Start launches the command and returns only when the port accepts.
func (p *ServerProcess) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd != nil {
		return newError("already-started", "this ServerProcess is running")
	}
	logFile, err := os.CreateTemp("", "b4n1-server-*")
	if err != nil {
		return newError("spawn-failed", err.Error())
	}
	args := p.Command
	if p.Engine && len(args) == 0 {
		lookup := func(name string) string {
			if p.Env != nil {
				if value, ok := p.Env[name]; ok {
					return value
				}
			}
			return os.Getenv(name)
		}
		resolved, err := EngineArgsWith(Version, p.Host, p.Port, p.Routes, p.Static, lookup)
		if err != nil {
			logFile.Close()
			os.Remove(logFile.Name())
			return err
		}
		args = resolved
	}
	// The child's output goes to a file, never to a pipe: nobody drains it
	// while we poll, and a full pipe would block the app instead of us.
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Dir = p.Dir
	cmd.Env = append(os.Environ(), envPairs(p.Env)...)
	if err := cmd.Start(); err != nil {
		logFile.Close()
		os.Remove(logFile.Name())
		return newError("spawn-failed", args[0]+": "+err.Error())
	}
	p.cmd = cmd
	p.logPath = logFile.Name()
	p.waited = false
	p.wait = make(chan error, 1)
	wait := p.wait
	go func() { wait <- cmd.Wait() }()

	deadline := time.Now().Add(p.readyTimeout())
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-wait:
			detail := fmt.Sprintf("exit %d; output: %s", cmd.ProcessState.ExitCode(), p.OutputTail())
			p.waited = true
			p.cmd = nil
			p.closeLog()
			return newError("server-exited", detail)
		case <-ticker.C:
			if accepting(p.Host, p.Port) {
				return nil
			}
			if time.Now().After(deadline) {
				detail := fmt.Sprintf("no answer on %s after %s", p.BaseURL(), p.readyTimeout())
				p.stopLocked(5 * time.Second)
				return newError("server-not-ready", detail)
			}
		}
	}
}

// Stop terminates the process, killing it if it ignores the signal. Safe twice.
func (p *ServerProcess) Stop(grace time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stopLocked(grace)
}

func (p *ServerProcess) stopLocked(grace time.Duration) {
	cmd, wait := p.cmd, p.wait
	p.cmd = nil
	if cmd != nil && cmd.Process != nil && !p.waited {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		select {
		case <-wait:
		case <-time.After(grace):
			_ = cmd.Process.Kill()
			<-wait
		}
		p.waited = true
	}
	p.closeLog()
}

// Pid is the child's pid, or 0 when it is not running.
func (p *ServerProcess) Pid() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd == nil || p.cmd.Process == nil {
		return 0
	}
	return p.cmd.Process.Pid
}

// OutputTail is the last 4 KiB the child printed.
func (p *ServerProcess) OutputTail() string {
	if p.logPath == "" {
		return ""
	}
	raw, err := os.ReadFile(p.logPath)
	if err != nil {
		return ""
	}
	if len(raw) > 4096 {
		raw = raw[len(raw)-4096:]
	}
	return string(raw)
}

func (p *ServerProcess) closeLog() {
	if p.logPath != "" {
		os.Remove(p.logPath)
		p.logPath = ""
	}
}

func (p *ServerProcess) readyTimeout() time.Duration {
	if p.ReadyTimeout <= 0 {
		return DefaultReadyTimeout
	}
	return p.ReadyTimeout
}

func accepting(host string, port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), 250*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func envPairs(env map[string]string) []string {
	pairs := make([]string, 0, len(env))
	for name, value := range env {
		pairs = append(pairs, name+"="+value)
	}
	return pairs
}
