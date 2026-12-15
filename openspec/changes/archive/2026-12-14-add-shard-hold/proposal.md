# Proposal

## Why

An application needs "a click survives an update": no DOM change inside a
shard between `pointerdown` and `pointerup` on a control, while a live frame,
a poll or a refresh brings a new answer. Today a page script cannot act before
a shard answer is applied: `templstack:shard` fires after the morph and cannot
be cancelled. The larger frameworks let navigation wait on a promise
(SvelteKit's `onNavigate`), and the platform has the same shape
(`ExtendableEvent.waitUntil`, the Navigation API's `intercept`).

## What Changes

- New document event `templstack:beforeshard`, dispatched after a shard answer
  that changes the page was received and checked, before anything of it is
  applied (before a view transition starts). `detail: { name, instance,
  hold(promise) }`.
- `detail.hold(promise)`, called during dispatch by any listener any number
  of times, delays the update until every held promise settled (fulfilled or
  rejected) or 5 seconds passed. A call after dispatch does nothing and is
  reported once in development mode; a value that is not thenable is ignored.
- Without a hold the answer is applied in the same task as today.
- A held update stays pending (`Pending()`, the page's busy mark); a newer
  request of the same instance drops it as a superseded answer is dropped; the
  instance leaving the page drops it without error.
- An unchanged answer (204, or content equal to the last answer) dispatches no
  `templstack:beforeshard`.
- Every cause of a shard update is covered (refresh, signal argument change,
  poll, live frame, a procedure's or form's refresh header, lazy and deferred
  loads); not a page's first render or a navigation.
- `examples/runtimeevents` gains the recipe: hold the updates of one shard
  while a pointer is down inside it. No Go API.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: a new requirement for `templstack:beforeshard` and its
  hold; the requirement "Event after a shard update" states where a held
  update's `templstack:shard` comes.

## Impact

- `browser/shardHold.js` (new), `browser/runtime.js` (the shard answer
  path), `browser/transition.js` (the "same as shown" check is exported),
  `browser/embed.go`, `browser/testdata/imports.json`,
  `internal/templgen/events.go`.
- Node tests, one Chrome end-to-end test, `examples/runtimeevents`,
  `docs/reference.md` (Events).
- No server or Go API change; no new dependency.
