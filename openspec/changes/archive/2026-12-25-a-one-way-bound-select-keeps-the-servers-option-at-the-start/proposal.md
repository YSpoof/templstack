## Why

A bound select whose signal took a value none of its options holds showed no
option, or stayed on the one before, depending on how it was bound and what
rendered. The server's page shows an option for the same value, and a form
sends what the select shows.

## What Changes

- A single select, bound two-way or by `value={ … }`, whose signal takes such a
  value after the start shows what the server's page shows for it, also in place
  of the visitor's choice. The signal keeps its value.
- As the page starts, and while the value is the same (a render that binds the
  select anew, a one-way value computed again), a restored or chosen option
  stays; a one-way select no longer shows none there.
- A shard answer's mark for another value of the signal does not show in a kept
  select.
- While no option holds the value, a select without a choice of the visitor's
  follows its options, and the value's option shows as it arrives.
- In a two-way select the mark on the option of the value the select itself was
  last rendered with is not the author's; a block or shard inside it renders no
  such mark.
- A choice made after a render left an option showing counts, also the same
  option again: the accepted gap is gone.
- A bound sensitive select emptied after a 422 shows its option of `""`, else
  as above.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: MODIFIED "Form field bindings start from the signal" and
  "First run never rewrites server output".
- `client-reactivity`: MODIFIED "Initial content of text areas and selects".
- `storage-signals`: MODIFIED "Read when the page is bound".
- `shards`: MODIFIED "A select keeps the visitor's choice, else follows the
  server".
- `forms`: MODIFIED "A control of a sensitive field shows what its author wrote
  after a 422".

## Impact

`browser/model.js`, `browser/bind.js`, `browser/morphChoice.js`,
`docs/bindings.md`. Specification only: no code is changed here.
