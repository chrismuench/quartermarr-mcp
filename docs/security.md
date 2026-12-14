# Security

- **Keys are powerful.** The Overseerr API key acts as an admin (Plex sign-in mode instead limits Overseerr actions to your own user), the Plex token has full access to your server, and Sonarr/Radarr keys can change those apps. Quartermarr only uses the API calls listed in [Tools](tools.md), but the keys themselves allow more.
- **HTTP mode always uses a bearer token** (16+ characters, compared in constant time). If you do not set one, a random 192-bit token is generated, saved with owner-only permissions and printed once in the logs, so treat the container logs as sensitive. Traffic is plain HTTP, so keep it on a trusted network or put TLS in front.
- **Secrets stay out of errors.** API keys and tokens are redacted from error text returned to the assistant.
- **Tool hints.** Tools are marked read-only, additive, or destructive so clients can ask before running them. Only `plex_remove_from_collection` is destructive, and it never deletes media.
- **Prompt injection.** Titles and descriptions come from outside services and could contain text meant to steer the assistant. Review requests your assistant proposes in unusual situations.
- **Container.** The image is distroless, runs as a non-root user, and contains only the Quartermarr binary.

Report vulnerabilities privately via GitHub's "Report a vulnerability" on the Security tab.
