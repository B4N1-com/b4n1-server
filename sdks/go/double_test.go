package server

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
)

// TestDoubleServer stands in for the application the user builds with
// b4n1-server. The test binary re-executes itself with B4N1_SERVER_DOUBLE=1,
// so the suite runs offline and needs no compiled artefact.
func TestDoubleServer(t *testing.T) {
	if os.Getenv("B4N1_SERVER_DOUBLE") != "1" {
		t.Skip("only runs as the HTTP double")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodHead:
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/":
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "server": "double"})
		case r.Method == http.MethodGet && r.URL.Path == "/text":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write([]byte("hola año"))
		case r.Method == http.MethodGet && r.URL.Path == "/redirect":
			http.Redirect(w, r, "/text", http.StatusFound)
		case r.Method == http.MethodGet && r.URL.Path == "/auth":
			writeJSON(w, http.StatusOK, map[string]any{"authorization": r.Header.Get("Authorization")})
		case r.Method == http.MethodPost && r.URL.Path == "/echo":
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write(body)
		default:
			writeJSON(w, http.StatusNotFound, map[string]any{"error": "urn:b4n1:error:route-not-found"})
		}
	})
	if err := http.ListenAndServe("127.0.0.1:"+os.Getenv("B4N1_SERVER_PORT"), mux); err != nil {
		t.Fatalf("double: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
