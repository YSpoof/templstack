# Proposal

## Why

Two branches merged after the last specification pass, with no change of
their own:

- A navigation that the effects of the state left start (`ui.Go`) while a
  back or forward makes the focused field's waiting write was started, and
  rewrote the entry reached; a traversal a newer navigation took over showed
  its entry anyway.
- Current-link marks were made as the walk met each link, before the page
  region's keys were bound: a layout's header link before the region whose
  query holds a render key's default (`/list?page=1` on `/list`) was
  unmarked on a fresh load and a body swap, marked after a region swap; the
  page of a region the runtime skips bound its held keys after the marks. A
  function literal given to a helper was not a read of a render key.

## What Changes

- `url-state`: "Pending writes and navigation": while a traversal makes the
  waiting write, a navigation the effects start does nothing and returns
  false; under the Navigation API driver the handlers show nothing when a
  newer navigation took over; the documented difference of an unrelated
  address write waiting at a back to another document, per driver (a limit).
  "Render keys": a function literal given to a helper, inline or by its
  variable's name, or named by another literal, is a read; a literal given to
  a component or to `on.*` is a handler; `ui.OncePerRequest`'s function
  counts; the links are marked once every key of the page is bound, a
  skipped region's held keys included.
- `client-navigation`: "Links to the page on screen": a first load and a body
  swap mark every link of the document once at the end. "Which links are
  current": a declared default counts for every link of the document (the
  limit "after the first element that reads the key" is gone); the fresh-load
  steps carry the navigation bar's links to the first page of the list and
  the wizard.

## Impact

`browser/navigateApi.js`, `browser/navigatePage.js`, `browser/current.js`,
`browser/runtime.js`, `browser/region.js`, `internal/templgen/renderkeys.go`;
docs `handleroptions.md`, `urlstate.md`, `currentlinks.md`. Specs `url-state`,
`client-navigation`. No code in this change.
