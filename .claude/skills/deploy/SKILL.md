---
name: deploy
description: Check, publish and verify a new release of the site.
disable-model-invocation: true
---

Publish the working tree to production. The user typing `/deploy` is the approval for one deploy, and not for any Terraform change.

1. Show `git status --short`, so the user sees what is going out. Uncommitted changes are included in the release.
2. Run `gofmt -l .`, `go vet ./...` and `go test ./...`. Stop if any of them fails.
3. Run `go run ./cmd/deploy` from the repo root. On Windows use PowerShell, not Git Bash: only the Windows `ssh` can reach the agent that holds the key.
4. Read the address with `terraform -chdir=infra output -raw url` and request it until the new release shows. The cache can take a minute; give up after two.
5. Report the release name, the URL and anything that failed. If the deploy rolled back, show the server's error and do not retry without a fix.

If SSH times out, the maintainer's IP has probably changed. Say so and propose updating `ssh_cidr` in `infra/terraform.tfvars`; applying it needs its own approval.
