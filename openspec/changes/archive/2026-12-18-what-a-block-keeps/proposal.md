# Proposal

## Why

A script of the application writes marks on a row (a class, a `data-*`) and
a block that renders again in the browser must not undo them without being
told. `Keep` already did this for shards and navigations; in a block it was
only said to build. The rules of what a block's rows keep were built, tested
and documented without a specification.

## What Changes

- In a block an unchanged row is untouched; a changed row is morphed in
  place: attributes the render lacks are removed.
- `Keep("class", "data-x")` keeps the listed attributes with the page's
  whole value; `Keep()` keeps the whole element, which a render never
  morphs.
- A new key is a new element; marks follow rows when they reorder.
- A whole re-render of the region keeps the listed attributes.
- An element without a key or `id` is not kept; development mode says so.
  The development check is not upset by the keep attribute.
- The coherence case `KeepRows` pins the browser's markup to the server's.

## Capabilities

### New Capabilities

### Modified Capabilities

- `reactive-structure`: the requirement "Keep in a block".

## Impact

`browser/block.js`, `browser/blockRows.js`, `browser/blockKeep*.js`;
`internal/coherence/blocks`; `docs/reactivity.md`, `docs/scripts.md`,
`docs/shards.md`. Tests and docs only on top of the built behaviour.
