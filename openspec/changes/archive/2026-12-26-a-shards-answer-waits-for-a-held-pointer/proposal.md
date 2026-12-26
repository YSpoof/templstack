## Why

A shard's answer that landed while the visitor held a pointer down could move
or remove the pressed control, and the click was lost or reached another one.
Only a page script could prevent it, with `templstack:beforeshard`.

## What Changes

- While a primary pointer is held on something inside a shard, an answer that
  changes the shard waits for the release and its click, 5 seconds at most,
  the listeners' holds included. No script is needed.
- The render after a write of a render key uses the same press: only the
  press's own end lets it go, no longer any `click` or `change` of the page,
  and it comes after the click's handlers.
- Not covered: a block that renders again in the browser during the press, an
  update of another shard above the pressed control, and an update in a view
  transition for a press that begins between the answer and the update.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: ADDED "A shard's answer waits for a held pointer";
  MODIFIED "Holding a shard update".
- `url-state`: MODIFIED "A render waits for what is under way in the part it
  replaces".

## Impact

`browser/press.js` (new), `browser/shardHold.js`, `browser/shardSend.js`,
`browser/renderHold.js`, `docs/reference.md`, `docs/shardstate.md`,
`examples/runtime_events`.
