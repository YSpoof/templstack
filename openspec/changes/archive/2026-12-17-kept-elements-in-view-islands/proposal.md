# Proposal

## Why

An element marked with `ui.Keep` inside a `Component` shard's content is kept
by a server navigation: the server writes the shard's content into its page,
so the destination holds the element. A navigation the browser renders writes
the shard empty and loads its content after the swap, so the element the page
left had nothing to meet and was dropped with the old body.

## What Changes

- A navigation the browser renders holds the kept elements of the page left
  that the view's own markup does not carry, out of the document, until every
  `Component` island the view wrote has had its first load: loaded, failed,
  too large, or disposed.
- An island's first answer runs the keep step over its content: the held
  elements the content holds come back as the same nodes, with the scroll
  offsets they had; the rest are dropped once every island settled.
- `Defer` and `Lazy` islands hold nothing: their content is no part of the
  server's page either, and a later refresh of any island is no navigation, so
  both keep nothing.

## Capabilities

### Modified Capabilities

- `client-navigation`: kept elements inside a view's `Component` islands.

## Impact

`browser/keepPage.js` (`holdKept`, `pairKept`), `browser/blockIsland.js`,
`browser/shardSend.js`, `browser/navigatePage.js`; `docs/navigation.md`.
