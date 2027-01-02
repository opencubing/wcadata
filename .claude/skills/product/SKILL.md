---
name: product
description: What WCA Analysis is for, what it leaves out, and how it talks to people. Read it before proposing or adding a chart, a page, a menu entry or any text of the site, and when deciding whether an idea belongs here.
---

# Product

WCA Analysis turns the official results of speedcubing competitions into charts that answer a question. It is public, read-only and free, for cubers and for people who follow the sport. It offers many comparisons, each one understood at a glance.

## What belongs here

- Analysis that the WCA site does not offer: comparisons, distributions, changes over time.
- A chart answers one question that a person could ask. If the question is hard to write, the chart is not ready.
- A chart needs enough data to be fair. Where there is too little, leave the chart out instead of showing noise.
- Use everyone the data allows. A chart that follows people after their debut counts all who have had that much time, not a fixed range of debut years, so newcomers join as time passes. Limit the period only when the question is about now ("the last 12 months").
- Compare like with like: one best result per person, shares instead of totals when sizes differ, twelve-month periods instead of an unfinished year.
- Show gender only as worldwide annual totals and shares, never by person or country.

## What does not

- Rankings, lists of results and lists of records. The WCA has them: link to it. The one exception is the page of a continent, with a chart of its 10 fastest people in 3x3 and another of its best result in each event: they summarize a scene and lead to our profiles. Do not extend them to pages or longer lists.
- Accounts, comments, or anything that stores what visitors write.
- Anything that makes the site look official. It is not, and the About page says so.

## Structure

The menu has Events, Countries, People, Trends and About, and "Cubing Profile" as a button. A profile opens by public WCA ID and analyzes the person's official history rather than reproducing their WCA results list. A profile leads to a page that compares that person with another one, chosen by name or WCA ID: how both improved, how they did at the same competitions and who is ahead in each event. It compares two people and no more, so that it does not become a ranking. The separate result comparator needs no ID. A new chart goes in the section of its subject. Its code goes in `internal/analysis`, in a file named after that section.

Header shortcuts are curated, not a mirror of every chart. The People panel ends with ten well-known competitors, chosen by hand from several countries and not by rank; one who leaves the export leaves the menu. The Countries panel ends the same way, with ten countries that are fast or have many competitors. A panel can name a planned research topic, but it must not have dummy results, a fake link or a promise of a date.

The search finds charts, countries, events, pages and competitors, by name or WCA ID. A competitor leads to their profile, and those with more competitions come first, so that it is not a ranking of results.

Each active event, each country with enough people and each continent has its own page. The continents share a selector under the title, also on the Countries page, which starts with the page that compares them; a chart that compares continents goes there, not on the page of one. The landing page defaults to All years and offers calendar year views. The year views cover speed, world records, countries, competition experience and finals. The All years view is a short selection: every chart in it links to the page where it lives, so a new chart goes in its section and the header menu, not on the front page. Keep historical or rolling-period charts out of calendar year views. Give each chart a different question, with a finding supported by its data. Keep repeated views of the same measure on event or country pages, not in the landing feed.

## Text

- The site is called WCA Analysis. Only the code, the command and the service are called `wcadata`.
- Write in plain English with the voice of an independent speedcubing analyst. Use the terms cubers know: single, average, first round, final and DNF. Define a statistical term in context when readers need it to interpret a chart.
- The title of a wide chart is a question when it can be ("Which events are the most popular?"). A small card has one or two words ("Speed").
- Under each home topic heading, introduce the question or contrast that connects its charts. Keep chart methods and specific findings in their own cards.
- Use the note to identify who or what counts, the result type, unit and period, and the denominator for a share. Call out exclusions, sample limits and incomplete periods when they change how to read the chart.
- Offer an observation when it helps the reader interpret a result. Tie it to a value, cohort or period the chart can verify. Distinguish association from causation: competition experience is not a measure of practice hours, and a finalist's result is not evidence of pressure.
- Use one language per page, including tooltips, controls and image credits. Write source messages in English. Translate whole sentences and edit them for the way cubers speak in the target language. Format dates, numbers and percentages for the active locale. Keep official event names and competition terms consistent, and do not translate competitor names, WCA IDs or competition names.
- A new way of measuring gets an entry under Methodology in `internal/web/templates/about.html`.

## Decisions

| Decision | Why |
|---|---|
| No rankings, except the two charts of each continent | The WCA already does them well; the maintainer wants to see at a glance who leads each continent |
| Fastest countries use the median of their best people | One champion does not make a fast country |
| Public and read-only, without accounts | Every page is the same for everyone, so it can be cached |
