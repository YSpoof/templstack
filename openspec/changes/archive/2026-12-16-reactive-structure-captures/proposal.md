# Proposal

## Why

An audit of reactive structure found that a block over a slice of structs
that is not state published every exported field of every element, also
those the block never shows; that state in a component a row calls was kept
by position; that a component built for a block outside a shard could bring
state into a block in a shard; that a block under `<svg>` or `<math>` broke
on its first render again; that the float-product conversion edited the Go
of components for every caller; and that `<SCRIPT>`-style names in other
cases were ordinary elements to the check.

## What Changes

- A block stops when a capture that is not state holds a struct with an
  exported field the block never reads.
- State in a component a row calls is kept by the key of the component's
  element; a component that declares state stops a block in a shard at
  every call.
- A block under `<svg>` or `<math>` stops; the development check compares
  namespaces.
- A block changes no Go outside its statement: a component whose float
  product would need a conversion stops it.
- `<script>` and `<style>` in any case stop a block.

## Capabilities

### Modified Capabilities

- `reactive-structure`: new requirements for captures, component state,
  foreign markup and the Go a block changes.
