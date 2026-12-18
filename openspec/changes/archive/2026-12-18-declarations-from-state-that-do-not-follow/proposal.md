# Proposal

## Why

`{{ n := count.Get() }}` outside every block runs once per render of its
template, so `n` keeps the first render's value. Read in markup rendered
once that is the way to keep a first value; read in a block or a reactive
binding the browser renders again, it shows the first value beside the
current state, silently. Two applications met this on their first days with
universal pages. The generator now warns where the declaration is.

## What Changes

- Generation warns at a `{{ x := … }}` outside every block that reads state
  (directly, through a call or through another such local) and is read in a
  block or reactive binding the browser renders again.
- No warning where the value is read only in markup rendered once, is
  declared inside the block (it follows), is a signal or a derived value,
  only seeds a signal (also through components of the module), is read in a
  block that stops, or is never used.
- A component the generator cannot read counts as reading its parameter:
  the warning stays.
- The coherence step cases `BlockLocals` and `BlockLocalsCalled` pin that
  a value declared inside a block, or in the body of a component the block
  calls, follows the state on the server and in the browser alike.

## Capabilities

### New Capabilities

### Modified Capabilities

- `templ-integration`: the warning for declarations from state that do not
  follow.

## Impact

`internal/templgen/staledecl.go`, `internal/templgen/compreads.go`;
`internal/coherence/blocks`; `docs/reactivity.md`, `docs/resources.md`.
Warnings only: no generated file changes.
