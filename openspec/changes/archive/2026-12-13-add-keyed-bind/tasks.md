# Tasks

Every command runs from the repository root through `scripts/test.sh`
(`PKGS=...` to limit it) or `scripts/e2e.sh`, never `go test` or `node`
directly. Build after `add-parse-decimal`. Task 1.1 comes first; groups 2,
3 and 4 then build in parallel, each owning the files in its heading;
group 5 needs 2 to 4; group 6 integrates. No file above 800 lines.

## 1. Proof and shared table (`.templstack/` scratch only, new `browser/testdata/keyedbind.json`)

- [x] 1.1 Prove design decision 7 before building: on a scratch copy of `examples/formrows`, add `{{ amounts.Set(amountsFor(keys.Get(), amounts.Get())) }}` in `Rows` and check in the end-to-end harness that after "Add a row" the shard's answer leaves `amounts` holding an entry for the new key; record the result in this task; on failure apply the fallback of `design.md` (Risks) before group 5
  Built: on the worktree's `examples/formrows` itself (no scratch copy: the change edits it anyway) with a throwaway end-to-end test that logged the shard requests. It held: after "Add a row" the next request carried `amounts` with an entry of the new key (`{"Key":"2","Quantity":"","Price":""}`), so no fallback. The test is removed.
- [x] 1.2 Write `browser/testdata/keyedbind.json`: cases of `{type, rows, key, field, element, value | checked}` for an `int` and a `string` key, a missing key, a repeated key, `string`, `int`, `float64` (`1e21`, `-0`, `0.1`) and `bool` fields, and the refused markers of the last `client-reactivity` requirement; verify it parses in both groups 2 and 3
  Built: 20 cases that bind and 25 refused markers; read by `rx/ref/bindat_test.go` (the cases that bind; two row types, key `int` and `string`) and `browser/test/runtime.keyedmodel.test.mjs` (all). The `string` field on a number input of a case shows the field's text; the browser's own sanitizing of text that is no number is not in the table (the fake DOM has none) and is tested as `""` written.

## 2. Server and generator (`rx/binding.go`, `rx/ref/bind.go` or new `rx/ref/bindat.go`, `rx/ref` tests, `rx/exported_test.go`, `internal/templgen/rewrite.go`, new `internal/templgen/bindat.go`, `internal/templgen/testdata/golden/bindat/**`, `internal/templgen/testdata/errors/bindat/**`)

- [x] 2.1 Add `BindAt` to `rx/binding.go` (unrewritten: fails the render naming the template rule) and `BindAtRef`, `BindAtContentRef` by design decisions 1, 6 and 9: row lookup by `Key`, first match, zero for a missing key, `value` or `checked`, the marker `[SIGNAL, KEY, FIELD] OPTIONS` through `render.Payload`, panics naming `BindAt` for a foreign signal, a non-struct row, no `Key` or another type, an unknown field, `Key` as the field, a non-scalar field, options on a `bool` field; verify `PKGS=./rx/... scripts/test.sh` with a test per case of `keyedbind.json` (attribute and marker) and per panic
  Built: `rx/ref/bindat.go` (new file) and `rx/ref/bindat_test.go`; `model` and `checkbox` of `rx/ref/bind.go` take the call's name so the panics say `rx.BindAt`; `render.FormatValue` (new, `Format` calls it) gives the text form of a field read by reflection. Every case of `keyedbind.json` has an attribute test and the marker has its own test.
