package server

import (
	"encoding/json"
	"net/http"
)

// Response is one answer from the server: status, headers and the raw body.
//
// A 3xx, 4xx or 5xx is a real answer, not an error: the caller decides what it
// means. Only a failure to speak HTTP at all raises *ServerError.
type Response struct {
	Status  int
	Headers http.Header
	Body    []byte
}

// Text returns the body as UTF-8 text.
func (r *Response) Text() string {
	return string(r.Body)
}

// Length is the body size in bytes.
func (r *Response) Length() int {
	return len(r.Body)
}

// Header returns one header value, or "" when the server did not send it.
func (r *Response) Header(name string) string {
	return r.Headers.Get(name)
}

// JSON decodes the body into v, failing with urn:b4n1:error:invalid-json.
func (r *Response) JSON(v any) error {
	if err := json.Unmarshal(r.Body, v); err != nil {
		return newError("invalid-json", err.Error())
	}
	return nil
}
