# Unraid

Quartermarr runs on Unraid as a small container that your AI app connects to over your home network. Nothing is opened to the internet: no port forwarding, no Cloudflare, no public address. These steps take about ten minutes.

## What you need

- Overseerr (or Seerr) and/or Plex running and reachable from Unraid. Sonarr and Radarr are optional.
- Your **Plex token**. Plex calls it the X-Plex-Token; there is no API key. Easiest way: open the Unraid terminal (the `>_` icon, top right) and run

  ```sh
  docker run --rm -it ghcr.io/chrismuench/quartermarr-mcp plex-login
  ```

  It prints a link. Open it, approve the sign-in, and the token is printed in the terminal. Nothing is saved. The manual way is in [Getting started](getting-started.md#1-get-your-plex-token).
- Optional: an Overseerr API key (Overseerr, Settings, General). Without one, Quartermarr signs in to Overseerr with your Plex token and requests are made as you. With one, requests are made as the admin. See [How Overseerr login works](configuration.md#how-overseerr-login-works).

## Install

**Quickest:** in the Unraid terminal, run

```sh
bash <(curl -fsSL https://raw.githubusercontent.com/chrismuench/quartermarr-mcp/main/scripts/unraid-setup.sh)
```

It creates the appdata folder, gets your Plex token (you approve in your browser), asks for your Overseerr and Plex addresses, and saves a filled-in template. Then do steps 2 to 5 below. ([Read the script](../scripts/unraid-setup.sh) first if you like; it changes nothing else.)

**By hand:**

Once Quartermarr is listed in Community Applications, search for it in the **Apps** tab, then continue at step 3 (still run the `mkdir` and `chown` from step 1 first). Until then, add the template by hand:

1. In the Unraid terminal, create the appdata folder and download the template:

   ```sh
   mkdir -p /mnt/user/appdata/quartermarr
   chown 99:100 /mnt/user/appdata/quartermarr
   wget -O /boot/config/plugins/dockerMan/templates-user/my-quartermarr.xml \
     https://raw.githubusercontent.com/chrismuench/unraid-templates/main/templates/quartermarr.xml
   ```

   The `chown` matters. The container runs as `nobody:users` (99:100) like most Unraid apps. If Unraid creates the folder itself it is owned by root, the token cannot be saved, and you get a new token on every restart.

2. Go to **Docker**, **Add Container**, and pick **quartermarr** from the **Template** dropdown (under "User templates").

3. Fill in the services you use. Leave the rest empty.
   - **Overseerr URL** and **Plex URL**: use your Unraid server's LAN IP, for example `http://192.168.1.10:5055` and `http://192.168.1.10:32400`. Not `localhost`: inside a container that means the container itself. Also see [Networking](#networking).
   - **Plex token**: from the step above.
   - **Overseerr API key**: optional, see above.
   - Sonarr, Radarr, your own auth token and the collection sync interval are under **Show more settings**.
   - **MCP port**: if 8080 is already used by another app, change the **host** port (for example to 8099) and leave the container port at 8080.
   - **Address for your AI app**: `http://<unraid-ip>:<MCP port>`, for example `http://192.168.1.10:8099`. The container cannot see which host port you picked, so this is how the logs know your real address. It is only used to print ready-to-paste settings.

4. Click **Apply**.

5. Check it. In the Docker tab, click the quartermarr icon, then **WebUI**. The page should say `ok`. Then click **Logs**. You should see `starting with: [overseerr plex]` (or whichever services you set) and, on the first start only, a line starting `AUTH TOKEN`. Copy the token. It is also saved in `/mnt/user/appdata/quartermarr/token` (`cat` it from the Unraid terminal). Below it, the logs show ready-to-paste settings for Claude Code and Claude Desktop with your address filled in.

6. Optional: check that it can sign in to each service. In the Unraid terminal:

   ```sh
   docker exec quartermarr /quartermarr check
   ```

   It prints who it is acting as in each service and files nothing. The container has no shell, so the **Console** button does nothing. Use `docker exec ... /quartermarr <command>` instead.

## Networking

The template uses the default **bridge** network. That works for nearly everyone as long as the URLs use the server's LAN IP.

- **Your apps are on a custom Docker network** (often called `proxynet`, used with SWAG or Nginx Proxy Manager): set Quartermarr's **Network Type** to the same network. Then you can use container names, for example `http://overseerr:5055` and `http://plex:32400`.
- **Plex uses host networking** (the usual Plex setup): use the LAN IP, `http://192.168.1.10:32400`.
- **A container has its own IP on `br0`**: use that container's IP. Containers on `br0` cannot reach the Unraid host itself unless **Settings, Docker, Host access to custom networks** is on.

## Connect your AI

Your AI app talks straight to Quartermarr on your home network. Your MCP endpoint is `http://<unraid-ip>:8080/mcp`, and every request needs the header `Authorization: Bearer <token>`.

This works for apps that run on your own computer: Claude Code, Claude Desktop, Open WebUI, LibreChat and similar. The only exceptions are claude.ai in a browser and the Claude phone apps. They connect from Anthropic's servers, so they cannot see your home network (see the [last section](#optional-claudeai-in-a-browser-and-the-claude-phone-apps)).

### Claude Code

```sh
claude mcp add --transport http quartermarr http://192.168.1.10:8080/mcp \
  --header "Authorization: Bearer <token>"
```

### Claude Desktop (local config)

Do **not** use **Settings, Connectors** (or **Add custom connector**). That screen only accepts `https://` addresses, because connectors are reached from Anthropic's servers, and those cannot see your home network. Use the config file instead. Settings menus change between versions, so open the file directly:

- **Mac**, in Terminal:
  ```sh
  mkdir -p ~/Library/Application\ Support/Claude
  touch ~/Library/Application\ Support/Claude/claude_desktop_config.json
  open -e ~/Library/Application\ Support/Claude/claude_desktop_config.json
  ```
- **Windows**: press Win+R and run `notepad %APPDATA%\Claude\claude_desktop_config.json`.

After saving, quit Claude Desktop completely (Cmd+Q on a Mac) and reopen it.

The config file only starts local programs, so use [mcp-remote](https://github.com/geelen/mcp-remote) (needs Node.js) as a bridge. In `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "quartermarr": {
      "command": "npx",
      "args": [
        "mcp-remote", "http://192.168.1.10:8080/mcp",
        "--header", "Authorization:${AUTH_HEADER}",
        "--allow-http"
      ],
      "env": { "AUTH_HEADER": "Bearer <token>" }
    }
  }
}
```

Write `Authorization:${AUTH_HEADER}` with no space, as shown; the space goes in the env value. This avoids a Windows argument bug. `--allow-http` is needed because the address is plain HTTP. That is fine on your own LAN or Tailscale.

### Open WebUI and LibreChat

- **Open WebUI** (0.6.31 or later): **Admin Panel**, **Settings**, **External Tools**, add an MCP server using Streamable HTTP with the URL above, and give it the token as a Bearer token.
- **LibreChat**, in `librechat.yaml`, then restart LibreChat:

  ```yaml
  mcpServers:
    quartermarr:
      type: streamable-http
      url: http://192.168.1.10:8080/mcp
      headers:
        Authorization: "Bearer ${QUARTERMARR_TOKEN}"
  ```

### Away from home

Use Tailscale or WireGuard on your laptop, and use the server's Tailscale IP (or its LAN address over WireGuard) in the same settings. Still nothing is opened to the internet.

### Optional: claude.ai in a browser and the Claude phone apps

Skip this unless you need it. These apps, and connectors added under Claude Desktop's **Settings, Connectors**, connect from Anthropic's servers, not from your device. So Quartermarr would need a public **HTTPS** address. Using Claude Code or Claude Desktop with the setup above avoids all of this. If you do want it, never forward port 8080 on your router. Use one of these:

- **Tailscale Funnel**, with the Tailscale plugin installed on Unraid. In the Unraid terminal run `tailscale funnel --bg 8080`. The first time, it prints a link to turn Funnel on for your tailnet. Your address is `https://<server>.<tailnet>.ts.net/mcp`. Run `tailscale funnel reset` to turn it off. Unraid's per-container **Use Tailscale** switch does not work with this image, because the image has no shell.
- **Cloudflare Tunnel**, with a `cloudflared` container: add a public hostname that points to `http://<unraid-ip>:8080`.
- **A reverse proxy you already run** (SWAG or Nginx Proxy Manager) with a valid HTTPS certificate.

