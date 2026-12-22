# Tasks

## 1. What a multiple select shows

- [x] 1.1 Each option among the texts sent is selected, none for a field not sent, a text no option holds or another form's failure keeps the author's while no outcome of its form shows (`internal/templgen/pagetest` `TestFormMultipleSelectMarksEveryTextSent`)
- [x] 1.2 A document submission that fails comes back with exactly the options sent selected (`ui` `TestFormMultipleSelectShowsWhatWasSent`)
- [x] 1.3 A value, a collapsed text, a duplicate and the empty value are compared as the single select's, and the browser's block equals the server's (`internal/coherence/blocks` `TestFormMultiplesCoherence`, `TestFormSelectsCoherence`)
- [x] 1.4 After `ui.Again` a slice's values show whether or not it was sent (`internal/templgen/pagetest` `TestFormMultipleSelectMarksEveryTextSent`, `TestFormMixedSelects`; `internal/coherence/blocks` `TestFormMultiplesCoherence`)
- [x] 1.5 A sensitive field marks nothing and keeps the author's `selected` (`internal/coherence/blocks` `TestFormMultiplesCoherence`)
- [x] 1.6 A select whose `multiple` a condition writes is not marked (`internal/coherence/blocks` `TestFormMultiplesCoherence`)
- [x] 1.7 An option a component makes is marked and the `selected` written in the component stays, in a multiple and in a single select (`internal/coherence/blocks` `TestFormMultiplesCoherence`)
- [x] 1.8 A single select before or after a multiple one marks the first match only (`internal/templgen/pagetest` `TestFormMixedSelects`; `internal/render` `TestChooseInAMultipleSelect`)

## 2. Disabled

- [x] 2.1 A disabled option and a select written `disabled?={ locked }` keep the author's `selected` beside the options sent (`internal/templgen/pagetest` `TestFormMixedSelects`)
- [x] 2.2 A select written `disabled` or `disabled?={ !s.Editable }` is the same in the browser (`internal/coherence/blocks` `TestFormMultiplesCoherence`)
- [x] 2.3 The render's state: marking, matching and the author's `selected` giving way (`internal/render` `TestChooseInAMultipleSelect`)
- [x] 2.4 The browser's builder: `openMultiple`, `chosen`, `multipleInitial` (`browser/test/boundSelect.test.mjs`: `a form's multiple select marks every option sent; its author's selected holds while the page shows no outcome`, `a disabled form's multiple select, or a disabled option, keeps its author's selected beside the options sent`)
- [x] 2.5 An option both sent and kept as its author's writes `selected` once (`internal/coherence/blocks` `TestFormMultiplesCoherence`; `internal/templgen/pagetest` `TestFormMixedSelects`)
- [x] 2.6 A block that holds a form's multiple select carries the form's descriptor, so a sensitive field is known in the browser when the form's attributes stand outside the block (`internal/coherence/blocks` `TestFormSecretsCoherence`)

## 3. Generation

- [x] 3.1 The `disabled` of the select and of an option with `selected` is read by the checkbox's rule, with the shared texts, and nowhere else (`internal/templgen` `TestErrors` cases `formmultiple`, `formcheckbox`)
- [x] 3.2 An option of a select with a binding or a form's Field is refused with the reworded texts, a `value` of the wrong type with the way out, in a multiple select too (`internal/templgen` `TestErrors` cases `formmultiple`, `boundselect`)
- [x] 3.3 The warning of a reactive `value` says `a select with a binding or a form's Field` (`internal/templgen` `TestWarnings` case `boundselect`)
- [x] 3.4 A multiple select with a binding, and a template without a multiple form select, generate as before (`internal/templgen` `TestGolden` case `boundselect`)

## 4. Docs

- [x] 4.1 `docs/formfields.md` ("Writing a control"), `docs/forms.md` and `docs/bindings.md` say the same: no test, read against the code
