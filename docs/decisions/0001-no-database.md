# 1. No database

## Context

The data comes from the public WCA export and changes only when a new one is published. Nobody writes to the site. It must be very fast and cost under $20 a month.

## Decision

`sync` turns each export into one file, a snapshot: columns of numbers in the order we read them, with the rankings already worked out. The server maps it into memory.

## Consequences

- There is nothing to run, back up or pay for besides the server, and no network between a request and its data.
- A wrong snapshot is never repaired: it is made again from the export. A change of format works the same way.
- Each export replaces everything, so a person removed by the WCA also leaves the site.
- Every new kind of query is code of ours, not SQL.

## Revisit when

The site stores anything that visitors write.
