// Command deploy builds the site for the server and installs it over SSH.
//
//	go run ./cmd/deploy
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

//go:embed remote.sh
var remoteScript string

func main() {
	log.SetFlags(0)
	host := flag.String("host", "", "SSH destination (default: the Terraform output ssh_host)")
	flag.Parse()
	if err := deploy(*host); err != nil {
		log.Fatalf("deploy: %v", err)
	}
}

func deploy(host string) error {
	if host == "" {
		out, err := exec.Command("terraform", "-chdir=infra", "output", "-raw", "ssh_host").Output()
		if err != nil {
			return fmt.Errorf("read ssh_host from Terraform (run from the repo root, after terraform apply): %w", err)
		}
		host = strings.TrimSpace(string(out))
	}
	// ssh would read a destination with a leading dash as an option.
	if host == "" || strings.HasPrefix(host, "-") || strings.ContainsAny(host, " \r\n") {
		return fmt.Errorf("invalid SSH destination %q", host)
	}

	dir, err := os.MkdirTemp("", "wcadata-deploy-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	release := time.Now().UTC().Format("20060102T150405Z")
	binary := filepath.Join(dir, "wcadata")
	log.Printf("building %s", release)
	build := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w -X main.version="+release, "-o", binary, "./cmd/wcadata")
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH=arm64", "CGO_ENABLED=0")
	build.Stdout, build.Stderr = os.Stdout, os.Stderr
	if err := build.Run(); err != nil {
		return fmt.Errorf("build: %w", err)
	}

	f, err := os.Open(binary)
	if err != nil {
		return err
	}
	defer f.Close()
	log.Printf("uploading to %s", host)
	if err := ssh(host, f, "cat > /tmp/wcadata-"+release); err != nil {
		return fmt.Errorf("upload: %w", err)
	}
	// On Windows, git may check the script out with CRLF line endings.
	script := strings.ReplaceAll(remoteScript, "\r\n", "\n")
	if err := ssh(host, strings.NewReader(script), "sudo bash -s -- "+release); err != nil {
		return fmt.Errorf("install: %w", err)
	}
	return nil
}

func ssh(host string, stdin io.Reader, command string) error {
	cmd := exec.Command("ssh", "-o", "StrictHostKeyChecking=accept-new", "-o", "ConnectTimeout=15", host, command)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
