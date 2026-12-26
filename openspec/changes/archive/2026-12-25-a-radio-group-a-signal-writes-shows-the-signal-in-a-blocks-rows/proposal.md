## Why

A radio group a signal writes in a block could show the visitor's earlier pick
after the block rendered again, not the signal's radio button: the pick was
put back over the signal, and the bindings of a row that is kept do not run
again to correct it.

## What Changes

- After a shard's update or a block's render, a group of which a signal writes
  any radio button's `checked` (`checked?={ … }`, `BindGroup`) shows the radio
  button the signal has checked, wherever in the block it stands and whichever
  rows changed. The visitor's pick stays only where no signal says otherwise.
- A group no signal writes is unchanged: it keeps the visitor's pick. So does
  one whose `checked` expression reads a local or a row's value, not state.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: MODIFIED "A group of radio buttons keeps the visitor's pick, else
  follows the server" and "Form controls keep their live state".

## Impact

`browser/morphChoice.js`, `docs/shardstate.md`. Specification only: no code is
changed here. Block cases are those of `browser/e2e`
`TestBoundRadiosOfABlockShowTheSignalInTheBrowser`; Node tests are in
`browser/test/runtime.boundRadios.test.mjs`.
