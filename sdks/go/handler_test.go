package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testApp() *HandlerApp {
	return NewHandlerApp(map[string]HandlerFunc{
		"/healthz": func(r *Request) (any, error) { return map[string]any{"json": map[string]any{"ok": true}}, nil },
		"/topic/{id}": func(r *Request) (any, error) { return map[string]any{"text": r.Params["id"]}, nil },
		"/boom": func(r *Request) (any, error) { return nil, http.ErrHandlerTimeout },
	})
}

func TestExactAndPatternRoutes(t *testing.T) {
	app := testApp()
	if got := app.Handle(&Request{Path: "/healthz"}).Status; got != 200 {
		t.Fatalf("healthz = %d", got)
	}
	if got := string(app.Handle(&Request{Path: "/topic/42"}).Body); got != "42" {
		t.Fatalf("pattern = %q", got)
	}
	if got := app.Handle(&Request{Path: "/nope"}).Status; got != 404 {
		t.Fatalf("unknown = %d", got)
	}
	if got := app.Handle(&Request{Path: "/boom"}).Status; got != 500 {
		t.Fatalf("handler error = %d", got)
	}
}

func TestAdaptRefusals(t *testing.T) {
	if _, err := Adapt(map[string]any{"text": "a", "json": map[string]any{"b": 1}}); err == nil {
		t.Fatal("text+json must be refused")
	}
	if _, err := Adapt(nil); err == nil || !strings.Contains(err.Error(), "nothing") {
		t.Fatalf("nil must be refused by name: %v", err)
	}
}

func TestOverTheWire(t *testing.T) {
	srv := httptest.NewServer(testApp())
	defer srv.Close()
	res, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("wire = %d", res.StatusCode)
	}
}

func TestJSONRefusesABadBody(t *testing.T) {
	var v any
	if err := (&Request{Body: []byte("not json")}).JSON(&v); err == nil {
		t.Fatal("bad body must be a named error")
	}
}
