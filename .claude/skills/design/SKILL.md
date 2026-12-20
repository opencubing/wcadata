---
name: design
description: How the site looks and behaves - color, type, logo, layout, phones, charts and accessibility. Read it before changing HTML, CSS, SVG, fonts or the logo, before drawing a new chart, and when reviewing how a page looks.
---

# Design

Calm and editorial: white page, black text, thin serif titles, and color only in the data. The styles live in `internal/web/page.html` and the chart template in `internal/web/home.html`. They are the truth for exact values; this file explains the choices.

## Rules

- The server renders complete HTML. Pages must be readable and filters must work without JavaScript.
- Plain CSS and plain browser APIs, no framework. Add JavaScript only for something HTML and CSS cannot do, and keep the content and controls usable without it.
- Every view has its own stable URL. Reject unknown filter values instead of ignoring them: each accepted variant is one more page to cache.
- Semantic HTML, real tables for tabular data, keyboard access, visible focus, WCAG AA contrast.
- Light theme only.
- Use `html/template`. Never mark export data as safe HTML.

## Color

- Color identifies a topic or a series. Controls and links stay black and gray, except for the footer and the analysis event capsule. They share lavender `#c394ff` and a dark shade of the same hue for text (`#2a0b45`, over 7:1 on lavender).
- Cards have one color per topic: blue for speed, orange for level, green for growth. In the sections, orange is for events and levels, green for people and blue for trends.
- Countries, and people from several countries, take the color of their continent, with a legend. They are the usual ones of the Olympic rings: Europe blue, Asia yellow, Africa black, Oceania green, America red, with pink for the south so that both can be told apart. Check any change with a color blindness simulation.
- A paler bar is one to read with care: a year that is not over, or a value under the reference of the chart. The note says which.
- Lines of one chart are steps of the same hue, darkest for the fastest.
- Use the existing variables and classes before adding a color.

## Type

- Newsreader for titles, never bold. Inter for everything else, up to weight 600. Chart titles are larger than their muted gray notes, which still meet AA contrast on white. The files are ours, in `internal/web/fonts`, with their licenses.
- Numbers use tabular figures, so columns line up.
- The logo has its own file, `logo-*.woff2`: Newsreader drawn for small sizes, with only the letters of "WCA Analysis". The large cut looks weak there. If the name changes, the file must be made again.
- Browsers keep a font for a year. Give a changed file a new name, or people will keep seeing the old one.
- Sentence case everywhere. No labels in capitals.

## Logo

The logo is the cubing sequence R U / R' U' in a two-by-two grid. The stepped counters of the R letters and unequal stems of the U letters recall charts. Keep it in one color: white to the left of the name in the black header pill, dark lavender in the footer and on the lavender tab icon. The same paths live in `internal/web/icons/brand-2.svg`. Give a changed icon a new asset name so browsers do not keep the old one.

## Footer

The same on every page: the symbol and the name, large and in one color, a way to "Find your level", and the main links. Keep the WCA attribution and data date separate from the bottom row with the site's copyright and links to the separate terms of use, data sources and privacy policy pages. Leave room for the back-to-top button when the row wraps. The footer's top edge is higher on the left and goes down in a diagonal. It has no form, because the site stores nothing from visitors.

## Shared links

Every page shows `internal/web/share-2.png`, of 1200 by 630 px, when someone shares it. Other sites keep it, so a new image needs a new name. Keep the previous URL working for old links. The README uses the same drawing.

## Layout

