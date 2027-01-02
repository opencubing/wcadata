# Working rules

WCA Analysis (`wcadata` in the code) is a public, read-only analytics site for World Cube Association (WCA) results. Its purpose is charts and analysis that the WCA site does not offer, so it has no ranking pages. It must be extremely fast and cost under $20 a month to host.

## Standards

The standards live in skills. Read the one that applies before starting:

| Skill | Read it before |
|---|---|
| [code](.claude/skills/code/SKILL.md) | Writing, changing or reviewing any code. Always, even for a small change |
| [product](.claude/skills/product/SKILL.md) | Proposing or adding a chart, a page or any text of the site |
| [design](.claude/skills/design/SKILL.md) | Changing HTML, CSS, charts, fonts or the logo |
| [architecture](.claude/skills/architecture/SKILL.md) | Changing how data flows, how pages are cached, what runs in AWS, or anything that affects speed |

[internal/web](internal/web/AGENTS.md) and [internal/chart](internal/chart/AGENTS.md) have short guides of their own: read them before working there.

Keep them current: when the maintainer decides something that changes a standard, update its skill in the same change as the code. Write the rule and its reason, not the story, and remove what no longer holds. Each rule lives in one place: this file has those that apply to every task.

## Commands

```
go run ./cmd/wcadata       # run locally at http://localhost:8080
gofmt -l .                 # must print nothing
go vet ./...
go test ./...
go run ./cmd/wcadata sync  # get the newest WCA export into data/
terraform -chdir=infra fmt -check
terraform -chdir=infra validate
```

Run the Go checks before calling any change done, and the Terraform ones when `infra/` changes. If one fails or was not run, say so.

## Boundaries

- Never run `terraform apply`, `terraform destroy` or `go run ./cmd/deploy` unless the user asks for it in that task. Show the Terraform plan first.
- AWS resources carry no tags. Those that need a name get an opaque one from `terraform.tfvars`; never write it in the repo. Add every new resource to the `dictionary` output in `infra/outputs.tf`.
- When working for the maintainer, handle version control: create the branch, commit, push and open the pull request. Merge it once its checks pass and the maintainer has accepted the work. Never force-push or rewrite `main`.
- `main` only changes through pull requests: one topic each, small enough to review. Merge them with a merge commit titled `Merge pull request #<number> <branch>`, with the title of the pull request as its body.
- Commits by anyone other than the maintainer must carry the co-author line in [CONTRIBUTING.md](CONTRIBUTING.md).
- Never commit secrets, Terraform state, `*.tfvars`, account IDs, personal IPs or WCA exports.
- Everything in the repo is in English: code, comments, messages, docs and site text. Chat with the user in their language.

## WCA data

- `-1` is DNF, `-2` is DNS and `0` means no result. None of them is ever ranked or averaged.
- Times are centiseconds. `333fm` singles are move counts, and its averages are stored times 100.
- `333mbf` and `333mbo` pack solved, attempted and time into one number. Lower is better, but it must be decoded for display.
- Ties share a rank, and the next rank skips: 1, 2, 2, 4.
- A person can have several rows in `persons`. `sub_id = 1` is the current name and country.
- `results.person_country_id` is the country at that time, which may differ from the current one. Country and continent rankings use it, as the official ones do, so someone who changed country appears in both.
- The official `ranks_single` and `ranks_average` tables are the reference for checking our rankings: run `go run ./cmd/wcadata sync -check` after changing the conversion. They can lag slightly behind `results`; explain any difference before accepting it.
- Match export columns by header name, never by position. Fail on an unknown major format version.
- Every page with WCA data must show the attribution and the export date required by the export's README.
- Each export replaces all data. Never carry a person over from an older one: people can ask the WCA to be removed.
