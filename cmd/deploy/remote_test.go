package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// The stand-ins for systemctl keep the started instances in $T/running, and curl answers with the content of the newest one. The one for runuser is "wcadata sync", and fails while $T/offline exists.
const harness = `
set -u
T=$(mktemp -d); export T
trap 'rm -rf "$T"' EXIT
mkdir "$T/bin" "$T/up" "$T/etc"
touch "$T/running"
for c in useradd journalctl sleep; do printf '#!/bin/bash\n' > "$T/bin/$c"; done
cat > "$T/bin/systemctl" <<'END_OF_SYSTEMCTL'
#!/bin/bash
unit=${@: -1}
case "$1" in
  start) if [ "$unit" = wcadata.service ]; then touch "$T/legacy"; else echo "$unit" >> "$T/running"; fi ;;
  stop) if [ "$unit" = wcadata.service ]; then rm -f "$T/legacy"; else sed -i "/^$unit\$/d" "$T/running"; fi ;;
  disable) if [ "$2" = --now ]; then sed -i "/^$unit\$/d" "$T/running"; fi ;;
  is-active) [ -e "$T/legacy" ] ;;
  list-units) cat "$T/running" ;;
esac
END_OF_SYSTEMCTL
cat > "$T/bin/curl" <<'END_OF_CURL'
#!/bin/bash
unit=$(tail -n 1 "$T/running"); release=${unit#wcadata@}
[ -n "$unit" ] && cat "$T/opt/releases/${release%%.service}"
END_OF_CURL
cat > "$T/bin/runuser" <<'END_OF_SYNC'
#!/bin/bash
[ ! -e "$T/offline" ] && mkdir -p "$T/data/snapshots" && touch "$T/data/snapshots/1.snap"
END_OF_SYNC
# Only root can give files to another user.
cat > "$T/bin/install" <<'END_OF_INSTALL'
#!/bin/bash
if [ "$1" = -d ]; then mkdir -p "${@: -1}"; else /usr/bin/install "$@"; fi
END_OF_INSTALL
chmod +x "$T"/bin/*
PATH=$T/bin:$PATH
cat > "$T/remote.sh" <<'END_OF_REMOTE'
%s
END_OF_REMOTE
# The single unit of earlier deploys, with settings added by the operator.
legacy() {
  : > "$T/running"
  touch "$T/legacy" "$T/etc/wcadata.service"
  mkdir -p "$T/etc/wcadata.service.d"
}
deploy() {
  if [ "$3" = offline ]; then touch "$T/offline"; else rm -f "$T/offline"; fi
  printf %%s "$2" > "$T/up/$1"
  bash -s -- "$1" https://example.com < "$T/remote.sh" >/dev/null 2>&1
  code=$?
  current=$(readlink "$T/opt/current") && current=$(basename "$current")
  running=$(sed 's/^wcadata@//; s/\.service$//' "$T/running" | xargs)
  old=no; [ -e "$T/legacy" ] && old=yes
  settings=no; [ -d "$T/etc/wcadata@.service.d" ] && settings=yes
  echo "exit=$code running=$running legacy=$old settings=$settings current=$current releases=$(ls "$T/opt/releases" | xargs) uploads=$(ls "$T/up" | xargs)"
}
`

// Git Bash does not create real symbolic links, so Windows needs WSL.
func linuxBash(t *testing.T) *exec.Cmd {
	t.Helper()
	args := []string{"bash", "-s"}
	if runtime.GOOS == "windows" {
		args = []string{"wsl", "-e", "bash", "-s"}
	}
	probe := exec.Command(args[0], args[1:]...)
	probe.Stdin = strings.NewReader("[ \"$(uname)\" = Linux ]")
	if err := probe.Run(); err != nil {
		t.Skipf("needs bash on Linux or WSL: %v", err)
	}
	return exec.Command(args[0], args[1:]...)
}

func TestRemoteScript(t *testing.T) {
	steps := []struct{ name, before, release, content, network, want string }{
		{"no data", "", "r0", "r0", "offline", "exit=1 running= legacy=no settings=no current= releases= uploads="},
		{"first release broken", "", "r0", "broken", "online", "exit=1 running= legacy=no settings=no current= releases= uploads="},
		{"first release", "", "r1", "r1", "online", "exit=0 running=r1 legacy=no settings=no current=r1 releases=r1 uploads="},
		{"second release replaces the first", "", "r2", "r2", "online", "exit=0 running=r2 legacy=no settings=no current=r2 releases=r1 r2 uploads="},
		{"broken release leaves the old one serving", "", "r3", "broken", "online", "exit=1 running=r2 legacy=no settings=no current=r2 releases=r1 r2 uploads="},
		{"fix after a broken release", "", "r4", "r4", "online", "exit=0 running=r4 legacy=no settings=no current=r4 releases=r1 r2 r4 uploads="},
		{"fourth kept, without network", "", "r5", "r5", "offline", "exit=0 running=r5 legacy=no settings=no current=r5 releases=r1 r2 r4 r5 uploads="},
		{"fifth kept", "", "r6", "r6", "online", "exit=0 running=r6 legacy=no settings=no current=r6 releases=r1 r2 r4 r5 r6 uploads="},
		{"oldest removed", "", "r7", "r7", "online", "exit=0 running=r7 legacy=no settings=no current=r7 releases=r2 r4 r5 r6 r7 uploads="},
		{"earlier single unit replaced", "legacy", "r8", "r8", "online", "exit=0 running=r8 legacy=no settings=yes current=r8 releases=r4 r5 r6 r7 r8 uploads="},
		{"broken release restores the single unit", "legacy", "r9", "broken", "online", "exit=1 running= legacy=yes settings=yes current=r8 releases=r4 r5 r6 r7 r8 uploads="},
	}

	remote := strings.ReplaceAll(remoteScript, "\r\n", "\n")
	for _, path := range [][2]string{
		{"/opt/wcadata", "$T/opt"},
		{"/etc/systemd/system", "$T/etc"},
		{"/tmp/wcadata-", "$T/up/"},
		{"/var/lib/wcadata", "$T/data"},
	} {
		if !strings.Contains(remote, path[0]) {
			t.Fatalf("remote.sh no longer uses %s: update this test", path[0])
		}
		remote = strings.ReplaceAll(remote, path[0], path[1])
	}
	script := fmt.Sprintf(harness, remote)
	for _, s := range steps {
		script += fmt.Sprintf("%s\ndeploy %s %s %s\n", s.before, s.release, s.content, s.network)
	}

	cmd := linuxBash(t)
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(got) != len(steps) {
		t.Fatalf("got %d results for %d steps:\n%s", len(got), len(steps), out)
	}
	for i, s := range steps {
		if got[i] != s.want {
			t.Errorf("%s:\n got %s\nwant %s", s.name, got[i], s.want)
		}
	}
}
