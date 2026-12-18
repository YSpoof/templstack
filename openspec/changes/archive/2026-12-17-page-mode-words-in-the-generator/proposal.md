# Proposal

## Why

`page-modes` gave pages the words `ssr=false` and `csr=false` and left the
generator's side out ("Not built" in `docs/pageviews.md`): nothing stopped
an `ssr=false` page whose view the browser cannot render until the program
panicked at start (`CheckModes`), nothing stopped a `csr=false` page from
holding `State`, `on.Click` or a shard placed with `Defer`, which never run
there, and `-explain` did not say a page's mode. A page template could also
write the document (`<html>`, `<head>`), which the layouts and the default
document write.

## What Changes

- An `ssr=false` page whose view does not exist, or whose view navigates
  through the server, is an error at generation, at the page's template,
  naming the construct that stops it and where.
- A `csr=false` page has no view (its verdict is `csr=false: the page loads
  no runtime`) and each construct of the page and of the components of its
  package it calls that only the runtime makes work is an error at its line,
  once for a component two pages call: `State`, `LiveState`, `Derived`,
  `LocalStorage`, `SessionStorage`, `Snapshot`, `Effect`, `Keep`, `Ref`,
  `ConfirmLeave`, `Bind`, `BindGroup`, `BindAt`, `BindField`, any function of
  package `on`, a shard placed with `Defer` or `Lazy`, and a shard declared
  with `Live`, `Every` or `Debounce` even when placed with `Component`.
- A page template that writes `<!DOCTYPE>`, `<html>`, `<head>` or `<body>`
  is an error, whatever its mode and also when it is `bare`.
- `-explain` prints each page's mode as its verdict (`SSR+CSR`, `SSR+CSR;
  CSR navigation through the server: WHY`, `CSR, ssr=false: the browser
  renders the first load`, `SSR, csr=false: no runtime`, `SSR: WHY`) and
  counts the modes in its last line; `-explain=all` lists the `csr=false`
  stop; the route tree's pages carry their mode.

## Capabilities

### Modified Capabilities

- `page-modes`: added requirements for the generator's checks of the words
  (the capability is new in the change `page-modes`).
- `page-views`: "Explain lists the verdicts".

## Out of scope

A mode on a layout or an error page, an `ssr=false` page of a slash tree
(`CheckModes` still stops the program at start), `//templstack:server` with a
mode word (the routes generator's error, `page-modes`), layouts and
components of other packages for the `csr=false` check, and `CheckModes`
itself, which stays the check at start-up.
