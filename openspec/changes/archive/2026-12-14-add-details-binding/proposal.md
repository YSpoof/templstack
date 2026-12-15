# Proposal

## Why

An application cannot close an open `<details>` from its own code, and a
one-way reactive `open` attribute (`<details open?={ sig.Get() }>`) is written
again at every render, closing a panel the visitor opened. Writing `open`
from the server only leaves no way to open a closed panel when a field error
inside it appears. A two-way binding of the open state, as Svelte's
`bind:open`, solves all three.

## What Changes

- `Bind(s)` with a `bool` signal (or a named bool type) gains an element:
  `<details { Bind(open)... }>`. The server writes `open` when the signal is
  true; the browser shows the signal as the element's open state and writes
  the signal from the element's `toggle` event.
- `BindField(state, "Open")` and `BindAt(rows, key, "Open")` with a bool
  field bind a `<details>` the same way.
- The generator refuses, at the marker, a signal (or field) of another type
  on `<details>`, and the options `Lazy` and `Debounce` there.
- A Go helper that returns the binding for a `<details>` wraps it in
  `ref.OpenRef`, the generated form on that element.
- `<dialog>` is not bound: `ShowModal`, `Close` and `on.Close` drive it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: a new requirement for the details binding and its
  refusals; "No second checked attribute" and "Only where the element is
  seen" cover `open` on `<details>`.
- `templ-integration`: "Binding options" refuses options on `<details>`.

## Impact

- `rx/binding.go` (doc), `rx/ref/bind.go` (`OpenRef`), generator
  `internal/templgen/rewrite.go`, `browser/model.js`.
- Tests at each layer, one Chrome end-to-end test, one example, docs.
- No new dependency; no change to `rx`'s functions.
