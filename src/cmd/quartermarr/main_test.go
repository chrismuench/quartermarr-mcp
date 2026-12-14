package main

import (
	"os"
	"path/filepath"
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
