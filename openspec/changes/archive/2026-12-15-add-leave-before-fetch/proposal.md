# Proposal

## Why

A page that saves a draft when it is left (an `on.Leave` handler or a
`templstack:leave` listener that calls a procedure) cannot have that draft
seen by the page shown next: the destination is fetched at once, in parallel
with the leave work, and a hover prefetch may have fetched it before the leave
began. A stepped form that offers "continue the kept creation?" renders
without the draft it just saved. The larger frameworks let leave work run
before the next page loads (SvelteKit's `beforeNavigate`/`onNavigate` with a
promise, Nuxt's async route guards); the runtime needs an opt-in for it.

## What Changes

- New option `on.BeforeFetch` of package `on`, accepted on `on.Leave` only:
  `{ on.Leave(func() { save.Call(draft.Get()) }, on.BeforeFetch)... }`. The
  marker reads `t leave/beforeFetch`. The generator refuses it on any other
  trigger or handler, and still refuses every other option on `on.Leave`,
  with a message that names the one it takes.
- The `templstack:leave` event's detail gains `hold(promise)`, with the
  contract of `templstack:beforeshard`'s: callable during dispatch only, any
  number of times, values that are not thenable ignored, a late call does
  nothing and is reported once in development.
- A navigation in place that leaves a page with a bound `on.BeforeFetch`
  handler, or whose `templstack:leave` was held, dispatches the event and
  starts the leave handlers first, waits until those handlers and the held
  promises settled or the leave limit (2 seconds) passed, and only then
  fetches the destination. A copy prefetch fetched earlier is not used: the
  page is fetched again.
- Pages that do not opt in keep today's timing: the destination is fetched
  at once and only the swap waits for the leave handlers. The leave event
  now always fires before the destination's fetch is requested.
- Out of scope, documented: document loads (`pagehide`), `ui.RefreshPage`.
- `examples/leave` gains the draft case; docs/navigation.md, docs/triggers.md
  and docs/reference.md describe the option and `hold`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: the leave wait may come before the fetch; the leave
  event's `hold`; prefetched copies are not used after leave work.
- `templ-integration`: `on.Leave` takes the option `on.BeforeFetch`.

## Impact

- Go: `on/options.go` (the option), `internal/templgen` (option checks and
  messages), `internal/render/options.go` (the trigger option table the
  marker check and the generator share).
- Browser: `browser/leave.js`, `browser/navigatePage.js` (prepare and the
  leave start), `browser/prefetch.js` (a fetch that skips the cache),
  `browser/shardHold.js` (the hold mechanism shared with the leave event),
  `browser/options.js` and `browser/triggers.js` (the option in the marker),
  `browser/testdata/markers.json`, `browser/testdata/imports.json`.
- No new dependency; no change for applications that do not opt in.
