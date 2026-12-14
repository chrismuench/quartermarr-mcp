package overseerr

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

// fake Overseerr: /auth/plex sets a session cookie; other routes require it.
func fake(logins *int32, expireNext *int32) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/auth/plex" {
			var b map[string]string
			json.NewDecoder(r.Body).Decode(&b)
			if b["authToken"] != "plextok" {
				http.Error(w, "bad token", 401)
				return
			}
			atomic.AddInt32(logins, 1)
			http.SetCookie(w, &http.Cookie{Name: "connect.sid", Value: "s", Path: "/"})
			w.Write([]byte(`{"id":2}`))
			return
		}
		if _, err := r.Cookie("connect.sid"); err != nil || atomic.CompareAndSwapInt32(expireNext, 1, 0) {
			http.Error(w, "no session", 401)
			return
		}
		w.Write([]byte(`{"results":[{"id":1,"mediaType":"movie","title":"Heat"}]}`))
	}))
}

func TestPlexSignInSession(t *testing.T) {
	var logins, expire int32
	srv := fake(&logins, &expire)
	defer srv.Close()
	c := NewWithPlexToken(srv.URL, "plextok")
	ctx := context.Background()

	if rs, err := c.Search(ctx, "heat"); err != nil || len(rs) != 1 {
		t.Fatalf("first search: %v %v", rs, err)
	}
	if _, err := c.Search(ctx, "heat"); err != nil || logins != 1 {
		t.Fatalf("session should be reused: err=%v logins=%d", err, logins)
	}
	atomic.StoreInt32(&expire, 1) // server drops the session once
	if _, err := c.Search(ctx, "heat"); err != nil || logins != 2 {
		t.Fatalf("should re-login after 401: err=%v logins=%d", err, logins)
	}
}

func TestPlexSignInBadToken(t *testing.T) {
	var logins, expire int32
	srv := fake(&logins, &expire)
	defer srv.Close()
	if _, err := NewWithPlexToken(srv.URL, "wrong").Search(context.Background(), "x"); err == nil {
		t.Fatal("expected sign-in error")
	}
}
