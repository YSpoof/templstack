## Why

A template could `Set` URL state while it rendered. The address does not
follow such a write: a document load showed the value written, and a
navigation in place to the same address showed the address's value, two pages
for one address.

## What Changes

- **BREAKING** `templstack generate` refuses a `Set` or `SetOptimistic` of URL
  state that any template runs while it renders, also through a local, an
  alias, a function literal the render calls and the parameters of the
  package's components, shards and Go functions, and the fields of a local
  struct.
- **BREAKING** A shard no longer sets a signal it received while it renders, a
  `State` neither: refused at generation, a panic on the server.
- `templstack generate` warns of an exported component that sets its parameter
  while it renders.
- **BREAKING** `Set` and `SetOptimistic` of URL state on the server panics, naming the key and the
  ways out, for what the generator cannot follow.
- A handler and an `Effect` still set URL state, and a render still sets a
  `State`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `url-state`: ADDED "No template sets URL state while it renders", "The generator
  warns of an exported component that sets its parameter", "A shard does not set
  its arguments while it renders" and "A Set of URL state on the server panics"; MODIFIED "Render keys" (its scenario "A
  literal kept for later, written or named" called a literal that set URL state
  during the render, which is now refused).

"A template's statements run no effects" of `expression-translation` lists no
template that is exempt, and stays as it is.

## Impact

`internal/templgen/urlstateset.go`, `internal/templgen/templgen.go`,
`internal/render/setrefused.go`, `internal/render/live.go`, `rx/signal.go`,
`rx/query.go` (comment), `ui/shard.go`, `ui/shardserve.go`,
`docs/expressions.md` ("Statements in templates"), `docs/shards.md`,
`docs/urlstate.md`.