- The content is at most 1440 px wide.
- The front page uses narrower desktop gutters, shared by the logo, the event capsule and the content. In its analysis, a black square marks each title. One card border encloses the title, note, plot and table controls.
- Summary cards use three columns from `60rem` up. Below `60rem` they stack, at full width on the front page.
- Wide charts take the full width and scroll sideways inside their card on a phone. The page itself never does.
- Keep a chart card near or below 800 px with its title, note and plot in view. Shorten the plot instead of clipping it or shrinking its text. An open data table expands the card.
- Controls are 2.5rem high. Navigation is round, filters have small corners.
- The menu is in the center of the header. A black capsule slides to the section under the pointer or the keyboard focus and goes back, in gray, to the current one. It uses CSS anchors; a browser without them paints each section instead, and it does not move for people who ask for less motion.
- The panel of the menu is one sheet for all sections: it changes its height and its content slides to the same side as the capsule. Its links are tiles with the icon of the event, the flag or a small chart in large. Each tile icon is its own drawing: a chart link gets an icon for that chart, not one reused for the whole section. Groups of up to six fill the sheet, and longer ones go in rows of six.
- The menu opens in panels with a pointer that can hover or from the keyboard. On a phone each item leads to its section, which has the same links.
- The front-page logo stays fixed at every width, including when the analysis is in one column. On other pages the logo scrolls with the header below `60rem`. Section anchors leave room for the fixed badges when they could cover a heading.
- The front page opens with the event picker as one round gray strip (black capsule on the current event) and the three cards of the selected event. Below them the analysis block has a left rail that sticks while the wide charts scroll on the right: a lavender event capsule that opens a `<details>`/`<summary>` dropdown, and the chart anchors as a plain list. The square and text stay gray until their chart crosses the reading line 30% down the viewport, then both turn black without changing weight. Each chart and its anchor share a named view timeline scoped to the analysis block. Without timeline support the anchors still work and remain gray.
- The chart list only appears from `72rem` up, where a rail and a wide plot fit side by side. Below that, the analysis uses one column without the list.
- The strip and dropdown are two forms of the event picker. A scroll-driven animation fixes the dropdown under the logo as the strip leaves the viewport, on phones as well as on desktop. When the footer enters, the dropdown and any chart list fade out in place. The footer timeline's `entry` phase drives the summary and sheet separately from the dropdown's entrance animation. Without timeline support or with reduced motion, the dropdown stays in the normal flow.
- Back to top is a white circle with an up arrow, fixed at the bottom right. A scroll-driven animation fades it in over the first scrolls and out again at the top; without support it simply stays visible.
- On a phone of 360 px the logo and "Find your level" fit on one line.

## Charts

- Charts are server-rendered SVG, except the heat map, which is a table. "Show as table" gives the complete data for each chart.
- Use `barChart`, `columnChart` or `lineChart` before writing another kind. Their helpers round, label and place tooltips.
- Bars start at zero. One vertical axis per chart.
- Bars are in order of value, highest first, unless the horizontal axis has its own order, such as years. A chart of speed puts the fastest first.
- Single-series bars and columns use four light dotted guides, including zero, without Y-axis numbers. Put a small value inside each bar when it fits, or just beyond the end. Use plain text around 10 px with enough contrast against the bar, not outlined text. Dense charts can shorten or omit labels; the tooltip and table keep the exact values.
- A bar of a country or a person has its flag under it, and a bar of an event its icon. The event icons are our own drawings, in the colors of the logo: never take them from an icon package. They are in `internal/web/icons`, one file for all pages with a new name after each change.
- The bar under the pointer gets a gray band and a white tooltip with a neutral border and a light shadow: name, value in large, and the rest in gray. A bar leads to the page of its country or event, and that of a person to their WCA profile.
- Every bar or point has a tooltip. Nothing is only in the tooltip: the table has it too.
- A tooltip follows the mouse without leaving the visible plot. With the keyboard or without JavaScript it keeps its server-rendered position.
- Columns for grouped counts go in the order of the groups, with horizontal labels. The tooltips on these columns also open on keyboard focus.
- The hit area of a point is its visible size, no more: a bigger one lets a neighbor steal the hover, and what can be seen is what can be pointed.
- A line breaks where a year has no data; it never joins across the gap.
- A record uses a step: it stays level until the date of the next record. The table gives the record at the end of each year instead of listing changes.
- Stack columns only for parts of one total: two shades for first-time and returning competitors, or continent colors for the full top 100. Give the parts and their total in the table.
- A heat map uses shades of one color and prints a percentage in every cell. Use row and column headings and put the underlying counts in the data table.
- Long names are cut under the bar and complete in the tooltip and the table.
- Line, scatter and stacked charts keep labeled scales. Use a thin gray grid with round numbers.

## Check before showing it

1. Look at the page in the browser at 1440 px and at 360 px wide.
2. No text is cut or touches another: values over the bars, axis labels, the last label, tooltips.
3. The page does not scroll sideways at 360 px.
4. The menu and the tooltips work, and the focus is visible with the keyboard.
5. Compare the biggest and the emptiest case: an event with minutes, one with few people, a country with a long name.

## Decisions

| Decision | Why |
|---|---|
| Own fonts instead of those of the system | The site looks the same everywhere, for 70 KB on the first visit |
| Newsreader and Inter | Free licenses, an elegant title and numbers that are easy to read |
| 1440 px at most | Wider pages felt empty and too stretched |
| JavaScript only for mouse coordinates | The menu, tooltips and tables work without it |
