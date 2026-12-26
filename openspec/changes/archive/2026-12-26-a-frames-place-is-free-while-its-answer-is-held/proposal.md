## Why

A shard's answer that waits for a held pointer kept one of the page's four
places for requests caused by frames. So did each frame behind a request under
way. With four answers held, a frame for a shard below the press, or for a live
resource, waited until the press ended.

## What Changes

- A frame's request holds its place from its sending until it ends or its
  answer is held. A wait's request or a refresh that replaces it keeps the
  place.
- A frame behind a request under way, or behind a held answer, holds no place.
- The one request that follows is asked for through the same queue when that
  request ends.
- A `cancel` during a debounced wait with a frame pending no longer sends a
  follow-up that the wait's request replaces.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `live-shards`: MODIFIED "Requests caused by frames are bounded" and "Refresh
  on a frame".
- `shards`: MODIFIED "Debounced requests".
- `browser-runtime`: MODIFIED "A shard's answer waits for a held pointer".

## Impact

`browser/liveFrames.js`, `browser/shardTiming.js`, `browser/shardSend.js`,
`docs/runtimeevents.md`.
