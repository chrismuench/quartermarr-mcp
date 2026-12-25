# Security

- **Keys are powerful.** The Overseerr API key acts as an admin (Plex sign-in mode instead limits Overseerr actions to your own user), the Plex token has full access to your server, and Sonarr/Radarr keys can change those apps. Quartermarr only uses the API calls listed in [Tools](tools.md), but the keys themselves allow more.
- **HTTP mode always uses a bearer token** (16+ characters, compared in constant time). If you do not set one, a random 192-bit token is generated, saved with owner-only permissions and printed once in the logs, so treat the container logs as sensitive. Traffic is plain HTTP, so keep it on a trusted network or put TLS in front.
- **Browser requests from other sites are refused.** `/mcp` rejects cross-site browser requests (the MCP spec's Origin check), so a web page you visit cannot use your browser to reach Quartermarr on your LAN.
- **No sessions.** HTTP mode is stateless: every request is checked and handled on its own, and nothing is kept in memory between calls.
- **Secrets stay out of errors.** API keys and tokens are redacted from error text returned to the assistant.
- **Tool hints.** Every tool has a title and is marked read-only, additive, or destructive (and idempotent where repeating a call changes nothing), so clients can ask before running them. Only `plex_remove_from_collection` is destructive, and it never deletes media. The server also sends instructions telling the assistant to confirm removals and to treat titles and descriptions as data.
- **Prompt injection.** Titles and descriptions come from outside services and could contain text meant to steer the assistant. Review requests your assistant proposes in unusual situations.
- **Container.** The image is distroless, runs as a non-root user, and contains only the Quartermarr binary.

Report vulnerabilities privately via GitHub's "Report a vulnerability" on the Security tab.
