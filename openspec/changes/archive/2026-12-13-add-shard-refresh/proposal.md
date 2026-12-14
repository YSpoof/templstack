# Proposal

## Why

A shard renders again only when a signal among its arguments changes. When a
procedure changed the data a shard shows, applications pass a hand-made
`version` signal to the shard and raise it after every call
(`examples/hello/todos.templ`). That signal is ceremony, travels in every
request, and has to be raised by every handler that may change the data; a
procedure cannot say on its own that a shard is stale.

## What Changes

- Browser: `results.Refresh()` in an event handler or an `Effect` function
  renders every instance of the shard on the page again, as a change of one
  of its signals does. It panics on the server.
- Server: `cx.Refresh(results, ...)` in a procedure names shards that are
  stale. The call's answer carries their names in the header
  `X-Templstack-Refresh`; after a successful answer the browser renders every
  instance of each named shard on the page again.
- `ui.Shard`, a sealed interface that `Shard0` to `Shard3` implement, is the
  parameter type of `cx.Refresh`.
- Translator: `Refresh` translates to a call of the runtime inside function
  literals and is refused elsewhere. The shard capture itself (descriptor
  `h`, payload the shard's name, `render.ShardOf`) comes from
  `add-pending-state`, which this change builds on.
- The example's todo list drops its `version` signal.

Not in this change: single-flight answers that carry the new HTML in the
procedure's response (a follow-up, see design), refreshing one instance
only, a shard's request state in expressions (`results.Pending()`,
`results.Failed()`), the shard capture and its descriptor: all defined by
`add-pending-state`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: rendering again on request, from a handler or a procedure; the
  rule "no other way to ask for a render" is dropped.
- `procedures`: `cx.Refresh` and its answer header.
- `reactive-expressions`: `Refresh` in handlers and effect functions.
- `expression-translation`: shards among the captures; the translation of
  `Refresh`.
- `browser-runtime`: `refresh()` on the shard capture and the page's
  registry of live instances.

## Impact

- Code: `ui/shard.go` (`Refresh`, `Shard`), `ui/cx.go`, `ui/call.go`,
  `internal/transpile` (the shard file `add-pending-state` adds, the call
  dispatch), `browser/wire.js`, `browser/runtime.js`,
  `browser/testdata/protocol.json`, `examples/hello/todos.*`.
- Docs: `docs/shards.md`, `docs/server.md`, `docs/reference.md`.
- Go initialization cycles: a shard whose own content refers to it, or calls
  a procedure that refreshes it, makes a cycle Go refuses; such a shard is
  assigned in an `init` function (design decision 6).
- Compatibility: additive. The `version` pattern keeps working.
