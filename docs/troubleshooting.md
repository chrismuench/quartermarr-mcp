# Troubleshooting

**"no services configured"**: set both the URL and key for at least one service.

**"QUARTERMASTER_AUTH_TOKEN ... is required"**: HTTP mode needs a token of 16+ characters. For stdio in Docker, clear the listen address: `docker run -i --rm -e QUARTERMASTER_LISTEN= ...`.

**HTTP 401 from the client**: the `Authorization: Bearer <token>` header is missing or wrong.

**Tool errors like `HTTP 401` or `HTTP 403`**: the Overseerr, Plex or *arr key is wrong.

**Connection refused or timeouts to a service**: inside a container use the server's LAN IP, not `localhost`. Check that the container can reach the service's port.

**Plex: "no Plex library named ..."**: the error lists the available library names. Names are matched case-insensitively.

**Plex: a title is in `not_found`**: it is not in Plex yet, or the name matches several items. Use the exact title.

**Overseerr: `needs_choice`**: more than one match. Give a year or use `overseerr_request_by_id`.

**Overseerr request fails after a match**: the title may be blocked, or your Overseerr user may lack request permission or quota.
