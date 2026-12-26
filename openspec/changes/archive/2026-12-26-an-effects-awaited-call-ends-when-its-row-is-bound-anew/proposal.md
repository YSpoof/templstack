## Why

A render of a block that bound a row anew released the row's `Effect`, so its
function stopped at the call it awaited: what it would have set afterwards
was never set, although the row stayed on the page.

## What Changes

- The function of an `Effect` that awaits a procedure call, a stream,
  `ui.CopyText` or a resource read while its keyed row is bound anew runs to
  its end, with the captures it started with; nothing is called or requested
  again because of it.
- A call owed to the new binding starts after the old one has ended.
- Its `ui.After` and `ui.AfterKeyed` timers, pending or started later, run.
- A row removed, or a block, shard or page part released, still stops the
  function at the await, aborts its stream and cancels its timers.
- That holds for a keyed row only. A render that binds an `Effect` anew
  anywhere else in a block (outside rows, a row without a key or whose key
  repeats) stops its function, aborts its stream and cancels its timers. So
  does a row the browser does not render one by one.
- A closed panel's procedure call is not aborted: the new panel's first call
  waits for its answer.
- Known limits, inside one keyed row: an `Effect` is found by its place (two
  branches with one component in one element; a `for` without keys).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: MODIFIED "Runs the new content starts again stop at the
  call", "Timers of ui.After belong to their part of the page", "A second
  timer from the same call site replaces the first".
- `client-reactivity`: MODIFIED "A keyed timer", "Dispatching from an
  Effect". "Effects run after a change"
  stays as written: the call owed still waits until the one under way ends.
- `reactive-structure`: MODIFIED "Disposal of a body".

## Impact

`browser/effectMarker.js`, `browser/blockRows.js`, `browser/procedure.js`,
`browser/device.js`, `docs/reactivity.md`, `docs/browsercalls.md`.
