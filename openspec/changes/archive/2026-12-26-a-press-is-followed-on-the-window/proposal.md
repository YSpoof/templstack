## Why

The runtime followed a press through capture listeners on the document. A
page's own capture listener on the document, added first, that stopped the
`click` or the `pointerup` hid it from the runtime: a shard's answer held for
the press then waited for a time limit.

## What Changes

- The runtime follows a press on the document's window, whose capture phase
  comes before the document's; on the document itself where it has no window.
- What a script dispatches on the window itself starts no press and ends none.
- Not covered: a capture listener on the window added before the runtime
  follows its first press, which stops the event.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: MODIFIED "A shard's answer waits for a held pointer".

## Impact

`browser/press.js`, `browser/test/fakeDom.mjs`, `docs/runtimeevents.md`.
