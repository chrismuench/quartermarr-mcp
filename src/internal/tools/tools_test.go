package tools

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermarr-mcp/src/internal/api"
	"github.com/chrismuench/quartermarr-mcp/src/internal/overseerr"
	"github.com/chrismuench/quartermarr-mcp/src/internal/plex"
)

type fakeSeerr struct {
	results  []overseerr.Result
	requests []string
	conflict bool
}

func (f *fakeSeerr) Search(context.Context, string) ([]overseerr.Result, error) {
	return f.results, nil
}
func (f *fakeSeerr) Request(_ context.Context, mt string, id int, _ []int, _ bool) (*overseerr.RequestInfo, error) {
	f.requests = append(f.requests, mt)
	if f.conflict {
		return nil, &api.Error{Status: 409, Body: "exists"}
	}
	return &overseerr.RequestInfo{ID: 7, Status: 1}, nil
}
func (f *fakeSeerr) ListRequests(context.Context, string, int) ([]overseerr.RequestSummary, int, error) {
	return nil, 0, nil
}

func movie(id int, title, date string, status int) overseerr.Result {
	r := overseerr.Result{ID: id, MediaType: "movie", Title: title, ReleaseDate: date}
	if status > 0 {
		r.MediaInfo = &struct {
			Status int `json:"status"`
		}{status}
	}
	return r
}

func TestRequestByTitle(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name    string
		results []overseerr.Result
		in      RequestTitleIn
		outcome string
		reqs    int
	}{
		{"single exact", []overseerr.Result{movie(1, "Heat", "1995-12-15", 0), movie(2, "Heat Wave", "2000-01-01", 0)}, RequestTitleIn{Title: "heat"}, "requested", 1},
		{"remakes need choice", []overseerr.Result{movie(1, "Dune", "1984-12-14", 0), movie(2, "Dune", "2021-09-15", 0)}, RequestTitleIn{Title: "Dune"}, "needs_choice", 0},
		{"year disambiguates", []overseerr.Result{movie(1, "Dune", "1984-12-14", 0), movie(2, "Dune", "2021-09-15", 0)}, RequestTitleIn{Title: "Dune", Year: 2021}, "requested", 1},
		{"already available", []overseerr.Result{movie(1, "Heat", "1995-12-15", overseerr.StatusAvailable)}, RequestTitleIn{Title: "Heat"}, "already_available", 0},
		{"already requested", []overseerr.Result{movie(1, "Heat", "1995-12-15", overseerr.StatusPending)}, RequestTitleIn{Title: "Heat"}, "already_requested", 0},
		{"no exact, many", []overseerr.Result{movie(1, "Heat Wave", "", 0), movie(2, "Heat Lightning", "", 0)}, RequestTitleIn{Title: "Heat"}, "needs_choice", 0},
		{"lone fuzzy result", []overseerr.Result{movie(1, "The Matrix", "1999-03-31", 0)}, RequestTitleIn{Title: "Matrix"}, "requested", 1},
		{"dry run requests nothing", []overseerr.Result{movie(1, "Heat", "1995-12-15", 0)}, RequestTitleIn{Title: "Heat", DryRun: true}, "would_request", 0},
		{"dry run still reports available", []overseerr.Result{movie(1, "Heat", "1995-12-15", overseerr.StatusAvailable)}, RequestTitleIn{Title: "Heat", DryRun: true}, "already_available", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeSeerr{results: c.results}
			out, err := RequestByTitle(ctx, f, c.in)
			if err != nil {
				t.Fatal(err)
			}
			if out.Outcome != c.outcome || len(f.requests) != c.reqs {
				t.Fatalf("outcome=%s reqs=%d, want %s/%d (%s)", out.Outcome, len(f.requests), c.outcome, c.reqs, out.Message)
			}
		})
	}
}

