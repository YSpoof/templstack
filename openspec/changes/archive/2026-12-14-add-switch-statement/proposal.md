# Proposal

## Why

The translator refuses `switch` in a function the browser runs, so an
application that picks the first non-empty of several values writes an
if-chain instead. A `switch` over string, bool or number cases reads better.

## What Changes

- Handlers, effect functions, shared handler functions and package functions
  accept the expression switch: with or without a tag, with or without an
  init statement, `default` in any position, several values per case,
  `break` ending the switch and `return` as in any block.
- The tag and the case values compare by the translator's own `==`, with its
  refusals; the tag is evaluated once, cases are tried in source order, and
  case values only until one matches, as in Go.
- `fallthrough` and the type switch are refused with a message that gives
  the rewrite; labels and `goto` stay refused as today.
- No new public API.

## Capabilities

### New Capabilities

### Modified Capabilities
- `reactive-expressions`: `switch` joins the statements of function
  literals and package functions; it leaves the list of rejected statements,
  where `fallthrough` and the type switch stay.

## Impact

`internal/transpile` (statement translation and the evaluation order check),
its tests and test data, a coherence case file under
`internal/coherence/cases`, a golden and an error case under
`internal/templgen/testdata`, one example, `docs/expressions.md`,
`docs/functions.md`. No generator change, no new dependency; existing
goldens keep their form.
