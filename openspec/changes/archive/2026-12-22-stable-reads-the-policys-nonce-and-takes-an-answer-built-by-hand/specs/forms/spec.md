## MODIFIED Requirements

### Requirement: A control's name is matched against the sensitive list without its row's index
The browser SHALL match a control's name against the form's list of sensitive
fields without the index of its row: `rowless(path)` SHALL give a field path
without a row's index (`Items.3.Pin` is `Items.Pin`) and any other path as it
is, the same as the server's `rowless` for every path of the shared table
`browser/testdata/rowless.json`. The runtime SHALL take an input, a select or a
textarea whose name without its index is in the list as sensitive, in every
row, and `b.formBound` SHALL match the path without its index against the
descriptor's list, so a select or a multiple select of a row's sensitive field
marks nothing and keeps its author's `selected`, on the server and in the
browser alike. A hand-written control named like a row's sensitive field
without an index (`name="Users.Pin"`) SHALL be treated as sensitive by the
browser, while the server knows no such field (`Sensitive("Users.Pin")` is
false).
A submission that sends such a name SHALL be refused with 400 before the
function runs, as a document and in place, and nothing of its value SHALL be in
the answer.

#### Scenario: The shared table
- **WHEN** each path of `browser/testdata/rowless.json` (`Users.0.Pin`, `Order.Users.12.Pin`, `Users.Pin`, `Users.00.Pin`, `Users.1000.Pin`, `Users.-1.Pin`, `Users.0.Pin.`, `users.0.Pin` and the others) is given to the server's and the browser's `rowless`
- **THEN** each gives the table's `rowless` (`internal/render` `TestRowlessFollowsTheSharedTable`; `browser` `form.test.mjs`: `rowless is the shared table's`)

#### Scenario: The controls of every row
- **WHEN** a form's marker lists `Users.Pin` as sensitive and the controls `Users.0.Pin`, `Users.7.Pin`, `Users.Pin` and `Users.0.Name` hold `typed`, and the submission is answered 422 in place
- **THEN** the three `Pin` controls are empty, `Users.0.Name` and the email input keep `typed` (`browser` `form.field.test.mjs`: `a sensitive row field's controls are emptied in every row after a 422 in place`)

#### Scenario: A hand-written name without an index
- **WHEN** a control is named `Users.Pin` and the server is asked whether `Users.Pin` is sensitive
- **THEN** the browser empties the control after a 422 in place as above, and `Sensitive("Users.Pin")` is false (`browser` `form.field.test.mjs`, the control `Users.Pin`; `internal/render` `TestSensitiveRowLeaf`)

#### Scenario: A name without an index is sent
- **WHEN** a form whose rows' `Pin` is written as a password input is sent `Users.Pin=hunter2`, as a document and in place
- **THEN** each answer is `400 bad request` without the value in body or headers, and the function does not run (`ui` `TestRowPasswordSentWithoutIndexIsRefused`)

#### Scenario: A row's single select in a render the browser makes
- **WHEN** a form whose descriptor lists `Users.Pin` renders single selects bound to `Users.0.Pin`, `Users.7.Pin` and `Users.0.Name`, the outcome holding a text for `Users.0.Name` alone
- **THEN** the two `Pin` selects mark nothing and keep the author's `selected`, and the `Name` select shows what was sent (`browser` `boundSelect.test.mjs`: `a sensitive row field's single select marks nothing and keeps the author's selected`)

### Requirement: A control of a sensitive field shows what its author wrote after a 422
After a 422, a control of a sensitive field SHALL show what its author wrote,
never what was sent. The server's page SHALL show a text-like input its `value`
and a textarea its text, a password input nothing, a radio its author's
`checked`, each option of a select its author's `selected`, a checkbox written
with `Field` unchecked, as it writes one on a page that shows an outcome of its
form, and another checkbox its author's `checked`. In place, the runtime SHALL
give each control of a sensitive field (a password input too, whatever its type
is by then) that still holds what was submitted the same state, after a 422 and
after a stay that keeps the values: a text-like input and a textarea their
default value (nothing for a password input whose author wrote none), a radio
its author's `checked`, each option of a select its author's `selected`, any
checkbox its author's `checked`, except that after a 422 a checkbox written with
`Field` and not disabled is unchecked. A hidden input SHALL be emptied, as the
browser keeps no value of it but its live one, where the server's page shows a
value its author wrote. The radios of one name in the form SHALL be one
control: when any of them differs from what was submitted, the whole group is
left; otherwise each gets its author's `checked`. A control whose state a signal
writes (`Bind`, `BindAt`, `BindField`, `BindGroup`: it carries the binding's
attribute) SHALL NOT be given its defaults, which a block's render writes from
the signal: it SHALL be emptied (a text-like input and a textarea without a
value, a checkbox and a radio unchecked, a select with the value `""`, which
shows its option of `""` if it has one), and its signal SHALL follow, so that no
signal bound to a sensitive control, no next render's markup and no page
refresh holds what was sent. A number or range input bound to a number SHALL
show `0` (a range its minimum) and its signal SHALL get that zero, as `f.Values`
holds for the field. A bound radio group SHALL be left with none checked, and
its signal SHALL become `""`: a `change` on a bound radio group with none
checked, which only a script sends, SHALL empty the signal. A control changed
while the request was in flight, or added since, SHALL be left as it is.
`input` and `change` SHALL fire on a control whose state changed and on none
that already showed its author's. A block rendered again afterwards SHALL write
attributes only and leave the restored state.

