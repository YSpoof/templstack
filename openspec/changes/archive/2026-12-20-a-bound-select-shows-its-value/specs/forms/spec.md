## MODIFIED Requirements

### Requirement: Values written by Field
After a failed submission of the instance `Field` SHALL write what was sent
for the field: `value` with the text sent on a text-like input, `checked`
on a checkbox or radio whose own `value` (`on` without one) was sent under
the field's name. On a `<select>` the first option whose value equals the
text sent SHALL be marked `selected`, none when no option holds it, and a
`<textarea>` that the template leaves empty SHALL get the text sent as its
content, escaped; both also without JavaScript, and a `<textarea>` with
content of the author's keeps it. A password or file input and an element
with its own `value` or `checked` SHALL get none, nor any control of a
sensitive field.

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

## ADDED Requirements

### Requirement: The author's selected in a form's select is its initial state
On an option of a select with `f.Field`, a `selected` the author writes
(plain, `selected?={ … }` or in a conditional attribute) SHALL be the form's
initial state, for instance an edit form's: it SHALL show only while nothing
was sent. Once a failed submission sent something, the sent value SHALL win
and the author's `selected` SHALL be off, so that never two options are
selected, and a second submission sends what the visitor picked. Generation
SHALL NOT refuse it, as it does on a select bound with `Bind`.

#### Scenario: Initial and sent
- **WHEN** a form's select has options `free`, `pro` and `team` whose `selected` is `selected?={ c == initial }` with `initial` `team`, and is rendered first, then after a failed submission that sent `pro`, then one that sent `gold`
- **THEN** the first render marks `team` only, the second marks `pro` only and the third marks none (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `rx/ref` `TestOptionInitialRef`)

#### Scenario: Plain, conditional and in a condition
- **WHEN** a form's select writes `selected`, `selected?={ initial == "pro" }` and `if initial == "pro" { selected }` on its options
- **THEN** generation succeeds and each is written while the select marks nothing (`internal/templgen` `TestGolden` case `boundselect`, template `Form`; `browser` `boundSelect.test.mjs`, "a form's select keeps the author's selected while nothing was sent")
