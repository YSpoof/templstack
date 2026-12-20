## MODIFIED Requirements

### Requirement: Values written by Field
After a failed submission of the instance `Field` SHALL write what was sent
for the field: `value` with the text sent on a text-like input, `checked`
on a checkbox or radio whose own `value` (`on` without one) was sent under
the field's name. On a `<select>` the first option whose value equals the
text sent for the field, exactly as sent and whatever the field's Go type (a
`bool` field's option holding `true`, `false` or `on` as sent, an `int`'s
text as typed), SHALL be marked `selected`, none when no option holds it; the
author's own `selected` on an option gives way only when a text was sent FOR
THAT FIELD: a field absent from the submission (a select left on a disabled
placeholder, which the browser leaves out of the form's data) SHALL keep the
author's option, a field present and matching marks that option with the
author's off, and a field present with no matching option marks none, the
author's off too. A `<select multiple>` with `f.Field` SHALL be unchanged: it
keeps the author's `selected`. A `<textarea>` that the template leaves empty
SHALL get the text sent as its content, escaped, written with one more line
feed in front when the text starts with a line break (HTML drops the first),
alike on the server and in the browser; both also without JavaScript, and a
`<textarea>` with content of the author's keeps it. A password or file input
and an element with its own `value` or `checked` SHALL get none, nor any
control of a sensitive field.

#### Scenario: Text kept
- **WHEN** a submission with `Name=Ann&Address.City=` fails
- **THEN** the `Name` input has `value="Ann"` and the `Address.City` input has no `value`

#### Scenario: Zero and a number that does not parse
- **WHEN** a submission with `Age=0`, then one with `Age=abc`, fails
- **THEN** the `Age` input has `value="0"`, then `value="abc"` beside `is not a whole number`

#### Scenario: Checkbox and radio
- **WHEN** a submission with `Terms=on&Plan=pro` fails, `Terms` a bool and `Plan` a string
- **THEN** the `Terms` checkbox and the radio with `value="pro"` are `checked`, the radio with `value="free"` is not

#### Scenario: No radio chosen
- **WHEN** a submission that sends no `Level`, an `int` with a radio `value="0"`, fails
- **THEN** no radio of `Level` is `checked`

#### Scenario: Password without Sensitive
- **WHEN** a submission of `Email=ann&Password=hunter2` to a form without `ui.Sensitive` fails on `Email`
- **THEN** the `<input type="password">` written with `Field` has no `value` and the page holds no `hunter2`

#### Scenario: Row and instance
- **WHEN** a submission of instance `7` with `Items.0.Qty=3` fails
- **THEN** `rf.Field(rf.Name("Items", 0, "Qty"))` of `rf := f.At("7")` writes `value="3"`, and the instance `8` writes none

#### Scenario: Select and text area
- **WHEN** a submission with `Plan=pro&Note=a < b` fails, and the page has a select with `f.Field("Plan")` and an empty text area with `f.Field("Note")`, loaded without JavaScript
- **THEN** the option `pro` is `selected` and the text area holds `a &lt; b` (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `rx/ref` `TestFormFieldSelectAndTextarea`; `browser` `boundSelect.test.mjs`, "a form's select shows the first text a failed submission sent")

#### Scenario: A text no option holds
- **WHEN** a submission with `Plan=gold` fails and no option holds `gold`
- **THEN** no option is marked (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `internal/coherence/pages` `TestPagesCoherence`, the path `POST /forms?_form=pages.profile Name=&Role=gold`)

#### Scenario: No submission
- **WHEN** the page renders with no failed submission
- **THEN** the select marks no option on its own and the text area stays empty (`rx/ref` `TestFormFieldSelectAndTextarea`)

#### Scenario: A select over a bool or an int
- **WHEN** a failed submission sends `Yes=false&Count=2&Plan=pro&Tier=gold`, then `Yes=on&Count=1&Plan=free&Tier=gold`, to a form whose `Yes` is a `bool` with options `true`, `false` and `on`, `Count` an `int` with options `1` and `2`
- **THEN** the options marked are `false`, `2`, `pro`, `gold`, then `on`, `1`, `free`, `gold`, and on the first render `true`, none, `Choose…` and `gold`, the author's (`internal/templgen/pagetest` `TestFormSelectMarksTheTextSent`; `browser/test/boundSelect.test.mjs`: `a form's select over a bool or an int marks the option of the text sent, as sent`)

#### Scenario: A field the submission did not send
- **WHEN** a failed submission sends `Yes=true&Count=1&Tier=gold` and no `Plan`, whose select begins with a disabled placeholder the author marked `selected`
- **THEN** the placeholder `Choose…` stays selected, the other selects mark `true`, `1` and `gold` (`internal/templgen/pagetest` `TestFormSelectKeepsTheInitialOfAFieldNotSent`; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected for a field not sent; a sent text no option holds marks none`)