Then in Claude: **Settings**, **Connectors**, **Add custom connector**. Enter the HTTPS URL ending in `/mcp`, choose no sign-in, and add the request header `Authorization` with the value `Bearer <token>`.

The token is then the only thing protecting it from the internet. Keep it secret. If it leaks, delete `/mnt/user/appdata/quartermarr/token` and restart the container to get a new one, then update your clients.

## Updating

- **New version**: Unraid shows **update ready** on the Docker tab when a new `latest` image is out. Click it, then **apply update**. To stay on one version, set the repository to a tag such as `ghcr.io/chrismuench/quartermarr-mcp:0.5.1`.
- **New template settings**: Unraid copies the template once, at install. Settings added to the template later do not show up in your existing container. Add them by hand (**Edit**, **Add another Path, Port, Variable**) using the names in [Configuration](configuration.md). Or download the template again (install step 1, without the `mkdir` and `chown`), then re-create the container from it. Your appdata and token are kept.

## Unraid problems

- **The token changes after every restart.** The logs say `could not save the token`. Run `chown 99:100 /mnt/user/appdata/quartermarr` and restart the container.
- **Connection refused or timeouts to Overseerr or Plex.** The URL probably says `localhost` or a container name on the wrong network. See [Networking](#networking).
- **The container stops right away.** The logs say `no services configured`. Fill in a URL, plus its key or token, for at least one service.
- **Console does nothing.** This is expected, because the image has no shell. Use `docker exec quartermarr /quartermarr check`.

More in [Troubleshooting](troubleshooting.md).
