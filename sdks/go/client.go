package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultTimeout bounds one request unless the caller sets Timeout.
const DefaultTimeout = 10 * time.Second

// Client is a thin HTTP client over one base URL.
//
// Redirects are NOT followed: the server decides status and Location, and a
// client that hides them cannot report what the server actually answered.
type Client struct {
	BaseURL string
	Timeout time.Duration
	Token   string

	http *http.Client
}

// NewClient validates the base URL and returns a client with a fresh transport.
func NewClient(baseURL string) (*Client, error) {
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		return nil, newError("bad-base-url", fmt.Sprintf("%q", baseURL))
	}
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		Timeout: DefaultTimeout,
		http: &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}, nil
}

// Request sends one call. A nil body sends none; a []byte or string is sent as
// is, anything else is encoded as JSON.
func (c *Client) Request(method, path string, body any, headers map[string]string) (*Response, error) {
	if path == "" || !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	var reader io.Reader
	if body != nil {
		payload, err := encode(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(payload)
	}
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout())
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), c.BaseURL+path, reader)
	if err != nil {
		return nil, newError("transport", err.Error())
	}
	request.Header.Set("User-Agent", UserAgent)
	if c.Token != "" {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	if body != nil && request.Header.Get("Content-Type") == "" {
		request.Header.Set("Content-Type", "application/json")
	}
	answer, err := c.http.Do(request)
	if err != nil {
		return nil, newError("transport", err.Error())
	}
	defer answer.Body.Close()
	payload, err := io.ReadAll(answer.Body)
	if err != nil {
		return nil, newError("transport", err.Error())
	}
	return &Response{Status: answer.StatusCode, Headers: answer.Header, Body: payload}, nil
}

func encode(body any) ([]byte, error) {
	switch value := body.(type) {
	case []byte:
		return value, nil
	case string:
		return []byte(value), nil
	default:
		payload, err := json.Marshal(value)
		if err != nil {
			return nil, newError("invalid-body", err.Error())
		}
		return payload, nil
	}
}

func (c *Client) timeout() time.Duration {
	if c.Timeout <= 0 {
		return DefaultTimeout
	}
	return c.Timeout
}

// Get performs a GET.
func (c *Client) Get(path string) (*Response, error) { return c.Request("GET", path, nil, nil) }

// Post performs a POST with the given body.
func (c *Client) Post(path string, body any) (*Response, error) {
	return c.Request("POST", path, body, nil)
}

// Put performs a PUT with the given body.
func (c *Client) Put(path string, body any) (*Response, error) {
	return c.Request("PUT", path, body, nil)
}

// Delete performs a DELETE.
func (c *Client) Delete(path string) (*Response, error) {
	return c.Request("DELETE", path, nil, nil)
}

// Head performs a HEAD.
func (c *Client) Head(path string) (*Response, error) { return c.Request("HEAD", path, nil, nil) }
