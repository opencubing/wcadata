package main

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"testing"
)

// The script runs with its paths under $T and with stand-ins for the system
// commands. A release is a text file: the stand-in for curl "answers" with the
// content of the current one, so a release is healthy if it holds its own name.
// The stand-in for runuser is "wcadata sync", which fails while $T/offline exists.
const harness = `
set -u
T=$(mktemp -d); export T
trap 'rm -rf "$T"' EXIT
mkdir "$T/bin" "$T/up" "$T/etc"
for c in useradd journalctl systemctl sleep; do printf '#!/bin/bash\n' > "$T/bin/$c"; done
printf '#!/bin/bash\ncat "$T/opt/current"\n' > "$T/bin/curl"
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
# The unit that each deploy finds names the release that was running.
deploy() {
  if [ "$3" = offline ]; then touch "$T/offline"; else rm -f "$T/offline"; fi
  if [ -e "$T/etc/wcadata.service" ]; then echo "of $(basename "$(readlink "$T/opt/current")")" > "$T/etc/wcadata.service"; fi
  printf %%s "$2" > "$T/up/$1"
  bash -s -- "$1" https://example.com < "$T/remote.sh" >/dev/null 2>&1
  code=$?
  current=$(readlink "$T/opt/current") && current=$(basename "$current")
  unit=new
  if grep -q '^of ' "$T/etc/wcadata.service" 2>/dev/null; then unit=$(cut -c4- "$T/etc/wcadata.service")
  elif [ -e "$T/etc/wcadata.service" ] && ! grep -q -- "-url https://example.com$" "$T/etc/wcadata.service"; then unit="without address"; fi
  echo "exit=$code unit=$unit current=$current releases=$(ls "$T/opt/releases" | xargs) uploads=$(ls "$T/up" | xargs)"
}
`

// linuxBash returns a command that runs a script from stdin. On Windows it uses
// WSL, because Git Bash does not create real symbolic links.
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
	steps := []struct{ name, release, content, network, want string }{
		{"no data", "r0", "r0", "offline", "exit=1 unit=new current= releases= uploads="},
		{"first release broken", "r0", "broken", "online", "exit=1 unit=new current= releases= uploads="},
		{"first release", "r1", "r1", "online", "exit=0 unit=new current=r1 releases=r1 uploads="},
		{"second release", "r2", "r2", "online", "exit=0 unit=new current=r2 releases=r1 r2 uploads="},
		{"broken release goes back", "r3", "broken", "online", "exit=1 unit=r2 current=r2 releases=r1 r2 uploads="},
		{"fix after going back", "r4", "r4", "online", "exit=0 unit=new current=r4 releases=r1 r2 r4 uploads="},
		{"fourth kept, without network", "r5", "r5", "offline", "exit=0 unit=new current=r5 releases=r1 r2 r4 r5 uploads="},
		{"fifth kept", "r6", "r6", "online", "exit=0 unit=new current=r6 releases=r1 r2 r4 r5 r6 uploads="},
		{"oldest removed", "r7", "r7", "online", "exit=0 unit=new current=r7 releases=r2 r4 r5 r6 r7 uploads="},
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
		script += fmt.Sprintf("deploy %s %s %s\n", s.release, s.content, s.network)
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