#### Scenario: The server's page
- **WHEN** a form whose `Text`, `Note`, `Agree`, `Mode`, `Plan` and `Tags` are sensitive and whose `Pass` is written as a password input, and whose fields of a row are all written as password inputs elsewhere, fails on a submission that sends `Text=t&Pass=p&Note=n&Mode=x&Plan=a&Tags=a`, for the fields of the form and, the same, for the fields of `Users.0`
- **THEN** the 422 page shows the text input with `value="mine"`, the password input with `value ""`, the textarea with `author`, the checkbox written with `Field` and `checked` unchecked, the radio `x` unchecked and `y` checked, and the select and the multiple select with `b` selected alone, at the top and in the row (`internal/coherence/blocks` `TestSecretKinds422Page`)

#### Scenario: In place
- **WHEN** the same controls, with what the visitor chose (`typed` in the text input, the password input and the textarea; the checkbox without `Field` unchecked; radio `x`; select `a`; multiple select `a` and not `b`), at the top and in a row, are answered 422 in place, the marker listing each field and each field of `Users` without its index
- **THEN** each shows the text `mine`, `""`, `author`, the checkbox written with `Field` unchecked, the one without it checked, radio `y` alone checked, `b`, and `["b"]`, as the page does (`browser` `form.field.test.mjs`: `a sensitive control shows what its author wrote after a 422 in place, as the server's page does`)

#### Scenario: An answer that changed nothing announces nothing
- **WHEN** a sensitive password input that is empty already and an unchecked checkbox are answered 422 in place, and a password input a show-password toggle made text, holding what was typed, is answered 422 in place
- **THEN** the first two get no `input` or `change`, and the third is empty and gets `input` and `change`, its bound signal following (`browser` `form.field.test.mjs`: `an empty sensitive control is left alone`, `a password input shown as text is emptied after a 422 in place`, `a bound sensitive control's signal is emptied too`)

#### Scenario: A control written during the request
- **WHEN** the visitor or a script writes a sensitive control, and the answer is a 422 in place, or a control is added meanwhile
- **THEN** that control keeps what was written and gets no `input` or `change` (`browser` `form.field.test.mjs`: `a sensitive control written again during a 422 submission keeps what was written`)

#### Scenario: A block rendered again
- **WHEN** a block that renders the form again with no outcome is morphed in after a 422 in place, over a checkbox written with `Field` (author's `checked`) and a select whose author selected `b`, the visitor having chosen `a`
- **THEN** the controls are kept, the checkbox stays unchecked and the select shows `b` (`browser` `form.field.test.mjs`: `a block rendered again after a 422 in place leaves a sensitive control as the server's page shows it`)

#### Scenario: A value the author wrote and the visitor sent
- **WHEN** a sensitive control whose author wrote the `value` `typed`, which the visitor sent unchanged, is answered 422 in place
- **THEN** it keeps `typed`, as the server's page shows it (`browser` `form.field.test.mjs`: `a sensitive control that sent the value its author wrote keeps it`)

#### Scenario: A bound control after a 422
- **WHEN** a password input bound to a signal, a radio group bound to a signal and a select bound to a signal, each in a block whose render writes the signal's state into its attributes and which holds what the visitor chose, are answered 422 in place
- **THEN** the input, the radios and the select are emptied, unchecked and valued `""`, the signals are `""`, the controls are the same elements after the morph, and the next render writes `value`, `checked` and `selected` none (`browser` `form.sensitiveBound.test.mjs`: `a bound sensitive control is emptied after a 422 in place, and the next render writes it empty`)

#### Scenario: A bound control whose attribute holds what was sent
- **WHEN** a bound password input whose `value` attribute holds what was sent is answered 422 in place
- **THEN** the control and its signal are `""` (`browser` `form.field.test.mjs`: `a bound sensitive control whose value attribute holds what was sent is emptied`)

#### Scenario: Every kind of binding
- **WHEN** a sensitive control is bound as a text, password, lazy, debounced, textarea, select, number, range, checkbox or radio input over its signal (a string, an integer, a float or a boolean), or as `BindField` or `BindAt` over a field of a struct or of a keyed row, holds what was sent, and is answered 422 in place
- **THEN** neither the control, nor its signal, nor the next render's attributes, nor the values a refresh carries hold what was sent; a select shows its option of `""`; a number or range input over a number shows `0` and its signal is zero (`browser` `form.sensitiveBound.test.mjs`: its rows `a bound sensitive control holds nothing sent after a 422 in place: …`)

#### Scenario: A radio group picked again in flight
- **WHEN** a radio group of a sensitive field, where the visitor picked `x` and then `z` while the request was in flight, and another where the visitor picked `x` and nothing after, whose author checked `y`, are answered 422 in place
- **THEN** the first group is left with `z` checked, and the second has `y` checked alone (`browser` `form.field.test.mjs`: `a sensitive radio group picked again during the submission keeps the pick; an untouched one gets its author's`)

#### Scenario: A script empties a radio group
- **WHEN** a script unchecks the radios of a bound group and dispatches `input`, then `change`
- **THEN** the signal keeps `s` after `input` and is `""` after `change` (`browser` `runtime.model.script.test.mjs`: `a script unchecks a radio group and dispatches change: its signal is emptied`)

#### Scenario: A hidden input
- **WHEN** hidden inputs of two sensitive fields, one still holding the `value` its author wrote and one a script wrote, and one of another field are answered 422 in place
- **THEN** the two sensitive ones are `""` and the third keeps its value (`browser` `form.field.test.mjs`: `a sensitive hidden input that holds what was sent is emptied after a 422 in place, an author's value too`)
