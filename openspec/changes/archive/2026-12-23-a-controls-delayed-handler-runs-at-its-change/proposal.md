## Why

A control's move is the visitor's, made at its `change`, but a debounced or
throttled handler of the control wrote after it: the move came late and
discarded what the visitor had entered meanwhile.

## What Changes

- A delayed handler of a control that is picked from, still waiting as the choice
  is made, runs then (at `change`; for a date or a time typed with keys on Enter
  or when it is left), so its move is made then.
- The specification states behaviour of the writes of a render key that was
  built and is now pinned by tests: whose write a clipboard event, a focus, a
  blur or a scroll is, a write a navigation drops, the fields of a date or a
  time, checkboxes, radio buttons, editable content, a focused `Lazy` field, what
  holds no render back, what a render keeps and waits for, and a view that fails.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `url-state`: MODIFIED "A write of a render key renders the page again", "Typed
  text is rendered behind the field it was typed into", "A move is a navigation to
  the address with the written keys", "A move is the visitor's or a script's", "A
  control that is picked from moves when its choice is made", "What a render after
  a write keeps" and "A render waits for what is under way in the part it
  replaces".

## Impact

`browser/handlers.js`, `browser/picker.js`, `browser/testdata/imports.json`,
`docs/urlstate.md`, and the tests under `browser/test`.
