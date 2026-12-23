## Why

A `Set` of a render key, or typing into a field bound to one, changed the
address and rendered nothing: what the page read where the browser does not
follow it stayed stale until a navigation. The generator warned at each such
write and asked for a GET form or a link instead, so a search box or a filter
over a server's list could not be written as a bound field.

## What Changes

- A write of a render key renders the page on screen again in place for the
  address with the new value, with no history entry. Typed text is written to
  the address and rendered behind its field, held back while something entered
  would be lost. Every other write is a move: a navigation to that address,
  the page keeping its values until the next is shown. The visitor's move asks
  the leave guard and discards what a link discards; a script's is made only
  where nothing would be lost, else dropped. A picker or a number box moves
  when its choice is made. A move restores no snapshot; typed text keeps one of
  the same record. The render waits for work under way, shows no other address,
  stops on a page that keeps writing by itself, and on failure keeps the page or
  loads the document.
- The warnings at a `Set` of a render key, at a field bound to one and at a
  layout's change of one are gone; `templstack generate -explain` notes each
  write with what it costs, and the JSON carries `advice`, `writes` and
  `inLayout`.
- `url-state` REMOVED the three warning requirements; ADDED the requirements of
  the render; MODIFIED "Render keys", "A navigation that changes a render key
  shows the page", "A flash goes with the next navigation", "The generator notes
  the render keys of a package" and "The page's State is kept across a
  navigation that changes a render key".
- `page-views` MODIFIED "Explain lists the render keys".

`cx.RefreshPage` and `ui.RefreshPage` are unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `url-state`, `page-views`.

## Impact

`browser/urlState.js`, `writer.js`, `entered.js`, `handlers.js`, `model.js`,
`navigateWritten.js`, `navigateMove.js`, `picker.js`, `renderHold.js`,
`reactive.js`, `snapshot.js`, `leave.js`, `navigateRefresh.js`, `navigatePage.js`,
`navigatePending.js`, `renderHold.js`, `refreshBrake.js`, `carryView.js`,
`regionState.js`, `busy.js`, `navigateFetch.js`; `internal/templgen/renderkeywrite.go`, `renderkeywarn.go`,
`renderkeyrewrite.go`, `renderkeyuses.go` (`handlewarn.go` removed);
`cmd/templstack/renderkeys.go`; docs `urlstate.md`, `refresh.md`, `navigation.md`, `timelimits.md`, `reactivity.md`, `migrationrecipes.md`, `reference.md`;
`examples/page_modes` (the report page), `internal/browsercases` (the filter
and record pages). Specification only: no code is changed here.
