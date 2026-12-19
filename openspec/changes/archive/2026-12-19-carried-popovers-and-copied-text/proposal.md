# Proposal

## Why

Three small gaps, each found while using the framework:

- A refresh in place noted each open popover and dialog and opened the new
  page's element of the same id again. A toast whose state went back to its
  start renders `hidden`; opened again it sat in the top layer with nothing
  on screen, and no effect ran to close it.
- A handler that copies text the page already shows had to hold the text a
  second time to give it to `ui.CopyText`.
- `templstack:content` was dispatched with an empty list when a shard's
  answer rendered no element, or when every listed element was removed by a
  listener of the event before.

## What Changes

- A refresh in place does not open again a popover or dialog whose new
  render carries `hidden`; one the new render shows opens again, one the new
  page's own code opened is left (`browser/carryView.js`).
- `ui.CopyTextOf(ref)` copies what an element shows: the `value` of an input
  or a textarea as it is, else the element's text trimmed. It is false for an
  element not in the page and for a refused write. It stands where
  `ui.CopyText` stands and is refused where it is: in a reactive expression,
  a nested function literal and a package function; on the server it panics
  (`ui/device.go`, `browser/device.js`, `browser/refs.js`,
  `internal/transpile/device.go`).
- `templstack:content` is not dispatched when no listed element is left in
  the page, or when nothing was swapped (`browser/appEvents.js`). The event
  before (`templstack:shard`, `templstack:navigate`) is dispatched as ever.

## Impact

`browser/carryView.js`, `browser/device.js`, `browser/refs.js`,
`ui/device.go`, `internal/transpile/device.go`; tests in `browser/test`,
`ui` and `internal/transpile`. A listener that counted `templstack:content`
events no longer sees one for an answer without an element.
