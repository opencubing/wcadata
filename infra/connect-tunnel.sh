#!/usr/bin/env bash
set +x
set -euo pipefail

host=$(terraform -chdir=infra output -raw ssh_host)
ssh_client=ssh
if command -v cygpath >/dev/null && [[ -n ${SYSTEMROOT:-} ]]; then
  windows_ssh=$(cygpath -u "$SYSTEMROOT")/System32/OpenSSH/ssh.exe
  if [[ -x $windows_ssh ]]; then
    ssh_client=$windows_ssh
  fi
fi

remote=$(cat <<'REMOTE'
sudo -n bash -c '
  set -eu
  token_path=/etc/cloudflared/tunnel-token
  unit_path=/etc/systemd/system/cloudflared.service
  if systemctl cat cloudflared.service >/dev/null 2>&1; then
    echo "cloudflared.service already exists; leaving it unchanged." >&2
    exit 1
  fi
  test -x /usr/bin/cloudflared
  install -d -m 0700 /etc/cloudflared
  umask 077
  set -o noclobber
  cat > "$token_path"
  umask 022
  cat > "$unit_path" <<EOF
[Unit]
Description=Cloudflare Tunnel
After=network-online.target
Wants=network-online.target

[Service]
DynamicUser=yes
LoadCredential=tunnel-token:/etc/cloudflared/tunnel-token
ExecStart=/usr/bin/cloudflared tunnel --no-autoupdate --metrics 127.0.0.1:20241 run --token-file %d/tunnel-token
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable --now cloudflared.service
  systemctl is-active cloudflared.service
'
REMOTE
)

trap 'unset token' EXIT
IFS= read -rsp "Paste the Cloudflare tunnel token (hidden): " token
printf '\n' >&2
if [[ ! $token =~ ^eyJ[A-Za-z0-9+/=_-]+$ ]]; then
  printf 'Paste only the tunnel token, not the installation command.\n' >&2
  exit 1
fi
printf '%s\n' "$token" | "$ssh_client" -o BatchMode=yes -o StrictHostKeyChecking=yes -o ConnectTimeout=10 "$host" "$remote"
printf 'Check that the connector is Healthy in Cloudflare before publishing the route.\n'
