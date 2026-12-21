![WCA Analysis. How fast is the world solving? A chart made of cube stickers shows how many people have each 3x3x3 average. Half are between 10 and 30 seconds.](.github/hero.png)

Charts that answer questions about speedcubing, from every official result of the World Cube Association (WCA). Which countries are the fastest? How much does practice help? How good is your time?

It shows what rankings do not: comparisons, distributions and changes over time, for each event and country.

## How it works

```mermaid
flowchart LR
    A[WCA export] -->|sync| B[Snapshot file] --> C[Go server] --> D[CloudFront] --> E[Browser]
```

A single Go binary converts the public WCA export into a compact file, maps it into memory and renders every page when it starts. There is no database or frontend framework. Charts and CSV downloads work without JavaScript; a small browser script adds chart customization, link copying and image downloads.

## Run it locally

You need [Go](https://go.dev/dl/) 1.27 or later. Get the newest export, about 130 MB:

```powershell
go run ./cmd/wcadata sync
```

Start the site at http://localhost:8080:

```powershell
go run ./cmd/wcadata
```

## Documentation

| Document | What it covers |
|---|---|
| [Product](.claude/skills/product/SKILL.md) | What the site is for and what it leaves out |
| [Design](.claude/skills/design/SKILL.md) | Color, type, layout and charts |
| [Architecture](.claude/skills/architecture/SKILL.md) | Data, cache, performance budgets and decisions |
| [Infrastructure](infra/README.md) | Create the AWS resources and deploy |
| [Code](.claude/skills/code/SKILL.md) | Style, good practices and tests |
| [Working rules](AGENTS.md) | Commands, permissions and rules of the WCA data |
| [Contributing](CONTRIBUTING.md) | How to send a change |

## Search visibility

1. At the HTTPS edge, permanently redirect HTTP on the public hostname to HTTPS and keep the existing `www` redirect. Preserve the path and query string and verify that both variants reach the HTTPS apex in one hop. For Cloudflare, a Single Redirect scoped to HTTP on the apex leaves the tunnel's local HTTP service unchanged.
2. Serve the app with `-url` set to the canonical HTTPS origin. Verify that `/sitemap.xml` returns XML and lists only that origin, and that the public `/robots.txt` includes its sitemap URL. Cloudflare may prepend managed crawler rules; make sure those rules still allow search crawlers to read the pages. Downloads and individual profiles use `noindex`, so leave those URLs crawlable.
3. Verify the domain property in [Google Search Console](https://search.google.com/search-console), submit `/sitemap.xml`, and inspect the home page, `/events/333`, `/trends` and `/countries/mexico`. Record indexed pages, impressions, clicks and available Core Web Vitals before making further changes. Share original findings with a stable chart link and the source data rather than creating extra pages for keyword variants.
| [Operating checklist](COMPLIANCE.md) | Privacy requests, releases, accessibility and advertising |

## Data

This is an independent site based on [competition results](https://worldcubeassociation.org/results) owned and maintained by the World Cube Association. The image above uses the export of December 19, 2026.
