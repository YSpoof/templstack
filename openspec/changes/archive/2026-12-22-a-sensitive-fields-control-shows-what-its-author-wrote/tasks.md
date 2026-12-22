# Tasks

## 1. A row's password field is sensitive in every row

- [x] 1.1 `Sensitive(path)` is true for a sensitive field and for a row's at any valid index (`Users.999.Pin` too), false for a path that names no field or a malformed one, and the outcome's `field` gives none of the true ones back (`internal/render` `TestSensitiveRowLeaf`)
- [x] 1.2 `SensitiveFields`, the descriptor and the marker name a row's field once, without its index (`TestSensitiveRowLeaf`, `TestOutcomeMemberLeavesPasswordsOut`; `ui` `TestRegisteredPasswordsAreSensitive`)
- [x] 1.3 A row's registered password written as text inputs in two rows is in no body, no member `o` and no `f.Values`, after a failure and after `ui.Again`, and the real form's descriptor lists `Users.Pin` (`ui` `TestRegisteredRowPasswordIsSensitive`)
- [x] 1.4 A select, a multiple select and a textarea of a row's sensitive field mark nothing and keep their author's, on the server and in the browser, with no text sent in the page or member `o` (`internal/coherence/blocks` `TestFormRowSecretsCoherence`)

## 2. The browser matches without the row's index

- [x] 2.1 `rowless` of the browser and of the server give the shared table's result for every path (`internal/render` `TestRowlessFollowsTheSharedTable`; `browser` `form.test.mjs`: `rowless is the shared table's`)
- [x] 2.2 A control of `Users.0.Pin`, `Users.7.Pin` and the hand-written `Users.Pin` is emptied after a 422 in place; `Users.0.Name` keeps what was typed (`browser/test/form.field.test.mjs`: `a sensitive row field's controls are emptied in every row after a 422 in place`)
- [x] 2.3 The browser's multiple select of a row's sensitive field keeps its author's `selected` in every row, a field that was not sent marks none (`browser/test/boundSelect.test.mjs`: `a sensitive row field's multiple select keeps the author's selected in every row`)

## 3. A control shows what its author wrote

- [x] 3.1 The server's 422 page shows each kind of control of a sensitive field, at the top and in a row, as its author wrote it (`internal/coherence/blocks` `TestSecretKinds422Page`)
- [x] 3.2 In place, the runtime gives each kind its author's state (`browser/test/form.field.test.mjs`: `a sensitive control shows what its author wrote after a 422 in place, as the server's page does`)
- [x] 3.3 A password input and a sensitive control are empty after a 422 in place, and a sensitive control after a stay that keeps the values (`form.field.test.mjs`: `a sensitive control is emptied after a 422 in place; the others keep what was typed`, `a password input is emptied after a 422 in place without ui.Sensitive`, `a sensitive control is emptied after a stay that keeps the values`)
- [x] 3.4 A password input shown as text, and a bound control's signal, are emptied with `input` and `change`; an empty control and an unchecked checkbox get none (`form.field.test.mjs`: `a password input shown as text is emptied after a 422 in place`, `a bound sensitive control's signal is emptied too`, `an empty sensitive control is left alone`)
- [x] 3.5 A control written during the request, or added since, is left (`form.field.test.mjs`: `a sensitive control written again during a 422 submission keeps what was written`, `a sensitive checkbox checked again during the submission stays checked`, `a sensitive select-multiple chosen again during the submission keeps its options`)
- [x] 3.6 A block rendered again after a 422 in place leaves the restored state (`form.field.test.mjs`: `a block rendered again after a 422 in place leaves a sensitive control as the server's page shows it`)
- [x] 3.7 A checkbox written with `Field` keeps its author's `checked` after a stay and is unchecked after a 422 (`form.field.test.mjs`: `a sensitive checkbox written with Field keeps its author's checked after a stay, unchecked after a 422`)
- [x] 3.8 A control whose author's value the visitor sent unchanged keeps it (`form.field.test.mjs`: `a sensitive control that sent the value its author wrote keeps it`)

## 4. A control a signal writes

- [x] 4.1 A bound password input, radio group and select are emptied, their signals follow, the next render writes them empty (`browser/test/form.sensitiveBound.test.mjs`: `a bound sensitive control is emptied after a 422 in place, and the next render writes it empty`)
- [x] 4.2 A bound control whose `value` attribute holds what was sent is emptied with its signal (`form.field.test.mjs`: `a bound sensitive control whose value attribute holds what was sent is emptied`)
- [x] 4.3 Every kind of binding holds nothing sent after a 422, a number or range input over a number showing `0` (`form.sensitiveBound.test.mjs`: its rows `a bound sensitive control holds nothing sent after a 422 in place: …`)
- [x] 4.4 A radio group changed in flight is left whole, an untouched one gets its author's `checked` (`form.field.test.mjs`: `a sensitive radio group picked again during the submission keeps the pick; an untouched one gets its author's`)
- [x] 4.5 A `change` on a bound radio group with none checked empties its signal (`browser/test/runtime.model.script.test.mjs`: `a script unchecks a radio group and dispatches change: its signal is emptied`)
