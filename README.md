![WCA Analysis. How fast is the world solving? A chart made of cube stickers shows how many people have each 3x3x3 average. Half are between 10 and 30 seconds.](.github/hero.png)

Charts that answer questions about speedcubing, from every official result of the World Cube Association (WCA). Which countries are the fastest? How much does practice help? How good is your time?

It shows what rankings do not: comparisons, distributions and changes over time, for each event and country.

## How it works

```mermaid
flowchart LR
    A[WCA export] -->|sync| B[Snapshot file] --> C[Go server] --> D[Cloudflare] --> E[Browser]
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
| [Operating checklist](COMPLIANCE.md) | Privacy requests, releases, accessibility and advertising |

## Search visibility

1. At the HTTPS edge, permanently redirect HTTP on the public hostname to HTTPS and keep the existing `www` redirect. Preserve the path and query string and verify that both variants reach the HTTPS apex in one hop. For Cloudflare, a Single Redirect scoped to HTTP on the apex leaves the tunnel's local HTTP service unchanged.
2. Serve the app with `-url` set to the canonical HTTPS origin. Verify that `/sitemap.xml` returns XML and lists only that origin, and that the public `/robots.txt` includes its sitemap URL. Cloudflare may prepend managed crawler rules; make sure those rules still allow search crawlers to read the pages. Downloads and individual profiles use `noindex`, so leave those URLs crawlable.
3. Verify the domain property in [Google Search Console](https://search.google.com/search-console), submit `/sitemap.xml`, and inspect the home page, `/events/333`, `/trends` and `/countries/mexico`. Record indexed pages, impressions, clicks and available Core Web Vitals before making further changes. Share original findings with a stable chart link and the source data rather than creating extra pages for keyword variants.

## Localizing the site

The English URLs are stable. A locale catalog in `internal/web/locale-*.json` supplies display text and lists the source paths with a complete translation. `/countries/*` includes the country profiles and comparison pages generated from the snapshot; it does not publish arbitrary paths. Write copy in the voice of someone explaining the sport to another cuber, not as a literal translation. Preserve WCA IDs, official names, chart anchors, and statistical definitions. When checking a translation, include metadata, navigation, tooltips, labels, errors and downloads.

Before releasing a locale, have a native speaker who competes and can read the English source review the rendered pages. Give them the comparison data and ask them to check what each claim actually means, especially averages, DNFs, thresholds and denominators. For Spanish (`/es/`), use `promedio`, `single` (introduce it as `intento individual`), `DNF`, `primera ronda` and `final`. For Brazilian Portuguese (`/pt-br/`), use `média`, `single` (`tentativa individual`), `DNF`, `primeira rodada` and `final`; use `modalidade` for a WCA event and `competição` for a meet. Review privacy and reuse notices against the English source as well.

Translated CSVs keep the same row order and numeric representation as their English equivalents, with translated headers and readable category labels. Do not apply presentation-only decimal separators or percentage spacing to values in the CSV.

Use the WCA export's international participation to prioritize languages, not to infer which language any individual speaks. In the December 21, 2026 export, current WCA person records include 30,482 people representing China, 10,615 Brazil, 7,102 Poland, 6,817 Russia, 5,108 France, 4,698 Korea, 4,527 Taiwan, 4,465 Indonesia, 4,406 Germany and 3,443 Japan. After Spanish, prioritize Brazilian Portuguese (which can reuse the Latin-script layout), Simplified and Traditional Chinese, Polish, Russian, French, Korean, Indonesian, German and Japanese. Validate demand in multilingual markets separately: a count for India, the Philippines, Malaysia or any other country does not tell us what language people want to read. Right-to-left locales are outside the current scope.

## Data

This is an independent site based on [competition results](https://worldcubeassociation.org/results) owned and maintained by the World Cube Association. The image above uses the export of December 19, 2026.
