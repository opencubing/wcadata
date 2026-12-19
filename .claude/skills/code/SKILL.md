---
name: code
description: Code style, good practices, comments and tests. Read it before writing, changing or reviewing any Go file, script, template or Terraform file of this repo.
---

# Code

The best code here is short, plain and obvious. Write the simplest thing that meets the need, and leave each file easier to read than it was.

## Style

- Names carry the meaning: `firstChartYear`, not `year1`. If a name needs an explanation, look for a better name.
- One function does one thing and reads from top to bottom. Return early instead of nesting.
- Keep related code together. Split a file by subject, not by size.
- Give a name to a number that is not obvious, with its unit in the name or the type.
- Packages are named after what they hold (`snapshot`), never `utils`, `common` or `helpers`.
- Follow the style of the code around it. `gofmt` decides the rest.

## Good practices

- Prefer the standard library. Add a dependency when owning the code would cost more than the dependency, and state the reason in the pull request.
- No interface before a second implementation, no option nobody uses, no package for a single small function. Two similar lines are better than an early abstraction.
- Reuse what exists before writing a new helper, and delete what is no longer used.
- Keep `cmd/` thin: flags, wiring and process lifetime. Logic lives in `internal/`.
- No mutable globals. Pass dependencies as arguments.
- Return errors with context: `fmt.Errorf("read persons: %w", err)`. Handle each error once: return it or log it. Do not panic on bad input.
- Put limits on everything that comes from outside: timeouts, sizes, page numbers, and the list of accepted filter values.
- A change does one thing. Leave unrelated cleanups for another one.

## Comments

The default is none. Code explains itself through names, types and tests, and the reasons behind a change belong in its pull request.

Write one only when the code is correct but would be misread or broken without a fact that is not in it:

- A rule or limit from outside: the WCA format, a browser, AWS, an unusual encoding or unit.
- A constraint that looks like a mistake, so that nobody "fixes" it.
- A link between two places that must change together.

Then one line is enough: state the fact and stop. Do not describe what the code does, repeat a name, tell its history, divide a file in sections or leave code commented out. If better code makes the comment unnecessary, change the code.

```go
// Wrong: says what the next line already says.
// sendFile sends a file.
func sendFile(...)

// Right: a fact that the code cannot show.
// Browsers keep fonts for a year: a changed file needs a new name.
var fonts embed.FS
```

Directives such as `//go:embed` are code, not comments. Remove a comment as soon as it stops being true or needed.

## Tests

- Use `testing` only, with table-driven tests when cases share a shape.
- Test behavior through the package's API. Test private functions only when they hold real logic that is hard to reach, such as parsers.
- A bug fix starts with a test that fails because of the bug.
- Use small made-up data written in the test. No network, no real exports, no real people.
- Cover the WCA edge cases in [AGENTS.md](../../../AGENTS.md) whenever code reads or ranks results.
- Parsers of external data get a fuzz test.
- Code on the request path gets a benchmark. Back performance claims with numbers: `go test -bench . -benchmem`.
- Do not chase a coverage percentage, and do not test the standard library.
