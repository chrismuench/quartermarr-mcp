# Getting started

Quartermaster runs in one of two modes.

| Mode | Use it when | How |
|---|---|---|
| **stdio** (default for the binary) | The AI client runs on the same machine and starts Quartermaster itself | Client launches `quartermaster` |
| **HTTP** (default in the container) | Quartermaster runs on a server (Unraid, a NAS, a VM) and clients connect over the network | Set `QUARTERMASTER_LISTEN` and `QUARTERMASTER_AUTH_TOKEN` |

## 1. Gather your keys

Your Plex token ([how to find it](https://support.plex.tv/articles/204059436-finding-an-authentication-token-x-plex-token/)) is all you need for Overseerr and Plex: Quartermaster signs in to Overseerr with it, so your requests are made as you. Optionally add the Sonarr and Radarr keys (Settings, General). For a shared server where everyone should act as admin, use an Overseerr API key instead (Settings, General).

## 2a. Local (stdio)

```sh
go install github.com/chrismuench/quartermaster-mcp/src/cmd/quartermaster@latest
```

Claude Code:

```sh
claude mcp add quartermaster \
  -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... \
  -- quartermaster
```

Claude Desktop, in `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "quartermaster": {
      "command": "quartermaster",
      "env": {
        "OVERSEERR_URL": "http://192.168.1.10:5055",
                "PLEX_URL": "http://192.168.1.10:32400",
        "PLEX_TOKEN": "..."
      }
    }
  }
}
```

## 2b. Server (HTTP)

Run the container (see [Unraid](unraid.md) for the Unraid way):

```sh
docker run -d --name quartermaster -p 8080:8080 \
  -e QUARTERMASTER_AUTH_TOKEN=$(openssl rand -hex 24) \
  -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... \
  ghcr.io/chrismuench/quartermaster-mcp:latest
```

Connect Claude Code:

```sh
claude mcp add --transport http quartermaster http://192.168.1.10:8080/mcp \
  --header "Authorization: Bearer <your token>"
```

## 3. Try it

> Request Severance in Overseerr.
> Make a Plex collection called "Heist Night" in Movies with Heat, Ocean's Eleven and Inside Man.
