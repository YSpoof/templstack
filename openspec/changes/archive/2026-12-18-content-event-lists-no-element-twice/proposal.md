# Proposal

## Why

`templstack:content` of cause `block` listed the region's top-level elements
and the rows inside them when both the markup outside rows and the rows
rendered. A script's `setUp(root)` over each listed element then visited the
rows twice, and an element inside another block's listed element was listed
beside it.

## What Changes

- The list of `templstack:content` holds only elements in the page and none
  inside another listed element, in document order.
- When the markup outside rows, or the whole region, rendered, a block lists
  the region's top-level elements alone: every row is one of them or inside
  one. When rows alone changed it lists the rows, as before.

## Capabilities

### New Capabilities

### Modified Capabilities

- `browser-runtime`: the requirements "Event for content that appeared or
  changed" and "Event for blocks rendered again".

## Impact

`browser/appEvents.js`, `browser/block.js`; `docs/scripts.md`,
`docs/reference.md`.
