# Runs on the server as root: bash -s -- <release>
# Installs /tmp/wcadata-<release>, and goes back to the previous release if the
# new one does not answer with its own version.
set -euo pipefail

release=$1
upload=/tmp/wcadata-$release
root=/opt/wcadata
unit=/etc/systemd/system/wcadata.service
trap 'rm -f "$upload"' EXIT

id wcadata >/dev/null 2>&1 || useradd --system --no-create-home --shell /sbin/nologin wcadata
mkdir -p "$root/releases"

cat > "$unit" <<'UNIT'
[Unit]
Description=wcadata web server
Wants=network-online.target
After=network-online.target

[Service]
User=wcadata
ExecStart=/opt/wcadata/current -addr :80
Restart=always
RestartSec=1
AmbientCapabilities=CAP_NET_BIND_SERVICE
CapabilityBoundingSet=CAP_NET_BIND_SERVICE
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes

[Install]
WantedBy=multi-user.target
UNIT

install -m 755 "$upload" "$root/releases/$release"
previous=$(readlink "$root/current" || true)

# Renaming over the link is atomic, so "current" always exists.
activate() {
  ln -sfn "$1" "$root/next"
  mv -Tf "$root/next" "$root/current"
  systemctl restart wcadata
}

healthy() {
  for _ in $(seq 20); do
    [ "$(curl -fsS -m 2 http://127.0.0.1/healthz 2>/dev/null)" = "$release" ] && return 0
    sleep 0.5
  done
  return 1
}

systemctl daemon-reload
systemctl enable --quiet wcadata

if ! { activate "$root/releases/$release" && healthy; }; then
  echo "release $release is not healthy" >&2
  journalctl -u wcadata -n 20 --no-pager >&2 || true
  if [ -n "$previous" ]; then
    activate "$previous"
    echo "went back to $(basename "$previous")" >&2
  else
    systemctl stop wcadata
    rm -f "$root/current"
  fi
  rm -f "$root/releases/$release"
  exit 1
fi

# Release names are UTC timestamps: keep the five newest.
ls -1 "$root/releases" | sort -r | tail -n +6 | while read -r old; do
  rm -f "$root/releases/$old"
done
echo "release $release is live"
