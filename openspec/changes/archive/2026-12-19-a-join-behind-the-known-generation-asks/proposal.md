# Proposal

## Why

A live frame that arrived between a page refresh's server render and its
swap was taken by the old content. The new content bound with the older
generation on the kept connection (a join sends nothing: the name is
already listed) and stayed stale until the shard's next change. The same
held for a navigation in place, a parent shard's answer that holds a live
shard, and a render that fills a live resource. The server also merges the
frames of a name into one carrying the generation current when it writes,
so a generation a render holds may never be framed at all.

## What Changes

- The live connection knows, of each name it lists, the generation current:
  the one listed at connect, at a change of its names only for names it did
  not know, then the latest framed; a name listed with 0 stays unknown.
- A live shard instance or live resource that joins with another generation
  than the one known, or whose resource a render filled with another one,
  asks once through the path of a frame; nothing is asked while the
  connection is down or the generation unknown; the member keeps its
  render's generation, so a late frame of it asks nothing.
- One request per member per task: a fill and a binding of the same
  resource compare once.
- A frame held for a mutation is not settled by a fill's generation.
- A region swap whose destination holds another generation of a kept
  layout's live resource asks for every set shown, not only those the
  destination did not bring (an older pin, changed on purpose).

## Capabilities

### New Capabilities

### Modified Capabilities

- `live-shards`: a join behind the known generation.
- `live-resources`: a join or a fill behind the known generation; kept
  layouts' resources ask for every set.

## Impact

`browser/live.js`, `browser/liveFrames.js` (the bookkeeping moved out of
`live.js`, a pure move), `browser/resource.js`; `docs/liveshards.md`
("Generations").
