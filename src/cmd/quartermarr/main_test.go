package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveToken(t *testing.T) {
	dir := t.TempDir()
	if _, err := resolveToken("short", dir); err == nil {
		t.Fatal("short explicit token should be rejected")
	}
	if got, _ := resolveToken("0123456789abcdef0123", dir); got != "0123456789abcdef0123" {
		t.Fatal("explicit token should win")
	}
	a, err := resolveToken("", dir)
	if err != nil || len(a) != 48 {
		t.Fatalf("generate: %q %v", a, err)
	}
	if st, _ := os.Stat(filepath.Join(dir, "token")); st.Mode().Perm() != 0o600 {
		t.Fatalf("token file perms %v", st.Mode().Perm())
	}
	if b, _ := resolveToken("", dir); b != a {
		t.Fatal("token should persist across restarts")
	}
	// unwritable dir: still works, temporary token
	if c, err := resolveToken("", filepath.Join(dir, "missing")); err != nil || len(c) != 48 {
		t.Fatalf("fallback: %q %v", c, err)
	}
}

func TestConnectHelp(t *testing.T) {
	got := strings.Join(connectHelp("http://10.240.82.25:1234/mcp/", ":8080"), "\n")
	for _, want := range []string{
		"claude mcp add --transport http quartermarr http://10.240.82.25:1234/mcp ",
		`"mcp-remote", "http://10.240.82.25:1234/mcp", "--header", "Authorization:${AUTH_HEADER}", "--allow-http"`,
		"only takes https",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	if got := strings.Join(connectHelp("", ":8080"), "\n"); !strings.Contains(got, "QUARTERMARR_URL") || !strings.Contains(got, "<port>") {
		t.Errorf("without a URL it should explain the port: %s", got)
	}
	if got := strings.Join(connectHelp("https://qm.example.ts.net", ":8080"), "\n"); strings.Contains(got, "--allow-http") {
		t.Errorf("https needs no --allow-http: %s", got)
	}
}
