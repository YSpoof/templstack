# Tasks

## 1. A select whose sent value no option has

- [x] 1.1 A form's select writes the author's `selected` after the option's own mark, unless an earlier option holds the text sent; a later match is marked too; an option both writes `selected` once (`rx/ref` `TestOptionInitialRef`, rows "an earlier option sent", "the initial option sent", "a later option sent"; `internal/templgen/pagetest` `TestFormSelectMarksTheTextSent`, which fails on an option selected twice)
- [x] 1.2 A text no option holds, an empty text, and the placeholder's own text keep the author's `selected`; a field not sent keeps it (`rx/ref` `TestOptionInitialRef`, row "a text no option holds"; `internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`, `TestFormSelectKeepsTheInitialOfAFieldNotSent`, `TestFormSelectAfterAgain`)
- [x] 1.3 The browser's block writes the same bytes (`browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected unless an earlier option holds the text sent`, `a form's select keeps the author's selected for a field not sent and for a sent text no option holds`, `a form's select over a bool or an int marks the option of the text sent, as sent`; `internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Plan=gold&Tier=x`, `Plan=zz&Late=zz`, `Late=`, `Plan=Choose%E2%80%A6&Late=x`)
- [x] 1.4 Chrome shows the last selected option of a select that is not `multiple`, also after `reset()`, so a value no option holds shows the placeholder (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`)

## 2. A bool that is not yes or no

- [x] 2.1 A `bool` sent as `""`, `1`, `maybe` or `On` is the field error `is not yes or no`, in the input and in a row; the shapes that are still refused stay refused (`internal/render` `TestDecodeForm`, `TestDecodeFormRefused`, `TestDecodeRows`, `TestDecodeRowsRefused`)
- [x] 2.2 The form answers 422, the function does not run, the text sent is shown again, a select keeps the author's placeholder (`ui` `TestFormBoolNotYesNo`)
- [x] 2.3 A text input over a bool shows the text sent, and after `ui.Again` `true` or `false`, in views alike (`internal/render` `TestFieldTextSubmitted`, `TestFieldTextOfAgain`; `internal/coherence/blocks` `TestFormSelectsCoherence`, the case `Yes=maybe&Count=x`)

## 3. A textarea with content of its own

- [x] 3.1 A textarea bound by `Bind`, `BindAt` or `BindField` or with `f.Field`, with content of its own, is written with one line feed first on the server and in the view; an unbound one is untouched (`internal/templgen` `TestGolden`, the cases `boundselect`, `bindat`, `bindfield` and `formfields`; `internal/coherence/blocks` `TestFormSelectsCoherence`, which expects `>\n\nlead</textarea>` and `>\nplain</textarea>`)
- [x] 3.2 In Chrome the content is held whole, a leading line break included, as the server and as the view render it (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `textareas rendered by the server and by the view`)

## 4. Pointer fields

- [x] 4.1 `*bool`, `*int` and `*float64` in an input and in its rows are nil when absent or sent empty, whitespace too for a number; another text follows the base type's rule, a bad one is its field error (`internal/render` `TestDecodePointers`, `TestDecodeRows`)
- [x] 4.2 Other pointer types are refused at start with a message naming what is allowed (`internal/render` `TestFormFields`, `TestRowFields`)
- [x] 4.3 A choice that must be made reaches the function as nil, comes back with the function's error and the placeholder, and a bad text is `is not yes or no` without the function running (`ui` `TestFormChoiceThatMustBeMade`)
- [x] 4.4 After `ui.Again` a nil field shows nothing and the author's `selected` and `checked` stay; a pointer to a value shows it, zero included; the table's texts leave a nil field out (`internal/render` `TestAgainShowsAPointerField`; `internal/templgen/pagetest` `TestMustFormShowsAPointer`; `internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Must=&Plan=pro`, `Must=false`)
- [x] 4.5 A view that reads `f.Values` of an input with a pointer field stops, naming the field (`internal/transpile` `TestRejected`, `testdata/rejected/formvalues.go`)

## 5. Docs

- [x] 5.1 `docs/formfields.md` ("A choice that must be made", the select and textarea rows), `docs/forms.md`, `docs/bindings.md`, `docs/security.md` and `docs/migrationrecipes.md` say the same as the code: no test, read against the code
