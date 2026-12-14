# Proposal

## Why

Handlers change state, and state changes the page, but some acts have no
state to set: moving the focus to a field, opening a `<dialog>` as a modal,
showing a popover, scrolling a new message into view, submitting a form
from a key shortcut. They need a DOM method on a chosen element, which a
handler cannot reach without hand-written JavaScript.

## What Changes

- `{{ box := Ref(ctx) }}` creates an element reference of the render, of
  type `ElementRef` in package `rx`. `<input { box.Attr()... }/>` names the
  element; a handler or an effect function calls one of a fixed list of
  methods: `Focus`, `Blur`, `Select`, `ScrollIntoView`, `Click`, `ShowModal`,
  `Show`, `Close`, `ShowPopover`, `HidePopover`, `Reset`, `RequestSubmit`.
  Each is one DOM method with no or constant arguments; nothing else of the
  element is reachable.
- A method does nothing when the element is not in the page, and on an
  element without that method, where development mode logs it once.
- One ref names one element: a second `Attr()` of the same ref is a
  generation error where the generator sees it and a render error
  otherwise. In a shard rendered again, the ref names the element of the new
  content.
- Protocol: the marker `data-ts-ref="TOKEN ID"` on the element; a new capture
  type `r` whose payload entry is the ref's identity, in the form of signal
  identities.
- New names in package `rx`: `Ref`, `ElementRef`.
- The focus trap for menus and dialogs that are not `<dialog>` is written down
  as a follow-up (design decision 7).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: element references and their methods.
- `templ-integration`: `Ref`, `Attr` and their checks.
- `expression-translation`: ref method calls in handlers and effect
  functions, the capture type `r`.
- `browser-runtime`: the ref marker, the registry and the methods.

## Impact

`rx` (`Ref`, `ElementRef`), `internal/render` (identity and payload entry of
a ref), `rx/ref` (capture type), `internal/transpile` (method calls, `r`),
`internal/templgen` (checks), `browser/refs.js` (new), `browser/bind.js`
(marker), a hook of three lines in `browser/wire.js` (the capture type,
reported), node and Chrome tests, `docs/`.
