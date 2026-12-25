package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const testToken = "0123456789abcdef0123456789abcdef"

type bearer struct{ token string }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return http.DefaultTransport.RoundTrip(r)
}

func testServer(t *testing.T) *httptest.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "quartermarr", Version: "test"}, &mcp.ServerOptions{Instructions: instructions})
	type in struct{}
	type out struct {
		OK bool `json:"ok"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "ping"}, func(context.Context, *mcp.CallToolRequest, in) (*mcp.CallToolResult, out, error) {
		return nil, out{OK: true}, nil
	})
	ts := httptest.NewServer(httpHandler(s, testToken))
	t.Cleanup(ts.Close)
	return ts
}

// Clients on the current protocol and on the previous one both list and call tools.
func TestHTTPProtocolVersions(t *testing.T) {
	ts := testServer(t)
	for _, v := range []string{"2026-07-28", "2025-11-25", "2025-06-18"} {
		t.Run(v, func(t *testing.T) {
			ctx := context.Background()
			c := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil)
			tr := &mcp.StreamableClientTransport{Endpoint: ts.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer{testToken}}, MaxRetries: -1}
			cs, err := c.Connect(ctx, tr, &mcp.ClientSessionOptions{ProtocolVersion: v})
			if err != nil {
				t.Fatalf("connect: %v", err)
			}
			defer cs.Close()
			if init := cs.InitializeResult(); init == nil || init.ProtocolVersion != v {
				t.Fatalf("negotiated %+v, want %s", init, v)
			} else if !strings.Contains(init.Instructions, "overseerr_request_title") {
				t.Fatalf("instructions missing: %q", init.Instructions)
			}
			tools, err := cs.ListTools(ctx, nil)
			if err != nil || len(tools.Tools) != 1 {
				t.Fatalf("list tools: %v %+v", err, tools)
			}
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "ping", Arguments: map[string]any{}})
			if err != nil || res.IsError {
				t.Fatalf("call: %v %+v", err, res)
			}
		})
	}
}

func TestHTTPRejects(t *testing.T) {
	ts := testServer(t)
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	post := func(auth, origin string) int {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/mcp", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if auth != "" {
			req.Header.Set("Authorization", auth)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
			req.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if got := post("", ""); got != http.StatusUnauthorized {
		t.Errorf("no token: got %d, want 401", got)
	}
	if got := post("Bearer wrong-token-wrong-token", ""); got != http.StatusUnauthorized {
		t.Errorf("wrong token: got %d, want 401", got)
	}
	if got := post("Bearer "+testToken, "https://evil.example"); got != http.StatusForbidden {
		t.Errorf("cross-site browser request: got %d, want 403", got)
	}
}
