package server

// Handler mode: one function per route, the SDK serves the wire.
// Mirror of the python reference (python/HANDLER-MODE.md).

import (
	"encoding/json"
	"io"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Request is one request as the handler sees it.
type Request struct {
	Method  string
	Path    string
	Query   map[string]string
	Headers http.Header
	Body    []byte
	Params  map[string]string
}

// JSON decodes the body; a bad body is a named error, never a silent zero.
func (r *Request) JSON(v any) error {
	if err := json.Unmarshal(r.Body, v); err != nil {
		return fmt.Errorf("body is not JSON: %w", err)
	}
	return nil
}

// HandlerResponse is an answer that skips the map adaptation.
type HandlerResponse struct {
	Status  int
	Body    []byte
	Headers map[string]string
}

// HandlerFunc answers a request: a map (status/text/json/headers/redirect)
// or a *HandlerResponse.
type HandlerFunc func(*Request) (any, error)

type pattern struct {
	re    *regexp.Regexp
	names []string
	fn    HandlerFunc
}

// HandlerApp is the route table: exact paths and {name} patterns.
type HandlerApp struct {
	exact    map[string]HandlerFunc
	patterns []pattern
}

func NewHandlerApp(routes map[string]HandlerFunc) *HandlerApp {
	app := &HandlerApp{exact: map[string]HandlerFunc{}}
	for path, fn := range routes {
		app.Add(path, fn)
	}
	return app
}

func (a *HandlerApp) Add(path string, fn HandlerFunc) *HandlerApp {
	if strings.Contains(path, "{") {
		var names []string
		var source strings.Builder
		for _, part := range regexp.MustCompile(`(\{[a-z_]+\})`).Split(path, -1) {
			_ = part
		}
		// build segment by segment: literal parts escaped, {name} a capture
		rest := path
		for {
			open := strings.Index(rest, "{")
			if open < 0 {
				source.WriteString(regexp.QuoteMeta(rest))
				break
			}
			close := strings.Index(rest[open:], "}")
			if close < 0 {
				source.WriteString(regexp.QuoteMeta(rest))
				break
			}
			source.WriteString(regexp.QuoteMeta(rest[:open]))
			names = append(names, rest[open+1:open+close])
			source.WriteString("([^/]+)")
			rest = rest[open+close+1:]
		}
		a.patterns = append(a.patterns, pattern{re: regexp.MustCompile("^" + source.String() + "$"), names: names, fn: fn})
	} else {
		a.exact[path] = fn
	}
	return a
}

func (a *HandlerApp) match(path string) (HandlerFunc, map[string]string) {
	if fn, ok := a.exact[path]; ok {
		return fn, map[string]string{}
	}
	for _, p := range a.patterns {
		if found := p.re.FindStringSubmatch(path); found != nil {
			params := map[string]string{}
			for i, name := range p.names {
				params[name] = found[i+1]
			}
			return p.fn, params
		}
	}
	return nil, map[string]string{}
}

// Handle runs one request through the table; a handler bug is a 500.
func (a *HandlerApp) Handle(req *Request) *HandlerResponse {
	fn, params := a.match(req.Path)
	if fn == nil {
		return &HandlerResponse{Status: 404, Body: []byte("not found")}
	}
	req.Params = params
	answer, err := fn(req)
	if err != nil {
		return &HandlerResponse{Status: 500, Body: []byte("handler failed: " + err.Error())}
	}
	res, err := Adapt(answer)
	if err != nil {
		return &HandlerResponse{Status: 500, Body: []byte("handler failed: " + err.Error())}
	}
	return res
}

// Adapt turns the handler's answer into a response; refusals are explicit.
func Adapt(answer any) (*HandlerResponse, error) {
	switch value := answer.(type) {
	case *HandlerResponse:
		return value, nil
	case map[string]any:
		return adaptMap(value)
	case nil:
		return nil, fmt.Errorf("handler returned nothing: it must return a map or a *HandlerResponse")
	default:
		return nil, fmt.Errorf("handler returned %T: expected a map or a *HandlerResponse", answer)
	}
}

func adaptMap(value map[string]any) (*HandlerResponse, error) {
	res := &HandlerResponse{Status: 200, Headers: map[string]string{}}
	if status, ok := value["status"].(int); ok {
		res.Status = status
	}
	if headers, ok := value["headers"].(map[string]string); ok {
		for k, v := range headers {
			res.Headers[k] = v
		}
	}
	if redirect, ok := value["redirect"].(string); ok {
		res.Headers["Location"] = redirect
		res.Status = 302
		return res, nil
	}
	text, hasText := value["text"]
	jsonValue, hasJSON := value["json"]
	if hasText && hasJSON {
		return nil, fmt.Errorf("handler answered text AND json: a response has one body")
	}
	if hasJSON {
		body, err := json.Marshal(jsonValue)
		if err != nil {
			return nil, fmt.Errorf("json body: %w", err)
		}
		res.Headers["Content-Type"] = "application/json; charset=utf-8"
		res.Body = body
		return res, nil
	}
	if hasText {
		res.Headers["Content-Type"] = "text/plain; charset=utf-8"
		res.Body = []byte(fmt.Sprint(text))
		return res, nil
	}
	return res, nil
}

// ServeHTTP lets a HandlerApp be an http.Handler (use httptest in tests).
func (a *HandlerApp) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	query := map[string]string{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			query[k] = v[len(v)-1]
		}
	}
	req := &Request{Method: r.Method, Path: r.URL.Path, Query: query, Headers: r.Header, Body: body}
	res := a.Handle(req)
	for k, v := range res.Headers {
		w.Header().Set(k, v)
	}
	w.WriteHeader(res.Status)
	_, _ = w.Write(res.Body)
}

// Serve runs the app over HTTP.
func (a *HandlerApp) Serve(addr string) error {
	return http.ListenAndServe(addr, a)
}
