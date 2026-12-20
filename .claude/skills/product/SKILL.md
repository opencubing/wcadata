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
- Compare like with like: one best result per person, shares instead of totals when sizes differ, twelve-month periods instead of an unfinished year.
- Show gender only as worldwide annual totals and shares, never by person or country.

## What does not

- Rankings, lists of results and lists of records. The WCA has them: link to it.
- Accounts, comments, or anything that stores what visitors write.
- Anything that makes the site look official. It is not, and the About page says so.

## Structure

The menu has Events, Countries, People, Trends and About, and "Find your level" as a button. A new chart goes in the section of its subject.

Each event that is still held and each country with enough people has its own page, which starts with the same three cards: speed, level and growth. The front page shows the three cards of the selected event, then an analysis block with the event options and the chart categories in a left sidebar.

## Text

- The site is called WCA Analysis. Only the code, the command and the service are called `wcadata`.
- Simple English: short sentences, common words, no jargon beyond what cubers use. Many readers are not native speakers.
- The title of a wide chart is a question when it can be ("Which events are the most popular?"). A small card has one or two words ("Speed").
- The note under the title says what is measured, in which unit and, if it is not obvious, whether higher or lower is better.
- Say "people" and "fastest". Avoid claims that the data does not prove, such as "strongest" or "best country".
- Warn when a year is not over.
- A new way of measuring gets an entry under Methodology in `internal/web/about.html`.

## Decisions

| Decision | Why |
|---|---|
| No rankings | The WCA already does them well |
| Fastest countries use the median of their best people | One champion does not make a fast country |
| Public and read-only, without accounts | Every page is the same for everyone, so it can be cached |
