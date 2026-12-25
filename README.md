<p align="center">
  <img src="https://raw.githubusercontent.com/chrismuench/unraid-templates/main/icons/quartermarr.png" width="96" alt="Quartermarr">
</p>

<h1 align="center">Quartermarr</h1>

<p align="center">
  <a href="https://github.com/chrismuench/quartermarr-mcp/releases"><img src="https://img.shields.io/github/v/release/chrismuench/quartermarr-mcp?label=version" alt="Version"></a>
  <a href="https://github.com/chrismuench/quartermarr-mcp/actions/workflows/ci.yml"><img src="https://github.com/chrismuench/quartermarr-mcp/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/chrismuench/quartermarr-mcp/pkgs/container/quartermarr-mcp"><img src="https://img.shields.io/badge/docker-ghcr.io-2496ED?logo=docker&logoColor=white" alt="Docker"></a>
  <a href="docs/unraid.md"><img src="https://img.shields.io/badge/Unraid-template-F15A2C?logo=unraid&logoColor=white" alt="Unraid"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/chrismuench/quartermarr-mcp" alt="Go">
  <a href="LICENSE"><img src="https://img.shields.io/github/license/chrismuench/quartermarr-mcp" alt="License: MIT"></a>
</p>

> **An [MCP](https://modelcontextprotocol.io) server that lets your AI assistant run your media stack: request movies and shows in Overseerr or Seerr, build Plex collections, and check Sonarr and Radarr.**

## 💬 Just ask

> "Add Severance to Overseerr."
> "Find highly rated Christmas comedies, request them, and put them in a Plex collection called Christmas Favorites."
> "What's waiting for approval? Approve the Dune request."
> "Is anything stuck in the Radarr queue?"

## 🎯 Key features

- **🎬 One-step requests.** Say a title and it is requested. If the name is ambiguous (two *Dune*s), nothing is requested and you get the choices.
- **📚 Collections that fill themselves.** Request a list and the Plex collection is created now and filled in as each title finishes downloading.
- **✅ Approve or decline** pending requests from chat.
- **👤 Requests made as you.** It signs in to Overseerr with your Plex account, so your quota and approval rules apply. An admin API key is optional.
- **👀 Preview first.** Requests and collection changes take `dry_run`, so the assistant can show you what would happen.
- **🧩 Only what you use.** Each service is optional, and tools appear only for the ones you set up.
- **🏠 Stays on your home network.** No port forwarding, no Cloudflare, no public address needed.

## 🔒 Security

- **🔑 Always password-protected over the network.** A token is generated on first start and saved in the data folder. It goes in a header, never in the URL.
- **🛡️ Spec-level protection.** Cross-site browser requests are refused (the MCP spec's Origin check), and HTTP mode is stateless, so nothing is kept between calls.
- **🐳 Small, locked-down image.** Distroless, runs as a non-root user, contains only the Quartermarr binary.
- **🤐 Secrets stay out of errors.** API keys and tokens are removed from anything returned to the assistant.
- **🏷️ Labelled tools.** Every tool is marked read-only, additive or destructive, so your AI app can ask before running it. The only destructive ones remove titles from a Plex collection (never from the library) and approve or decline requests.
- **🤖 Automated checks.** CI runs `go vet`, the tests and an image build on every push; Dependabot sends one bundled update a month.

More in [Security](docs/security.md).

## 🛠️ Tools

**Overseerr / Seerr**

| Tool | What it's for |
|---|---|
| `overseerr_request_title` | Search and request in one step. Skips titles already requested or available. |
| `overseerr_search` | Search, showing what is already requested or available. |
| `overseerr_request_by_id` | Request a specific title after an ambiguous name. |
| `overseerr_list_requests` | Recent requests and their status, filtered by pending, approved and so on. |
| `overseerr_review_request` | Approve or decline a pending request. |

**Collections**

| Tool | What it's for |
|---|---|
| `overseerr_discover` | Find titles by keyword, genre, rating and year to build a list. |
| `overseerr_request_many` | Request up to 40 titles at once, and optionally queue them for a Plex collection. |
| `plex_plan_collection` | Queue titles for a collection; they are added as they arrive in Plex. |
| `plex_sync_collections` | Check Plex now for queued titles that have arrived. Also runs by itself every 15 minutes. |
| `plex_collection_plans` | Show queued collections and what is still downloading. |

**Plex**

| Tool | What it's for |
|---|---|
| `plex_libraries` | List libraries. |
| `plex_search` | Find titles in a library. |
| `plex_collections` | List collections, or the titles in one. |
| `plex_add_to_collection` | Add titles to a collection, creating it if needed. |
| `plex_remove_from_collection` | Remove titles from a collection. They stay in the library. |

**Sonarr and Radarr**

| Tool | What it's for |
|---|---|
| `sonarr_list` / `radarr_list` | What is in the library, with monitored and file status. |
| `sonarr_queue` / `radarr_queue` | What is downloading, with progress and errors. |
| `sonarr_search` / `radarr_search` | Tell Sonarr or Radarr to look for releases of something already in its library. |

Details and more example prompts: [Tools](docs/tools.md).

## 🚀 Quick start

### Option 1: Unraid (recommended)

In the Unraid terminal:

```sh
bash <(curl -fsSL https://raw.githubusercontent.com/chrismuench/quartermarr-mcp/main/scripts/unraid-setup.sh)
```

It gets your Plex token, asks for your Overseerr and Plex addresses, and prepares the template. Then **Docker**, **Add Container**, pick **quartermarr**, **Apply**. Full walk-through: [Unraid guide](docs/unraid.md).

### Option 2: Docker

```sh
docker run -d --name quartermarr -p 8080:8080 \
  -v /path/to/quartermarr:/data \
  -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=your-plex-token \
  ghcr.io/chrismuench/quartermarr-mcp:latest
```

**Docker Compose:**

```yaml
services:
  quartermarr:
    image: ghcr.io/chrismuench/quartermarr-mcp:latest
    container_name: quartermarr
    ports:
      - "8080:8080"
    volumes:
      - ./quartermarr:/data
    environment:
      - OVERSEERR_URL=http://192.168.1.10:5055
      - PLEX_URL=http://192.168.1.10:32400
      - PLEX_TOKEN=your-plex-token
    restart: unless-stopped
```

The auth token is printed in the logs on first start (`docker logs quartermarr`) and saved in `/data/token`.

### Option 3: On your own computer

```sh
go install github.com/chrismuench/quartermarr-mcp/src/cmd/quartermarr@latest
claude mcp add quartermarr -e OVERSEERR_URL=http://192.168.1.10:5055 \
  -e PLEX_URL=http://192.168.1.10:32400 -e PLEX_TOKEN=your-plex-token -- quartermarr
```

Your AI app starts it directly, so there is no port or token.

**🎟️ Need your Plex token?** Run `quartermarr plex-login` (or `docker run --rm -it ghcr.io/chrismuench/quartermarr-mcp plex-login`) and approve the sign-in in your browser.

## 🔌 Connect your AI

Use `http://<server-ip>:8080/mcp` with the header `Authorization: Bearer <token>`.

| App | How |
|---|---|
| **Claude Code** | `claude mcp add --transport http quartermarr http://<server-ip>:8080/mcp --header "Authorization: Bearer <token>"` |
| **Claude Desktop** | Its config file (`claude_desktop_config.json`), through [mcp-remote](https://github.com/geelen/mcp-remote): [config example](docs/unraid.md#claude-desktop-local-config). Not Settings, Connectors: that only takes https and cannot reach your home network. |
| **Open WebUI** | Admin Panel, Settings, External Tools: add an MCP server (Streamable HTTP) with the URL and token |
| **LibreChat** | `type: streamable-http` in `librechat.yaml`: [example](docs/unraid.md#open-webui-and-librechat) |
| **claude.ai, Claude phone apps** | Optional. These need a public HTTPS address: [how to do it safely](docs/unraid.md#optional-claudeai-in-a-browser-and-the-claude-phone-apps) |

## ⚙️ Configuration

| Variable | What it's for |
|---|---|
| `OVERSEERR_URL` | Overseerr or Seerr address |
| `OVERSEERR_API_KEY` | Optional. Requests are made as the admin. Leave empty to sign in with your Plex token instead. |
| `PLEX_URL`, `PLEX_TOKEN` | Plex address and token |
| `SONARR_URL`, `SONARR_API_KEY` | Optional |
| `RADARR_URL`, `RADARR_API_KEY` | Optional |
| `QUARTERMARR_URL` | Optional. Your address, e.g. `http://192.168.1.10:8080`, so the logs print ready-to-paste client settings. |
| `QUARTERMARR_AUTH_TOKEN` | Optional. Your own token (16+ characters) instead of a generated one. |

All variables: [Configuration](docs/configuration.md).

## 🔧 Troubleshooting

- **Check every service at once:** `quartermarr check` (in Docker: `docker exec quartermarr /quartermarr check`). It signs in to each service and files nothing.
- **Connection refused to Overseerr or Plex:** inside a container, `localhost` is the container itself. Use the server's LAN IP.
- **401 from your AI app:** the `Authorization: Bearer <token>` header is missing or wrong.
- **Is it up?** Open `http://<server-ip>:8080/healthz`. It should say `ok`.

More in [Troubleshooting](docs/troubleshooting.md).

## 📚 Documentation

- **[Getting started](docs/getting-started.md)**: stdio versus HTTP, step by step
- **[Unraid](docs/unraid.md)**: install, networking, connecting each AI app
- **[Tools](docs/tools.md)**: every tool and example prompts
- **[Configuration](docs/configuration.md)**: all settings and how Overseerr sign-in works
- **[Security](docs/security.md)** and **[Troubleshooting](docs/troubleshooting.md)**
- **[Releasing](docs/releasing.md)**: for maintainers

## 🧑‍💻 Development

```sh
go vet ./... && go test ./...
```

`src/cmd/quartermarr` is the entry point (stdio and HTTP), and `src/internal/` holds the Overseerr, Plex and \*arr clients and the tools. Built on the official [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk).

## 📄 License

MIT, see [LICENSE](LICENSE).

## 🙏 Acknowledgments

- [Overseerr](https://overseerr.dev/) and its successor [Seerr](https://github.com/seerr-team/seerr)
- [Plex](https://www.plex.tv/), [Sonarr](https://sonarr.tv/) and [Radarr](https://radarr.video/)
- [Model Context Protocol](https://modelcontextprotocol.io)
