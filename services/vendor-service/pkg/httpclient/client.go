package httpclient

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is a small HTTP wrapper with timeout and a simple failure-count circuit breaker.
type Client struct {
	baseURL string
	http    *http.Client
	br      *breaker
}

func New(baseURL string, timeout time.Duration) *Client {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	var transport http.RoundTripper = http.DefaultTransport
	if t, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = t.Clone()
	}
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		http: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
		br: &breaker{},
	}
}

// Do executes an HTTP request. On transport errors or 5xx responses, records a breaker failure.
// 4xx responses do not trip the breaker (service is reachable).
func (c *Client) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	if err := c.br.allow(); err != nil {
		return nil, err
	}
	if ctx != nil {
		req = req.WithContext(ctx)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		c.br.recordFailure()
		return nil, err
	}
	if resp.StatusCode >= 500 {
		c.br.recordFailure()
	} else {
		c.br.recordSuccess()
	}
	return resp, nil
}

func (c *Client) BaseURL() string { return c.baseURL }

// NewRequest builds a URL under BaseURL + path (path should start with /).
func (c *Client) NewRequest(method, path string, body io.Reader) (*http.Request, error) {
	url := c.baseURL + path
	return http.NewRequest(method, url, body)
}
