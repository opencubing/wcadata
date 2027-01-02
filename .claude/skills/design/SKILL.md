---
name: design
description: How the site looks and behaves - color, type, logo, layout, phones, charts and accessibility. Read it before changing HTML, CSS, SVG, fonts or the logo, before drawing a new chart, and when reviewing how a page looks.
---

# Design

Calm and editorial: white page, black text, thin serif titles, and color only in the data. The styles live in `internal/web/templates/page.html` and the chart template in `internal/web/templates/home.html`. They are the truth for exact values; this file explains the choices.

## Rules

- The server renders complete HTML. Pages must be readable and filters must work without JavaScript.
- Plain CSS and plain browser APIs, no framework. Add JavaScript only for something HTML and CSS cannot do, and keep the content and controls usable without it.
- Every view has its own stable URL. Reject unknown filter values instead of ignoring them: each accepted variant is one more page to cache.
- Semantic HTML, real tables for tabular data, keyboard access, visible focus, WCAG AA contrast.
- Light theme only.
- Use `html/template`. Never mark export data as safe HTML.

## Color

- Color identifies a topic or a series. Keep those colors separate from the brand: crimson `#a6192e` on the footer, favicon, and primary profile controls, with white text; use pale red `#ffd9db` and dark red `#611120` for the analysis selector and other soft accents.
- Cards have one color per topic: blue for speed, orange for level, green for growth. They are the colors of a cube, each with at least 3:1 contrast on white. In the sections, orange is for events and levels, green for people and blue for trends.
- Countries, and people from several countries, take the color of their continent, with a legend. They are the usual ones of the Olympic rings: Europe blue, Asia yellow, Africa black, Oceania green, America red, with pink for the south so that both can be told apart. Check any change with a color blindness simulation.
- A paler bar is one to read with care: a year that is not over, or a value under the reference of the chart. The note says which.
- Lines of one chart are steps of the same hue, darkest for the fastest. Lines of continents take the color of each continent, with its legend.
- Use the existing variables and classes before adding a color.

## Type

- Newsreader for titles, never bold. Inter for everything else, up to weight 600. Chart titles are larger than their muted gray notes, which still meet AA contrast on white. The files are ours, in `internal/web/static/fonts`, with their licenses.
- Numbers use tabular figures, so columns line up.
- The logo has its own file, `logo-*.woff2`: Newsreader drawn for small sizes, with only the letters of "WCA Analysis". The large cut looks weak there. If the name changes, the file must be made again.
- Browsers keep a font for a year. Give a changed file a new name, or people will keep seeing the old one.
- Our fonts cover Latin only. Chinese, Japanese, Korean and Cyrillic text falls back to system fonts, to keep the download small. Newsreader lacks the Vietnamese letters, and Georgia stacks their marks badly, so Vietnamese titles use Times New Roman. Japanese titles break lines between phrases (`word-break: auto-phrase`), not in the middle of a word.
- Sentence case everywhere. No labels in capitals.

## Logo

The logo is the cubing sequence R U / R' U' in a two-by-two grid. The stepped counters of the R letters and unequal stems of the U letters recall charts. Keep the mark in one color: white in the black header pill and on the crimson footer and favicon. The favicon lives in `internal/web/static/icons/brand-3.svg`. Google Search does not list SVG among its favicon formats, so the same drawing is also in `icon-1.png`, in `favicon.ico` and, with square corners because iOS rounds them, in `touch-1.png`: change them together. Give a changed icon a new asset name so browsers do not keep the old one, except `favicon.ico`, which has a fixed name and a one-day cache.

## Footer

The same on every page: the symbol and the name, large and in one color, a link to Cubing Profile, and the main links. Keep the WCA attribution and data date separate from the bottom row with the site's copyright, the maintainer's GitHub credit and links to the separate terms of use, data sources and privacy policy pages. Leave room for the back-to-top button when the row wraps. On pages with translations, the bottom row ends with a language selector: a round outlined button with a globe and the current language that opens a list of links upward. It is a `<details>` of links, not a `<select>`, so it works without JavaScript and needs no form. The footer's top edge is higher on the left and goes down in a diagonal. It has no form, because the site stores nothing from visitors.

## Shared links

A link to a chart shows that chart, and a link to a page shows its first one. `internal/sharecard` draws them at 1200 by 630 px: who or what it is about, the title, the plot, and a crimson band with the logo, the address, the source and the date. They are seen small in a chat, so they carry fewer marks than the page and larger text: ten bars when they have icons, eight rows, no tooltips. The colors repeat those of `page.html`: change both together. The images need their own typefaces in `internal/web/sharefonts`, with Cyrillic, Chinese, Japanese and Korean, because the server has no system fonts to fall back to.

