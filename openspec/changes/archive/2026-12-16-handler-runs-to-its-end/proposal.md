# Proposal

## Why

A handler that awaits a procedure is abandoned when the shard it lives in
renders again before the answer arrives: the statements after the `Call`
never run. Every shard can render mid-call (a refresh, a poll, a live frame,
single-flight riders), so applications hit it as real bugs: a refused radio
choice stays checked, a "saved" flag never shows.

## What Changes

- **BREAKING** (behaviour): an event handler's run belongs to its page, not
  to its part of the page. It runs to its end while the page is shown: the
  statements after an awaited `Call` run when the shard rendered again
  meanwhile, against the page as it is then. Signal writes reach the live
  signal of the same identity; a second `Call` is sent; a waiting `ui.Queue`
  call is sent.
- The same for the triggers that run once per element or announcement:
  `on.Mount`, `on.Flash`, `on.Failure`.
- Unchanged: an `Effect` function and the restarting triggers `on.Visible`,
  `on.SizeChange` and `on.Interval`, which the new content runs again, stop
  at the call; streams end with their part; leaving the page (navigation in
  place) stops every handler as before.
- `ui.After` timers started by a continuing run belong to the page: a render
  of the shard no longer cancels them; leaving the page does.
- An element reference used by a run reaches the element its own render
  bound while the update keeps it, and does nothing once it is gone, never
  another element that now holds the same identity.
- Docs: `docs/shards.md`, `docs/server.md`, `docs/singleflight.md`,
  `docs/browsercalls.md`, `docs/triggers.md`, `docs/reactivity.md`; the
  example `examples/live` shows a refused choice, a saved flag and a delete
  across live renders.

## Capabilities

### New Capabilities

### Modified Capabilities
- `browser-runtime`: calls end with their page, not their part; queued calls
  of a continuing run are sent; `ui.After` timers of handlers belong to the
  page; refs reach their own element or nothing.
- `shards`: a call of a handler whose part was replaced goes on, and so does
  the handler.
- `single-flight`: statements after a second wait in a handler inside the
  refreshed shard run.

## Impact

Browser runtime only: `browser/bind.js`, `browser/procedure.js`,
`browser/handlers.js`, `browser/triggers.js`, `browser/device.js`,
`browser/refs.js`. No wire, marker, generator or server change. Existing
code that relied on the abandon now runs its continuation.
