---
name: architecture
description: How the data flows, how pages are rendered and cached, what runs in AWS, the performance budgets and the reasons behind each choice. Read it before changing packages, the snapshot, routes, caching, the infrastructure or the deploy, and before adding a dependency or a service.
---

# Architecture

Sections marked **planned** are agreed but not built yet. Remove the mark when they are.

## Overview

```
browser -> Cloudflare (HTTPS) -> tunnel -> EC2 (Go binary) -> snapshot file on disk
                                                                 ^
                                        WCA export -> conversion |
```

The data is read-only and changes only when the WCA publishes an export. Everything follows from that: there is no database, pages can be cached, and the server holds nothing that cannot be rebuilt.

## Layout

| Path | Holds |
|---|---|
| `cmd/wcadata` | The site's binary: the server, and `sync` to update the data |
| `cmd/deploy` | Build, upload over SSH, health check and rollback |
| `infra` | Terraform for the server and network |
| `infra/state` | Terraform for the bucket that holds the state of `infra` |
| `internal/export` | Download and parse the WCA export |
| `internal/convert` | Turn the export into a snapshot, and check it against the official rankings |
| `internal/snapshot` | Rankings, and the snapshot file: write it and map it into memory. `snapshottest` has the made-up snapshots that tests share |
| `internal/locale` | Translations, in `catalogs`, and how each language writes numbers and dates |
| `internal/chart` | Every kind of chart: its geometry, scales, tooltips and CSV |
| `internal/raster` | Draw shapes, text and our icons on an image |
| `internal/sharecard` | The image of a chart that other sites show beside a link |
| `internal/analysis` | What each page shows: its charts, findings and facts. A file starts with its section: `event_`, `country_`, `people_`, `trend_`, `home_`, `profile_` |
| `internal/web` | Routes, search, menu and how pages are rendered and sent |
| `internal/web/templates` | HTML templates, with the styles |
| `internal/web/static` | Scripts, fonts, icons and images, served by their own name: a new file needs no list |

Dependencies point one way: `web` -> `analysis` -> `snapshot` <- `convert` -> `export`. The site never sees the export format, and `analysis` knows nothing of requests or templates. `chart` uses only `locale`, and knows nothing of the WCA: `analysis` gives it names and numbers. `sharecard` joins `chart` and `raster`. `locale` and `raster` depend on no other package of ours.

## Data

`wcadata sync` does steps 1, 2, 3 and 5. On the server, each deploy runs it, and so does the `wcadata-sync` systemd timer every day at 02:00 UTC, a while after the WCA publishes. A lock keeps the two from running at once.

1. It asks the WCA API whether there is a new export, and stops if it already has a snapshot of it.
2. `internal/export` downloads only the tables it needs, using HTTP ranges on the ZIP. `scrambles` is skipped. Each table is stored as `.tsv.gz` with the compressed bytes as published, and its checksum is verified when it is read.
3. `internal/convert` builds a snapshot: columns of fixed-size integers, sorted for the queries we serve, with the rankings of all time and of each year already computed. It stops at any row it does not understand.
4. The file is renamed into place only when complete. The timer then sends `SIGHUP` to the running server, which builds every page from the newest snapshot while it keeps serving the old one, then switches without a restart. If the new one cannot be opened or rendered, the current one stays. The old data closes a minute later, once its requests are done. A reload peaks at about 1.3 GB, since both sets of pages live in one process for a while.
5. The last three snapshots of the current format are kept, and the downloaded tables are removed once converted. A server keeps reading a removed file it has already mapped.

Snapshots carry a format version, also in their name, so a release only sees the files it can read. A format change means rebuilding from the export, never migrating.

Competition venues use the competition's country, separate from the country in a result. Gender is read for the worldwide annual counts during conversion; the snapshot never stores gender by person.

Conversion joins the WCA's `result_attempts` table by result ID. It stores the valid attempt count per round in one byte per result and counts DNFs by WCA ID in one four-byte total per person. Event volume charts sum valid attempts at startup for individual events and the global view, where country totals roll up to WCA continents.

