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
	"regexp"
	"strings"
	"time"
)

//go:embed remote.sh
var remoteScript string

func main() {
	log.SetFlags(0)
	host := flag.String("host", "", "SSH destination (default: the Terraform output ssh_host)")
	site := flag.String("url", "", "public address of the site (default: the Terraform output url)")
	flag.Parse()
	if err := deploy(*host, *site); err != nil {
		log.Fatalf("deploy: %v", err)
	}
}

// The address goes into a shell command and a systemd unit: no special characters.
var siteAddress = regexp.MustCompile(`^https://[a-z0-9.-]+$`)

func deploy(host, site string) error {
	if host == "" {
		var err error
		if host, err = terraformOutput("ssh_host"); err != nil {
			return err
		}
	}
	if site == "" {
		var err error
		if site, err = terraformOutput("url"); err != nil {
			return err
		}
	}
	if !siteAddress.MatchString(site) {
		return fmt.Errorf("invalid site address %q: want https:// and a domain", site)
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
	if err := ssh(host, strings.NewReader(script), "sudo bash -s -- "+release+" "+site); err != nil {
		return fmt.Errorf("install: %w", err)
	}
	return nil
}

func terraformOutput(name string) (string, error) {
	out, err := exec.Command("terraform", "-chdir=infra", "output", "-raw", name).Output()
	if err != nil {
		return "", fmt.Errorf("read %s from Terraform (run from the repo root, after terraform apply): %w", name, err)
	}
	return strings.TrimSpace(string(out)), nil
}

func ssh(host string, stdin io.Reader, command string) error {
	cmd := exec.Command("ssh", "-o", "StrictHostKeyChecking=accept-new", "-o", "ConnectTimeout=15", host, command)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, os.Stdout, os.Stderr
	return cmd.Run()
}
