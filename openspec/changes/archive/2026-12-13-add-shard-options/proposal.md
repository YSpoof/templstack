# Proposal

## Why

A shard asks the server whenever a signal argument changes, once per flush,
and otherwise never. Three common cases need more control over when and how
often it asks: a search field bound to the shard's argument sends one request
per keystroke; a dashboard has to show data that changes on the server
without a visitor's action; a long page's deferred parts far below the fold
load at page start although most visitors never scroll to them.

## What Changes

- `ui.Debounce(300*time.Millisecond)`, an optional last argument of
  `ui.NewShard0` to `ui.NewShard3`: a change of a signal argument waits that
  long without a further change before the request is sent. The signal itself
  updates at once; `results.Pending()` is true from the change. At most 10 s.
- `ui.Every(5*time.Second)`, the same kind of option: while an instance is on
  the page, it renders again on a timer; paused while the document is hidden,
  never overlapping a request, slower after failures, stopped when its part of
  the page is released. At least 1 s.
- `@results.Lazy(args..., fallback)`: placed like `Defer`, but the load waits
  until the fallback scrolls near the viewport (`IntersectionObserver`);
  without one it loads like `Defer`.
- Marker words `debounce=MS`, `every=MS` and `lazy`, by the word rule of
  `add-shard-defer`, pinned with the limits in `browser/testdata/shards.json`.
  A shard without options keeps today's markers byte for byte.
- `ui.ShardOption`, the option type.

Not in this change: a "not modified" answer for polls, per-placement options,
throttling, options for procedures (a parallel change gives procedures their
own policy option).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: shard options at registration, debounced requests, polling, lazy
  placement.
- `browser-runtime`: the option words of a shard marker and the runtime's
  timers and observers.

## Impact

- Code: `ui/shardoptions.go` (new), `ui/shard.go` (`NewShard0` to `NewShard3`
  take options, `registerShard` records them, `placeShardAs` writes the
  words), `internal/templgen/shards.go` (the component is the second argument
  of `NewShard*`, no longer the last), `browser/shardMarker.js`,
  `browser/shardTiming.js` (new), `browser/runtime.js` (`bindShard` hands
  changes to the timing), `browser/testdata/shards.json`, `browser/fakeDom.mjs`
  (a fake `IntersectionObserver`, visibility).
- Docs: `docs/shards.md`, `docs/reference.md`, `docs/security.md`.
- Compatibility: additive. A runtime of an older build reads a marker with
  options as malformed and leaves the shard's content as rendered.
