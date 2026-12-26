## Why

A block that renders again binds a changed row anew, its effect too. When one
update changed the row's data and a signal the effect reads, the new effect
started from the value computed then, and the change never reached the
effect's function.

## What Changes

- An effect that a block's render binds anew calls its function once, with the
  value computed from the new captures, when state its expression read, a
  pending or failed state included, changed in the same update and that value
  differs from the one the function last saw.
- A call still awaited when the row is bound anew ends before the next one.
- A change of the row's data alone, or of a signal the expression only peeks
  at, still calls nothing, and the row keeps its `State`.
- A function that keeps changing its own watched value stays slowed when its
  row is bound anew.
- Not covered: a replaced row element, a conditional text before the effect,
  rows without a key that shift, and one component called twice behind a
  condition.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-reactivity`: MODIFIED "Effects do not run at start" and "Effects run
  after a change".

## Impact

`browser/effectMarker.js`, `browser/reactive.js`, `docs/reactivity.md`,
`docs/structure.md`.
