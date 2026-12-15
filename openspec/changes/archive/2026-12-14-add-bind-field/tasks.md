# Tasks

Every command runs from the repository root through `scripts/test.sh`
(`PKGS=...` to limit it), `scripts/e2e.sh` or `scripts/capped.sh`, at low
priority, never `go test` or `node` directly. No file above 800 lines.

## 1. Server (`rx/binding.go`, `rx/markers.go`, `rx/ref/bindat.go`, new `rx/ref/bindfield.go`, tests)

- [x] 1.1 Add `rx.BindField` (unrewritten: fails the render naming the template rule) and its entry in `handWritten`; add it to `rx/exported_test.go` and the unrewritten-call test
- [x] 1.2 Factor `scalarField`, `fieldAttrs` and `fieldContent` out of `BindAtRef` (design decision 3) and add `BindFieldRef` and `BindFieldContentRef`; verify `BindAt`'s tests unchanged and new tests: value and checked from the struct, content form, marker, a panic per fault naming `rx.BindField`, a signal of another render

## 2. Generator (`internal/templgen/bindat.go`, `rewrite.go`, `implicit.go`, testdata)

- [x] 2.1 Factor `boundField` out of `bindAt`, add `bindField`, rewrite `BindField` to `BindFieldRef` or `BindFieldContentRef` by `Bind`'s rule; count it as a binding in `implicit.go`
- [x] 2.2 Verify a golden `testdata/golden/bindfield` (input, number with an int and a string field, textarea, select, checkbox, checkbox with its own checked, input with its own value, options, a field named by a variable) and an errors case per message (no struct, unknown, unexported, embedded, non-scalar field, an option on a select)

## 3. Browser (`browser/keyedModel.js`, `browser/model.js`, new `browser/test/runtime.fieldmodel.test.mjs`)

- [x] 3.1 Add `fieldTarget` and the shared view bookkeeping (design decision 6); dispatch `[SIGNAL, [FIELD]]` in `bindModel`
- [x] 3.2 Node tests: each control kind (text, textarea, select, number with int, float64 and string fields, range, checkbox), typing replaces only the field, an equal write notifies nobody, a set from elsewhere shows, two controls on two fields of one signal, two controls on one field, options, a signal from the signal table, refused markers without the field's name

## 4. End to end (`browser/e2e`)

- [x] 4.1 A page with a struct signal, two inputs bound by `ref.BindFieldRef`, a text of the struct and a shard taking the struct: typing in each input updates the text and renders the shard once per change; verify through `scripts/e2e.sh -run TestBindFieldInTheBrowser`

## 5. Example and docs

- [x] 5.1 `examples/fields`: a struct signal with two bound fields and a summary; regenerate; extend its test; update its README and `examples/README.md`
- [x] 5.2 `docs/templates.md`, `docs/reactivity.md`, `docs/reference.md`: `BindField` beside `BindAt`

## 6. Integration

- [x] 6.1 Map each scenario of the delta to a test under this task; verify `scripts/test.sh -count=1`, the end-to-end test and `openspec validate --all --strict`
  Scenarios (16) and their tests; JS is `browser/test/runtime.fieldmodel.test.mjs` (J), Go is `rx/ref/bindfield_test.go` (R), `rx/reactivity_test.go` (X), `internal/templgen` goldens and errors `bindfield` (G), `examples/fields/fields_test.go` (F), `browser/e2e/bindfield_e2e_test.go` (E):
  - Values of another render are refused: Field binding of a signal kept: X `TestBindAtOfAnotherRender` (the `BindField` forms); the other three unchanged.
  - Field binding: Typing writes the field: J "typing writes a copy of the struct...". Handler write shows: J "a write to the signal from elsewhere shows in the field".
  - Field types of a field binding: Number field of a struct: J "an int field takes what parses...". Checkbox field of a struct: J "a click on a checkbox of a bool field writes it". The other pairs and options: J "field binding shows the field: ...", "a float64 field on a range input and a string field on a number input", "a select writes its field", "Debounce writes the field once...".
  - A field write replaces the struct: Two fields of one signal: E `TestBindFieldInTheBrowser`, J "two fields of one signal keep each other's writes".
  - Server rendering of a field binding: Value from the struct: R `TestBindFieldRendersTheStruct`, F `TestStartAgrees`.
  - Field binding checked before serving: Misspelt field of a struct, Signal of a scalar: G `errors/bindfield`. Struct field name from a variable: R `TestBindFieldPanics`, G `golden/bindfield` (the variable is accepted).
  - Field binding in a Go helper: R `TestBindFieldRendersTheStruct`; X `TestBindAtFromGoCode` (unrewritten), `TestUnrewrittenReactivityFails`.
  - The marker of a field binding: R `TestBindFieldMarker`.
  - Field bindings the browser cannot apply are skipped: J "field binding refused: ..." (9 markers); the signal table: J "a signal of the page's signal table binds by its reference".
