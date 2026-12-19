# WCA Analysis

World Cube Association analytics. A Go binary on EC2 behind CloudFront, with no database.

See [AGENTS.md](AGENTS.md) for the working rules and [architecture](.claude/skills/architecture/SKILL.md) for how it fits together.

## Development

Get the newest WCA export, about 130 MB, and convert it into `data/`:

```powershell
go run ./cmd/wcadata sync
```

Then run the site at http://localhost:8080:

```powershell
go run ./cmd/wcadata
```

## Create the infrastructure

You need Terraform, AWS credentials and an SSH key at `~/.ssh/id_ed25519.pub`. If the key has a passphrase, load it into `ssh-agent`.

1. Copy `infra/terraform.tfvars.example` to `infra/terraform.tfvars` and set your public IP, AWS account ID and resource names.
2. Create the bucket that stores the Terraform state, once per AWS account. Its configuration asks for the account ID and a name prefix, and prints the bucket name:

```powershell
terraform -chdir=infra/state init
```

```powershell
terraform -chdir=infra/state apply
```

3. Initialize with that bucket and your AWS CLI profile. Do the same on every new computer:

```powershell
terraform -chdir=infra init -backend-config="bucket=BUCKET" -backend-config="profile=PROFILE"
```

4. Apply:

```powershell
terraform -chdir=infra apply
```

`apply` shows the changes and asks for confirmation. AWS starts charging from that point.

The state lives in the private bucket, with its previous versions. Keep the bucket name somewhere safe: it is not in the repo.

AWS resources have no tags and their names say nothing. To see what each one is for:

```powershell
terraform -chdir=infra output dictionary
```

## Deploy

```powershell
go run ./cmd/deploy
```

It builds for Linux ARM, uploads the binary over SSH, gets the newest WCA export on the server, restarts the service and checks that it answers. If that fails, it goes back to the previous release. Changes take up to a minute to show through CloudFront.

If your IP changes, update `ssh_cidr` and run `apply` again.

## Remove everything

```powershell
terraform -chdir=infra destroy
```

The state bucket is protected and stays. Delete it by hand if you no longer need it.
