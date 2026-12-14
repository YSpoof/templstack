# Proposal

## Why

Some reactions start from things that are not DOM events: an element comes
into view (lazy content, infinite lists, "seen" marks), an element changes
size (layouts that depend on the space they get, which the server cannot
know), or time passes (polling, a clock). Each needs an observer or a timer
today, which a handler cannot create, and which would outlive its part of
the page.

## What Changes

- Three triggers in package `on`, spread like handlers:
  `{ on.Visible(func() { ... }, on.Once)... }` runs when the element enters
  the viewport; `{ on.SizeChange(func(w, h int) { ... })... }` runs when its
  size changes, with its border box in whole CSS pixels;
  `{ on.Interval(5*time.Second, func() { ... })... }` runs repeatedly while
  the element is in the page, paused while the document is hidden, never
  overlapping itself.
- Each lives exactly as long as the element's part of the page.
- Options: `on.Once` on `Visible`; `on.Debounce` and `on.Throttle` on
  `SizeChange`; none on `Interval`. The generator refuses the others, a
  trigger inside `on.Window` or `on.Document`, and an interval that is not a
  constant from 100 ms to one hour.
- Protocol: one marker kind `t` beside `e`, `w`, `d`:
  `data-ts-REF="TOKEN t visible/once PAYLOAD"`, `t size PAYLOAD`,
  `t interval/every:5000 PAYLOAD`, pinned by the shared table.
- The name `on.Resize` stays the `resize` event; the size trigger is
  `on.SizeChange`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `templ-integration`: the three triggers and their checks.
- `browser-runtime`: observers and timers owned by the element's part of the
  page; the marker kind `t`.
- `expression-translation`: a handler of type `func(int, int)`.

## Impact

`on/` (three functions), `internal/render` (trigger rules), `internal/templgen`
(rewrite, checks, goldens, errors), `rx/ref` (`TriggerRef`),
`browser/triggers.js` (new), `browser/bind.js` (kind `t`), fake observers for
node tests, a Chrome test, `browser/testdata/markers.json`, `docs/`.
