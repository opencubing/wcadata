# 3. The new release starts beside the old one

## Context

There is one small server, and a release needs over a minute to make its pages. Restarting would leave the site down during each deploy.

## Decision

Each release runs as its own service. The new one makes its pages while the old one serves, and both can listen on the same port. The deploy stops the old one only when `/healthz` reports the new version. New data needs no deploy: the running server builds the new pages and then switches.

## Consequences

- A deploy or an update of the data never stops the site, and a release that does not start leaves the old one in place.
- Two releases must fit in memory for a while, so the service sets a memory limit for Go.
- It needs no load balancer or second server, which the budget does not allow.

## Revisit when

One server cannot handle the load, or losing it for a while becomes a problem.
