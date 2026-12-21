package server

import (
	"strings"
	"testing"
	"time"
)

func TestEarlyExitNamesTheReason(t *testing.T) {
	process, err := NewServerProcess([]string{"sh", "-c", "exit 3"}, ProcessOptions{Port: freePort(t)})
	if err != nil {
		t.Fatalf("new process: %v", err)
	}
	err = process.Start()
	typed, ok := err.(*ServerError)
	if !ok || typed.Code != errorPrefix+"server-exited" {
		t.Fatalf("expected server-exited, got %v", err)
	}
	if !strings.Contains(typed.Detail, "exit 3") {
		t.Fatalf("the exit code is missing from %q", typed.Detail)
	}
	if process.Pid() != 0 {
		t.Fatalf("the process is still alive: %d", process.Pid())
	}
}

func TestArgumentsAreTyped(t *testing.T) {
	if _, err := NewServerProcess(nil, ProcessOptions{Port: 1234}); !hasCode(err, "bad-command") {
		t.Fatalf("expected bad-command, got %v", err)
	}
	if _, err := NewServerProcess([]string{"sh"}, ProcessOptions{Port: 0}); !hasCode(err, "bad-port") {
		t.Fatalf("expected bad-port, got %v", err)
	}
	if _, err := NewClient("nope"); !hasCode(err, "bad-base-url") {
		t.Fatalf("expected bad-base-url, got %v", err)
	}
}

func TestServerThatNeverListensIsTyped(t *testing.T) {
	process, err := NewServerProcess([]string{"sh", "-c", "sleep 5"}, ProcessOptions{
		Port:         freePort(t),
		ReadyTimeout: 600 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("new process: %v", err)
	}
	if err := process.Start(); !hasCode(err, "server-not-ready") {
		t.Fatalf("expected server-not-ready, got %v", err)
	}
}

func TestStartTwiceIsTyped(t *testing.T) {
	process := startDouble(t)
	if err := process.Start(); !hasCode(err, "already-started") {
		t.Fatalf("expected already-started, got %v", err)
	}
}

func TestStopIsIdempotent(t *testing.T) {
	process := startDouble(t)
	client, err := process.Client()
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	client.Timeout = 5 * time.Second
	if answer, err := client.Get("/"); err != nil || answer.Status != 200 {
		t.Fatalf("get: %v %v", answer, err)
	}
	process.Stop(5 * time.Second)
	if process.Pid() != 0 {
		t.Fatalf("pid after stop: %d", process.Pid())
	}
	process.Stop(5 * time.Second)
	client.Timeout = time.Second
	if _, err := client.Get("/"); !hasCode(err, "transport") {
		t.Fatalf("expected transport after stop, got %v", err)
	}
}

func hasCode(err error, code string) bool {
	typed, ok := err.(*ServerError)
	return ok && typed.Code == errorPrefix+code
}