- [x] 2.2 Add `BindAt` to `rx/exported_test.go`; verify it passes
- [x] 2.3 Rewrite `BindAt` in `internal/templgen/rewrite.go` (`bindKind`, content form by `Bind`'s rule, `checked` for a `bool` field) and check it in `bindat.go` by design decision 10; verify a golden `testdata/golden/bindat` (input, textarea, select, checkbox, number with a string field, an element with its own `value`) and an error case per scenario of "Keyed binding checked before serving" through `PKGS=./internal/templgen/... scripts/test.sh`
  Built: golden `bindat` and errors `bindat` (one line per scenario, plus a select with an option, a key of another type and rows that are no structs); `implicit.go` counts `BindAt` as `Bind` for a bound textarea's content.

## 3. Browser (`browser/model.js`, new `browser/keyedModel.js`, new `browser/runtime.keyedmodel.test.mjs`, `browser/runtime.model.test.mjs`)

- [x] 3.1 Add the `string` model on `number` and `range` inputs to `modelFor` (design decision 5); verify a case in `browser/runtime.model.test.mjs`: `1e3` written, `""` for a field whose text is no number, a signal set to `2.5` shown
  Built: the `string` model on `number` and `range` is `textModel` itself (the pair added in `modelFor`); the one existing test that expected a `string` signal on a number input to be skipped (`other combinations are reported and skipped`) loses that case.
- [x] 3.2 Add `browser/keyedModel.js`: payload checks and the view of design decisions 6 and 9 (shared per signal, key and field), the development report for a missing key once per binding; call it from `bindModel` for a three-member payload; verify `browser/runtime.keyedmodel.test.mjs` through `scripts/test.sh`: every case of `keyedbind.json` (first value shown, refused markers reported without values), typing writes a new slice with one row changed and the others the same objects, an equal write notifies nobody, a handler write shows, a middle row removed leaves the others right, a repeated key writes the first, a missing key drops typing, a waiting write and a reset, `Debounce` and `Lazy`, checkbox click and a prevented click, `int` text that does not parse, a layer shown and cleared by typing
  Built: `keyedTarget` (payload checks, shared view) instead of calling a function named `bindModel` for the three members; the view's `slice` member lets `model.js` find the signal that holds the layers (`layered`). The development report is once per view (the bindings of one signal, key and field), not per element; `browser/embed.go` lists the new file. Test file: `browser/test/runtime.keyedmodel.test.mjs` (the plan's `browser/runtime.keyedmodel.test.mjs` moved with the test layout).

## 4. Example (`examples/formrows/app.templ`, `examples/formrows/order.go`, generated files, `examples/formrows/formrows_test.go`, `examples/formrows/formrows_e2e_test.go`, `examples/formrows/README.md`)

