# internal/web

The server: it turns what `internal/analysis` works out into pages and answers requests. Calculations do not belong here.

At startup, in this order:

1. `content.go` gathers what the site shows for an export, with the menu.
2. `pages.go` lists the pages that are the same for everyone, with their titles and descriptions.
3. `build.go` renders them in each language with `render.go`, and compresses pages and CSV files.
4. `web.go` connects the routes. `pageserver.go` answers for those pages.

Profiles and comparisons of two people are rendered when somebody asks, in `profile_routes.go` and `duel_routes.go`.

## Rules

- A new kind of page is a function in `pages.go`. It enters the sitemap and the search by itself.
- A page in other languages needs its address in each catalog of `internal/locale/catalogs`.
- Nothing that only the startup needs may stay reachable from a handler: memory is the tightest budget.
- A file of `static` is served by its name and kept by browsers for a year. A changed file needs a new name, and the old one stays while old pages may ask for it.
- Keep the files of `static` and `templates` in line with the [design guide](../../.claude/skills/design/SKILL.md).