#### Scenario: A field sent empty or with a text no option holds
- **WHEN** a failed submission sends `Yes=false&Count=2&Plan=&Tier=` and another `Plan=gold&Tier=x`
- **THEN** the first marks `false`, `2`, no option of `Plan`, whose options hold no empty text, and the option of the empty value of `Tier`, the author's `gold` off; the second marks none of `Plan`, `Tier` and `Count`, and `Yes`, not sent, keeps the author's `true` (`internal/templgen/pagetest` `TestFormSelectKeepsTheInitialOfAFieldNotSent`; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected for a field not sent; a sent text no option holds marks none`)

#### Scenario: A text area that starts with a line break
- **WHEN** a failed submission sends `Note=%0Afoo`, `Note=%0D%0Afoo` and `Note=%0A%0A` to a form with an empty text area with `f.Field("Note")`, rendered by the server and by a block in the browser
- **THEN** the text area holds the note with one more line feed in front, and the browser's markup equals the server's (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A block in the browser
- **WHEN** a block with selects of a `bool`, an `int`, a placeholder and an empty-valued option, and a text area, all with `f.Field`, is rendered on the server and in the browser for no submission, for failed submissions that send `Yes=false&Count=2&Plan=pro&Tier=gold`, `Yes=on&Count=1&Plan=free&Tier=`, `Yes=true&Tier=`, `Yes=true&Plan=gold&Tier=x`, `Plan=gold&Tier=x`, and after `ui.Again` for `Yes=false&Count=2&Tier=` and `Plan=pro&Note=%0Afoo`
- **THEN** the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormSelectsCoherence`)

### Requirement: Values written by Field after Again
When `ui.Again` replaced the input, `Field` SHALL write the input's value
instead: `value` with a string as it is or a number in its shortest form,
`checked` when the option's value decodes to the field's value, or to one of a
slice's, and on a `<select>` the first option whose value equals the value as
`Format` writes it (a `bool` field's `true` or `false`). The zero value SHALL
show only for a field the submission SENT (`0`, `false`: the visitor's "No"
stays chosen, in a text input too); for a field it did not send the zero value
shows nothing: no `value`, no `checked`, and a select keeps the author's
`selected`. A field not sent whose value is not zero shows its value.

#### Scenario: Row added
- **WHEN** the function returns `ui.Again(in)` with `in.Items[2].Qty` 4
- **THEN** the input of `Items.2.Qty` has `value="4"`

#### Scenario: A field sent at its zero value
- **WHEN** a submission sends `Yes=false&Count=0` and the function returns `ui.Again(in)`, a form whose page writes a select of `Yes` whose author selects `true`, and a text input of `Count`
- **THEN** the select marks `false` and the input writes `value="0"`; a submission that sends `Count=2` alone keeps the author's `true` and writes `value="2"` (`ui` `TestAgainShowsTheFieldsSent`)

#### Scenario: The zero value of a field not sent
- **WHEN** the input after `Again` holds `Yes` false, `Count` 0, `Plan` `pro` and `Other` 0, and the submission sent `Yes`, `Count` and `Plan`
- **THEN** `Yes` shows `false`, `Count` `0` and `Plan` `pro`, a checkbox or radio of the sent zero is checked, and `Other` shows nothing and has nothing checked, text input included (`internal/render` `TestAgainShowsAFieldSentAtItsZeroValue`)

#### Scenario: Selects after Again
- **WHEN** after `ui.Again` a submission that sent `Yes=false&Count=2&Tier=` is shown, then one that sent `Plan=pro` alone
- **THEN** the first marks `false`, `2`, the author's `Choose…` and the empty option, and the second `true` (the author's), none for `Count`, `pro` and `gold` (`internal/templgen/pagetest` `TestFormSelectAfterAgain`)

### Requirement: The outcome of a failed submission in the page's table
While the browser renders views, the page of a failed submission SHALL carry
member `o`, `[NAME, KEY, TEXTS, INPUT]`: the texts sent for the fields the
form declares (a field or row that is not declared, and a row beyond the ones
the input holds, left out), as the controls show them, and the input with the
sensitive fields blank; a stored file field and a file field SHALL be in
neither: the input SHALL travel without them, as every struct does
(`typed-values`), with its other fields. After `ui.Again` the texts SHALL be the input's values as `Format`
writes them, the zero value too for a field the submission sent and none for a
zero value of a field it did not send. The sensitive fields' values SHALL appear nowhere in the page.
Under the default setting no page SHALL carry `o`.

#### Scenario: A failed submission
- **WHEN** `f` fails with `Title` `t<`, `Password` `hunter2`, `Count` `3x`, `Agree`, `Tags` and an item
- **THEN** the table holds the texts of `Title`, `Count`, `Agree`, `Tags` and `Items.0.Name`, the input with `Password` `""`, the reader reads it back, and `hunter2` appears nowhere; with the default, nothing

