# Infrastructure

One EC2 server behind a Cloudflare Tunnel, described with Terraform. The reasons are in the [architecture](../.claude/skills/architecture/SKILL.md). Run every command from the root of the repo.

## Create it

You need Terraform, AWS credentials and an SSH key at `~/.ssh/id_ed25519.pub`. If the key has a passphrase, load it into `ssh-agent`.

1. Copy `infra/terraform.tfvars.example` to `infra/terraform.tfvars` and set your public IP, AWS account ID, the site's public address and resource names.

2. Create the bucket that stores the Terraform state, once per AWS account. It asks for the account ID and a name prefix, and prints the bucket name. Keep that name somewhere safe: it is not in the repo.

   ```powershell
   terraform -chdir=infra/state init
   ```

   ```powershell
   terraform -chdir=infra/state apply
   ```

3. Initialize with that bucket and your AWS CLI profile. Do the same on every new computer.

   ```powershell
   terraform -chdir=infra init -backend-config="bucket=BUCKET" -backend-config="profile=PROFILE"
   ```

4. Review the changes and confirm. AWS starts charging from this point.

   ```powershell
   terraform -chdir=infra apply
   ```

## Deploy

```powershell
go run ./cmd/deploy
```

It builds for Linux ARM, uploads the binary over SSH and gets the newest WCA export on the server. The new release starts beside the running one, which keeps serving until the new one answers and then stops. If the new release does not answer, it is stopped and the running one stays. Visitors get the new release as soon as it answers.

The server also gets the newest export by itself every day at 02:00 UTC and switches to it without a restart. Check it with `systemctl list-timers wcadata-sync.timer` and `journalctl -u wcadata-sync -u 'wcadata@*'`.

If your IP changes, update `ssh_cidr` in `infra/terraform.tfvars` and apply again. To allow another single IPv4 address without replacing the primary rule, set `additional_ssh_cidr` to that address with a `/32` mask.

## Connect the Cloudflare Tunnel

The site has no open web port: `cloudflared` connects out from the server, and Cloudflare handles DNS and HTTPS.

1. Delegate DNS to Cloudflare and create a remotely managed tunnel. Install `cloudflared` on the EC2 instance using [Cloudflare's Amazon Linux package repository](https://pkg.cloudflare.com/).
2. From Bash on the maintainer's computer, run `bash infra/connect-tunnel.sh` and paste the tunnel token at the hidden prompt. If the local Cloudflare CLI is authenticated, `cloudflared tunnel token TUNNEL_ID | bash infra/connect-tunnel.sh` transfers the token directly. Keep it out of Terraform, Git, and terminal arguments.
3. When the connector is Healthy, publish the domain as a public hostname in the tunnel with `http://127.0.0.1:80` as its service.
4. Verify HTTPS and `/healthz`, then deploy. `cmd/deploy` reads the public address from `url` in `infra/terraform.tfvars` through the Terraform output, so shared pages link to the domain.
5. Add no cache rule: every request reaches the server. The [architecture](../.claude/skills/architecture/SKILL.md) gives the reason.

## What each resource is for

AWS resources have no tags and their names say nothing. This prints their purpose:

```powershell
terraform -chdir=infra output dictionary
```

## Remove everything

```powershell
terraform -chdir=infra destroy
```

The state bucket is protected and stays. Delete it by hand if you no longer need it.
