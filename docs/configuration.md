# Configuration

All configuration is by environment variable. A service is enabled only when **both** its URL and key are set; tools for unset services do not appear.

| Variable | Required | Description |
|---|---|---|
| `OVERSEERR_URL` | with key | Base URL, e.g. `http://192.168.1.10:5055` |
| `OVERSEERR_API_KEY` | with URL | Overseerr, Settings, General |
| `PLEX_URL` | with token | e.g. `http://192.168.1.10:32400` |
| `PLEX_TOKEN` | with URL | Your Plex token |
| `SONARR_URL` / `SONARR_API_KEY` | optional | Sonarr, Settings, General |
| `RADARR_URL` / `RADARR_API_KEY` | optional | Radarr, Settings, General |
| `QUARTERMASTER_LISTEN` | optional | Address like `:8080`. Set it to serve MCP over HTTP at `/mcp`. Unset means stdio. The container image sets `:8080`. |
| `QUARTERMASTER_AUTH_TOKEN` | with `LISTEN` | Bearer token, at least 16 characters. Quartermaster refuses to start in HTTP mode without it. |

At least one service must be configured or the program exits with an error.

Health endpoint: `GET /healthz` (no auth, returns `ok`). The container `HEALTHCHECK` uses it.
