## Why

A finger on a slider sends no `mousedown`, so a field bound with `Lazy` or
`Debounce` keeps the focus and its typed text is not written yet. Written
later, by the field's `change` or delay, it replaced what the slider set.

## What Changes

- Another control's write of a signal (of the same field of a row or struct)
  first writes the unwritten text of the focused `Lazy` or `Debounce` field
  bound to it: the control touched last holds the signal.
- A field of another signal, row or field is not written; a write that waited
  for a press writes none; a `Set` by code is no control's write; a reset of a
  form that holds a control of the signal is one.
- A delayed field that loses the focus has its write due then, also where the
  browser fires no `change`; it waits for a press like any other.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: MODIFIED "Debounced and lazy fields".
- `url-state`: MODIFIED "Pending writes and navigation".

## Impact

`browser/model.js`, `browser/handlers.js`, `docs/handleroptions.md`.
