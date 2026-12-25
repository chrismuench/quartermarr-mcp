# Quartermarr

An [MCP](https://modelcontextprotocol.io) server that lets an AI assistant run your media stack.

> "Add Severance to Overseerr."
> "Put all the Alien movies in a Plex collection called Xenomorph."
> "Is anything stuck in the Radarr queue?"

One small Go binary or container. Each service is optional: Quartermarr only offers tools for the ones you configure.

## What it can do

| Service | Tools |
|---|---|
| **Overseerr** | `overseerr_request_title` (search and request in one step), `overseerr_search`, `overseerr_request_by_id`, `overseerr_list_requests`, `overseerr_review_request` (approve or decline) |
| **Collections** | `overseerr_discover`, `overseerr_request_many` (with `collection`), `plex_plan_collection`, `plex_sync_collections`, `plex_collection_plans`: request a list and the Plex collection fills in as downloads finish |
| **Plex** | `plex_libraries`, `plex_search`, `plex_collections`, `plex_add_to_collection` (creates the collection if needed), `plex_remove_from_collection` |
| **Sonarr** | `sonarr_list`, `sonarr_queue`, `sonarr_search` |
| **Radarr** | `radarr_list`, `radarr_queue`, `radarr_search` |

`overseerr_request_title`, `overseerr_request_many`, `plex_add_to_collection` and `plex_remove_from_collection` take `dry_run`, so the assistant can show you what would happen first.

`overseerr_request_title` is meant to just work: it requests the best match, but if a name is ambiguous (two *Dune*s) it requests nothing and returns candidates. It skips titles that are already requested or available.

## Quick start

On your own computer (stdio, simplest: nothing to authenticate):

```sh
go install github.com/chrismuench/quartermarr-mcp/src/cmd/quartermarr@latest
# signs in to Overseerr with your Plex token, so requests are made as you
claude mcp add quartermarr -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... -- quartermarr
```

Need your Plex token? Run `quartermarr plex-login`. To check things work without changing anything: `quartermarr check`.

As a shared server (Docker or Unraid, HTTP; a token is generated on first start and shown in the logs):

```sh
docker run -d --name quartermarr -p 8080:8080 \
  -e OVERSEERR_URL=http://192.168.1.10:5055 -e OVERSEERR_API_KEY=... \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... \
  ghcr.io/chrismuench/quartermarr-mcp:latest

claude mcp add --transport http quartermarr http://192.168.1.10:8080/mcp \
  --header "Authorization: Bearer <token from the container logs>"
```

## Documentation

- [Getting started](docs/getting-started.md)
- [Configuration](docs/configuration.md)
- [Tools and example prompts](docs/tools.md)
- [Unraid](docs/unraid.md) (template in [chrismuench/unraid-templates](https://github.com/chrismuench/unraid-templates))
- [Security](docs/security.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Releasing](docs/releasing.md)

## Safety in one paragraph

Your Overseerr key and Plex token are powerful. Keep Quartermarr on your LAN or VPN. Never forward its port on your router. claude.ai needs a public HTTPS address, so use a tunnel for that, as described in [Unraid](docs/unraid.md#optional-claudeai-in-a-browser-and-the-claude-phone-apps). HTTP mode will not start without a bearer token. The only destructive tool removes titles from a Plex collection, never from your library. See [Security](docs/security.md).

## Development

```
src/cmd/quartermarr   entry point (stdio and HTTP)
src/internal/           api client, overseerr, plex, arr, tools
```

```sh
go vet ./... && go test ./...
```

Works with Overseerr and should work with its successor Seerr (same API).

## License

MIT
