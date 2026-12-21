# Tasks

## 1. The server writes the hints

- [x] 1.1 Without an error `aria-describedby` holds the hints; with one `aria-invalid` and `HINTS ERRORID`; another field's error leaves a field's hints; an instance escapes its ids; the marker's 4th member holds the hints; a hidden input and kind `name` have none (`rx/ref` `TestFormFieldHints`)
- [x] 1.2 An id that is empty, holds ASCII whitespace or is no UTF-8 panics, naming the form (`rx/ref` `TestFormFieldBadHint`)

## 2. The browser writes and follows them

- [x] 2.1 A render in the browser writes the server's bytes for each hint case, and the same panic message for a bad id (`ui` `TestFormRenderTable`; `browser/test/formRender.test.mjs`: `f.Field(path) is the server's`, `a hint of f.Field that is no id panics, as the server's does`)
- [x] 2.2 An error appearing sets `HINTS ID`, going sets `HINTS`, a stay keeps it; a field without hints keeps neither attribute (`browser/test/form.field.test.mjs`: `a field's hints stay in aria-describedby, the error's id after them while it shows`)
- [x] 2.3 A marker whose 4th member is no text of ids, or with five members, is skipped; a marker of three members binds as before (`browser/test/form.field.test.mjs`: `a malformed field marker is skipped`, `aria-invalid and aria-describedby follow the errors in place`)
- [x] 2.4 `bindField` moved to `browser/formField.js`: no requirement; the tests above run through it

## 3. The generator

- [x] 3.1 Options that are not inline `ui.DescribedBy`, a slice spread, no id, a spread of ids, a bad constant id, an option on a hidden input and an `aria-describedby` beside `Field` (naming `ui.DescribedBy`) fail generation with the pinned text (`internal/templgen` `TestErrors`, `testdata/errors/formhints/errors`)
- [x] 3.2 Hints are passed after the arguments of `FormField` in a template and in a block's function; a `ui` alias, a dot import and a type use of `ui` keep or drop the import as the goldens pin (`internal/templgen` `TestGolden`: `formhints`, `formhintsalias`, `formhintsdot`, `formhintstype`)
- [x] 3.3 A generic helper may call `Field(name, option)`; a non-constant path of a known form still stops its block (`internal/templgen` `TestBlockFormPaths`)

## 4. Docs

- [x] 4.1 `docs/formfields.md`, `docs/forms.md` and `docs/reference.md` say the same: no test, read against the code
