## Why

A shard's update in place changed what a `<select>` showed: an option the
answer added arrived selected by the parser and replaced the visitor's choice,
and a select whose chosen option left, or that the visitor never changed,
could show another option than a page loaded now.

## What Changes

- A select keeps the option the visitor chose while the answer still has it,
  also when options are added, moved or disabled around it, in an `optgroup`
  too. An option the answer adds is not selected unless it carries `selected`.
- The last option marked `selected`, when it newly carries the mark, is shown
  in place of the choice in a single select, unless the visitor had chosen it
  before; a `multiple` select adds every newly marked one.
- A select the visitor never changed, and a single one whose chosen option
  left, show what a page loaded now shows.
- A block or shard inside a select that a signal writes leaves the select on
  the option it shows while that option remains.
- The update now writes, in one case, the live state of a select's option.
- Observable by a `MutationObserver`: each update writes the `selected`
  attribute on the shown option of an unmarked single select and removes it
  again, and, where the shown option is not the last marked one, may toggle
  its `selected` and `disabled`.
- Not covered: options a browser-rendered `for` inserts, which arrive without
  this update.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `shards`: MODIFIED "Form controls keep their live state"; ADDED "A select
  keeps the visitor's choice, else follows the server".

## Impact

`browser/morph.js`, `browser/test/fakeElement.mjs`, `docs/shardstate.md`.
Specification only: no code is changed here.
