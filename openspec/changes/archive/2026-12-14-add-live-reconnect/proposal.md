# Proposal

## Why

An application needs "the page shows the current state within 5 seconds of
the application answering again". After a lost live connection a page today
waits 1 s doubling to 30 s plus up to a tenth (about 33 s at worst), and
nothing shortens a pending wait: not the window's `online` event, not a
shard or procedure request that the server answered, not a navigation. A
live shard whose request failed during the loss keeps `Failed()` after the
connection opens again when its content did not move.

## What Changes

- While a retry after a `lost` or `shutdown` end is pending, the page tries
  at once when the window fires `online`, when it becomes visible
  (`visibilitychange`, `pageshow`), or when a request of the runtime gets a
  successful answer of the framework (a shard, procedure or stream request,
  a navigation fetch); at most one such early attempt per second. A failed
  early attempt continues the backoff. The `capped` wait (429/503) is never
  shortened.
- New live option `ui.Reconnect(d time.Duration) ui.LiveOption`: after a
  loss the page tries again at least every `d`, 1 s to 30 s; the backoff's
  cap becomes `d` and a wait, jitter included, never passes it. A page uses
  the smallest `d` among its kept live shards. Default 30 s.
- The wait after a loss never passes its cap, jitter included (default
  worst case 30 s instead of about 33 s).
- When a connection opens, every live instance whose shard's `Failed()` is
  set asks again, also when its generation did not move.
- The open frame gains an optional third field, the bound in milliseconds,
  written only when a kept shard has `ui.Reconnect`.
- Docs: the schedule, what shortens it, the option, the `capped` state, the
  server-load note, and `data-templstack-live` as the documented signal of
  the connection's state, with a CSS example.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `live-shards`: the live option `Reconnect`, the open frame's bound, the
  bounded and shortened wait after a loss, failed instances asking again on
  open.

## Impact

- `ui/live.go`, `ui/liveserve.go`, `ui/shardoptions.go` (the option and the
  open frame), their tests.
- `browser/live.js` (schedule, early attempts, failed instances),
  `browser/stale.js` (tells a page's live registry of a framework's
  successful answer), `browser/navigatePage.js` (one call on a page fetch of
  this build).
- `docs/liveshards.md`, `docs/reference.md`, `examples/live`.
- No new dependency; one new public function, `ui.Reconnect`.
