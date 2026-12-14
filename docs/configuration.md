# Configuration

All configuration is by environment variable. A service is enabled only when **both** its URL and key are set; tools for unset services do not appear.

| Variable | Required | Description |
|---|---|---|
| `OVERSEERR_URL` | to enable Overseerr | Base URL, e.g. `http://192.168.1.10:5055` |
| `OVERSEERR_API_KEY` | optional | Overseerr, Settings, General. If set, requests are made as the admin who owns the key. If unset, Quartermaster signs in with `PLEX_TOKEN` instead (see below). |
| `PLEX_URL` | with token | e.g. `http://192.168.1.10:32400` |
| `PLEX_TOKEN` | with URL | Your Plex token |
| `SONARR_URL` / `SONARR_API_KEY` | optional | Sonarr, Settings, General |
| `RADARR_URL` / `RADARR_API_KEY` | optional | Radarr, Settings, General |
| `QUARTERMASTER_LISTEN` | optional | Address like `:8080`. Set it to serve MCP over HTTP at `/mcp`. Unset means stdio. The container image sets `:8080`. |
| `QUARTERMASTER_AUTH_TOKEN` | with `LISTEN` | Bearer token, at least 16 characters. Quartermaster refuses to start in HTTP mode without it. |

## How Overseerr login works

- **Plex sign-in (recommended for your own client).** Set `OVERSEERR_URL` and `PLEX_TOKEN`, and leave `OVERSEERR_API_KEY` empty. Quartermaster signs in the way the Overseerr website does, using your Plex token, and keeps the session (signing in again if it expires). Requests are made as you, with your quota and approval rules. You must already be an Overseerr user, which means you have signed in to Overseerr with Plex at least once.
- **API key (shared or admin setups).** If `OVERSEERR_API_KEY` is set it wins. Requests are made as the admin who owns the key and are normally auto-approved. Use this for a shared Unraid container.

At least one service must be configured or the program exits with an error.

Health endpoint: `GET /healthz` (no auth, returns `ok`). The container `HEALTHCHECK` uses it.
