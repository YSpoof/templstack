## Why

Where no option held a bound select's value, the first binding left the select
alone, so the mark the server or a shard's answer wrote for another value of
the signal showed: with a storage signal as the page started, and in a select an
answer added. An option that had shown as the signal's and was then given
another value in place counted as the visitor's choice and stayed.

## What Changes

- A single bound select whose value no option holds shows what the server's
  page shows also at its first binding, but for an option the browser restored
  or the visitor chose.
- An option that shows the signal's value, whoever had it shown, is no choice:
  given another value in place, it gives way.
- A one-way choice that never showed it stays. A multiple select does what it
  did.
- Checked in Chrome.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: MODIFIED "Form field bindings start from the signal".
- `shards`: MODIFIED "A select keeps the visitor's choice, else follows the
  server".
- `client-reactivity`: MODIFIED "Initial content of text areas and selects".

## Impact

`browser/model.js`, `browser/morphChoice.js`, `docs/bindings.md`.
Specification only: the code is built.
