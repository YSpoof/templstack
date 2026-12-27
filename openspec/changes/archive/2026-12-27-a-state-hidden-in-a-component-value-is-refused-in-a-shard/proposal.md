## Why

A block inside a shard may not hold a `State`, but the generator did not see
one that a component held in a component value, such as
`@ui.NotFound(counter())`, and built the block. A shard's state is numbered by
the server at each answer, a block's follows its branches and rows: after the
browser closes and reopens a branch, or removes a row, the next answer of the
shard gives a `State` another one's value (`browser/test`
`runtime.shardBlockState.test.mjs`: 5 shown where 7 was counted; row b shown
with row a's value once the shard has answered).

## What Changes

- A block of a shard whose called component holds a `State` or a `Ref` in a
  component value is rendered once on the server, with the warning
  `calls X, whose body declares state inside a shard`, X being the component
  the block calls; also through a component of another package of the module.
- A component value that holds neither stops nothing, nor does the parameter
  that takes one. Outside a shard a hidden `State` still stops nothing.
- Limit: only a block of the shard's own template or of a helper of it is
  checked. A block of any other component the shard calls, one it gives no
  argument of its own or one of another package, builds without a warning, and
  its state can show another value after an answer.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `reactive-structure`: MODIFIED "Rows and state in a body".
- `block-state-scopes`: MODIFIED "State in children and component values".

## Impact

`internal/templgen/blockhidden.go`, `blockcalls.go`, `foreign.go`,
`docs/structure.md`. No code changes
for the limit: `internal/templgen/shards.go` (`shardComponents`) decides what a
shard's block is.
