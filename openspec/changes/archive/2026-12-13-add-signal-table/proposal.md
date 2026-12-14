# Proposal

## Why

Every marker that captures a signal carries the signal's whole value as
`[id, TYPE, value]`, and every marker that captures a form carries the
form's whole error map as `[NAME, ERRORS]`; the browser ignores every
occurrence after the first. A page therefore grows with (markers) times
(value size): the rows shard of `examples/formrows` answers 446 KB for 50
rows and 130.5 MB for 1000; its 422 page with 50 failing rows is 2 MB. The
per-render encoding cache (`internal/render/payloadcache.go`) removed the
CPU cost, not the bytes. Decided by the owner: each value is written once
per page or shard answer, and markers refer to it.

## What Changes

- The framework's page render and shard render write one **signal table**
  each: a comment `<!--ts= TOKEN {"s":[...],"f":[...]}-->` holding every
  signal and derived value (`s`) and every form's errors (`f`) that the
  render's markers captured, once. A page writes it just before the body's
  real end tag; a shard answer ends with it. A render that captured none
  writes none.
- In those renders a marker refers to a signal or derived value as `[id]`
  and to a form by its name. Plain values, field paths, procedures, streams,
  shards and element references stay in the marker.
- A signal entry is today's `[id, TYPE, value]` (URL state's and snapshots'
  binding as a fourth member); a derived entry is `[id, "=", REF, PAYLOAD]`
  with `[id]` references inside; a form entry is `[NAME, ERRORS]`. Each holds
  the value the render first wrote, which is the value the browser starts
  from today.
- Any other render (`ui.NewContext`, documented for tests and static output)
  writes markers exactly as today, self-contained. The browser and the Go
  test reader accept both forms for good.
- The browser reads the table of the page (load, navigation in place) or of
  the shard answer (render again, deferred load), checks the declared type
  on every reference, creates only what a bound marker refers to, and drops
  the table after its first binding pass; the page's table comment is
  removed from the document once read, and a shard answer's never enters it.
- The table carries the render's token and is ignored without it. A table
  that is malformed, or missing while markers refer to it, binds nothing
  that refers to it, with one report.
- The per-render encoding cache is removed.
- `ui/uitest`: `Clean()` strips the table; `Answer.Shard` resolves signal
  arguments from it.
- **BREAKING** (page format of `ui.Page` and shard answers only, which
  `docs/testing.md` says is not a compatibility promise): markers and shard
  start comments of those renders change form. Requests the browser sends
  do not change. The output of `ui.NewContext` does not change.

Measured with a scratch prototype of this design (`design.md`, decision
11): the 1000-row answer drops from 130.5 MB to 2.6 MB, the 422 page with 50
failing rows from 2.04 MB to 132 KB.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: how page and shard renders write captures; the table,
  its place, the value it holds, its size bound; other renders unchanged.
- `browser-runtime`: resolving references in the table; type checks per
  reference; token, malformed and missing tables; the table released after
  binding.
- `client-reactivity`: a derived value is written once per render in a
  table render, once per payload elsewhere.
- `forms`: a form's errors are written once per render in a table render.
- `shards`: a shard answer ends with its own table; requests unchanged.
- `typed-values`: where the signal entry stands.
- `url-state`, `snapshots`: a binding is read from a table entry carrying
  the token, or from a marker in a render without a table.
- `test-helpers`: `Clean()` strips the table; placed signal arguments come
  from it.

## Impact

- Server: `internal/render` (`payload.go`, `derived.go`, `context.go`, new
  `table.go`, `markerparse.go`, `rendertest`; `payloadcache.go` removed),
  `ui/render.go`, `ui/shardserve.go`, `ui/sharddefer.go`, `ui/shard.go`
  (comments), `ui/testwire.go`.
- Browser: `browser/wire.js`, `browser/runtime.js`, `browser/form.js`,
  `browser/shardRequest.js`, `browser/model.js`, `browser/effectMarker.js`,
  new `browser/signalTable.js`.
- Shared tables: new `browser/testdata/signaltable.json`;
  `browser/testdata/shards.json`.
- Tests: hand-written marker fixtures move to shared helpers first (one
  step that changes no form), then switch with the writer and readers.
  Route and generator goldens do not change.
- Built last in its round, after `add-live-shards`,
  `add-framework-event-handlers`, `add-mount-trigger`, `add-shared-handlers`,
  `add-lasting-streams` and the `readsKept` fix merge (`tasks.md`).
- Docs: `docs/reactivity.md`, `docs/security.md`, `docs/shards.md`,
  `docs/testing.md`, `docs/forms.md`.
- No new dependency, no new public API.
