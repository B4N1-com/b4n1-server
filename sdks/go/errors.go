package server

import "strings"

const errorPrefix = "urn:b4n1:error:"

// ServerError is a failed call, with the typed reason in Code.
//
// The prefix is added once, so a caller can compare Code directly without
// knowing whether the raiser passed the short or the full form.
type ServerError struct {
	Code   string
	Detail string
}

func newError(code, detail string) *ServerError {
	if !strings.HasPrefix(code, errorPrefix) {
		code = errorPrefix + code
	}
	return &ServerError{Code: code, Detail: detail}
}

func (e *ServerError) Error() string {
	if e.Detail == "" {
		return e.Code
	}
	return e.Code + ": " + e.Detail
}
