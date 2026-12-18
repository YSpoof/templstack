# Proposal

## Why

A direct upload widget shared by the forms of several inputs, a progress bar
with its bytes and a Cancel button, is generic over its form
(`templ Upload[T any](f ui.Form[T])`). The generator stopped every view that
used one: a generic component could read only `Error`, `Pending`, `Failed`,
`Attrs` and `ErrorFor` of its form.

## What Changes

- A generic component over `ui.Form[T]` also reads `Progress`, `Sent` and
  `Total`, and calls `Reset` and `Cancel` in a handler: what the builder and
  the translator write for them depends on the form's name, errors and
  submission, not on `T`.
- Any other use of such a form (`Values`, `At`, `Name`, a read of the form
  itself) stops with a message that lists what a generic component may do.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "Generic components".

## Impact

`internal/templgen/genericforms.go`, `blockgeneric.go`; `docs/formfields.md`,
`docs/directuploads.md`.
