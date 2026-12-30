// Handler mode in one runnable file: go run ./examples/handler_app
package main

import (
	"fmt"

	server "github.com/B4N1-com/b4n1-server/sdks/go"
)

func main() {
	app := server.NewHandlerApp(map[string]server.HandlerFunc{
		"/healthz": func(r *server.Request) (any, error) {
			return map[string]any{"json": map[string]any{"ok": true}}, nil
		},
		"/topic/{id}": func(r *server.Request) (any, error) {
			return map[string]any{"text": "topic " + r.Params["id"]}, nil
		},
	})
	for _, path := range []string{"/healthz", "/topic/42", "/nope"} {
		res := app.Handle(&server.Request{Method: "GET", Path: path})
		fmt.Printf("%-12s -> %d %s\n", path, res.Status, string(res.Body))
	}
}
