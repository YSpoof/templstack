# Proposal

## Why

A live shard's frames reach every page that shows it, so a shard whose
content belongs to one visitor (a payment's state, an account's inbox) turns
one visitor's change into a render in every connected page, and tells each
page the timing of the others' changes. `docs/liveshards.md` names the fix,
an audience key, as a later step: this change builds it.

## What Changes

- `ui.Audience(fn)`, a new `ui.LiveOption`: `fn(ctx)` names whom a page
  belongs to (an account's id), with the request's context after the shard's
  middleware, at connect and at placement. `""` means no audience.
- `ui.InvalidateFor(s, audience)`: tells only the open pages of `s` whose
  audience is `audience` that `s` is stale; other pages learn nothing.
  `ui.Invalidate(s)` still reaches every page, whatever its audience.
- Every generation drawn at random (53 bits, never 0), a shard's own and
  each audience's, so one visitor cannot count the others' invalidations;
  a page hidden during an invalidation still renders once when it connects
  again. At most 100 000 audience generations per shard; past it the shard
  drops them and draws its own anew without a frame (an extra render, never
  a missed one).
- The rate rule (one frame per 100 ms plus a trailing one) holds per
  (shard, audience).
- The browser lists a name's generation when all its instances agree, else
  0, which the server answers with a refresh frame.
- An answer that ran `ui.StartSession` or `ui.EndSession` and changed the
  session carries `X-Templstack-Live: reconnect`; the page then makes its
  live connection again, once, from any answer but the live connection's
  own. A navigation in place keeps `data-templstack-live`.
- The development warning for a live shard that reads the session applies
  only to a shard without `ui.Audience`.
- Misuse (no `ui.Audience`, an empty audience or one over 256 bytes) fails
  as `ui.Invalidate` misuse does; the option twice or with a nil function
  panics when the program starts.
- The wire is unchanged: frames still carry a name and a generation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `live-shards`: audiences of a live shard, `ui.InvalidateFor`, generations
  per audience, the bound and the rate per audience, misuse, the session
  change header, the browser's generation rule, the development warning.

## Impact

- Code: `ui/live.go`, `ui/livehub.go`, `ui/liveserve.go`,
  `ui/shardoptions.go`, `ui/shard.go`, `ui/cookie.go`, `browser/live.js`,
  `browser/stale.js`, `browser/navigatePage.js`,
  `browser/testdata/protocol.json` (the new header).
- Public API: `ui.Audience`, `ui.InvalidateFor`, the response header
  `X-Templstack-Live`.
- Docs: `docs/liveshards.md`, `docs/shards.md`; lines for
  `docs/reference.md`, `docs/security.md` and `docs/sessions.md` handed to
  the integrator.
- Example: `examples/live` gains a per-account inbox.
- No new dependency.
