## Why

A press whose release the page is not told of (a `select`'s list closed with a
key) held answers until a limit. An answer of a shard above the pressed control
moved it, and the click was lost or reached another one.

## What Changes

- A press also ends at a key other than a modifier alone, its repeats not counted, and at a move of its
  pointer with no button down.
- A shard's answer waits for a press inside the shard or on anything after the
  shard's start in document order. A shard entirely after the pressed element
  does not wait, also where layout lets it move that element.
- A key typed while the button is really held ends the press: its click may be
  lost.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: MODIFIED "A shard's answer waits for a held pointer" and
  "Holding a shard update".
- `url-state`: MODIFIED "A render waits for what is under way in the part it
  replaces".

## Impact

`browser/press.js`, `browser/shardHold.js`, `browser/shardSend.js`,
`docs/reference.md`, `docs/shardstate.md`, `examples/runtime_events`.
