# Proposal

## Why

An application ported to the framework keeps small scripts of its own only
because five browser abilities are missing: a context menu that opens at the
pointer, a fullscreen button, an element scrolled into view centred and
smoothly, a value a stream sets that a page script follows as an event, and
a window keyboard shortcut that does not swallow a space typed in a text
field. Each is a few lines a handler written in Go could say directly.

## What Changes

- Pointer position on an `Event`: `e.ClientX()`, `e.ClientY()`, `e.PageX()`,
  `e.PageY()`, rounded `int`s of the event's own coordinates, 0 for an
  event without them; allowed in window and document handlers.
- Fullscreen: `r.RequestFullscreen()` on an `ElementRef` and on
  `ElementByID`, and `ui.ExitFullscreen()`; a refusal of the browser is
  swallowed (development mode logs it once). `on.FullscreenChange` exists
  already and reaches `on.Document` and `on.Window`; the state is kept in a
  signal the application flips there.
- `r.ScrollIntoView(options...)` takes constant options of package `rx`:
  one alignment of `AlignNearest` (the default), `AlignCenter`,
  `AlignStart`, `AlignEnd`, and `Smooth`. Without options the call and its
  output are unchanged.
- `Dispatch` in the function of an `Effect`, dispatching from the element
  the effect's marker stands in, and in an `on.SizeChange` handler, from its
  element.
- Handler option `on.NotEditable`: the handler does not run, and
  `on.Prevent` does not act, when the event's target is a text field, a
  `<textarea>`, a `<select>` or inside editable content.
- Docs: an `Effect` does not run at page start (a dialog whose flag is set
  when the page renders needs `on.Mount`); a middleware's plain
  `http.Redirect` is turned into the navigation's answer.
- `examples/carousel` gains a context menu at the pointer, a centred smooth
  scroll, a fullscreen button and a window `space` shortcut.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `expression-translation`: the pointer methods, the `ScrollIntoView`
  options, `ui.ExitFullscreen`, and `Dispatch` in an `Effect` function.
- `client-reactivity`: what the pointer methods, `RequestFullscreen`, the
  scroll options and `Dispatch` from an `Effect` do in the page.
- `browser-runtime`: the `notEditable` filter of handler options.
- `templ-integration`: the option `on.NotEditable`.

## Impact

- Go: `rx/event.go`, `rx/elementref.go`, `rx/dispatch.go`, `ui/device.go`,
  `on/options.go`, `internal/render/options.go`, `internal/transpile`
  (`call.go`, `ref.go`, `device.go`, `dispatch.go`).
- Browser: `browser/handlers.js`, `browser/options.js`, `browser/refs.js`,
  `browser/device.js`, `browser/expr.js`, `browser/appEvents.js`,
  `browser/effectMarker.js`, `browser/triggers.js`.
- Docs: `docs/expressions.md`, `docs/refs.md`, `docs/browsercalls.md`,
  `docs/reactivity.md`, `docs/middleware.md`; lines for the hot files are
  handed to the integrator.
- No new dependency. Existing outputs and markers are unchanged.
