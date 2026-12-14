# Proposal

## Why

The server renders the whole page before it sends anything, so one slow part
(a report, a search over a slow store, a call to another service) holds the
whole page. A shard can already be rendered on its own; what is missing is a
way to leave it out of the page's render and fetch it once the page is
shown.

## What Changes

- `@results.Defer(args..., fallback)` places a shard like `Component`, but
  the page renders the fallback component in its place and never calls the
  shard's component. The start comment carries the word `defer`.
- The browser requests every deferred shard as soon as the page is bound
  (after a load or a navigation in place), one ordinary shard request each,
  and shows the answer in place of the fallback, as a render again does.
- Inside a shard's render again, `Defer` renders the component in place, as
  `Component` does: no flicker of the fallback and no chain of requests.
- A failed load keeps the fallback, reports the failure once and leaves the
  shard's failure state set (`add-pending-state`); the next signal change or
  `Refresh()` tries again.
- Without JavaScript the fallback stays.
- The load of a deferred shard does not empty the cache of fetched pages,
  as procedure calls and renders again do.

Not in this change: streaming the deferred part in the page's own response,
batching several shards in one request, automatic retries, a server-side
timeout that renders the shard inline when it is fast.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: deferred placement, the fallback, loading, failures, `Defer`
  inside a render again, no JavaScript; "The first render sends nothing"
  now excepts deferred shards.
- `browser-runtime`: the deferred marker.
- `client-navigation`: which requests empty the cache of fetched pages.

## Impact

- Code: `ui/shard.go` (`Defer` on `Shard0` to `Shard3`, placement),
  `ui/shardserve.go` (marks the render as a shard's render again),
  `internal/render` (`ShardComments` with the deferred word, the flag on the
  render context), `browser/runtime.js` (`bindShard`, `boot`), a shared
  table `browser/testdata/shards.json` for the marker forms, an example page.
- Docs: `docs/shards.md`, `docs/reference.md`, `docs/navigation.md`.
- Compatibility: additive. A runtime of an older build reads a deferred
  marker as malformed, reports it and binds the fallback as ordinary content:
  the fallback stays, nothing breaks.
