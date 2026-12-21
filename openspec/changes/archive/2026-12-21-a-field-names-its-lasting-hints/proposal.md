# Proposal

## Why

A branch was built without a change of its own. `{ f.Field(path)... }` wrote
`aria-describedby` only while its field had an error, naming the error's id, so
a hint that stays on screen (`At least 12 characters.`) stopped being read by a
screen reader the moment an error appeared, or never was, and the author could
not write `aria-describedby` beside `Field` (refused).

## What Changes

- `forms` MODIFIED "Field attributes": `{ f.Field(path, ui.DescribedBy(ids...))...
  }` writes `aria-describedby="HINTS"` without an error and `aria-invalid="true"
  aria-describedby="HINTS ERRORID"` with one, hints first, single spaces; the
  marker `data-ts-field` carries the hints as a 4th member only when there are
  any (a 3-member marker is as before); a hidden input takes none; an id that
  is empty, holds ASCII whitespace or is not valid UTF-8 panics, naming the form.
- `forms` MODIFIED "Field attributes follow errors in place": the browser sets
  `HINTS ID` when an error appears and `HINTS` when it goes, and never removes
  `aria-describedby` while there are hints.
- `forms` ADDED "A field's hints are written alike by the server and the
  browser": a render in the browser writes the same bytes, and throws the same
  message for a bad id.
- `forms` ADDED "DescribedBy is checked at generation": each option written
  inline as `ui.DescribedBy(ids...)` (alias and dot import accepted), a
  constant bad id refused, an option on a hidden input refused, an
  `aria-describedby` beside `Field` refused with a message that names
  `ui.DescribedBy`, the `ui` import removed when only `DescribedBy` used it, a
  generic helper may call `Field(name, option)`.
- `bindField` moves from `browser/form.js` to `browser/formField.js`: a pure
  move, no requirement.

## Impact

`ui/form.go`, `rx/ref/form.go`, `internal/templgen/formhints.go`, `forms.go`,
`blockform.go`, `helperpaths.go`, `imports.go`, `browser/formRender.js`,
`browser/formField.js`, `docs/formfields.md`, `docs/forms.md`,
`docs/reference.md`. Specification only: no code is changed here.
