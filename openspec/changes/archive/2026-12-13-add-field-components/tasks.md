# Tasks

## 1. Generator tests of components with parameters

- [x] 1.1 Golden `internal/templgen/testdata/golden/fieldcomponent`: `TextField` with a form, a name and a signal (`Bind`, `Class`, `aria-invalid`, `aria-describedby`, hidden error text, a handler on the received signal), `PlainField` without a signal, and generic `GenericField[T any]`; verify `TestGolden/fieldcomponent` passes and every error expression in the table reads `f.error(name)` with captures `["F", "t"]`

## 2. Field paths in the translator

- [x] 2.1 `internal/transpile/path.go`: capture a field path of a variable whose struct cannot be captured whole, once per path and expression, from the selector case of `expr.go` and from `procReceiver`; verify `TestPaths` in `internal/transpile/paths_test.go` (form, signal, string, nested, two variables, same path twice, struct value, handler, form state, unexported sibling field)
- [x] 2.2 Rejections: through a pointer, a path of a type that cannot be captured (naming the field that blocks it), a form or procedure path as a value, a field of a function result, an unexported field; verify `TestRejected` with `internal/transpile/testdata/rejected/paths.go`
- [x] 2.3 Existing output unchanged: verify the existing golden trees of `internal/templgen`, the cases of `internal/transpile` and `internal/coherence` pass without `UPDATE_GOLDEN`; the one changed case, `hidden.Name` in `testdata/rejected/composite.go`, is now accepted by the rule and moved to `testdata/api/paths.go`, its rejection pinned by `hidden.secret`
- [x] 2.4 Coherence: `internal/coherence/cases/paths.go` and `paths_test.go` read value fields, a nested struct, a slice index and a division through field paths; verify Go and node agree for each options value
- [x] 2.5 Golden `internal/templgen/testdata/golden/fieldoptions` replaces the error fixture: an options-struct component with `Bind(o.Value)`, `Class`, `aria-invalid`, `hidden?=`, error text, `o.Value.Get()` and a handler setting `o.Value`; errors fixture `testdata/errors/fieldpaths` for a pointer and a struct value; verify `TestGolden/fieldoptions` and `TestErrors/fieldpaths`

## 3. Example and documentation

- [x] 3.1 `examples/fieldcomponent`: the field name a parameter of each component, `Address.City` nested; a text input (`Field`, and `OptionsField(FieldOptions{...})` bound to a signal for the email), a textarea bound to a signal (`TextAreaField`, `BindContentRef`), a select (`SelectField`) and a checkbox (`CheckboxField`), each with the error class, `aria-invalid`, a static `aria-describedby` naming the always-present error element and the error text; regenerate with `scripts/capped.sh go run ./cmd/templstack generate examples/fieldcomponent`; verify `fieldcomponent_test.go`: the 422 page with the error state and text of all controls and the submitted values (selected option, checked box), the JSON errors of a submission in place, `exprs.js` and each control's markers reading the form's errors, the textarea bound by the marker alone
- [x] 3.2 README of the example and its row in `examples/README.md`; verify the row links the directory
- [x] 3.3 "Shared field components" in `docs/templates.md` (both shapes, what is still refused, handlers), "Field paths" in `docs/expressions.md`, a pointer in `docs/forms.md`; verify the quoted messages match `testdata/rejected/paths.go` and `testdata/errors/fieldpaths/errors`
- [x] 3.4 Bound textarea, select and checkbox in a shared component: golden `fieldcomponent/controls.templ`; verify `TestGolden/fieldcomponent` shows `BindContentRef` on the textarea and `BindRef` on the select and checkbox

## 4. Review fixes

- [x] 4.1 `aria-invalid` written `"true"` or `"false"` with `If` in the example, `docs/templates.md`, the forms spec scenarios and the goldens `postforms`, `fieldcomponent` and `fieldoptions`; verify the example's tests assert `aria-invalid="true"` and `"false"` and `TestGolden` passes after `UPDATE_GOLDEN=1` with the diff reviewed
- [x] 4.2 An id parameter (`ID` in `FieldOptions`), `""` for the field's name, in the example's components; verify `TestIDs`
- [x] 4.3 The example's CSS built from `styles/app.css` and linked by `@ui.Styles()`, no inline `<style>`; verify `TestStyles`
- [x] 4.4 A field path rooted in a variable of another package rejected with its own message; a struct of another package that can be captured whole keeps `selector`; verify `TestRejected`
- [x] 4.5 One helper for the field that blocks capturing a struct whole (`blockingField`) and one for rejecting handles as values (`rejectHandle`); verify `internal/transpile` and the goldens pass unchanged
- [x] 4.6 Tests: an unknown field name reads `""` in Go (`rx/ref` `TestFormErrorUnknownField`) and in the browser (`browser/form.test.mjs`); a promoted field accepted (`pathPromoted`); an embedded pointer, a pointer to a struct that could be captured whole, `o.Count++` and `o.Count += 2` rejected; verify `TestPaths`, `TestRejected`
- [x] 4.7 `docs/expressions.md` and `docs/security.md`: the selected field's value travels to the page, the other fields do not

## 5. Whole check

- [x] 5.1 `openspec validate add-field-components --strict` passes
- [x] 5.2 `scripts/test.sh -count=1` passes for the whole module
