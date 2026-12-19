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
const harness = `
set -u
T=$(mktemp -d); export T
trap 'rm -rf "$T"' EXIT
mkdir "$T/bin" "$T/up" "$T/etc"
for c in useradd journalctl systemctl sleep; do printf '#!/bin/bash\n' > "$T/bin/$c"; done
printf '#!/bin/bash\ncat "$T/opt/current"\n' > "$T/bin/curl"
chmod +x "$T"/bin/*
PATH=$T/bin:$PATH
cat > "$T/remote.sh" <<'END_OF_REMOTE'
%s
END_OF_REMOTE
deploy() {
  printf %%s "$2" > "$T/up/$1"
  bash -s -- "$1" < "$T/remote.sh" >/dev/null 2>&1
  code=$?
  current=$(readlink "$T/opt/current") && current=$(basename "$current")
  echo "exit=$code current=$current releases=$(ls "$T/opt/releases" | xargs) uploads=$(ls "$T/up" | xargs)"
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
	steps := []struct{ name, release, content, want string }{
		{"first release broken", "r0", "broken", "exit=1 current= releases= uploads="},
		{"first release", "r1", "r1", "exit=0 current=r1 releases=r1 uploads="},
		{"second release", "r2", "r2", "exit=0 current=r2 releases=r1 r2 uploads="},
		{"broken release goes back", "r3", "broken", "exit=1 current=r2 releases=r1 r2 uploads="},
		{"fix after going back", "r4", "r4", "exit=0 current=r4 releases=r1 r2 r4 uploads="},
		{"fourth kept", "r5", "r5", "exit=0 current=r5 releases=r1 r2 r4 r5 uploads="},
		{"fifth kept", "r6", "r6", "exit=0 current=r6 releases=r1 r2 r4 r5 r6 uploads="},
		{"oldest removed", "r7", "r7", "exit=0 current=r7 releases=r2 r4 r5 r6 r7 uploads="},
	}

	remote := strings.ReplaceAll(remoteScript, "\r\n", "\n")
	for _, path := range [][2]string{
		{"/opt/wcadata", "$T/opt"},
		{"/etc/systemd/system", "$T/etc"},
		{"/tmp/wcadata-", "$T/up/"},
	} {
		if !strings.Contains(remote, path[0]) {
			t.Fatalf("remote.sh no longer uses %s: update this test", path[0])
		}
		remote = strings.ReplaceAll(remote, path[0], path[1])
	}
	script := fmt.Sprintf(harness, remote)
	for _, s := range steps {
		script += fmt.Sprintf("deploy %s %s\n", s.release, s.content)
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