## Requests and cache

- Cloudflare does not cache pages: every request reaches the server, which serves them from memory. Browsers always revalidate. The `s-maxage` the server sends would let a CDN cache each page for a minute with no explicit invalidation.
- The general pages are rendered once at startup. Cubing Profile pages are rendered on demand from the same snapshot through an in-memory index of results by person, and cached by public WCA ID and event in the path. The lookup form uses the existing `page` query parameter to redirect to that path; the lookup responses themselves are not cached.
- Pre-rendered HTML in every language and every chart CSV are stored once in gzip form to limit the memory cost per locale. Browsers that accept gzip get the stored bytes; other clients get the same bytes decompressed. The CDN already varies by encoding, and the two representations have distinct ETags.
- The comparisons of two competitors follow the same rules as profiles: rendered on demand, cached by both WCA IDs and the event in the path, and not indexed. The name typed to find the second person travels in the body of a POST, whose response is not cached.
- Cubing Profile pages are compressed as they are sent, at the fastest level. It takes about a millisecond and cuts what leaves the server, which AWS charges for, to under a quarter.
- Rendering every page at startup leaves several times more garbage than the handler keeps, so the server returns it to the system once the handler is built (`debug.FreeOSMemory`). Without that, the startup peak stays resident.
- Shared-competition counts read compact, deduplicated competition rosters built at startup. Only rosters for the selected person's competitions are visited; no pairwise graph is stored. The full list is rendered in pages of 30 with the existing `page` cache key.
- The landing period is part of the path: `/` shows All years and each supported `/years/{year}` page is pre-rendered. The links do not require a new query parameter.
- Chart display settings and image export run in the browser. Neither changes the page cache key.
- A link to a chart is `page?chart=<id>#<id>`. Other sites never see the fragment, so the parameter tells the server which chart goes in the `og:` tags; the fragment takes people to it. The canonical stays on the page, and an unknown chart redirects to its page, so old links keep working.
- `/chart-image/` draws those charts as PNG from the same geometry as the SVG, when somebody asks: there are tens of thousands and few are shared. One is drawn at a time (about 20 ms), so that they never slow the pages down, and Cloudflare keeps each for a day. The address carries the export date, because other sites keep an image by its address. They are not in `robots.txt`, or the sites that respect it would show no image. The English charts stay in memory for this, so their closures must not hold a list of everyone.
- Event time distributions precompute counts for each valid year range at startup. The page includes the all-time chart, and the slider fetches a cacheable HTML fragment by event and year range. The fragment renders only the precomputed counts, never scans results, and does not add a query parameter.
- Chart CSV downloads use the same snapshot as the pages and are cached by path. Only profile downloads are generated on demand. A download includes all chart rows, regardless of display settings.
- Profile pages and their CSV downloads ask search engines not to index them. The lookup and profile pages do not send a referrer; this does not make their public URLs private.
- The server reads only the query parameters `region`, `year`, `page` and `chart`. Cloudflare's cache key includes the whole query string, so a new filter needs no edge change, and other parameters only split the cache.
- Profile photos are optional. The browser requests approved thumbnails only for the open profile and example profiles in view, one at a time. It keeps thumbnail URLs for up to an hour in the tab and shares only the API cooldown time across tabs. Lists of people at the same competitions show flags, never photos. No WCA API call is made by the Go server or needed to render profile data.
- Search finds pages and charts in the browser. Each language has an index at `/search/{language}.json`, under 10 KB compressed, built at startup from the list of pages and fetched only when the search opens. New sections and charts enter by themselves; a country adds only its page, because its charts repeat those of every other country. There are too many competitors for that, so the browser sends the text to `/search/people`, which scans the folded names in memory and answers with eight. It is a POST that nobody caches or logs, because what people type must not end up in addresses. `golang.org/x/text` folds the names like the browser does, accents and Korean included.
- Pages have an `ETag` made of the release and the export, so revalidating an unchanged page does not send it again.
- The site serves its own fonts from `/fonts/`. Their names carry a version, so browsers keep them for a year.
- The server gets its public address with `-url`, because a link shared on other sites needs the whole address of its image. `cmd/deploy` defaults to the Terraform output `url`, set in `terraform.tfvars`.
- Canonicals and the sitemap use the configured public origin, not the request host. The sitemap is generated at startup from the public page routes. Lookups, chart fragments, downloads and individual profiles stay out of the search index. `robots.txt` also blocks downloads, chart fragments and search indexes, so crawlers spend their visits on pages; never block profiles there, or crawlers could not read their `noindex`. The HTTPS redirect belongs at the edge, where the visitor's scheme is known.
- English keeps its existing URLs. Other languages use a locale prefix and server-rendered templates with embedded catalogs, so locale selection never varies a cached path by cookie or request header. Only paths with their own translation appear in the sitemap and reciprocal language alternates; never publish a localized URL that serves an English copy.
- A Cloudflare Tunnel serves the domain. `cloudflared` connects out from EC2 and forwards traffic to the local Go server. Cloudflare handles DNS and HTTPS; the connector credential stays out of Terraform state. See [the infrastructure guide](../../../infra/README.md).
- Cloudflare Web Analytics counts visits. Cloudflare adds its script to the pages at the edge, so the repo has no script tag, only the permission in the content security policy: one host to load it and one to send its data. It is the only outside script, and its 10 KB come on top of the budget for ours. The privacy policy describes what it sends: change both together.
- `/healthz` returns the running release and is never cached.
- The firewall accepts only SSH, from the maintainer's addresses; no web port is open. The hop from `cloudflared` to the server is plain HTTP on the same machine. The server sends HSTS and its other protections itself, since no edge policy adds them.

