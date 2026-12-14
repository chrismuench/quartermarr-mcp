# Quartermaster

An [MCP](https://modelcontextprotocol.io) server that lets an AI assistant run your media stack.

> "Add Severance to Overseerr."
> "Put all the Alien movies in a Plex collection called Xenomorph."
> "Is anything stuck in the Radarr queue?"

One small Go binary or container. Each service is optional: Quartermaster only offers tools for the ones you configure.

## What it can do

| Service | Tools |
|---|---|
| **Overseerr** | `overseerr_request_title` (search and request in one step), `overseerr_search`, `overseerr_request_by_id`, `overseerr_list_requests` |
| **Plex** | `plex_libraries`, `plex_search`, `plex_collections`, `plex_add_to_collection` (creates the collection if needed), `plex_remove_from_collection` |
| **Sonarr** | `sonarr_list`, `sonarr_queue`, `sonarr_search` |
| **Radarr** | `radarr_list`, `radarr_queue`, `radarr_search` |

`overseerr_request_title` is meant to just work: it requests the best match, but if a name is ambiguous (two *Dune*s) it requests nothing and returns candidates. It skips titles that are already requested or available.

## Quick start

Docker or Unraid (HTTP, token protected):

```sh
docker run -d --name quartermaster -p 8080:8080 \
  -e QUARTERMASTER_AUTH_TOKEN=$(openssl rand -hex 24) \
  -e OVERSEERR_URL=http://192.168.1.10:5055 -e OVERSEERR_API_KEY=... \  # shared server: acts as admin
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... \
  ghcr.io/chrismuench/quartermaster-mcp:latest

claude mcp add --transport http quartermaster http://192.168.1.10:8080/mcp \
  --header "Authorization: Bearer <your token>"
```

Local binary (stdio):

```sh
go install github.com/chrismuench/quartermaster-mcp/src/cmd/quartermaster@latest
# signs in to Overseerr with your Plex token, so requests are made as you
claude mcp add quartermaster -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... -- quartermaster
```

## Documentation

- [Getting started](docs/getting-started.md)
- [Configuration](docs/configuration.md)
- [Tools and example prompts](docs/tools.md)
- [Unraid](docs/unraid.md) (template included in `unraid/`)
- [Security](docs/security.md)
- [Troubleshooting](docs/troubleshooting.md)
- [Releasing](docs/releasing.md)

## Safety in one paragraph

Your Overseerr key and Plex token are powerful. Keep Quartermaster on your LAN or VPN, never on the open internet. HTTP mode will not start without a bearer token. The only destructive tool removes titles from a Plex collection, never from your library. See [Security](docs/security.md).

## Development

```
src/cmd/quartermaster   entry point (stdio and HTTP)
src/internal/           api client, overseerr, plex, arr, tools
```

```sh
go vet ./... && go test ./...
```

Works with Overseerr and should work with its successor Seerr (same API).

## License

MIT
