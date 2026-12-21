# Proposal

## Why

The archived change `2026-12-21-an-entry-is-its-address-text` wrote the entry
rule into the requirement text of `url-state` and `client-navigation`, but
three parts had no test yet and no scenario: an empty `href` and `href="?"`,
a GET form and `ui.Go` to the address on screen, and the known difference
between the drivers for an application's own `pushState` entry. The tests
exist now (`browser/test/navigate.sameEntry.test.mjs`).

## What Changes

- `url-state` MODIFIED "Query pairs are compared by key": the text says that on
  a page with a fragment `href=""` is the address without it, which the
  browser loads and the runtime leaves alone; scenarios for an empty `href`
  (on an address without and with a fragment), `href="?"`, a GET form to the
  address on screen, `ui.Go` to it, and the known difference as such.
- `client-navigation` MODIFIED "Link to the page already shown": scenarios for
  an empty `href` (without and with a fragment) and `href="?"`.

## Impact

Specification only: no code, no docs are changed here.
