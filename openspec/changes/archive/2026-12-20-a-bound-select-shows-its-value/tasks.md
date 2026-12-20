# Tasks

## 1. The server marks the option

- [x] 1.1 A bound select marks its first option whose value equals the bound value, none when no option holds it (`rx/ref` `TestOptionValueRefMarksTheFirstMatch`)
- [x] 1.2 An option outside a bound select writes its value alone; an `int` compares by its text (`rx/ref` `TestOptionValueRefOutsideABoundSelect`)
- [x] 1.3 An option without a `value` is compared by its text, stripped and collapsed (`rx/ref` `TestOptionTextRef`)
- [x] 1.4 An option with a constant `value` is compared as written (`rx/ref` `TestOptionSelectedRefIsExact`)
- [x] 1.5 A bound textarea without content gets the bound value, for `Bind`, `BindField` and `BindAt` (`rx/ref` `TestBoundTextRef`)
- [x] 1.6 An option of a block inside a bound select is not marked; a select inside the block marks its own (`rx/ref` `TestOptionValueRefInABlock`)

## 2. The generator

- [x] 2.1 Options inside `if`, `for`, `switch`, `<optgroup>` and a component's children, textareas, keyed rows, a field of a struct and a generic row component are rewritten; unbound and `multiple` selects are left alone (`internal/templgen` `TestGolden` case `boundselect`)
- [x] 2.2 `selected` of the author on a bound select, in every form, and values and contents the generator cannot follow are refused (`internal/templgen` `TestErrors` case `boundselect`)
- [x] 2.3 `OptionValue` is refused on another element and beside `value` or `selected` (`internal/templgen` `TestErrors` case `optionvalue`)
- [x] 2.4 `OptionValue` joins the name-collision list (`internal/templgen` `TestErrors` case `collisionnames`; `rx` `TestExportedNames`)
- [x] 2.5 A reactive `value` of an option outside a block warns (`internal/templgen` `TestWarnings` case `boundselect`)

## 3. The browser

- [x] 3.1 The browser's render marks the same options as the server, byte for byte, with blocks, components, rows and hostile texts (`internal/coherence/blocks` `TestBlocksCoherence`, cases `BoundSelects`; `browser` `boundSelect.test.mjs`)
- [x] 3.2 As the page starts a select that holds none of the value is left alone and the signal stays; later writes go through (`browser` `boundSelect.test.mjs`)

## 4. Forms

- [x] 4.1 After a failed submission a form's select marks the sent option and the textarea shows the sent text, without script (`rx/ref` `TestFormFieldSelectAndTextarea`; `internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `browser` `boundSelect.test.mjs`; `internal/coherence/pages` `TestPagesCoherence`)
- [x] 4.2 The author's `selected` on a form's select shows while nothing was sent and gives way to the option sent (`rx/ref` `TestOptionInitialRef`; `internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `browser` `boundSelect.test.mjs`)

## 5. Docs

- [x] 5.1 `docs/bindings.md` ("A bound select or textarea", with the migration note) and `docs/formfields.md` describe the rule and its limits (no test: documentation)
