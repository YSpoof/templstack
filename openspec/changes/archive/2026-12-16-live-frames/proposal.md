# Proposal

## Why

A layout fed by live data almost never stayed on screen: every
`ui.Invalidate` of a live shard in a layout changed its `live=GEN` word and
content, so the next navigation's frame digest differed and the body was
replaced. And a layout whose `<main>` scrolls the page showed the new page
at the old page's scroll position after a region swap.

## What Changes

- A layout's live shards are opaque to the frame digest: their name,
  instance, other words and arguments count; their generation, content and
  the state only their content captures do not.
- At a region swap, a kept live shard asks again only when the
  destination names another generation than the one it holds, or its last
  request failed; a destination holding it with other arguments replaces
  the body.
- The elements around the page region whose computed overflow scrolls are
  the page's scroll: reset on a navigation forward, restored on back and
  forward, kept with `data-templstack-noscroll` and on a refresh.

## Capabilities

### New Capabilities

### Modified Capabilities

- `client-navigation`: the frame digest, a layout's shards, the region's
  scroll containers.

## Impact

`internal/render/frame.go`, `internal/render/table.go`, `ui/region.go`,
`ui/shard.go`, `ui/sharddefer.go`, `browser/region.js`, `browser/live.js`,
`browser/runtime.js`, `browser/regionScroll.js`, `browser/navigatePage.js`,
`browser/navigateApi.js`, `browser/navigateHistory.js`; docs layouts,
liveshards, navigation. Applications see layouts with live shards stay, and
their page scroll container start at the top.
