## Why

A `State` in a component passed as a value was not seen by the block: two
branches that gave one to `ui.NotFound` shared a slot, and a call or a row that
left handed its state to the next. Looking for an `Effect` in such values also
made a stale package fail the run for a block that renders nothing of it.

## What Changes

- A `State` or `Ref` behind a component value (a call given to `ui.NotFound`, a
  local, a parameter, a field, a component that hands it on, also of another
  package) has a slot of its own for each written call.
- In a loop it follows the row's key where the row's element carries one the
  generator can express, else the row's index, without a warning.
- Such a `State` stops no block, warns nothing and drops no view; a `State` seen
  directly stops a shard's block and an unkeyed row as before.
- A component form records that its body hides a `State`; its fingerprint
  includes it.
- The refusal of a stale package is raised only at a call the block renders: a
  block that stops before it only warns.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `block-state-scopes`: MODIFIED "Every scope of a block has its own name",
  "State in children and component values", "State rendered by a component of
  another package". The known limit of `State` behind `ui.NotFound` is now only
  that of a row without a usable key.
- `reactive-structure`: MODIFIED "A package outside the run is generated in
  memory".

## Impact

`internal/templgen` (`blockhidden.go`, `blockcalls.go`, `blockjs.go`,
`blockloops.go`, `blockrowkeys.go`, `componentform.go`, `foreign.go`),
`docs/structure.md`. Fingerprints of the components that hide a `State` change,
so their packages are generated again.
