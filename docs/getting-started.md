# Getting started

Quartermarr runs in one of two modes.

| Mode | Use it when | How |
|---|---|---|
| **stdio** (default for the binary) | The AI client runs on the same machine and starts Quartermarr itself | Client launches `quartermarr` |
| **HTTP** (default in the container) | Quartermarr runs on a server (Unraid, a NAS, a VM) and clients connect over the network | Set `QUARTERMARR_LISTEN` and `QUARTERMARR_AUTH_TOKEN` |

## 1. Get your Plex token

Plex has no "API key"; its equivalent is called the X-Plex-Token. Easiest way: run

```sh
quartermarr plex-login
```

It prints a link. Open it, approve the sign-in, and the token is printed in your terminal. Nothing is saved.

Manual way (from [Plex support](https://support.plex.tv/articles/204059436-finding-an-authentication-token-x-plex-token/)): in Plex Web open any title, click the three dots, **Get Info**, **View XML**, and copy the `X-Plex-Token=` value from the address bar.

## 2. Gather your other keys

Your Plex token (step 1) is all you need for Overseerr and Plex: Quartermarr signs in to Overseerr with it, so your requests are made as you. Optionally add the Sonarr and Radarr keys (Settings, General). For a shared server where everyone should act as admin, use an Overseerr API key instead (Settings, General).

## 3a. Local (stdio)

```sh
go install github.com/chrismuench/quartermarr-mcp/src/cmd/quartermarr@latest
```

Claude Code:

```sh
claude mcp add quartermarr \
  -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... \
  -- quartermarr
```

Claude Desktop, in `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "quartermarr": {
      "command": "quartermarr",
      "env": {
        "OVERSEERR_URL": "http://192.168.1.10:5055",
                "PLEX_URL": "http://192.168.1.10:32400",
        "PLEX_TOKEN": "..."
      }
    }
  }
}
```

## 3b. Server (HTTP)

Run the container (see [Unraid](unraid.md) for the Unraid way):

```sh
docker run -d --name quartermarr -p 8080:8080 \
  -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=... \
  ghcr.io/chrismuench/quartermarr-mcp:latest
```

The first start generates a token, saves it in the container's `/data/token` and prints it once in the logs (`docker logs quartermarr`). Mount a volume at `/data` so it survives recreation. Connect Claude Code:

```sh
claude mcp add --transport http quartermarr http://192.168.1.10:8080/mcp \
  --header "Authorization: Bearer <token from the container logs>"
```

## 4. Check it

With the same variables set, `quartermarr check` signs in to each service and prints who it is acting as. It files nothing.

## 5. Try it

> Request Severance in Overseerr.
> Make a Plex collection called "Heist Night" in Movies with Heat, Ocean's Eleven and Inside Man.
