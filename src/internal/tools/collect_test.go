package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermarr-mcp/src/internal/overseerr"
	"github.com/chrismuench/quartermarr-mcp/src/internal/plans"
	"github.com/chrismuench/quartermarr-mcp/src/internal/plex"
)

func TestRequestManyThenCollectAsTitlesArrive(t *testing.T) {
	// Fake Overseerr: two movies, neither requested yet.
	movies := map[string]overseerr.Result{
		"elf":   {ID: 10, MediaType: "movie", Title: "Elf", ReleaseDate: "2003-11-07"},
		"klaus": {ID: 20, MediaType: "movie", Title: "Klaus", ReleaseDate: "2019-11-08"},
	}
	var requested []string
	seerr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/v1/search":
			q := strings.ToLower(r.URL.Query().Get("query"))
			w.Write([]byte(`{"results":[` + mustJSON(movies[q]) + `]}`))
		case r.URL.Path == "/api/v1/request" && r.Method == "POST":
			var b map[string]any
			json.NewDecoder(r.Body).Decode(&b)
			requested = append(requested, fmt.Sprint(b["mediaId"]))
			w.Write([]byte(`{"id":9,"status":2}`))
		}
	}))
	defer seerr.Close()

	// Fake Plex with a stateful library and collections.
	var mu sync.Mutex
	inPlex := []string{`{"ratingKey":"100","title":"Elf","type":"movie","guid":"plex://movie/aaa","Guid":[{"id":"tmdb://10"}]}`}
	collections := []string{}
	var members []string
	plexSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case r.URL.Path == "/library/sections":
			w.Write([]byte(`{"MediaContainer":{"Directory":[{"key":"1","title":"Movies","type":"movie"}]}}`))
		case r.URL.Path == "/library/sections/1/all":
			w.Write([]byte(`{"MediaContainer":{"Metadata":[` + strings.Join(inPlex, ",") + `]}}`))
		case r.URL.Path == "/library/sections/1/collections":
			w.Write([]byte(`{"MediaContainer":{"Metadata":[` + strings.Join(collections, ",") + `]}}`))
		case r.URL.Path == "/identity":
			w.Write([]byte(`{"MediaContainer":{"machineIdentifier":"m"}}`))
		case r.URL.Path == "/library/collections" && r.Method == "POST":
			collections = append(collections, `{"ratingKey":"900","title":"`+r.URL.Query().Get("title")+`","type":"collection"}`)
			members = append(members, r.URL.Query().Get("uri"))
			w.Write([]byte(`{}`))
		case strings.HasSuffix(r.URL.Path, "/items") && r.Method == "PUT":
			members = append(members, r.URL.Query().Get("uri"))
			w.Write([]byte(`{}`))
		default:
			w.Write([]byte(`{}`))
		}
	}))
	defer plexSrv.Close()

	st, _ := plans.Open(t.TempDir())
	col := &Collector{P: plex.New(plexSrv.URL, "tok"), St: st}
	s := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	RegisterOverseerr(s, overseerr.New(seerr.URL, "key"), col)
	RegisterCollector(s, col)
	ct, stt := mcp.NewInMemoryTransports()
	ctx := context.Background()
	s.Connect(ctx, stt, nil)
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "overseerr_request_many", Arguments: map[string]any{
		"items":      []map[string]any{{"title": "Elf", "year": 2003}, {"title": "Klaus", "year": 2019}},
		"collection": "Christmas Favorites", "library": "Movies",
	}})
	if err != nil || res.IsError {
		t.Fatalf("request_many: %v %+v", err, res)
	}
	b, _ := json.Marshal(res.StructuredContent)
	out := string(b)
	if len(requested) != 2 {
		t.Fatalf("expected 2 requests, got %v", requested)
	}
	// Elf is already in Plex -> collection created now; Klaus waits.
	if !strings.Contains(out, `"added_now":["Elf (2003)"]`) || !strings.Contains(out, `"waiting_for_download":["Klaus (2019)"]`) {
		t.Fatalf("unexpected plex status: %s", out)
	}
	if len(collections) != 1 || !strings.Contains(members[0], "metadata/100") {
		t.Fatalf("collection not created with Elf: %v %v", collections, members)
	}

	// Klaus finishes downloading and appears in Plex; the next sync adds it to the existing collection.
	mu.Lock()
	inPlex = append(inPlex, `{"ratingKey":"200","title":"Klaus","type":"movie","guid":"plex://movie/bbb","Guid":[{"id":"tmdb://20"}]}`)
	mu.Unlock()
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "plex_sync_collections", Arguments: map[string]any{}})
	if err != nil || res.IsError {
		t.Fatalf("sync: %v %+v", err, res)
	}
	b, _ = json.Marshal(res.StructuredContent)
	if !strings.Contains(string(b), `"added_now":["Klaus (2019)"]`) || len(collections) != 1 || !strings.Contains(members[len(members)-1], "metadata/200") {
		t.Fatalf("sync did not add Klaus to the existing collection: %s %v", b, members)
	}

	// A further sync does nothing and does not re-add.
	n := len(members)
	cs.CallTool(ctx, &mcp.CallToolParams{Name: "plex_sync_collections", Arguments: map[string]any{}})
	if len(members) != n {
		t.Fatal("items were re-added")
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
