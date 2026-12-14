// Command quartermaster is an MCP server for Overseerr, Sonarr, Radarr and Plex.
package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/chrismuench/quartermaster-mcp/src/internal/arr"
	"github.com/chrismuench/quartermaster-mcp/src/internal/overseerr"
	"github.com/chrismuench/quartermaster-mcp/src/internal/plex"
	"github.com/chrismuench/quartermaster-mcp/src/internal/tools"
)

var version = "dev"

func main() {
	log.SetFlags(0)
	log.SetPrefix("quartermaster: ")
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck())
	}
	s := mcp.NewServer(&mcp.Implementation{Name: "quartermaster", Version: version}, nil)

	var enabled []string
	if u, k, pt := os.Getenv("OVERSEERR_URL"), os.Getenv("OVERSEERR_API_KEY"), os.Getenv("PLEX_TOKEN"); u != "" {
		switch {
		case k != "":
			tools.RegisterOverseerr(s, overseerr.New(u, k))
			enabled = append(enabled, "overseerr (api key)")
		case pt != "":
			tools.RegisterOverseerr(s, overseerr.NewWithPlexToken(u, pt))
			enabled = append(enabled, "overseerr (plex sign-in)")
		default:
			log.Print("OVERSEERR_URL is set but there is neither OVERSEERR_API_KEY nor PLEX_TOKEN; Overseerr disabled")
		}
	}
	if u, k := os.Getenv("SONARR_URL"), os.Getenv("SONARR_API_KEY"); u != "" && k != "" {
		tools.RegisterArr(s, arr.New(arr.Sonarr, u, k))
		enabled = append(enabled, "sonarr")
	}
	if u, k := os.Getenv("RADARR_URL"), os.Getenv("RADARR_API_KEY"); u != "" && k != "" {
		tools.RegisterArr(s, arr.New(arr.Radarr, u, k))
		enabled = append(enabled, "radarr")
	}
	if u, t := os.Getenv("PLEX_URL"), os.Getenv("PLEX_TOKEN"); u != "" && t != "" {
		tools.RegisterPlex(s, plex.New(u, t))
		enabled = append(enabled, "plex")
	}
	if len(enabled) == 0 {
		log.Fatal("no services configured; set OVERSEERR_URL + OVERSEERR_API_KEY, SONARR_*, RADARR_*, and/or PLEX_URL + PLEX_TOKEN")
	}
	log.Printf("%s starting with: %v", version, enabled)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if addr := os.Getenv("QUARTERMASTER_LISTEN"); addr != "" {
		serveHTTP(ctx, s, addr)
		return
	}
	if err := s.Run(ctx, &mcp.StdioTransport{}); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

// serveHTTP exposes the server over streamable HTTP at /mcp, guarded by a bearer token.
// It refuses to start without a token because the server holds admin credentials.
func serveHTTP(ctx context.Context, s *mcp.Server, addr string) {
	token := os.Getenv("QUARTERMASTER_AUTH_TOKEN")
	if len(token) < 16 {
		log.Fatal("QUARTERMASTER_AUTH_TOKEN (at least 16 characters) is required when QUARTERMASTER_LISTEN is set")
	}
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil)
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") })
	mux.Handle("/mcp", requireToken(token, mcpHandler))
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	log.Printf("listening on %s (endpoint /mcp, bearer token required)", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func requireToken(token string, next http.Handler) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("Authorization"))
		if subtle.ConstantTimeCompare(got, want) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // tool calls are tiny; cap request bodies at 1 MiB
		next.ServeHTTP(w, r)
	})
}

// healthcheck is used by the container HEALTHCHECK (the image has no curl).
func healthcheck() int {
	addr := os.Getenv("QUARTERMASTER_LISTEN")
	if addr == "" {
		return 0
	}
	if addr[0] == ':' {
		addr = "127.0.0.1" + addr
	}
	resp, err := http.Get("http://" + addr + "/healthz")
	if err != nil || resp.StatusCode != 200 {
		return 1
	}
	return 0
}
