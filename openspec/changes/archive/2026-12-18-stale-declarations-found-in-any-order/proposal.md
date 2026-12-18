# Proposal

## Why

The warning for declarations from state that do not follow
(`declarations-from-state-that-do-not-follow`) missed a declaration when a
plain identifier stood beside the state read (`count.Get() + k`), because
the search stopped at the first sibling of the read. A component of another
module, or a method component, was said to count as reading its parameter,
so the warning stayed; the code makes the block that calls one stop on the
server alone, so nothing is stale there. Tests that read the declaration in
many places, in a chain and given to unreadable callees were written without
a change.

## What Changes

- The warning fires whatever the order of the state read and of plain
  identifiers in the initializer (`first`, `last`, `args`, `paren`, `unary`
  of `order.templ`).
- One warning for each declaration, at the declaration, naming the state read
  at the head of a chain of values.
- A local given to a component of another module or to a method component
  makes no stale warning: the block stops, and only the warning of the stop is
  made.

## Capabilities

### New Capabilities

### Modified Capabilities

- `templ-integration`: the requirement "A declaration from state that the
  browser does not follow is warned"; its sentence about components the
  generator cannot read changes.

## Impact

`internal/templgen/staledecl.go`; `docs/reactivity.md`. Warnings only.
