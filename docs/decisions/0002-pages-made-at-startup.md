# 2. Go makes the pages when the server starts

## Context

Almost every page is the same for everyone until the next export. Pages must appear at once on a phone, work without JavaScript and be easy to index.

## Decision

One Go program makes the HTML and the SVG charts with the standard library. At startup it renders every general page in each language and keeps it compressed in memory. Profiles and comparisons of two people are too many for that, so they are rendered when somebody asks.

## Consequences

- Serving a page is sending bytes that are ready.
- Startup takes over a minute on the server, and its memory peak is the tightest limit. Each language and each chart adds to both.
- A chart is drawn once in Go and used by the page, its SVG download and the image of a shared link.

## Revisit when

Startup no longer fits in the server's memory, or a view needs real interaction in the browser.
