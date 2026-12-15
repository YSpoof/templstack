# Proposal

## Why

A signal made inside a shard reaches the browser only when a marker captures
it, so state that only Go code reads ("the room last seen", "this is a first
run") is never sent back and starts from its initial value on every render
again. Applications had to fold such state into a signal that markup reads.
`docs/shards.md` already says that state made inside a shard is sent back with
every request: this change makes it true.

## What Changes

- Every signal `State` creates in a shard scope (the shard's instance and the
  shards nested in it) gets an entry in the signal table of the page or shard
  answer, captured or not. An entry no marker captures holds the value the
  signal has when the render ends. Page-scope signals are unchanged: only
  captured ones are written.
- The browser creates the shard-scope entries no bound marker refers to
  before it drops the table, holds them like any other signal of the scope,
  and sends them back with the shard's requests.
- `uitest.Client.Refresh` sends these entries too, since it sends what the
  table holds for the instance.
- The limits per scope stay as they are; they already count every `State` of
  a shard. A render through `ui.NewContext` (no table) is unchanged.
- Docs: `docs/shards.md`, `docs/reactivity.md`, `docs/security.md` (every
  `State` of a shard reaches the browser), `docs/testing.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: state made inside a shard travels whether or not a marker reads
  it; a shard answer holds a table when its render created shard state.
- `page-rendering`: the table holds the uncaptured state of shards, with its
  value at the render's end.
- `browser-runtime`: the runtime creates the shard-scope entries no bound
  marker refers to.
- `test-helpers`: `Refresh` sends the uncaptured state of the instance.
- `templ-integration`: the rule that a signal only unspread markers capture
  does not reach the page holds outside shards.

## Impact

- `internal/render/table.go` (held signals of shard scopes), `rx/signal.go`
  (`State` notes the signal), `browser/wire.js` and `browser/runtime.js`
  (creating the entries), tests, the fixture `ui/uitest/internal/fixture`,
  goldens of shard answers that create uncaptured state, docs.
- Size: each answer grows by the entries of its uncaptured shard state.
- Security: a value kept in a shard's `State` reaches the visitor even when no
  template shows it, as captured state did already.
- No new public API, no new dependency.
