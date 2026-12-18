# Proposal

## Why

The browser's builder (`blockRender.js`) renders blocks and page views, but it
could not write the markers whose payload holds more than an expression's
captures: a two-way binding to a field of a struct a signal holds
(`BindField`) or of a keyed row (`BindAt`), the leave guard (`ConfirmLeave`)
and the leave, flash and failure triggers. A block or page that held one
stayed on the server. The universal template needs them written in the
browser too; the generator will write the calls once the runtime is pinned.

## What Changes

- `browser/blockMarkers.js` adds `b.bindField(form, s, name, option)`, `b.bindAt(form,
  rows, key, name, option)` and `b.guard(ref, captures, message)`, which
  write the server's attributes byte for byte but for the payload: `@N`, an
  entry of the render's live list, which the bind pass reads where the
  server's page has JSON.
- `guard.js` takes the guard's message from the live entry when the payload
  is `@N`.
- The triggers `on.Leave`, `on.Flash` and `on.Failure` need no method of
  the module (the builder's `b.on("t", ...)` writes their marker); their
  markup and behaviour in a render of the browser are pinned beside the
  others.
- The module loads only with a module of generated code that calls these
  methods (`ui/assets.go formsImport`).
- `browser/testdata/markertwins.json` holds the server's markup for twelve
  cases, held to the server's render by `rx/ref` `TestMarkersTwins` and to the
  browser's by `blockMarkers.twins.test.mjs`.

## Capabilities

### Modified Capabilities

- `browser-runtime`: added requirements for the builder's field bindings,
  leave guard and triggers, their module, and their twin table.

## Out of scope

The generator writing `b.bindField`, `b.bindAt`, `b.guard` or `b.on` for
these markers: it does not call them yet, so a block or a page that holds a
`BindField`, `BindAt` or `ConfirmLeave` still stops with the stop it had.
