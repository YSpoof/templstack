# Proposal

## Why

- A binding of a shard handle's `Pending()` or `Failed()` (or of a form's or
  procedure's state) whose first run came after the state left rest, such as a
  binding placed after a deferred shard or a view's island whose load starts
  first, kept what the server rendered at rest: "idle" while the load ran.
- A server that answered every new live connection with `["reconnect"]` got a
  new connection per round trip, for as long as the page was shown.

## What Changes

- The runtime counts its own request state (a form's, a procedure's, a
  shard's) as a read that makes a binding write on its first run once the state
  moved from its value at rest, anywhere; at rest nothing changes.
- The state of a shard is per page and per shard name: two placements of one
  shard read `Pending()` while either loads and the last failure.
- The first `["reconnect"]` frame connects at once; one that ends a connection
  right after another reconnect end, with no other end and no frame after the
  open one between, waits as after a loss (doubling to the bound, with
  jitter). Any other frame or end resets it.

## Capabilities

### Modified Capabilities

- `shards`: request state in a binding's first run, bound late.
- `live-shards`: a planned reconnect right after another one backs off.

## Impact

`browser/wire.js` (`readsKept`), `browser/reactive.js` (`runtimeState`,
`readsRuntimeState`), `browser/live.js`; `docs/liveshards.md` ("Causes and
retries").
