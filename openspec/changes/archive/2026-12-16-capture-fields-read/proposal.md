# Proposal

## Why

In a list, a handler or reactive expression that reads a field of the loop
variable, `pick.Set(r.ID)`, captures the whole row: every marker of every
row carries the row encoded, though the browser reads only `r.ID`. A page
of 100 rows of eight fields with two such bindings per row is 69984 bytes,
four times what the ids need, and the row's type is checked per capture.

## What Changes

- A struct variable that an expression reads only through chains of
  exported fields selected by value is captured as the field paths it
  reads (`r.ID`, `r.Owner.Name`), as a struct that cannot be captured as a
  whole already is. A path that is read as a value captures that sub-value
  (`r.Owner`).
- A struct used as a value anywhere in the expression (passed on, compared
  whole, copied, a method's receiver) is captured whole, once, as before.
- Paths through a pointer stay rejected; no template that was rejected
  becomes valid.

## Capabilities

### New Capabilities

### Modified Capabilities

- `expression-translation`: "Field paths are captured on their own" applies
  to every struct variable, not only to one that cannot be captured whole;
  "Captures are limited to transferable types" says what a struct read by
  fields captures.

## Impact

- Code: `internal/transpile/path.go` (the rule), `transpile.go` and
  `shared.go` (a second run with the variables used whole).
- Generated files: the arguments of `OnRef`, `ClassRef` and the other
  binding calls and the expression table change for every template that
  reads a struct by its fields; regenerated.
- Behaviour in the browser is unchanged; pages get smaller.