The front page and the pages without charts show `internal/web/static/images/share-2.png` instead. Other sites keep it, so a new image needs a new name. Keep the previous URL working for old links. The README has its own image, `.github/hero.png`: competitors per year as cube stickers in the colors of their continents, on white.

## Layout

- The content is at most 1440 px wide.
- The front page uses narrower desktop gutters, shared by the logo, the period capsule and the content. Its analysis category headings use small, monochrome icons; individual chart headings stay text-only. One card border encloses the title, note, plot and toolbar.
- Summary cards use three columns from `60rem` up. Below `60rem` they stack, at full width on the front page.
- Wide charts take the full width and scroll sideways inside their card on a phone, with a shadow on the side that has more. Those by year open at the latest one. The page itself never scrolls sideways.
- Keep chart cards compact. Use 22 px titles and 13 px notes at the default text size, and shorten the plot itself instead of clipping it.
- Controls are 2.5rem high. Navigation is round, filters have small corners.
- Put a small diagonal arrow after the title of a linked feature and after contextual links to another page or an external source. Skip it for menus, tabs and links that only jump within the page. The arrow is decorative and does not change how the link opens.
- The header is a text-only editorial index. Desktop section names are links to their overview pages. Hover or keyboard focus opens a gutter-aligned gray panel with a category rail on the left and a link grid on the right. Without scripting, the overview links work directly. On smaller screens, Explore opens the shortcuts in collapsible sections. Disable sliding for reduced motion, and link only to live destinations. The language list is behind a plain globe next to the search, or the last section of Explore on smaller screens, where the bar has no room for it. The panels scroll when they do not fit, but never show a scrollbar: one that comes and goes distracts from the links.
- The navigation bar hides on downward scroll and reappears after a short upward scroll. Keep it visible while a menu is open or navigation has keyboard focus. The front-page logo stays fixed at every width; on other pages below `64rem` it follows the bar. Leave room below the bar for the fixed analysis selector and section anchors.
- Search sits to the left of "Cubing Profile": a gray pill with its name from `80rem` up, only the magnifier below. It opens a native dialog with a combobox, and "/" opens it too, except while typing in a field. Results are grouped by kind, best group first, with the first one already selected for Enter. Without JavaScript the button is hidden, because the menu and the overview pages already lead everywhere.
- Group period, category and view links in the same gray capsule control. Its black capsule slides to the hovered or keyboard-focused link, then returns to the selected link or disappears if none is selected. Keep the selected link identifiable by weight, and move the capsule instantly for reduced motion. Category and view links wrap when needed.
- The landing page opens with its period links, followed by the summary cards and the analysis topics. The compact pale-red calendar capsule is the second form of the same selector and shares its height with the logo badge. The rail links jump to whole topics and highlight in black while the reading line 30% down the viewport is inside that topic.
- The left chart index appears from `72rem` up. On the landing page it tracks topics; on other analysis views it groups links by subject and highlights the individual chart that crosses the same reading line. Below that width, the analysis uses one column without the index. Keep direct chart links and the scroll highlight usable without JavaScript. When the index does not fit, it scrolls with a thin thumb on a hairline, black while the index is in use, and its links fade at the edge that hides more.
- A scroll-driven animation fixes the period dropdown under the logo as the strip leaves the viewport, on phones as well as on desktop. When the footer enters, the dropdown and topic list fade out. Without timeline support or with reduced motion, the dropdown stays in the normal flow.
- Back to top is a white circle with an up arrow, fixed to the bottom-right corner of the viewport, independent of the content gutter. A scroll-driven animation fades it in over the first scrolls and out again at the top; without support it simply stays visible.
- On a phone of 360 px the logo, the search icon and Explore fit on one line. "Cubing Profile" is inside Explore there.

## Charts

