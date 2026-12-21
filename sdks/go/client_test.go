package server

import (
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve a port: %v", err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func startDouble(t *testing.T) *ServerProcess {
	t.Helper()
	port := freePort(t)
	process, err := NewServerProcess([]string{os.Args[0], "-test.run=TestDoubleServer"}, ProcessOptions{
		Port: port,
		Env: map[string]string{
			"B4N1_SERVER_DOUBLE": "1",
			"B4N1_SERVER_PORT":   fmt.Sprint(port),
		},
	})
	if err != nil {
		t.Fatalf("new process: %v", err)
	}
	if err := process.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	t.Cleanup(func() { process.Stop(5 * time.Second) })
	return process
}

func TestClientAnswers(t *testing.T) {
	process := startDouble(t)
	client, err := process.Client()
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	client.Timeout = 5 * time.Second

	t.Run("1. exists and is correct: GET / answers JSON", func(t *testing.T) {
		answer, err := client.Get("/")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if answer.Status != 200 {
			t.Fatalf("status %d", answer.Status)
		}
		var body map[string]any
		if err := answer.JSON(&body); err != nil {
			t.Fatalf("json: %v", err)
		}
		if body["server"] != "double" || body["ok"] != true {
			t.Fatalf("body %v", body)
		}
		if answer.Header("Content-Length") != fmt.Sprint(answer.Length()) {
			t.Fatalf("content-length %q vs %d", answer.Header("Content-Length"), answer.Length())
		}
	})

	t.Run("POST /echo answers 201 with the same body", func(t *testing.T) {
		answer, err := client.Post("/echo", map[string]any{"a": 1})
		if err != nil {
			t.Fatalf("post: %v", err)
		}
		if answer.Status != 201 {
			t.Fatalf("status %d", answer.Status)
		}
		var body map[string]any
		if err := answer.JSON(&body); err != nil {
			t.Fatalf("json: %v", err)
		}
		if body["a"] != float64(1) {
			t.Fatalf("body %v", body)
		}
	})

	t.Run("a text body decodes as utf8", func(t *testing.T) {
		answer, err := client.Get("/text")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if answer.Text() != "hola año" {
			t.Fatalf("text %q", answer.Text())
		}
	})

	t.Run("HEAD keeps the status and has no body", func(t *testing.T) {
		answer, err := client.Head("/")
		if err != nil {
			t.Fatalf("head: %v", err)
		}
		if answer.Status != 200 || answer.Length() != 0 {
			t.Fatalf("status %d, body %d", answer.Status, answer.Length())
		}
	})

	t.Run("2. exists and is wrong: 404 is an answer, not a crash", func(t *testing.T) {
		answer, err := client.Get("/no-existe")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if answer.Status != 404 || !strings.Contains(answer.Text(), "urn:b4n1:error:route-not-found") {
			t.Fatalf("status %d, body %q", answer.Status, answer.Text())
		}
	})

	t.Run("4. must not exist and is correctly absent: a 3xx is not followed", func(t *testing.T) {
		answer, err := client.Get("/redirect")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if answer.Status != 302 || answer.Header("Location") != "/text" {
			t.Fatalf("status %d, location %q", answer.Status, answer.Header("Location"))
		}
	})

	t.Run("the bearer token reaches the server", func(t *testing.T) {
		client.Token = "secret"
		defer func() { client.Token = "" }()
		answer, err := client.Get("/auth")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		var body map[string]any
		if err := answer.JSON(&body); err != nil {
			t.Fatalf("json: %v", err)
		}
		if body["authorization"] != "Bearer secret" {
			t.Fatalf("body %v", body)
		}
	})

	t.Run("a non-JSON body is a typed invalid-json", func(t *testing.T) {
		answer, err := client.Get("/text")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		var body map[string]any
		err = answer.JSON(&body)
		if typed, ok := err.(*ServerError); !ok || typed.Code != errorPrefix+"invalid-json" {
			t.Fatalf("expected invalid-json, got %v", err)
		}
	})
}