## Performance budgets

| What | Limit |
|---|---|
| Server time for an uncached page, p99 | 5 ms |
| Our JavaScript per page, compressed | 10 KB |
| CSS per page, compressed | 15 KB |
| LCP, mid-range phone on 4G | 1 s |
| Server and conversion together, resident memory | 1.5 GB |

A change that breaks a budget needs the user's agreement.

## Deploy

`cmd/deploy` runs from the maintainer's computer; no hosting service has access to the repo. Releases are named by UTC time and the last five stay on the server. Before the switch, the new release runs `sync` on the server; if that fails, the deploy goes on with the data already there, and stops if there is none.

Each release runs as its own instance of the `wcadata@` systemd unit, so a deploy never stops the site:

- The new release renders every page before it opens the port, then tells systemd it is ready. Startup takes over a minute on the server, and the old release serves meanwhile.
- Both bind port 80 with `SO_REUSEPORT`, so the kernel spreads connections between them. The deploy waits until `/healthz` reports the new version, then stops the old instance, which finishes its requests first.
- A release that never reports its version is stopped, and the old one keeps serving.
- The unit sets `GOMEMLIMIT=700MiB`: without it, startup peaks at 1.4 GB, which does not fit beside the running release on a `t4g.small`. With it, the peak is about 0.9 GB.

## Decisions

| Decision | Why | Revisit when |
|---|---|---|
| No database | Read-only data; a local file avoids memory, network and upkeep | We store anything users write |
| Go, standard library first | One binary, fast, cross-compiles from Windows | Never, without a measured need |
| Server-rendered HTML | Fast first paint, works without JavaScript, indexable | A view needs real client-side interaction |
| One EC2 `t4g.small` | Data stays in memory, within the $20 budget | Restarts or load become a problem |
| Cloudflare Tunnel, free plan | HTTPS, DNS and cache with no open web port, at no cost | The free plan's limits get in the way |
| Terraform state in a private S3 bucket | Survives the loss of a computer; versioned and locked | Never, without a concrete problem |
| No spending alert | Maintainer's choice | The maintainer asks |
| No CDN cache for pages | Maintainer's choice: visitors always get what the server serves | The server's load becomes a problem |

When a decision changes, edit its row in the same change as the code. The longer stories are in [docs/decisions](../../../docs/decisions/README.md); add a record there when a choice is hard to reverse.
