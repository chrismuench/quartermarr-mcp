# Quartermaster

An [MCP](https://modelcontextprotocol.io) server that lets an AI assistant run your media stack.
Say *"add Severance and Heat to Overseerr"* or *"put all the Alien movies in a Plex collection called Xenomorph"* and it happens.

One small Go binary. Each service is optional: Quartermaster only exposes tools for the ones you configure.

## What it can do

| Service | Tools |
|---|---|
| **Overseerr** | `overseerr_request_title` (search + request in one step), `overseerr_search`, `overseerr_request_by_id`, `overseerr_list_requests` |
| **Plex** | `plex_libraries`, `plex_search`, `plex_collections`, `plex_add_to_collection` (creates the collection if needed), `plex_remove_from_collection` |
| **Sonarr** | `sonarr_list`, `sonarr_queue`, `sonarr_search` |
| **Radarr** | `radarr_list`, `radarr_queue`, `radarr_search` |

`overseerr_request_title` is built so it "just works":

- It finds the best match and requests it in one call.
- If the name is ambiguous (two *Dune*s), it requests **nothing** and returns candidates, so the assistant can ask you or retry with a year.
- It skips titles that are already requested or available.
- TV requests cover all seasons unless you name some.

## Install

You need Go 1.26+ (or use Docker below).

```sh
go install github.com/chrismuench/quartermaster-mcp/cmd/quartermaster@latest
```

### Configure

Set environment variables for the services you use:

| Variable | Where to find it |
|---|---|
| `OVERSEERR_URL`, `OVERSEERR_API_KEY` | Overseerr → Settings → General |
| `PLEX_URL`, `PLEX_TOKEN` | [Finding your Plex token](https://support.plex.tv/articles/204059436-finding-an-authentication-token-x-plex-token/) |
| `SONARR_URL`, `SONARR_API_KEY` | Sonarr → Settings → General |
| `RADARR_URL`, `RADARR_API_KEY` | Radarr → Settings → General |

URLs look like `http://192.168.1.10:5055` (no trailing path).

### Claude Code

```sh
claude mcp add quartermaster \
  -e OVERSEERR_URL=http://localhost:5055 -e OVERSEERR_API_KEY=... \
  -e PLEX_URL=http://localhost:32400 -e PLEX_TOKEN=... \
  -- quartermaster
```

### Claude Desktop (and other clients)

```json
{
  "mcpServers": {
    "quartermaster": {
      "command": "quartermaster",
      "env": {
        "OVERSEERR_URL": "http://localhost:5055",
        "OVERSEERR_API_KEY": "...",
        "PLEX_URL": "http://localhost:32400",
        "PLEX_TOKEN": "..."
      }
    }
  }
}
```

### Docker

```sh
docker build -t quartermaster .
docker run -i --rm -e OVERSEERR_URL=... -e OVERSEERR_API_KEY=... quartermaster
```

## Safety

- The Overseerr API key can request media as an admin; the Plex token has full access to your server. Treat them as secrets and keep Quartermaster on your own machine or network.
- Tools are annotated read-only / additive / destructive so clients can prompt accordingly. The only destructive tool is `plex_remove_from_collection`, and it removes titles from a collection, not from your library.
- Secrets are redacted from error messages.

## Notes

- Works with Overseerr and should work with its successor Seerr (same API).
- Plex collections are created as regular (non-smart) collections.

## Development

```sh
go test ./...
go vet ./...
```

## License

MIT
