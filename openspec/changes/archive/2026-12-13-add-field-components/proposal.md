# Proposal

## Why

An application renders every form field through one shared templ component,
at 62 call sites with an options struct (`TextField(TextFieldOptions{...})`).
After a failed submission the error text, the error class, `aria-invalid` and
`aria-describedby` must follow the form's errors in place. A form passed as a
parameter already worked, untested; a form or signal in an options struct was
refused with a misleading message (`reading a field of ... with the unexported
field name of ui.Form[...]`).

## What Changes

- Guarantee by tests that a component receiving a form (`ui.Form[T]`, also
  generic over `T`), a field name and optionally a signal renders the
  field's error text and error state reactively, and that the server renders
  them for a failure without JavaScript.
- Field paths: when an expression reads `o.Form`, `o.Value` or `o.Inner.Name`
  of a variable whose struct cannot be captured as a whole, each path is
  captured on its own, as a variable of the field's type. A struct that can be
  captured whole is unchanged, byte for byte.
- Clear rejections for paths that still cannot be captured: through a
  pointer, of a type that cannot be captured, from a function result.
- `examples/fieldcomponent`: one field through a component with parameters,
  one through a component with an options struct; `aria-describedby` names
  the always-present error element.
- Document both shapes in `docs/templates.md`, field paths in
  `docs/expressions.md`, a pointer in `docs/forms.md`, a row in
  `examples/README.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`: errors read through a form passed to a component, as a parameter
  or in an options struct, follow the form's state.
- `expression-translation`: field paths of a struct that cannot be captured
  whole are captures of their own; their rejections.

## Impact

`internal/transpile` (`path.go`, the selector case of `expr.go`,
`procReceiver`, the field-read rejection, capture parameter names), its
tests and test data; `internal/coherence` (`cases/paths.go`,
`paths_test.go`); `internal/templgen` test data (goldens `fieldcomponent`,
`fieldoptions`, errors `fieldpaths`); the example; documentation. No wire
format change: a path capture has its field's code and descriptor.
