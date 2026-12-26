## Why

A keyed row bound anew found the effect to go on from by the place of its
comment. A conditional text before an `Effect`, or one component called in two
branches, gave a function, its timers and its stream to another call, or lost
the change owed to it.

## What Changes

- A block, and a component for a block, in which an `Effect` may run name
  their scopes; a render in the browser records each effect's call path, rows
  named by index marked. A scope named for an `Effect` alone extends that path
  only: `State` slots are as before. A page's view names none for
  an `Effect`.
- A component a template makes in an `@` element or a `{{ }}`, as one given to
  `ui.NotFound`, is followed for an `Effect`, not for `State`.
- In a keyed row an effect goes on from the one the same call (path and
  references) made before, wherever its comment stands. One that was not there
  starts anew.
- Where a path is unknown, shared or through a row named by its index, the
  kept comment tells. An effect hands over at most once.
- Known limits: a branch that the same change opens starts anew (by design),
  also every row of one list written as two loops; a replaced row element; rows
  without a key that shift; a signal set and set back; a `for` without keys
  inside a keyed row; a component value fed two values at one `@v`; a server's
  row no render was paired with; `State` behind a component given to
  `ui.NotFound`; pages generated before, by place for all their effects.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `block-state-scopes`: MODIFIED "Every scope of a block has its own name",
  "State rendered by a component of another package".
- `client-reactivity`: MODIFIED "Effects run after a change".
- `browser-runtime`: MODIFIED "Runs the new content starts again stop at the
  call".

## Impact

`internal/templgen/blockcalls.go`, `internal/templgen/blockjs.go`,
`internal/templgen/blockloops.go`, `internal/templgen/blockmarkers.go`,
`internal/templgen/componentform.go`,
`browser/blockRender.js`, `browser/blockRows.js`, `browser/effectMarker.js`,
`docs/effects.md`.
