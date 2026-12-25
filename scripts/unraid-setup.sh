#!/bin/bash
# Quartermarr setup for Unraid. Run it in the Unraid terminal (the >_ icon, top right):
#
#   bash <(curl -fsSL https://raw.githubusercontent.com/chrismuench/quartermarr-mcp/main/scripts/unraid-setup.sh)
#
# It creates the appdata folder, gets your Plex token (you approve the sign-in in your browser),
# asks for your Overseerr and Plex addresses, and saves a filled-in template. Then you open
# Docker, Add Container, pick "quartermarr" and click Apply. It changes nothing else.
set -euo pipefail

IMAGE=ghcr.io/chrismuench/quartermarr-mcp:latest
APPDATA=/mnt/user/appdata/quartermarr
TEMPLATES=/boot/config/plugins/dockerMan/templates-user
TEMPLATE_URL=https://raw.githubusercontent.com/chrismuench/unraid-templates/main/templates/quartermarr.xml
OUT="$TEMPLATES/my-quartermarr.xml"

if [ ! -d "$TEMPLATES" ]; then
  echo "This does not look like Unraid ($TEMPLATES is missing). Run it in the Unraid terminal."
  exit 1
fi

lan_ip=$(ip -4 route get 1.1.1.1 2>/dev/null | awk '{for (i = 1; i < NF; i++) if ($i == "src") print $(i + 1)}')
lan_ip=${lan_ip:-192.168.1.10}

echo "== 1/4 Appdata folder"
mkdir -p "$APPDATA"
chown 99:100 "$APPDATA"
echo "   $APPDATA (owned by nobody:users, so the auth token survives restarts)"

echo
echo "== 2/4 Addresses (press Enter to accept the suggestion, or type - to skip a service)"
read -r -p "   Port for Quartermarr on this server (change it if 8080 is taken) [8080]: " port
port=${port:-8080}
if ! [[ "$port" =~ ^[0-9]+$ ]] || [ "$port" -lt 1 ] || [ "$port" -gt 65535 ]; then
  echo "   $port is not a port number."
  exit 1
fi
read -r -p "   Overseerr or Seerr URL [http://$lan_ip:5055]: " overseerr_url
overseerr_url=${overseerr_url:-http://$lan_ip:5055}
read -r -p "   Plex URL [http://$lan_ip:32400]: " plex_url
plex_url=${plex_url:-http://$lan_ip:32400}
[ "$overseerr_url" = "-" ] && overseerr_url=""
[ "$plex_url" = "-" ] && plex_url=""
for u in "$overseerr_url" "$plex_url"; do
  case "$u" in
    *localhost* | *127.0.0.1*) echo "   Note: $u will not work from inside a container. Use the server's LAN IP ($lan_ip)." ;;
  esac
done
if [ -z "$overseerr_url" ] && [ -z "$plex_url" ]; then
  echo "   Quartermarr needs at least Overseerr or Plex. Run this again when you have one."
  exit 1
fi

echo
echo "== 3/4 Plex token"
plex_token=""
read -r -p "   Get your Plex token now? You approve the sign-in in your browser. [Y/n]: " ans
if [ "${ans:-y}" != "n" ] && [ "${ans:-y}" != "N" ]; then
  docker pull -q "$IMAGE" >/dev/null
  tmp=$(mktemp)
  docker run --rm "$IMAGE" plex-login | tee "$tmp"
  plex_token=$(grep -v '^[[:space:]]*$' "$tmp" | tail -n 1 | tr -d '[:space:]')
  rm -f "$tmp"
  if [ ${#plex_token} -lt 10 ] || [[ "$plex_token" == *[!A-Za-z0-9_-]* ]]; then
    echo "   No token received. You can paste it into the template later (Plex token field)."
    plex_token=""
  fi
fi
if [ -n "$overseerr_url" ] && [ -z "$plex_token" ]; then
  echo "   Without a Plex token, Overseerr needs its API key (Overseerr, Settings, General)."
fi

echo
echo "== 4/4 Template"
tmp=$(mktemp)
curl -fsSL "$TEMPLATE_URL" -o "$tmp"

# xml_escape makes a value safe inside XML text.
xml_escape() {
  local v=$1
  v=${v//&/&amp;}
  v=${v//</&lt;}
  v=${v//>/&gt;}
  printf '%s' "$v"
}

# Fill a variable's value: <Config ... Target="NAME" .../> becomes <Config ...>value</Config>.
fill() {
  local target=$1 value
  value=$(xml_escape "$2")
  [ -z "$value" ] && return 0
  local line out=""
  while IFS= read -r line || [ -n "$line" ]; do
    if [[ "$line" == *"Target=\"$target\""* && "$line" == *"/>" ]]; then
      line="${line%/>}>$value</Config>"
    fi
    out+="$line"$'\n'
  done <"$tmp"
  printf '%s' "$out" >"$tmp.new"
  mv "$tmp.new" "$tmp"
}
fill 8080 "$port"
fill QUARTERMARR_URL "http://$lan_ip:$port"
fill OVERSEERR_URL "$overseerr_url"
fill PLEX_URL "$plex_url"
fill PLEX_TOKEN "$plex_token"

if [ -f "$OUT" ]; then
  cp "$OUT" "$OUT.bak"
  echo "   Kept your previous template as $OUT.bak"
fi
mv "$tmp" "$OUT"
echo "   Saved $OUT"

cat <<EOF

Done. Now in the Unraid web page:

  1. Docker tab, Add Container, Template: pick "quartermarr" (under User templates).
  2. Check the addresses. Fill in the Overseerr API key only if you want requests made as the admin.
  3. Apply.
  4. Click the quartermarr icon, then Logs. Copy the AUTH TOKEN line (also in
     $APPDATA/token: run cat $APPDATA/token). The logs also show ready-to-paste
     settings for Claude Code and Claude Desktop.

Your AI app connects to  http://$lan_ip:$port/mcp  with the header
Authorization: Bearer <that token>.

  Claude Code:
    claude mcp add --transport http quartermarr http://$lan_ip:$port/mcp \\
      --header "Authorization: Bearer <token>"

  Claude Desktop: use Settings, Developer, Edit Config with mcp-remote (see the guide).
  Not Settings, Connectors: that screen only takes https and cannot reach your home network.

Full guide: https://github.com/chrismuench/quartermarr-mcp/blob/main/docs/unraid.md
EOF
