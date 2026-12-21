# Proposal

## Why

One branch (`orch/form3/build`) was built without a change of its own. It made a
form say what the visitor did not choose, and not guess:

- A form's select answered a sent value that no option holds (a record deleted
  meanwhile, a forged id) by marking nothing, so the browser showed the first
  enabled option and a second save moved the record silently. It now keeps the
  author's placeholder or stored value.
- A `bool` field sent with a text other than `on`, `true` or `false` (an enabled
  empty placeholder over a bool, `1`, `maybe`) rejected the whole submission
  with a plain 400, which an honest visitor could reach. It is now a field
  error, as a number that does not parse.
- A textarea with content of its own lost the first line break of that content,
  which HTML drops after `<textarea>`.
- A choice that must be made had no type: a `bool` is false when absent, so
  "not chosen" and "chosen no" were one value. `*bool`, `*int` and `*float64`
  are nil when the field is absent or sent empty.

## What Changes

- `forms` MODIFIED "Values written by Field" (a select marks the first option
  holding the text sent, as sent, and keeps the author's `selected` unless an
  earlier option holds it; a later match is marked too; a text no option holds
  keeps the author's; an option both writes `selected` once; a text input over a
  bool shows the text sent; a textarea with content of its own gets one line
  feed first), "Values written by Field after Again" (a nil pointer field shows
  nothing, the author's `selected` and `checked` stay), "The author's selected
  in a form's select is its initial state" (the same one-pass rule, in place of
  "the author's `selected` gives way once a text was sent"), "Malformed
  submissions are refused" (a bool value that is not `on`, `true` or `false` is
  no longer one of the 400 shapes; a field error instead), "Fields map to the
  input struct" (`*bool`, `*int`, `*float64` in the input and in its rows),
  "The outcome of a failed submission in the page's table" (no text for a nil
  pointer field after `ui.Again`).
- `forms` ADDED "A bool that is not yes or no is a field error" (`is not yes or
  no`: 422, the function does not run, the text sent shown again; every declared
  scalar field's malformed value is a field error; the list of shapes that still
  answer 400), "A choice that must be made" (nil when absent or sent empty,
  another text by the base type's rule, other pointer types refused at start,
  nothing shown for a nil field after `ui.Again`, a view that reads such an
  input stops).
- `client-reactivity` MODIFIED "Initial content of text areas and selects":
  a bound `<textarea>` with content of its own gets one line feed in front, so
  a leading line break of the content survives.

## Impact

`rx/ref/option.go`, `internal/render/context.go`, `internal/render/form.go`,
`internal/render/formoutcome.go`, `internal/render/formrows.go`,
`internal/render/formvalues.go`, `internal/templgen/boundselect.go`,
`internal/templgen/blockform.go`, `internal/templgen/implicit.go`,
`internal/transpile/formvalues.go`, `browser/blockRender.js`, `ui/form.go`,
`docs/formfields.md`, `docs/forms.md`, `docs/bindings.md`, `docs/security.md`,
`docs/migrationrecipes.md`. Specification only: no code is changed here.
