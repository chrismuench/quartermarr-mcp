# Unraid

## Option A: use the template (easiest)

1. Open the Unraid terminal (top-right `>_` icon) and run:

   ```sh
   wget -O /boot/config/plugins/dockerMan/templates-user/my-quartermarr.xml \
     https://raw.githubusercontent.com/chrismuench/quartermarr-mcp/main/unraid/quartermarr.xml
   ```
2. Go to **Docker**, **Add Container**, and choose **quartermarr** from the **Template** dropdown (under "User templates").
3. Fill in:
   - **Auth token**: leave empty. A token is generated on first start (see "Connect your client").
   - **Overseerr/Seerr URL and API key**, **Plex URL and token**. Sonarr and Radarr are under Show more settings.
   - Use your Unraid server's LAN address in the URLs, for example `http://192.168.1.10:5055`. `localhost` inside a container means the container itself.
   - If port 8080 is already used by another app, change the **host** side of the port (for example 8099). Leave the container side at 8080.
4. **Apply**.

## Option B: no template

**Add Container**, then:

- Name `quartermarr`
- Repository `ghcr.io/chrismuench/quartermarr-mcp:latest`
- Add a Port: container 8080, host 8080
- Add a Path: container `/data`, host `/mnt/user/appdata/quartermarr`
- Extra Parameters: `--user 99:100` (so it can write to appdata)
- Add Variables from the [configuration table](configuration.md)

## Connect your client

On first start Quartermarr generates a token, saves it in the appdata folder (`/mnt/user/appdata/quartermarr/token`) and prints it once in the container logs (Docker tab, container menu, Logs). Copy it from either place. To choose your own, set the Auth token field (16+ characters).

```sh
claude mcp add --transport http quartermarr http://<unraid-ip>:8080/mcp \
  --header "Authorization: Bearer <your token>"
```

Check it is up: open `http://<unraid-ip>:8080/healthz` in a browser, which should say `ok`.

## Updating

Unraid shows an update badge when a new `latest` image is published. Click **apply update**. Pin a version by using a tag such as `:0.1.0` as the repository tag.

## Do not expose it to the internet

Anyone with the token can request media and edit your Plex collections. Keep port 8080 on your LAN or behind a VPN such as Tailscale or WireGuard. If you must put it behind a reverse proxy, use HTTPS and keep the token.
