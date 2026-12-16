# Proposal

## Why

A navigation in place fetches the destination page and swaps it in, with a
runtime whose modules are loaded already. Its answer still carries some 5 KB
of `modulepreload` links (the same bytes as a document load) that the browser
parses and throws away.

## What Changes

- `ui.Scripts()` writes no preload links when the request carries
  `X-Templstack-Navigate: 1`, a prefetch included. The rest of the page, the
  head digest included, is unchanged: the digest never covered the links.
- Every page answer to GET or HEAD carries `Vary: X-Templstack-Navigate`, as
  the two bodies now differ and a cache must not hand the short one to a
  document load.

## Capabilities

### New Capabilities

### Modified Capabilities

- `page-rendering`: a new requirement, "Navigation answers leave out the preload links".

## Impact

`ui/render.go`; docs of navigation. No change in `browser/`.
