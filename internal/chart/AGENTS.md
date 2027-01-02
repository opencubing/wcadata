# internal/chart

How charts are drawn: geometry, scales, tooltips and CSV. This package knows nothing of the WCA; `internal/analysis` gives it names and numbers.

## Rules

- Start from `Bars`, `Columns`, `Lines` or another existing kind before writing a new one.
- Work out positions here. The templates of `internal/web` and the images of `internal/sharecard` only print them, so a new kind must work in both.
- Build a chart inside `Localized`, which makes it again in each language. Text and numbers go through the `locale.Locale` it receives.
- Sizes are SVG units, about one pixel on a card. Pass positions through `Round` to keep pages small.
- `Head` and `Rows` are the CSV: they have everything the chart shows, tooltips included.
- The English charts stay in memory. Their closures must not hold a list of everyone; `Forget` drops the rows that only the CSV needs.

Colors, guides and labels follow the [design guide](../../.claude/skills/design/SKILL.md).