// fakePlex serves just enough of the Plex API to exercise the collection flow.
func fakePlex(t *testing.T, log *[]string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Plex-Token") != "tok" {
			http.Error(w, "unauthorized", 401)
			return
		}
		*log = append(*log, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/library/sections":
			w.Write([]byte(`{"MediaContainer":{"Directory":[{"key":"1","title":"Movies","type":"movie"}]}}`))
		case r.URL.Path == "/library/sections/1/all":
			if r.URL.Query().Get("title") == "Heat" {
				w.Write([]byte(`{"MediaContainer":{"Metadata":[{"ratingKey":"10","title":"Heat","year":1995,"type":"movie","guid":"plex://movie/5d776825880197001ec967c8","Guid":[{"id":"tmdb://949"}]},{"ratingKey":"11","title":"Heat Wave","type":"movie","guid":"plex://movie/5d7768"}]}}`))
			} else {
				w.Write([]byte(`{"MediaContainer":{}}`))
			}
		case r.URL.Path == "/library/sections/1/collections":
			w.Write([]byte(`{"MediaContainer":{}}`))
		case r.URL.Path == "/identity":
			w.Write([]byte(`{"MediaContainer":{"machineIdentifier":"abc123"}}`))
		default:
			w.Write([]byte(`{}`))
		}
	}))
}

func TestPlexAddCreatesCollection(t *testing.T) {
	var log []string
	srv := fakePlex(t, &log)
	defer srv.Close()

	s := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	RegisterPlex(s, plex.New(srv.URL, "tok"))
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "plex_add_to_collection", Arguments: map[string]any{
		"library": "movies", "collection": "Crime", "titles": []string{"Heat", "Nope"},
	}})
	if err != nil || res.IsError {
		t.Fatalf("call failed: %v %+v", err, res)
	}
	b, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(b), `"not_found":["Nope"]`) || !strings.Contains(string(b), "Created collection") {
		t.Fatalf("unexpected output: %s", b)
	}
	var created string
	for _, l := range log {
		if strings.HasPrefix(l, "POST /library/collections?") {
			created = l
		}
	}
	for _, want := range []string{"title=Crime", "sectionId=1", "type=1", "metadata%2F10"} {
		if !strings.Contains(created, want) {
			t.Fatalf("create call missing %q: %s", want, created)
		}
	}
}

func TestRequestConflictIsAlreadyRequested(t *testing.T) {
	f := &fakeSeerr{results: []overseerr.Result{movie(1, "Heat", "1995-12-15", 0)}, conflict: true}
	out, err := RequestByTitle(context.Background(), f, RequestTitleIn{Title: "Heat"})
	if err != nil || out.Outcome != "already_requested" {
		t.Fatalf("got %+v err=%v", out, err)
	}
}

// plexSession connects an in-memory client to a server with the Plex tools.
func plexSession(t *testing.T, url string) *mcp.ClientSession {
	t.Helper()
	s := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	RegisterPlex(s, plex.New(url, "tok"))
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

func TestPlexDryRunChangesNothing(t *testing.T) {
	var log []string
	srv := fakePlex(t, &log)
	defer srv.Close()
	cs := plexSession(t, srv.URL)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "plex_add_to_collection", Arguments: map[string]any{
		"library": "Movies", "collection": "Crime", "titles": []string{"Heat"}, "dry_run": true,
	}})
	if err != nil || res.IsError {
		t.Fatalf("call failed: %v %+v", err, res)
	}
	b, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(b), "Dry run: would add 1") {
		t.Fatalf("unexpected output: %s", b)
	}
	for _, l := range log {
		if !strings.HasPrefix(l, "GET ") {
			t.Fatalf("dry run made a change: %s", l)
		}
	}
}

func TestReviewRequest(t *testing.T) {
	var got []string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		w.Write([]byte(`{"id":5,"status":2}`))
	}))
	defer srv.Close()
	s := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	RegisterOverseerr(s, overseerr.New(srv.URL, "key"), nil)
	ct, st := mcp.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := s.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	call := func(args map[string]any) *mcp.CallToolResult {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "overseerr_review_request", Arguments: args})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	if res := call(map[string]any{"request_id": 5, "action": "approve"}); res.IsError {
		t.Fatalf("approve failed: %+v", res)
	}
	if len(got) != 1 || got[0] != "POST /api/v1/request/5/approve" {
		t.Fatalf("calls: %v", got)
	}
	if res := call(map[string]any{"request_id": 5, "action": "delete"}); !res.IsError {
		t.Fatal("unknown action should fail")
	}
	status = http.StatusForbidden
	res := call(map[string]any{"request_id": 5, "action": "decline"})
	b, _ := json.Marshal(res.Content)
	if !res.IsError || !strings.Contains(string(b), "Manage Requests") {
		t.Fatalf("403 should explain the permission: %s", b)
	}
}
