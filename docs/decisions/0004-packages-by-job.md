# 4. Packages are split by what they do

## Context

`internal/web` had grown to 164 files in one folder, with the server, the calculations, the drawing of charts and the translations together. Anything could use anything.

## Decision

Each job has a package, and they depend on each other in one direction: `web` serves, `analysis` works out what to show, `chart` draws, `locale` translates and `sharecard` makes the images of shared links.

`analysis` is not split further by countries, events or people, because those files share most of their code. Their names start with the section instead.

## Consequences

- The compiler stops a calculation from using a request or a template.
- A new chart usually touches only `analysis`, and a new kind of chart `chart`.
- `analysis` stays a large folder.

## Revisit when

A part of `analysis` stops sharing code with the rest.
