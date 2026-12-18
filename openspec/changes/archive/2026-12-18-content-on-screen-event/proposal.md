# Proposal

## Why

A page's own script (a tooltip library, a chart, a player that marks the
playing row) must set up elements when they appear and again when the
browser changed them. The runtime had one event for each moment (`ready`,
`navigate`, `shard`) and none for a block the browser rendered again, so a
script listened to three events and could not know a row had changed.

## What Changes

- One event, `templstack:content` on `document`, with
  `detail: { cause, elements }`, fires after the specific event of the same
  moment: `ready`, `navigate`, `shard` and `block`.
- `block` lists the rows added or changed and, when the markup outside rows
  or the whole region was rendered, the region's top-level elements; one
  event per reactive flush, deduplicated, in document order, connected
  elements only.
- A block's first run reports nothing: its content is part of the event of
  the moment that put it on the page, so a view navigation fires `navigate`
  alone.
- The existing events are unchanged.

## Capabilities

### New Capabilities

### Modified Capabilities

- `browser-runtime`: the event `templstack:content`.

## Impact

`browser/appEvents.js`, `browser/block.js`, `browser/blockRows.js`,
`browser/navigatePage.js`, `browser/runtime.js`, `browser/shardSend.js`,
`browser/testdata/imports.json`; `docs/scripts.md`, `docs/reference.md`,
`docs/shards.md`, `docs/reactivity.md`.
