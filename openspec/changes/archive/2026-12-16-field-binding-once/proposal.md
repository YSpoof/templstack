# Proposal

## Why

`Field` writes no `value` or `checked` beside a binding or a reactive
`value` or `checked`. Written inside a conditional attribute, that binding
may not be there: with the condition false, a text input gets no `value`
from anyone after a failed document submission.

## What Changes

- `templstack generate` refuses `Field` on an `<input>` whose binding, or
  reactive `value` or `checked`, is written inside a condition.
- What a binding writes is decided by its type where the generator knows
  it: a bool binding writes `checked`, so on a text input `Field` still
  writes `value`.

## Capabilities

### New Capabilities

### Modified Capabilities

- `forms`: new requirement "A binding beside Field is written once".

## Impact

- Code: `internal/templgen/forms.go`, `internal/templgen/check.go`.
- Tests: the generator's error case `formfields` and golden `formfields`.
- Docs: `docs/formfields.md`.
