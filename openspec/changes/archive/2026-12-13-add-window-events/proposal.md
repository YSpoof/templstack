# Proposal

## Why

A template can bind handlers to element events only. Keyboard shortcuts for
the whole page, `popstate`, `online`, `storage`, `visibilitychange` and the
other events of the window and the document are refused today ("templstack
has no form for window and document events yet"), so an application has to
leave the framework for them, and a hand-written listener outlives the page
that added it when navigation happens in place.

## What Changes

- `on.Window(h)` and `on.Document(h)` wrap one handler of package `on`,
  spread on any element: `<div { on.Window(on.KeyDown(func(e Event) { ... }))... }>`.
  The listener goes on the window or the document and lives exactly as long
  as the element's part of the page.
- The events that fire only on the window or the document get generated
  functions in package `on` (`on.PopState`, `on.Online`, `on.Storage`,
  `on.VisibilityChange`, ...), usable only inside the wrapper of their own
  target.
- The generator refuses such an event outside its wrapper, a wrapper around
  an event that cannot fire on its target where that is known, `e.Value()`
  and `e.Checked()` inside a window or document handler, and `beforeunload`,
  `DOMContentLoaded` and `readystatechange`, each with a message that says
  why and what to write.
- Two marker kinds beside `e`: `w` (window) and `d` (document), pinned for
  the server and the runtime by a shared table. Every existing marker stays
  byte-identical.
- **BREAKING** for nothing written today: `on.Event("popstate", ...)` was
  already refused; its message now shows the form to write.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: the window and document events get functions and the
  two wrappers; the requirement that they have no function changes.
- `browser-runtime`: handlers on the window and the document, owned by the
  element's part of the page.
- `client-reactivity`: what `Event` offers inside a window or document
  handler.

## Impact

`on/` (wrappers, regenerated `events_gen.go`), `internal/templgen` (event
tables, rewrite of the wrappers, messages, goldens), `rx/ref` (two forms),
`browser/bind.js` (two marker kinds), shared table
`browser/testdata/markers.json`, node and browser tests, `docs/reactivity.md`,
`docs/reference.md`, `README.md`.
