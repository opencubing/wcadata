# Working rules

WCA Analysis (`wcadata` in the code) is a public, read-only analytics site for World Cube Association (WCA) results. Its purpose is charts and analysis that the WCA site does not offer, so it has no ranking pages. It must be extremely fast and cost under $20 a month to host.

Read [docs/architecture.md](docs/architecture.md) before changing how data flows, how pages are cached or what runs in AWS.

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

## Code

- Prefer the standard library. Add a dependency when owning the code would cost more than the dependency, and state the reason in the change.
- Write the simplest code that meets the need. No interface before a second implementation, no option nobody uses, no package for a single small function.
- Keep `cmd/` thin: flags, wiring and process lifetime. Logic lives in `internal/`.
- Packages are named after what they hold (`snapshot`), never `utils`, `common` or `helpers`.
- No mutable globals. Pass dependencies as arguments.
- Return errors with context: `fmt.Errorf("read persons: %w", err)`. Handle each error once: return it or log it. Do not panic on bad input.
- Put limits on everything that comes from outside: timeouts, sizes, page numbers, and the list of accepted filter values.

## Comments

- Explain why: a constraint, a trade-off, a surprising fact. Do not repeat what the code says.
- Every package, and every exported name that is not obvious, has a Go doc comment that starts with its name.
- State units and encodings wherever a number is ambiguous (`centiseconds`, `days since 1970`).
- No commented-out code, no history ("changed from X"), no section banners in Go files.
- `TODO` only with what is missing and when it matters.
- When code changes, update or delete its comments in the same change.

## Tests

- Use `testing` only, with table-driven tests when cases share a shape.
- Test behavior through the package's API. Test private functions only when they hold real logic that is hard to reach, such as parsers.
- A bug fix starts with a test that fails because of the bug.
- Use small made-up data written in the test. No network, no real exports, no real people.
- Cover the WCA edge cases below whenever code reads or ranks results.
- Parsers of external data get a fuzz test.
- Code on the request path gets a benchmark. Back performance claims with numbers: `go test -bench . -benchmem`.
- Do not chase a coverage percentage, and do not test the standard library.

## Frontend

- The server renders complete HTML. Pages must be readable and filters must work without JavaScript.
- Plain CSS and plain browser APIs, no framework. Add JavaScript only for something HTML and CSS cannot do.
- Every view has its own stable URL. Reject unknown filter values instead of ignoring them: each accepted variant is one more page to cache.
- Semantic HTML, real tables for tabular data, keyboard access, visible focus, WCAG AA contrast. Light theme only.
- Charts are SVG drawn by the server, each with a table of the same data. Color identifies a topic or a series, so controls stay black and gray.
- Use `html/template`. Never mark export data as safe HTML.

## Performance budgets

| What | Limit |
|---|---|
| Server time for an uncached page, p99 | 5 ms |
| JavaScript per page, compressed | 10 KB |
| CSS per page, compressed | 15 KB |
| LCP, mid-range phone on 4G | 1 s |
| Server and conversion together, resident memory | 1.5 GB |

A change that breaks a budget needs the user's agreement.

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
