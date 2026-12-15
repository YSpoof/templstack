# Proposal

## Why

An element reference (`Ref(ctx)`) belongs to its render: a handler in one
shard cannot reach an element of another shard. A reported case: a
`<dialog>` whose open state is URL state, in one shard, opened by a button
of another shard. When the dialog is opened by Forward or a restore, its
opener never had the focus, so the browser returns the focus to `body` when
the dialog closes. The author wants to give it back to the opener from the
dialog's `on.Close`.

## What Changes

- `ElementByID(id)` in package `rx` returns an `ElementRef` that finds its
  element by its DOM id when a method is called:
  `ElementByID("loadButton").Focus()`. Every acting method of a ref works on
  it; on the server they do nothing. `Attr()` on it panics.
- The generator accepts it only as the receiver of an immediate method call
  in a handler or an effect function, also in a shared handler function,
  with a constant id of at least one character and no space; it refuses a
  variable, a capture, an argument, `Attr`, a call in a package function and
  any use outside a handler.
- The browser looks the element up with the page document's `getElementById`
  at each call. An absent id or an element not in the page does nothing;
  development mode logs it once per id and method. Two elements with one id:
  the first in document order.
- Translation: `$.byID("loadButton").focus()`, the id a string literal of the
  generated JavaScript. `browser/expr.js` re-exports `byID` from
  `browser/refs.js`, which shares the method table of refs.
- New name in package `rx`: `ElementByID`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: an element found by its id.
- `templ-integration`: the generation checks of `ElementByID`.
- `expression-translation`: the translation of `ElementByID(...).Method()`.
- `browser-runtime`: the lookup by id at each call.

## Impact

`rx/elementref.go`, `internal/transpile/ref.go`, `internal/templgen/refs.go`,
`browser/refs.js`, one line in `browser/expr.js`, node and Chrome tests,
`examples/refs`, `docs/refs.md` (new, the "Element references" section moved
out of `docs/reactivity.md`), `docs/expressions.md`, `docs/reference.md`.
