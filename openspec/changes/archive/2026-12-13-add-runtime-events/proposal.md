# Proposal

## Why

A page's own script cannot tell when a shard replaced its markup, so a widget
it set up is lost after a render, and it cannot show one message for any
failed request: each control needs its own `Failed()`. The runtime already
fires `templstack:navigate`; two more events close these gaps. A page-wide
indicator of requests under way needs a `Pending()` per procedure today; one
mark on the `html` element, as navigation has, covers them all.

## What Changes

- The runtime fires `templstack:shard` on `document` after a shard's markup
  was replaced (first load of a deferred shard, every render again, also in a
  view transition), `detail: { name, instance, elements }`: the shard's
  top-level elements after the update, so a script sets up inside them.
- The runtime fires `templstack:error` on `document` when a request of a
  procedure, stream, shard or form failed, as its `Failed()` is set,
  `detail: { kind, name, status, reason }`.
- Neither fires for a superseded answer, a dropped call, a form's 422 with
  field errors, a request whose page reloads for another build, or an error
  of a stream's own function.
- Both are made as `templstack:navigate` is: custom events that do not bubble
  and cannot be cancelled.
- The runtime sets `data-templstack-busy` on the `html` element while a
  procedure call, stream, shard request or form submission has been under way
  for 200 ms, until the last one ends; a shard's poll, a deferred or lazy
  shard's first load and navigation in place do not count.
- Documentation (`docs/reference.md`, `docs/shards.md`, `docs/server.md`) and
  the example `examples/runtimeevents`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: two events for the page's own scripts, after a shard's
  update and on a failed request, and the page-wide busy mark.

## Impact

- `browser/appEvents.js` (one helper), `browser/runtime.js`,
  `browser/procedure.js`, `browser/stream.js`, `browser/form.js`: the
  dispatches; failures carry the answer's HTTP status. `browser/busy.js`:
  the busy count, started and ended by the same four modules;
  `browser/navigatePage.js` keeps the mark across a navigation's swap of the
  `html` element's attributes.
- Tests: `browser/runtime.announce.test.mjs`, `browser/busy.test.mjs`, `browser/form.test.mjs`,
  `browser/runtimeevents_e2e_test.go` with `browser/runtimeEventsE2e.js`.
- No server change, no wire change, no new dependency. Application event
  names already may not start with `templstack:`.
