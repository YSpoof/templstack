# Proposal

## Why

Two rules of today's runtime work turned out wrong in a second review:

- A debounced handler's pending run was taken over by the kept element's new
  handler with equal captures (`held-writes-keep-their-target`). Equal
  captures can still name different records when a capture is positional:
  `for i, r := range rows` with `save.Call(i, e.Value())` in an unkeyed list
  gave row A's text to row B's handler under index 0 once A was removed.
  Every variant of the takeover needs to know which record an element stands
  for, which the runtime cannot know for positional captures. No published
  version had the takeover; nobody asked for it.
- A live member refused with a final status (401, 403) was not asked again
  after the connection was remade because the session changed (a sign-in in
  the same tab): the server sent no refresh frame either, so the shard kept
  its failed state until its next change.

## What Changes

- A debounced or throttled handler's pending run is dropped when its content
  is updated (a shard swapped in, a block or a row rendered again, a
  navigation), as in every published version (`browser/handlers.js`; the
  capture identities of `browser/wire.js` `bind` go with it). The waiting
  write of a debounced `Bind` keeps its handover: what must not be lost is a
  value, bound and acted on in an `Effect`.
- The first open of a connection remade because the session changed
  (`browser/live.js` `remake`) asks every failed member again, a final status
  too; a connection that dropped and came back, and `online`, ask only those
  whose request got no answer or a status that is not final
  (`browser/liveRetry.js` `askAgain`).

## Impact

- Specs: `browser-runtime` (Debounced and throttled handlers), `live-shards`
  (A server that does not come back).
- Docs: `docs/handleroptions.md`, `docs/handlers.md`, `docs/shards.md`.
