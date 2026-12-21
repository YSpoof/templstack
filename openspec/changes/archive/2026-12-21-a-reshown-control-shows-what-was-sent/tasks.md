# Tasks

## 1. A hidden input over a bool

- [x] 1.1 A hidden `f.Field` input over a `bool` without a `value`, with one written only inside a condition, or with `value?={ … }`, fails generation with the message that says to write `value="true"` or `value="false"`; `value="true"` and `value={ expr }` are accepted, and one over a `*bool` goes without (`internal/templgen` `TestErrors`, the case `formfields`, its lines `bad.templ:29:25`, `32:25`, `33:25`, `34:47` and none for lines 30, 31, 35)
- [x] 1.2 A hidden input shows nothing on the first render, the text sent after a failure, the input's value after `ui.Again` (none for a nil pointer), and keeps a `value` of its own; the first render's own submission is the field error `is not yes or no` for a `bool` (`ui` `TestHiddenInputs`)

## 2. A radio group with the author's checked

- [x] 2.1 The author's `checked` is written while nothing was sent for the field, after a failure that sent another radio's value only the radio holding the value is checked, none for a value no radio holds (`rx/ref` `TestCheckedInitialRef`)
- [x] 2.2 The same in a page over a `*bool`, as sent and after `ui.Again` (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)
- [x] 2.3 The browser's block writes the same bytes (`browser/test/boundSelect.test.mjs`: `a form's radio keeps the author's checked while nothing was sent for its field`; `internal/coherence/blocks` `TestFormSelectsCoherence`)
- [x] 2.4 In Chrome the last of two checked radios shows, and after a failure no radio is checked for a value no radio holds, only the one sent otherwise (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtests `values no option holds` and `a later and an earlier option`)

## 3. A checkbox with the author's checked

- [x] 3.1 The author's `checked` is written while the page shows no outcome of the form instance (a first render, another form's failure) and once one is shown the box is checked as sent; one written `disabled` keeps it (`rx/ref` `TestCheckboxInitialRef`)
- [x] 3.2 A bool box, a group over a slice, the other form's failure and `ui.Again` in a page (`internal/templgen/pagetest` `TestMustFormCheckboxes`)
- [x] 3.3 The browser's block writes the same bytes: sent, absent, disabled, the other form, a group and `ui.Again` (`internal/coherence/blocks` `TestFormSelectsCoherence`; `browser/test/boundSelect.test.mjs`: `a form's checkbox keeps the author's checked while the page shows no outcome of its form, or while written disabled`)
- [x] 3.4 A `disabled` inside an `if` and a condition that cannot be evaluated twice fail generation; `disabled` and a variable are accepted (`internal/templgen` `TestErrors`, the case `formcheckbox`)
- [x] 3.5 In Chrome a box the visitor unchecked stays unchecked after a failure on another field, and neither submission sent it (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `a checkbox the visitor unchecked stays unchecked`)

## 4. A multiple select, a row's pointer, a pointer input in a view, a bound textarea

- [x] 4.1 A `<select multiple>` with `f.Field` is not marked and keeps the author's `selected`, and a `*bool` field of a row shows the text sent in a block, nil the placeholder (`internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Tags=b`, `Tags=a&Tags=b`, `Rows.0.Pick=`, `Rows.0.Pick=true`, `Rows.0.Pick=false`)
- [x] 4.2 A universal page that reads a pointer input through `f.Values` fails generation, naming the field and three ways out; `-explain` says the same; the page with `Field` alone generates (`cmd/templstack` `TestPointerFormValuesIsNotUniversal`; `internal/transpile` `TestRejected`)
- [x] 4.3 A bound textarea morphed in place keeps the typed text and never shows the line feed (`browser/test/textareaFeed.test.mjs`; `browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `a block rendered again keeps its textareas' text`)

## 5. An entry is its address's text

- [x] 5.1 A link to the same pairs in another order adds an entry and fetches nothing on a page with followed keys; on a page without a key it is fetched and adds an entry; back and forward fetch nothing, under both drivers (`browser/test/navigate.pairOrder.test.mjs`: the titles beginning `history: with followed keys, ...`, `history: without keys, ...`, and the `api:` ones)
- [x] 5.2 Under the History driver a link whose text is the address on screen replaces the entry, and each entry keeps its own scroll position (`browser/test/navigate.pairOrder.test.mjs`: `history: a link to the address on screen as written is fetched and replaces the entry`, `history: two entries whose pairs differ only in order keep their own scroll positions (followed keys)` and `(no key)`)

## 6. Warnings at a parameter, render keys in a block

- [x] 6.1 A `Set`, a `Bind` and a `BindGroup` of a signal parameter warn once for each render key given to it, each saying `(given at FILE:LINE:COL)`; a chain of components names its entry; a parameter given only `State`s warns nothing (`internal/templgen` `TestRenderKeyParamWarnings`, `TestRenderKeyInline`, `testdata/renderkeys/renderkeys.golden`)
- [x] 6.2 A block that declares a `Query` stops, with the use `a read in a block that stops`; an inline `Query` whose key is no constant fails generation (`internal/templgen` `TestRenderKeyShapes`, the row `declaredInABlock`; `TestRenderKeyInlineKeyConstant`)

## 7. Docs

- [x] 7.1 `docs/formfields.md` and `docs/migrationrecipes.md` say the same as the code: no test, read against the code
