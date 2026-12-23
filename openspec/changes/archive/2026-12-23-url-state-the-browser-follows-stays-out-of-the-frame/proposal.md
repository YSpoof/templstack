## Why

A layout that showed URL state (a tab's link, a search box, a filter's mark)
counted its value in the frame digest, so every link, form or write that
changed such a key replaced the body and the layouts lost their state,
although the browser sets URL state from the address after a region swap and
renders what follows it. A value the server had set, which is not the
address's, has to keep counting.

## What Changes

- A span a marker renders from URL state, and the value in its table entry,
  no longer count in the frame digest, on a page of a named visitor or none;
  the entry's binding counts.
- URL state never leaves a block's body out; live state or a live resource
  still does for a named visitor.
- What captures a form counts while the page shows the form's outcome.
- `templstack generate -explain` tells that a write takes the layouts only
  where a layout's frame counts the key, and as a condition.
- A signal the server `Set` counts whole, live state too, and a span rendered
  from then on that captures it counts in full; so does URL state where the
  browser does not follow it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: ADDED "URL state the browser follows stays out of the
  frame" and "Where a layout's URL state still counts"; MODIFIED "Live state
  stays out of the frame" (a signal the server set, a form's outcome) and "Values leave the frame for
  a named visitor" (URL state).
- `client-navigation`: ADDED also "A kept layout follows a key it shows
  through markers".
- `url-state`: ADDED "The note of a key a layout's frame counts".
- `live-resources`: MODIFIED "Live resources of kept layouts" (a span that
  counts for what else it captures).
- `page-rendering`: MODIFIED "What the frame digest tells apart" (what the
  browser keeps current is excepted).

## Impact

`internal/render` (`live.go`, `frame.go`, `block.go`, `table.go`), `rx`
(`query.go`, `signal.go`), `rx/ref` (`live.go`, `toggle.go`),
`internal/templgen` (`layoutframe.go`), `cmd/templstack` (`renderkeys.go`),
`docs/layouts.md`, browser tests under `browser/test`,
`internal/browsercases` and `examples/page_modes`.
Specification only: no code is changed here.
