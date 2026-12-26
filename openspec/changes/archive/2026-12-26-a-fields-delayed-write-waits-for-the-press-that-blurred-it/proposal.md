## Why

A press on another control takes the focus from a field bound with `Lazy` or
`Debounce`, so its `change` came with the button down. A block that read the
signal then moved or removed the pressed control, and the click was lost.

## What Changes

- The write of a `change`, or of a `Debounce` whose delay ends, waits while a
  primary press is held on another element: until the first handler runs, the
  press ends, or 1 second.
- The page and its effects follow the write before the handler's code; every
  handler of the event runs once, also where that removes its element.
- A box or radio button keeps the click's choice; of two writes of one signal
  the one due last lands last, a delayed control's own unwaited write after the
  waiting ones; a form reset leaves the default.
- The typed text replaces a `Set` of its signal made during the wait by code
  no handler starts then.
- A link's click, a form's submit, `pagehide`, another control of the signal, a
  navigation, a refresh and a snapshot make the write earlier.
- Still lost: a click whose press outlasts the second, one where a handler runs
  between press and click and the block moves the control, and one under a
  block that renders for another reason.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: MODIFIED "Debounced and lazy fields".
- `browser-runtime`: MODIFIED "A shard's answer waits for a held pointer",
  "Pending field writes" and "A navigation in place writes the focused field".
  "Debounced and throttled handlers" stays: it does not say when a field writes.
- `url-state`: MODIFIED "Pending writes and navigation".

## Impact

`browser/handlers.js`, `browser/model.js`, `browser/press.js`, `browser/bind.js`,
`browser/morphChoice.js`, `browser/reactive.js`,
`browser/navigatePage.js`, `browser/navigatePending.js`,
`browser/navigateRefresh.js`, `browser/snapshot.js`, `docs/handleroptions.md`,
`docs/bindings.md`, `docs/runtimeevents.md`.