- Charts are server-rendered SVG, except the heat map, which is a table. The grid icon in the toolbar, "Export data", downloads the complete chart data as a CSV without JavaScript.
- Put the WCA Analysis signature above the plot on the right, opposite the legend when there is one. The toolbar also offers a chart link, a standalone SVG download, and display settings. The SVG shows the description and any reading note above the plot, with the source below it.
- Every chart of a country, continent or event page says which one it is about in a line over the title, with its flag or icon, because people share screenshots of single charts. `nameCharts` adds it. The charts of a profile carry the name of the person, their flag and the event. Those that compare two people carry both names, with blue for the first and orange for the second everywhere on the page.
- The Speed and Level cards say after the title, in small gray text, whether they show singles or averages. They sit together and their figures do not compare.
- Chart titles are text only. Keep decorative event icons out of headings. Toolbar icons stay, and every chart whose data are events or countries, on the front page too, shows their icons or flags next to the names, because they are recognized faster than text.
- Display settings are local to the card. Offer label size and only the filters that apply to the plot. Hiding content keeps the original scale and CSV data, and an image reflects the visible plot.
- Event time distributions use one card with a two-handle year range below the plot. Default to all time; year ranges change the underlying data and both exports, not just which bars are visible. Keep the default chart and its CSV available without scripting.
- Use `chart.Bars`, `chart.Columns` or `chart.Lines` before writing another kind, in `internal/chart`. Their helpers round, label and place tooltips.
- Bars start at zero. One vertical axis per chart.
- Bars are in order of value, highest first, unless the horizontal axis has its own order, such as years. A chart of speed puts the fastest first.
- The charts share two marks with the brand: the sticker, a small rounded square like those of a cube, and the black of the logo. The sticker marks the end of a line, the points under the pointer, and the keys of legends and tooltips. Zero is a black line; the other guides are thin, light and solid, so that the data stand out.
- Single-series bars and columns use four guides, including zero, without Y-axis numbers. Put the value in black semibold text just beyond the end of each bar, never inside: it reads the same on every color. A label never runs over a taller neighbor. Dense charts can shorten or omit labels; the tooltip and CSV keep the exact values.
- The end of a line has its value in semibold and, when there are several lines, its name. The chart leaves the room that this text needs. A single line needs no name, because the title says it.
- A bar of a country or a person has its flag under it, and a bar of an event its icon. The event icons are our own drawings, in the colors of the puzzles: never take them from an icon package. They are in `internal/web/static/icons`, one file for all pages with a new name after each change.
- The bar under the pointer or with keyboard focus keeps its color while the others fade; without JavaScript it gets a light gray band. The tooltip is black like the logo, with the main value in Newsreader, large, and the rest in small Inter. Draw tooltips above the flags and event icons, without taking away the icon's link. Size the box to its own lines. A bar leads to the page of its country or event, and that of a person to their WCA profile.
- Every bar or point has a tooltip. Nothing is only in the tooltip: the CSV has it too.
- A tooltip follows the mouse without leaving the visible plot. With the keyboard or without JavaScript it keeps its server-rendered position.
- In a line chart, a pointer click or tap leaves no selection. Keyboard focus shows the crosshair and tooltip instead of outlining a whole year band.
- Columns for grouped counts go in the order of the groups, with horizontal labels. The tooltips on these columns also open on keyboard focus.
- The hit area of a point is its visible size, no more: a bigger one lets a neighbor steal the hover, and what can be seen is what can be pointed.
- A line breaks where a year has no data; it never joins across the gap.
- A record uses a step: it stays level until the date of the next record. The CSV gives the record at the end of each year instead of listing changes.
- Stack columns only for parts of one total: two shades for first-time and returning competitors, or continent colors for the full top 100. Give the parts and their total in the CSV.
- A heat map uses shades of one color and prints its value in every cell: the percentage that the shade shows, or another measure when the shade says how many people are behind it. The note explains the shade. Use row and column headings, leave a cell without enough data empty, and put the underlying counts in the CSV.
- When the values are close to each other, use `dotChart` instead of bars: a row for each one, with a line from the reference to a dot. The scale does not need to start at zero, because the dots show distances and not totals. It also compares each value with another one, such as a continent with the world; the reference is gray and the value goes next to the dot it belongs to.
- To show how a total is divided among many, use `blockChart`: the area of each block is its share, in a pale tone so that flags and black text read well. A block shows only the texts that fit, the tooltip has them all, and what does not fit in the chart goes in one gray block. The CSV lists every part.
- To compare the spread of paired changes, use a line for the middle half and a dot for the median, with a visible zero reference. Keep the quartiles and sample size in the tooltip and CSV.
- In scatter and interval charts, dim the other data marks on hover; in a line chart, keep the line that is being read. Always keep axes, tooltips and reference lines legible. Apply the same emphasis when an interactive SVG mark receives keyboard focus. Exports keep the normal opacity.
- Use shaded scatter quadrants only for named reference cuts. State both cutoffs and which direction is faster; keep all eligible points and avoid presenting the zone as a ranking.
- Long names are cut under the bar and complete in the tooltip and the CSV.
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
| JavaScript only for interaction enhancements | Menu disclosures, default charts, tooltips and CSV export work without it |
