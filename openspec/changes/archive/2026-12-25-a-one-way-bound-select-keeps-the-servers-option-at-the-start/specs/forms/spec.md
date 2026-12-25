## MODIFIED Requirements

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
shows its option of `""` if it has one, else, a single one, what the server's
page shows for a value no option holds (`client-reactivity`, "Initial content
of text areas and selects"), its signal `""`), and its signal SHALL follow, so that no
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

The runtime SHALL write an unbound control's live state only where it differs
from its author's, so that a control that already showed it follows a later
answer's default, except that it SHALL always write the value of an unbound
number, date, time, month, week or datetime-local input, and of any input the
browser reports as holding text its type does not take (`validity.badInput`),
so that no text the visitor typed stays on screen where the control's value
does not tell of it. The radio button or the single select's option that an
unbound control shows once it was given back SHALL NOT count as the visitor's
choice: a later answer or block render that marks another member SHALL move
the group or the select to it, until the visitor chooses again.

A control that was written keeps what it was given against a later default: a
text-like input, a textarea, a checkbox or a `multiple` select that had to be
changed (but a hidden input, whose value is its attribute and which so follows
a later answer's), and, changed or not, an input whose value is always written
and a `range` or `color` input without a `value`. Two single selects may not
follow a later mark: one with a `size` above 1 that went back to no option can
stay empty when the mark lands on the option the visitor had chosen, and one
whose `value` a signal writes one way keeps the option it was given.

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

#### Scenario: A choice given back follows a later mark
- **WHEN** a form in a shard holds a sensitive select and radio group, their
  author marking a member or none, untouched or changed by the visitor, the
  form is answered 422 in place or with a stay that keeps the values, and
  later answers of the shard move the mark, set one where none was or take it
  off, and back
- **THEN** each shows the member each answer marks, and without a mark the
  select its first enabled option and the group none (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`; `browser`
  `form.field.test.mjs`: `a sensitive select and radio group, changed, follow
  a later mark after …, until the visitor chooses` and its `untouched` rows)

#### Scenario: Chosen again after it was given back
- **WHEN** after the control was given back the visitor chooses another
  option, or clicks the radio button that shows already, and later answers
  mark others
- **THEN** the visitor's choice stays (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`, rows `SelectChosenAfter` and
  `RadioChosenAfter`; `browser` `form.field.test.mjs`, the same rows as above)

#### Scenario: An untouched control follows a later default
- **WHEN** a sensitive text input, textarea, checkbox and `multiple` select
  that the visitor never changed are answered 422 in place or with a stay that
  keeps the values, and a later answer changes their defaults
- **THEN** each shows the new default (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`; `browser`
  `form.field.test.mjs`: `a sensitive control that shows its author's is not
  written after …: it shows a later default`)

#### Scenario: A changed control keeps what it was given back
- **WHEN** the visitor had typed into a sensitive text input and textarea,
  checked a checkbox and chosen in a `multiple` select, the form is answered
  the same way, and a later answer changes their defaults
- **THEN** each keeps what it was given back (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`, rows `TextTyped`,
  `AreaTyped`, `BoxChanged`, `MultiChanged`)

#### Scenario: Nothing entered stays on screen
- **WHEN** a sensitive password input holds typed text, a number input
  `4111-22`, date, time, month, week and datetime-local inputs are half
  filled, and a text input holds text an input method is still composing, and
  the form is answered 422 in place or with a stay that keeps the values
- **THEN** each control shows on screen what it showed as the page loaded
  (`browser/e2e` `TestSensitiveChoiceGivenBackIsNotTheVisitors`)

#### Scenario: Written where the value may hide text
- **WHEN** sensitive number, date, time, month, week and datetime-local
  inputs, one whose type is written `NUMBER`, an email input the browser
  cannot take and a text input, all holding their author's value, are answered
  422 in place or with a stay that keeps the values
- **THEN** the value of each but the text input is written (`browser`
  `form.field.test.mjs`: `a sensitive control that may show text its value
  hides is written after …, though its value is its author's`)

#### Scenario: A bound select without an option of the empty text
- **WHEN** bound selects of a sensitive field, the signal's option marked by the server or one chosen by the visitor, with and without a disabled first option and an option of `""`, are answered 422 in place
- **THEN** each shows its option of `""` where it has one and else its first enabled option, never the one it was rendered with for that, and each signal is `""` (`browser/e2e` `TestBoundRowsSensitiveSelectShowsItsDefaultInTheBrowser`, rows `Marked`, `MarkedChosen`, `Placeholder`, `Empty`, `EmptyDisabled`, `EmptyChosen`)
