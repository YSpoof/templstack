# Proposal

## Why

An `if`, `for` or `switch` of a template whose header reads state is
rendered once, on the server, with a warning: the browser never shows
another branch or another list. Making the component a shard renders it
again, but through a request, for markup the browser could compute from
values it already has. Filtering a list, opening a panel or showing a list
kept in `LocalStorage` should need no request and no shard.

## What Changes

- An `if` (with its `else if` and `else`), a `for` or a `switch` whose
  header reads state, and whose body translates, becomes a **block**: the
  server renders it as templ does, between two comments `<!--ts% ...-->` and
  `<!--/ts% ...-->`, and the generator translates the whole block into one
  JavaScript function of the file's expression table. The browser runs it
  again when the state it reads changes, morphs the new markup into the
  region and binds it, as a shard answer, with no request.
- Automatic. The line `//templstack:static` before a block keeps it
  rendered once, with no warning.
- A block whose body holds a construct the browser cannot render keeps
  today's behaviour; the warning names the construct and its position.
- `State` declared inside a block's body is kept per row key and branch
  across renders in the browser.
- Markers inside a client render carry `@N`, an index in the render's list
  of live values, instead of a JSON payload; only a client render accepts it.

## Capabilities

### New Capabilities

- `reactive-structure`: blocks, the check, the opt-out, the server format,
  the browser's render again, state in a body.

### Modified Capabilities

- `client-reactivity`: "Derived values and procedure state count as state"
  and "State reached through any expression": a plain `if` over such state
  becomes a block instead of a warning.
- `shards`: "Warnings inside a shard" and "Warnings outside a shard name
  shards": the warnings apply to a block the browser cannot render, and name
  the construct.

## Impact

`internal/render` (block stack, `ts%` kind), `rx` (`State` records its
identity), `rx/ref` (`BlockOpen`, `BlockClose`), `internal/templgen` (check,
builder, Go edits, table entries), `browser/` (`block.js`, `blockRender.js`,
`rerender.js`, live payloads in `wire.js`, `effectMarker.js`, `model.js`),
`internal/coherence/blocks`, docs, `examples/lists`, `examples/structure`.
Existing templates: every `if`/`for`/`switch` that warned "rendered once" and
passes the check now follows its state.