#### Scenario: Again
- **WHEN** the outcome has no texts, as after `ui.Again`, and the submission sent `Yes`, `Count` and `Plan` but not `Other`
- **THEN** the texts are the input's values formatted: `false`, `0` and `pro`, none for `Other` (`internal/render` `TestAgainShowsAFieldSentAtItsZeroValue`; `internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A stored file
- **WHEN** the form has a stored file field and a file field, and fails with `Title` `t`
- **THEN** the texts and the input hold `Title` alone, the reference and the file name are in no text, and the input is not `null`: `"o":[["f","",{"Title":["t"]},{"Title":"t"}]]` (`internal/render` `TestOutcomeMemberLeavesStoredOut`; `browser/testdata/signaltable.json`, `failed submission of a form with a stored file field: the input without it`)

#### Scenario: A 422 page
- **WHEN** a sign-in form fails with the email `a@b` and the password `hunter2`, with the default and with views on
- **THEN** the first page holds no `"o":`; the second holds `"o":[["uiFormField.signIn","",{"Email":["a@b"]},{"Email":"a@b","Password":"","Again":false}]]` and no `hunter2`

### Requirement: The author's selected in a form's select is its initial state
On an option of a select with `f.Field`, a `selected` the author writes
(plain, `selected?={ … }` or in a conditional attribute) SHALL be the form's
initial state, for instance an edit form's, or a disabled placeholder's: it
SHALL show while nothing was sent FOR THE SELECT'S FIELD, also after a failed
submission that did not send the field (a disabled placeholder is left out of
the form's data). Once a failed submission sent a text for the field, the text
sent SHALL win, exactly as sent whatever the field's type, and the author's
`selected` SHALL be off, so that never two options are selected, and a second
submission sends what the visitor picked; a text no option holds SHALL mark
none, the author's off too. After `ui.Again` a field the submission sent
counts as sent with its value, the zero value too, and a field it did not send
keeps the author's. Generation SHALL NOT refuse it, as it does on a select
bound with `Bind`. One limit stands: options a block inside the select renders
(an `if` or a `for` over state there) are not marked, so after a failed
submission they show the author's initial option, not the one sent; the whole
select goes inside the block, or the options outside one (`docs/bindings.md`,
`docs/formfields.md`).

#### Scenario: Initial and sent
- **WHEN** a form's select has options `free`, `pro` and `team` whose `selected` is `selected?={ c == initial }` with `initial` `team`, and is rendered first, then after a failed submission that sent `pro`, then one that sent `gold`
- **THEN** the first render marks `team` only, the second marks `pro` only and the third marks none (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `rx/ref` `TestOptionInitialRef`)

#### Scenario: Plain, conditional and in a condition
- **WHEN** a form's select writes `selected`, `selected?={ initial == "pro" }` and `if initial == "pro" { selected }` on its options
- **THEN** generation succeeds and each is written while the select marks nothing (`internal/templgen` `TestGolden` case `boundselect`, template `Form`; `browser` `boundSelect.test.mjs`, "a form's select keeps the author's selected while nothing was sent")

#### Scenario: A placeholder after a failure on another field
- **WHEN** a form's select begins with `<option disabled selected>Choose…</option>`, and a failed submission sends the other fields and not this one
- **THEN** the placeholder stays selected, as on the first render, and sending `Plan=pro` marks `pro` only (`internal/templgen/pagetest` `TestFormSelectKeepsTheInitialOfAFieldNotSent`, `TestFormSelectMarksTheTextSent`; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected for a field not sent; a sent text no option holds marks none`; `ui` `TestAgainShowsTheFieldsSent`)

## ADDED Requirements

### Requirement: A password field is written as no other control that shows what was sent
A field path written by `Field` both as a password input and as a control that
shows what was sent (a text-like or hidden input, a checkbox or radio, a
select, a textarea), in either order, in one render of a page that shows a
failed submission, SHALL panic with a message naming the form and the field:
`ui: form "NAME": Field: "PATH" is written as a password input and as a control
that shows what was sent, which would show the password: write a password field
as password inputs only`. A row's field SHALL count in any row (`Items.0.Qty`
and `Items.1.Qty` are one field), and a path written as a password input twice,
or another path beside it, SHALL NOT panic.

#### Scenario: Either order
- **WHEN** `Plan` is written as a text area, a select, a text input, a hidden input or a checkbox and then as a password input, as a password input and then as a text area or a text input, and `Items.0.Qty` as a text input and `Items.1.Qty` as a password input, in a render of a failed submission
- **THEN** each pair panics with the message above for the second path written (`rx/ref` `TestFormFieldRefusesAPasswordWrittenTwice`)

#### Scenario: Not twice
- **WHEN** a field is written as a password input twice, and another field as a text input
- **THEN** nothing panics (`rx/ref` `TestFormFieldRefusesAPasswordWrittenTwice`)