- [x] 4.1 Apply the after picture of `design.md` (bind the quantity and price inputs, complete the values in `Rows`, remove `put`, `drop`, the handlers, the inputs' own `value`), generate again; verify `app.templ` is 135 lines and `order.go` 245 (or report the difference), and `PKGS=./examples/formrows scripts/test.sh` passes
  Built: `app.templ` 147 to 145 lines and `order.go` 257 to 247 (428 to 380 was against the earlier line, 404 now: 392; the longer comment of `Rows` and `amountsFor` stay). The completion line stands inside the `else` of `Rows`, after the check of `forged`, so a forged request is refused before the work. The 422 page of `TestRowError` keeps its assertions byte for byte: `Clean()` drops the markers.
- [x] 4.2 In `formrows_test.go` replace the `put` and `drop` cases by `amountsFor` cases (new key, removed key, order of the keys); add a render test: a 422 page after a failed save shows each row's submitted quantity and price in its bound input; verify it passes
  Built: `TestAmountsFor` (new key, removed key, order, repeated key, none), `TestSubmittedValuesInBoundInputs`; `TestTotals` calls `amountsFor` where it called `put` and `drop`.
- [x] 4.3 Add to `formrows_e2e_test.go`: typing a price in the second of three rows changes its line and the total with no request to `/_templstack/shard/`; "Remove" of the middle row, then typing in the last row changes the last line only and the first row's input keeps its value; "Add a row" then typing in the new row counts in the total; Save shows the same total; with 50 rows, log the time from an input event to the total's update; verify `scripts/e2e.sh -run TestFormRowsInTheBrowser` passes
  Built: `TestFormRowsBoundInputs` (the plan's cases, Enter in a bound input, a write to the signal shown with the shard held, the shard request carrying the typed price, 50 rows: about 2.6 ms from the input event to the total in headless Chrome); `newRowsServer` shared with `TestFormRowsInTheBrowser`, whose assertions are unchanged.
- [x] 4.4 Update `examples/formrows/README.md` (bindings by key, no handlers); verify it names no removed function

## 5. Documentation (`docs/templates.md`, `docs/reactivity.md`, `docs/forms.md`, `docs/shards.md`, `docs/reference.md`)

- [x] 5.1 `docs/templates.md` ("Form fields"): `BindAt` with an example row, the `Key` rule, the field types and pairs (with `string` on `number`), the missing key, the server's `value`, the helper forms; `docs/reactivity.md` ("Two-way bindings"): one line pointing there; verify each rule names its test of groups 2 to 4
  Built: `docs/templates.md` ("A field of a row, by key" under "Form fields", and the `string` on `number` pair), `docs/reactivity.md` one line.
- [x] 5.2 `docs/forms.md` ("Rows", in the browser): the rows' values bound by key, seeded from `f.Values`, completed in the shard's render, the signal's value winning for `value`, "Remove" without `drop`, the live total through `rx.ParseDecimal`; the example's code block updated; verify it matches `examples/formrows/app.templ`
- [x] 5.3 `docs/shards.md` ("State inside a shard"): a keyed binding writes the shard's own state, typing asks for nothing, the values go with the next request; a `Set` in the shard's render wins over the sent value; `docs/reference.md`: `BindAt`, `ref.BindAtRef`, `ref.BindAtContentRef` in the lists; verify the lists match `rx/exported_test.go`
  Built: `docs/shards.md` is at 799 lines: two lines only; the rest of the rules are in `docs/forms.md`, "Rows". `docs/expressions.md` was 819 lines: its "Package functions" and "Strings and parsing" moved to the new `docs/functions.md` (226 lines), the first leaves a two-line pointer; links updated (`README.md`, `docs/security.md`, `docs/reference.md`, `examples/money/README.md`, the table and cross references in `docs/expressions.md`, comments in `examples/formrows/order.go` and `internal/coherence/cases/parse.go`).

## 6. Integration

- [x] 6.1 Map each scenario of the `client-reactivity` delta to a test, listed under this task; verify `scripts/test.sh` and `scripts/e2e.sh -run TestFormRowsInTheBrowser` pass, no source file exceeds 800 lines, and `openspec validate add-keyed-bind --strict` passes
  Scenarios (28) and their tests; JS is `browser/test/runtime.keyedmodel.test.mjs` (K) or `runtime.model.test.mjs` (M), Go is `rx/ref/bindat_test.go` (R), `rx/reactivity_test.go` (X), `internal/templgen` goldens and errors (G), `examples/formrows` (F, `formrows_test.go`; E, `formrows_e2e_test.go`):
  - Number binding: Valid number, Invalid number text, Range moved, Signal set by a handler: M, unchanged. Number text in a string signal: M "a string signal on a number or range field holds the text as reported", K "a string field on a number input holds the text as reported".
  - Values of another render are refused: Signal kept from an earlier request, Derived value over a foreign signal: X, unchanged. Keyed binding of a signal kept: X `TestBindAtOfAnotherRender`, R `TestBindAtPanics`.
  - Keyed binding: Typing writes the row: K "typing writes a new slice...". Handler write shows: K "a handler's write to the signal shows in the field". Debounced keyed binding: K "Debounce writes the row once, after the last key; Lazy on change".
  - A row is found by its key: Middle row removed: K "a middle row removed...". Repeated key: K "a repeated key...", R `TestBindAtFirstRowCounts`.
  - A missing key: Row removed while its input remains: K "a row removed under its input", "typing in the input of a key no row has", "a debounced write that finds its row gone is dropped", "the reset of a form...". Server render of a missing key: R `TestBindAtRendersTheRow` (the cases "missing ... key").
  - Field types: Number field: K "an int field takes what parses...", "a float64 field...". Checkbox field: K "a click on a checkbox of a bool field...". String field on a number input: K, R (table case).
  - Server rendering: Value from the row: R `TestBindAtRendersTheRow`, F `TestRowError`. Page rendered again after a failed submission: F `TestSubmittedValuesInBoundInputs`.
  - A keyed write replaces one row: Total follows typing: E `TestFormRowsBoundInputs` (no shard request), K "typing writes a new slice...". Values travel with the next request: E `TestFormRowsBoundInputs` (the request body after "Remove").
  - Keyed binding checked before serving: Misspelt field, Row without a key: G `errors/bindat`. Field name from a variable: R `TestBindAtPanics` ("an unknown field", naming BindAt and the field), G `golden/bindat` (the variable is accepted).
  - Keyed binding in a Go helper: R `TestBindAtRendersTheRow`, `TestBindAtContentRef`; X `TestBindAtFromGoCode` (unrewritten).
  - The marker of a keyed binding: R `TestBindAtMarker`.
  - Keyed bindings the browser cannot apply are skipped: Forged field name: K "keyed binding refused: ..." (25 markers).
  Verified: `scripts/test.sh -count=1` (all packages) and `scripts/e2e.sh -run 'TestFormRowsBoundInputs|TestFormRowsInTheBrowser'` pass; the packages touched pass with `-count=2 -shuffle=on`; no source file above 800 lines; `openspec validate add-keyed-bind --strict` and `openspec validate --all --strict` pass.

## Workflow follow-up

- Archive the change after review.
- When `add-signal-table` lands after this change, its payload decode in `browser/model.js` covers the three-member form: a test there binds a keyed marker whose signal is `[id]`.
