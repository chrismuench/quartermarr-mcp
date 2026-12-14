// Package api is a tiny JSON-over-HTTP client shared by all service packages.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client talks to one service. Header is added to every request (API key/token).
type Client struct {
	Base   string
	Header map[string]string
	HTTP   *http.Client
}

// New builds a client for baseURL with default headers.
func New(baseURL string, header map[string]string) *Client {
	return &Client{
		Base:   strings.TrimRight(baseURL, "/"),
		Header: header,
		HTTP:   &http.Client{Timeout: 30 * time.Second},
	}
}

// Error is returned for non-2xx responses.
type Error struct {
	Status int
	Body   string
}

func (e *Error) Error() string {
	return fmt.Sprintf("HTTP %d: %s", e.Status, e.Body)
}

// Do sends a request. body (if non-nil) is JSON-encoded; out (if non-nil) receives the JSON response.
func (c *Client) Do(ctx context.Context, method, path string, q url.Values, body, out any) error {
	u := c.Base + path
	if len(q) > 0 {
		// Use %20 rather than "+" for spaces; some services (Overseerr) are picky.
		u += "?" + strings.ReplaceAll(q.Encode(), "+", "%20")
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.Header {
		req.Header.Set(k, v)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return redact(err, c.Header)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		msg := strings.TrimSpace(string(data))
		if len(msg) > 400 {
			msg = msg[:400] + "…"
		}
		return &Error{Status: resp.StatusCode, Body: msg}
	}
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}

// redact keeps secrets out of error text.
func redact(err error, header map[string]string) error {
	s := err.Error()
	for _, v := range header {
		if v != "" {
			s = strings.ReplaceAll(s, v, "***")
		}
	}
	return fmt.Errorf("%s", s)
}
