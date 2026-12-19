# Proposal

## Why

A field bound with `Debounce` or `Lazy` holds its write back. When a shard
or a block rendered again inside the wait, the old content was released
before the morph kept the field: the release made the write at once, the
new binding of the field never saw a change after the update, and the
effect that saves the field (a procedure call, a search) ran with the wrong
timing, or not for the text typed. A debounced handler's pending run was
dropped by the same release, and a navigation in place left the focused
field's waiting write behind, so the leaving page's effects never saw it.

## What Changes

- A held write belongs to the field, not to its binding (`browser/model.js`):
  when the field is kept by an update, the field's new binding takes the
  write over with the rest of its wait, and the new content's effects see
  the value as a change when the wait ends. The field keeps its focus,
  caret and typed text.
- A write no binding takes over (the field is gone, or bound no more) is
  made once the update is bound, in a microtask after the release.
- A navigation in place makes the focused field's waiting write when it
  begins (`browser/navigatePage.js`).
- A debounced handler's pending run is left by the released handler and
  taken over by the kept element's handler of the same key, which runs it
  when the wait ends; one nothing takes over in that task is dropped. A
  throttled handler's pending run is still dropped (`browser/handlers.js`).
- `docs/handleroptions.md`, `docs/reactivity.md` and `docs/shards.md`
  describe it.

## Impact

`browser/model.js`, `browser/handlers.js`, `browser/navigatePage.js`; tests
in `browser/test`. A lazy field rendered again no longer writes on release:
the write is made on `change`, as before the update. A write whose field is
gone is made after the release, no longer dropped.
