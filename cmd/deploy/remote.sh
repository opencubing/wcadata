# Runs as root: bash -s -- <release> <public address>
set -euo pipefail

release=$1
site=$2
upload=/tmp/wcadata-$release
root=/opt/wcadata
data=/var/lib/wcadata
trap 'rm -f "$upload"' EXIT

id wcadata >/dev/null 2>&1 || useradd --system --no-create-home --shell /sbin/nologin wcadata
mkdir -p "$root/releases"
install -d -o wcadata -g wcadata "$data"
install -m 755 "$upload" "$root/releases/$release"

# The running release needs memory and CPU. This script is stdin: nothing else may read it.
if ! runuser -u wcadata -- flock "$data/sync.lock" env GOMEMLIMIT=500MiB nice "$root/releases/$release" sync -data "$data" </dev/null; then
  if ! compgen -G "$data/snapshots/*.snap" >/dev/null; then
    echo "there is no data to serve" >&2
    rm -f "$root/releases/$release"
    exit 1
  fi
  echo "could not update the data: using what the server has" >&2
fi

units=/etc/systemd/system
# Each release runs as its own instance, so the old one serves until the new one is ready.
cat > "$units/wcadata@.service" <<UNIT
[Unit]
Description=wcadata web server %i
Wants=network-online.target
After=network-online.target

[Service]
Type=notify
User=wcadata
# Startup peaks at 1.4 GB without it, too much beside the release still serving.
Environment=GOMEMLIMIT=700MiB
ExecStart=/opt/wcadata/releases/%i -addr :80 -data /var/lib/wcadata -url $site
TimeoutStartSec=5min
ExecReload=/bin/kill -HUP \$MAINPID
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
# Each day, the newest release gets the newest export, and the running one switches to it.
cat > "$units/wcadata-sync.service" <<UNIT
[Unit]
Description=Get the newest WCA export for wcadata
Wants=network-online.target
After=network-online.target

[Service]
Type=oneshot
User=wcadata
Nice=10
ExecStart=/usr/bin/flock /var/lib/wcadata/sync.lock /opt/wcadata/current sync -data /var/lib/wcadata
Environment=GOMEMLIMIT=500MiB
ExecStartPost=+/usr/bin/systemctl reload wcadata@*.service
NoNewPrivileges=yes
ProtectSystem=strict
ReadWritePaths=/var/lib/wcadata
ProtectHome=yes
PrivateTmp=yes
UNIT
# The WCA publishes the export shortly after midnight UTC.
cat > "$units/wcadata-sync.timer" <<UNIT
[Unit]
Description=Daily WCA export for wcadata

[Timer]
OnCalendar=*-*-* 02:00:00 UTC
RandomizedDelaySec=30min
Persistent=true

[Install]
WantedBy=timers.target
UNIT
# Settings that the operator added to the single unit of earlier deploys.
if [ -d "$units/wcadata.service.d" ] && [ ! -d "$units/wcadata@.service.d" ]; then
  cp -r "$units/wcadata.service.d" "$units/wcadata@.service.d"
fi
systemctl daemon-reload

new=wcadata@$release.service
running=$(systemctl list-units 'wcadata@*.service' --state=active --plain --no-legend | awk '{print $1}')
# The single unit of earlier deploys does not share the port: stop it first, once.
legacy=no
if systemctl is-active --quiet wcadata.service; then
  legacy=yes
  systemctl stop wcadata.service
fi

# Both releases answer on the port, so wait until the new one does.
healthy() {
  for _ in $(seq 40); do
    [ "$(curl -fsS -m 2 http://127.0.0.1/healthz 2>/dev/null)" = "$release" ] && return 0
    sleep 0.5
  done
  return 1
}

if ! { systemctl start "$new" && healthy; }; then
  echo "release $release is not healthy" >&2
  journalctl -u "$new" -n 20 --no-pager >&2 || true
  systemctl stop "$new" || true
  if [ "$legacy" = yes ]; then
    systemctl start wcadata.service
    echo "went back to the earlier unit" >&2
  else
    echo "the running release keeps serving" >&2
  fi
  rm -f "$root/releases/$release"
  exit 1
fi

systemctl enable --quiet "$new"
systemctl enable --now --quiet wcadata-sync.timer
for unit in $running; do
  [ "$unit" = "$new" ] || systemctl disable --now --quiet "$unit"
done
if [ "$legacy" = yes ] || [ -e "$units/wcadata.service" ]; then
  systemctl disable --quiet wcadata.service || true
  rm -rf "$units/wcadata.service" "$units/wcadata.service.d"
  systemctl daemon-reload
fi
# Renaming over the link is atomic, so "current" always exists.
ln -sfn "$root/releases/$release" "$root/next"
mv -Tf "$root/next" "$root/current"

# Release names are UTC timestamps.
ls -1 "$root/releases" | sort -r | tail -n +6 | while read -r old; do
  rm -f "$root/releases/$old"
done
echo "release $release is live"
