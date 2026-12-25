## Why

A `for` over state inside a `<select>` renders its option rows one by one,
outside the update that keeps a select's choice: a select could show another
option than a page loaded now. A select a signal writes stayed on the option it
showed, so a signal's option that a block or a shard brought was not shown, and
the marks of a render could take the select away from its signal.

## What Changes

- Rows of a select's options rendered again alone settle the select as a
  shard's answer does: the visitor's choice stays, else what a page loaded now
  shows.
- After a block or a shard inside a select that a signal writes renders again,
  the select shows the signal's option, also one that just arrived, whatever
  the render marks. Without one it stays on the option shown, or, that one
  removed, shows what a page loaded now shows; the signal keeps its value.
- Another option the visitor chose under a one-way `value` stays while it
  remains and the signal does not change. An option a render left showing
  because none held the value is not that choice; a visitor who leaves it and
  returns between two renders is not told apart (accepted gap).
- Only the marker of a two-way binding or of a reactive `value` makes a select
  a signal's: a `value` attribute alone leaves it unbound.
- The update now writes the `selected` property in two more cases: on the
  signal's option, or the one shown, of a select a signal writes, and to
  deselect an option chosen before that the browser fell back to.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: ADDED "A select keeps its choice when a block renders its option
  rows again"; MODIFIED "A select keeps the visitor's choice, else follows the
  server" and "Form controls keep their live state".
- `client-reactivity`: MODIFIED "Options of a block inside a bound select are
  not marked".

## Impact

`browser/morph.js`, `browser/blockRows.js`, `browser/model.js`,
`browser/testdata/imports.json`, `docs/bindings.md`, `docs/shardstate.md`.
Specification only: no code is changed here.
