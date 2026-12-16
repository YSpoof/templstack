# Tasks

## 1. Server

- [x] 1.1 `render`: error id, shown field value and checked state, sensitive mark and `Shown`; tests in `internal/render` pass (`scripts/test.sh ./internal/render`)
- [x] 1.2 `ui`: `Form.Field`, `Form.ErrorFor`, `Sensitive` with its start-up panics, outcome carries the fields; tests in `ui` (Values zeroed, panics, ids) pass
- [x] 1.3 `rx/ref`: `FormField` per element kind and state, `FormRef` marker with sensitive paths; tests in `rx/ref` pass

## 2. Generator

- [x] 2.1 `templgen`: rewrite of `Field`, checks of `Field` and `ErrorFor`; error testdata and a golden beside the form goldens; `scripts/test.sh ./internal/templgen` passes

## 3. Browser

- [x] 3.1 `form.js` `bindField` and sensitive clearing, `bind.js` dispatch; Node tests for aria attributes in place and emptied controls pass (`browser/test/form.field.test.mjs`)

## 4. Example, uitest, docs

- [x] 4.1 `examples/forms`: `Field`/`ErrorFor` on some fields, one explicit, a sensitive field; regenerated; its tests and the Chrome test pass
- [x] 4.2 A test through the uitest client `c.Submit` reading the attributes after a 422 passes (`examples/forms` `TestFieldHelper`: the uitest package has route trees, where a hand-made page serves no form)
- [x] 4.3 `docs/forms.md`, `docs/formfields.md`, `docs/templates.md`; `.templstack/hotfile-edits.md` for the hot files; every file under 800 lines

## 5. Audit

- [x] 5.1 A password input never gets a value from `Field` (pagetest `TestPasswordNotWrittenBack`, golden)
- [x] 5.2 An emptied sensitive control sends input and change; a bound signal is emptied, plain, lazy, debounced (`form.field.test.mjs`)
- [x] 5.3 `Field` writes the text sent; an option is checked only when its value was sent (`TestFieldTextSubmitted`, `TestFieldCheckedSubmitted`, `TestFieldKeepsWhatWasTyped`)
- [x] 5.4 A type, or an option's value, inside a condition is refused (errors testdata)
- [x] 5.5 `Field` panics for a path that is no field (`TestFormFieldUnknownPath`)
- [x] 5.6 `ErrorFor` writes `aria-live="polite"` unless the element has its own role or aria-live; no aria attributes on a hidden input (`TestFieldAccessibility`)
- [x] 5.7 One hook for a form's fields and sensitive paths; tests trimmed
- [x] 5.8 The form's state starts from the rendered errors (`form.document.test.mjs`, `TestFormsInTheBrowser` documentEdit)

## 6. Verification

- [x] 6.1 Whole repository, race run, forms browser tests; no other generated file changes; `openspec validate --all --strict`
