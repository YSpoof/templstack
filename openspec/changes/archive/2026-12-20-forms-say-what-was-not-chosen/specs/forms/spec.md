## MODIFIED Requirements

### Requirement: Malformed submissions are refused
A name that is no field path, a scalar or row field given twice, `_shards` or
`_resources` given twice, invalid UTF-8 in a name or a value, a name over 256
bytes, text for a file field, row indexes with a gap or out of range, or a
malformed body SHALL be answered 400 before the function runs. A value of a
declared scalar field that does not parse SHALL NOT be one of these: it is a
field error ("A bool that is not yes or no is a field error").

#### Scenario: Unknown field
- **WHEN** the body holds `Emial=a`
- **THEN** the answer is 400 and the function does not run (`internal/render` `TestDecodeFormRefused`)

#### Scenario: Scalar twice
- **WHEN** the body holds `Email=a&Email=b`
- **THEN** the answer is 400 and the function does not run (`internal/render` `TestDecodeFormRefused`)

#### Scenario: A row's field twice, a value that is not UTF-8, a gap in the rows
- **WHEN** the body holds `Items.0.Quantity=1&Items.0.Quantity=2`, `Items.0.Description=%ff`, or row indexes that skip one
- **THEN** each is refused and the function does not run (`internal/render` `TestDecodeRowsRefused`)

#### Scenario: A bool value that is no bool is not refused
- **WHEN** the body holds `Terms=yes` or `Terms=On`
- **THEN** the form is not answered 400: `Terms` is a field error (`internal/render` `TestDecodeForm`; `TestDecodeFormRefused` no longer holds `Terms=yes` or `Terms=On`)

### Requirement: Fields map to the input struct
A field's name in the body SHALL be the exported Go field name; a field of a
nested struct SHALL be named `Outer.Inner`, a field of a row `Items.0.Inner`.
A slice of `string`, `int` or `float64` SHALL take every value of its name in
order. Field types SHALL be `string`, `int`, `float64`, `bool`, named types
of those, `*bool`, `*int` and `*float64` ("A choice that must be made"), such
slices, the file fields of `form-uploads`, slices of structs (rows), and nested
structs of these, at most 8 levels deep. A row's fields SHALL be scalars,
named scalars and those pointers only.

#### Scenario: Nested and repeated
- **WHEN** the body is `Address.City=Lisbon&Tags=a&Tags=b`
- **THEN** the function receives `Address.City` `Lisbon` and `Tags` `[a b]` (`internal/render` `TestDecodeForm`)

#### Scenario: Rows
- **WHEN** the body is `Items.0.Description=Pump&Items.0.Quantity=2&Items.1.Description=Hose`
- **THEN** the function receives `Items` with two rows, `Pump` with quantity 2 and `Hose` with quantity 0 (`internal/render` `TestDecodeRows`)

#### Scenario: Pointer fields in an input and in a row
- **WHEN** the input has `*bool`, `*int` and `*float64` fields, and a row has the same
- **THEN** `FormFields` accepts them, with no message (`internal/render` `TestFormFields`, `TestRowFields`)

### Requirement: Values written by Field
After a failed submission of the instance `Field` SHALL write what was sent
for the field: `value` with the text sent on a text-like input, a number or a
`bool` that did not parse included, `checked` on a checkbox or radio whose own
`value` (`on` without one) was sent under the field's name. On a `<select>`
the first option whose value equals the text sent for the field, exactly as
sent and whatever the field's Go type (a `bool` field's option holding `true`,
`false` or `on` as sent, an `int`'s text as typed), SHALL be marked
`selected`, in one pass over the options: the `selected` the author writes on
an option SHALL be written unless an EARLIER option of the same select holds
the text sent for that field, and a LATER option that holds it SHALL be marked
too (a select that is not `multiple` shows its last selected option, also
after `form.reset()`). A field absent from the submission (a select left on a
disabled placeholder, which the browser leaves out of the form's data), one
sent with a text no option holds (a record deleted meanwhile, a forged id)
SHALL keep the author's `selected`, so the placeholder or stored value stays and the browser never
shows the first enabled option. An option both marked and written `selected`
by the author SHALL write `selected` once, after its own mark. Server and view
SHALL write the same bytes. A `<select multiple>` with `f.Field` SHALL mark
nothing and keep the author's `selected`. A `<textarea>` that the template
leaves empty SHALL get the text sent as its content, escaped, written with
one more line feed in front when the text starts with a line break (HTML drops
the first), alike on the server and in the browser; both also without
JavaScript. A `<textarea>` with `f.Field` and content of the author's SHALL
keep it, written with one line feed in front, so that a line break the content
starts with survives; an unbound `<textarea>` SHALL be untouched. A password or
file input and an element with its own `value` or `checked` SHALL get none,
nor any control of a sensitive field.

#### Scenario: Text kept
- **WHEN** a submission with `Name=Ann&Address.City=` fails
- **THEN** the `Name` input has `value="Ann"` and the `Address.City` input has no `value`

#### Scenario: Zero and a number that does not parse
- **WHEN** a submission with `Age=0`, then one with `Age=abc`, fails
- **THEN** the `Age` input has `value="0"`, then `value="abc"` beside `is not a whole number`

#### Scenario: A text input over a bool
- **WHEN** a submission with `Terms=maybe` fails, `Terms` a `bool`
- **THEN** the text input of `Terms` has `value="maybe"` beside `is not yes or no` (`internal/render` `TestFieldTextSubmitted`; `ui` `TestFormBoolNotYesNo`)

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
- **WHEN** a submission with `Plan=gold` fails and no option holds `gold`, the select's author marking `team` `selected`
- **THEN** `team` stays the only option marked, the author's (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `rx/ref` `TestOptionInitialRef`, row "a text no option holds"; `internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Plan=gold&Tier=x`, `Plan=zz&Late=zz`)

#### Scenario: No submission
- **WHEN** the page renders with no failed submission
- **THEN** the select marks no option on its own, the author's `selected` stays, and the text area stays empty (`rx/ref` `TestFormFieldSelectAndTextarea`)

#### Scenario: A select over a bool or an int
- **WHEN** a failed submission sends `Yes=false&Count=2&Plan=pro&Tier=gold`, then `Yes=on&Count=1&Plan=free&Tier=gold`, to a form whose `Yes` is a `bool` with options `true` (the author's `selected`), `false` and `on`, `Count` an `int` with options `1` and `2`, `Plan` with a disabled `Choose…` the author selects
- **THEN** the options marked are `true` and `false`, `2`, `Choose…` and `pro`, `gold`, then `true` and `on`, `1`, `Choose…` and `free`, `gold`, so the browser shows the last, `false`, `2`, `pro`, then `on`, `1`, `free`; on the first render `true`, none, `Choose…` and `gold`, the author's, and no option is written `selected` twice (`internal/templgen/pagetest` `TestFormSelectMarksTheTextSent`; `browser/test/boundSelect.test.mjs`: `a form's select over a bool or an int marks the option of the text sent, as sent`)

#### Scenario: A field the submission did not send
- **WHEN** a failed submission sends `Yes=true&Count=1&Tier=gold` and no `Plan`, whose select begins with a disabled placeholder the author marked `selected`
- **THEN** the placeholder `Choose…` stays selected, the other selects mark `true`, `1` and `gold` (`internal/templgen/pagetest` `TestFormSelectKeepsTheInitialOfAFieldNotSent`; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected for a field not sent and for a sent text no option holds`)

#### Scenario: A field sent empty or with a text no option holds
- **WHEN** a failed submission sends `Yes=false&Count=2&Plan=&Tier=`, another `Plan=gold&Tier=x`, and another `Plan=Choose%E2%80%A6`
- **THEN** the first marks `true` and `false`, `2`, the placeholder `Choose…` (whose options hold no empty text) and the option of the empty value of `Tier`, the author's `gold` marked no more; the second marks `true`, no option of `Count`, `Choose…` and `gold`, the author's; the third marks `true`, `Choose…` once and `gold` (`internal/templgen/pagetest` `TestFormSelectKeepsTheInitialOfAFieldNotSent`; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected for a field not sent and for a sent text no option holds`)

#### Scenario: Earlier, the author's own and later options
- **WHEN** a select has options `pro`, `free` (the author's `selected`) and `team`, and a failed submission sends `Plan=pro`, `Plan=free` and `Plan=team`
- **THEN** the options written `selected` are `pro` alone (the author's `free` comes after an earlier option that holds the text), `free` once, and `free` and `team` (the browser showing `team`), as `OptionSelectedRef` marks and `OptionInitialRef` follows it (`rx/ref` `TestOptionInitialRef`, rows "an earlier option sent", "the initial option sent", "a later option sent"; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected unless an earlier option holds the text sent`)

#### Scenario: A placeholder that comes last
- **WHEN** a select begins with an enabled option `x` and ends with the author's disabled placeholder `Choose one`, and a failed submission sends `Late=x`, `Late=zz` and `Late=`
- **THEN** the server and the browser's block write the same markup each time (`internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Plan=Choose%E2%80%A6&Late=x`, `Plan=zz&Late=zz`, `Late=`)

#### Scenario: A select that is not multiple shows the last selected option
- **WHEN** a document's select is not `multiple` and has a disabled placeholder selected first and a later option selected, and a form submission on `/choose` sends a value no option holds in two selects, or a value that an option after the first select's placeholder holds, and one that an option before the second select's placeholder, written last, holds
- **THEN** Chrome shows the placeholder of each for the value no option holds, the later option of the first select, and the earlier option of the second, whose placeholder is not marked, also after `form.reset()` (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`)

#### Scenario: A text area that starts with a line break
- **WHEN** a failed submission sends `Note=%0Afoo`, `Note=%0D%0Afoo` and `Note=%0A%0A` to a form with an empty text area with `f.Field("Note")`, rendered by the server and by a block in the browser
- **THEN** the text area holds the note with one more line feed in front, and the browser's markup equals the server's (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A text area with content of its own
- **WHEN** a page writes `<textarea { f.Field("Note")... }>{ "\nlead" }</textarea>` and `<textarea { f.Field("Note")... }>plain</textarea>`, rendered by the server and by a block in the browser, with and without a failed submission
- **THEN** the markup holds `>\n\nlead</textarea>` and `>\nplain</textarea>`, and the browser's equals the server's; a textarea written without `Field` or `Bind` gets no line feed (`internal/coherence/blocks` `TestFormSelectsCoherence`; `internal/templgen` `TestGolden`, the cases `boundselect` and `formfields`)

#### Scenario: A text area's value in Chrome
- **WHEN** the page `/choose` has a `f.Field` textarea whose content starts with a line break and another without, and is rendered by the server and by the page's view
- **THEN** `.value` of each is the content, whole, the leading line break included (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `textareas rendered by the server and by the view`)

#### Scenario: A block in the browser
- **WHEN** a block with selects of a `bool`, an `int`, a placeholder, an empty-valued option, a placeholder that comes last and a `*bool`, and text areas, all with `f.Field`, is rendered on the server and in the browser for no submission, for failed submissions that send `Yes=false&Count=2&Plan=pro&Tier=gold`, `Yes=on&Count=1&Plan=free&Tier=`, `Yes=true&Tier=`, `Yes=true&Plan=gold&Tier=x`, `Plan=gold&Tier=x`, `Yes=maybe&Count=x`, `Must=`, `Must=true`, `Must=false`, `Must=maybe`, and after `ui.Again` for `Yes=false&Count=2&Tier=`, `Plan=pro&Note=%0Afoo`, `Must=&Plan=pro` and `Must=false`
- **THEN** the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormSelectsCoherence`)

### Requirement: Values written by Field after Again
When `ui.Again` replaced the input, `Field` SHALL write the input's value
instead: `value` with a string as it is or a number or a `bool` in its shortest
form (`true`, `false`), `checked` when the option's value decodes to the field's
value, or to one of a slice's, and on a `<select>` the first option whose value
equals the value as `Format` writes it (a `bool` field's `true` or `false`),
under the rule of "Values written by Field" for the author's `selected`. The
zero value SHALL show only for a field the submission SENT (`0`, `false`: the
visitor's "No" stays chosen, in a text input too); for a field it did not send
the zero value shows nothing: no `value`, no `checked`, and a select keeps the
author's `selected`. A field not sent whose value is not zero shows its value.
A pointer field SHALL show nothing while it is nil, also when the submission
sent it: no `value`, no `checked`, no option marked, so the author's
`selected` and `checked` stay; a pointer to a value SHALL show that value as
its type writes it, the zero value too (`false`, `0`).

#### Scenario: Row added
- **WHEN** the function returns `ui.Again(in)` with `in.Items[2].Qty` 4
- **THEN** the input of `Items.2.Qty` has `value="4"`

#### Scenario: A field sent at its zero value
- **WHEN** a submission sends `Yes=false&Count=0` and the function returns `ui.Again(in)`, a form whose page writes a select of `Yes` whose author selects `true`, and a text input of `Count`
- **THEN** the select marks `true` and `false`, the browser showing `false`, and the input writes `value="0"`; a submission that sends `Count=2` alone keeps the author's `true` and writes `value="2"` (`ui` `TestAgainShowsTheFieldsSent`)

#### Scenario: The zero value of a field not sent
- **WHEN** the input after `Again` holds `Yes` false, `Count` 0, `Plan` `pro` and `Other` 0, and the submission sent `Yes`, `Count` and `Plan`
- **THEN** `Yes` shows `false`, `Count` `0` and `Plan` `pro`, a checkbox or radio of the sent zero is checked, and `Other` shows nothing and has nothing checked, text input included (`internal/render` `TestAgainShowsAFieldSentAtItsZeroValue`)

#### Scenario: A text input over a bool after Again
- **WHEN** the input after `Again` holds `Terms` true
- **THEN** the text input of `Terms` has `value="true"`, and a bool at zero not sent shows none (`internal/render` `TestFieldTextOfAgain`)

#### Scenario: Selects after Again
- **WHEN** after `ui.Again` a submission that sent `Yes=false&Count=2&Tier=` is shown, then one that sent `Plan=pro` alone
- **THEN** the first marks `true` and `false`, `2`, the author's `Choose…` and the empty option, and the second `true` (the author's), none for `Count`, `Choose…` and `pro`, and `gold` (`internal/templgen/pagetest` `TestFormSelectAfterAgain`)

#### Scenario: A pointer field after Again
- **WHEN** after `ui.Again` the input holds `*bool` fields `No` pointing to `false`, `Yes` nil though the submission sent it, `Unset` nil, and `Count` a `*int` pointing to `0`
- **THEN** `No` and `Count` show `false` and `0` in `FieldSent`, `FieldText` and `FieldChecked`, and `Yes` and `Unset` show nothing and check nothing, and member `o` holds the texts of `No` and `Count` only (`internal/render` `TestAgainShowsAPointerField`)

#### Scenario: A pointer field in a page
- **WHEN** a page writes a select over a `*bool` with a disabled `Choose…` the author selects, and radios, and the submission sent `Buy=`, `Buy=true`, `Buy=false` or `Buy=maybe`, as sent and after `ui.Again`
- **THEN** the placeholder stays selected for `Buy=`, `Buy=maybe`, and after `ui.Again` for a nil field, `true` or `false` is marked and its radio checked for `Buy=true` and `Buy=false`, and after `ui.Again` for a pointer to `false` (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

### Requirement: The outcome of a failed submission in the page's table
While the browser renders views, the page of a failed submission SHALL carry
member `o`, `[NAME, KEY, TEXTS, INPUT]`: the texts sent for the fields the
form declares (a field or row that is not declared, and a row beyond the ones
the input holds, left out), as the controls show them, and the input with the
sensitive fields blank; a stored file field and a file field SHALL be in
neither: the input SHALL travel without them, as every struct does
(`typed-values`), with its other fields. After `ui.Again` the texts SHALL be the input's values as `Format`
writes them, the zero value too for a field the submission sent and none for a
zero value of a field it did not send, and none for a nil pointer field. The
sensitive fields' values SHALL appear nowhere in the page.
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
the form's data). Once a failed submission sent a text for the field, the
author's `selected` SHALL be written unless an earlier option of the select
holds the text sent, in one pass, after the option's own mark: the text sent
marks its option, exactly as sent whatever the field's type, and a later option
that holds it is marked too, so that the browser shows the last selected option
of a select that is not `multiple`, and a second submission sends what the
visitor picked. A text no option holds (a record deleted meanwhile, a forged
id) SHALL leave the author's `selected` as it is, so the placeholder or stored
value stays and the browser never shows the first enabled option. An option
that is both the author's and the one marked SHALL write `selected` once. After
`ui.Again` a field the submission sent counts as sent with its value, the zero
value too, and a field it did not send keeps the author's; a nil pointer field
keeps the author's. Generation SHALL NOT refuse it, as it does on a select
bound with `Bind`. One limit stands: options a block inside the select renders
(an `if` or a `for` over state there) are not marked, so after a failed
submission they show the author's initial option, not the one sent; the whole
select goes inside the block, or the options outside one (`docs/bindings.md`,
`docs/formfields.md`).

#### Scenario: Initial and sent
- **WHEN** a form's select has options `free`, `pro` and `team` whose `selected` is `selected?={ c == initial }` with `initial` `team`, and is rendered first, then after a failed submission that sent `pro`, then one that sent `gold`
- **THEN** the first render marks `team` only, the second marks `pro` only, `pro` being an earlier option than the author's `team`, and the third marks `team`, the author's (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `rx/ref` `TestOptionInitialRef`)

#### Scenario: Plain, conditional and in a condition
- **WHEN** a form's select writes `selected`, `selected?={ initial == "pro" }` and `if initial == "pro" { selected }` on its options
- **THEN** generation succeeds and each is written while the select marks nothing, after the option's own mark (`internal/templgen` `TestGolden` case `boundselect`, template `Form`; `browser` `boundSelect.test.mjs`, "a form's select keeps the author's selected unless an earlier option holds the text sent")

#### Scenario: A placeholder after a failure on another field
- **WHEN** a form's select begins with `<option disabled selected>Choose…</option>`, and a failed submission sends the other fields and not this one
- **THEN** the placeholder stays selected, as on the first render, and sending `Plan=pro` marks the placeholder and `pro`, the browser showing `pro` (`internal/templgen/pagetest` `TestFormSelectKeepsTheInitialOfAFieldNotSent`, `TestFormSelectMarksTheTextSent`; `browser/test/boundSelect.test.mjs`: `a form's select keeps the author's selected for a field not sent and for a sent text no option holds`; `ui` `TestAgainShowsTheFieldsSent`)

#### Scenario: A multiple select
- **WHEN** a select with `multiple` has `f.Field`
- **THEN** it is not marked and keeps the author's `selected`: no test holds this (see the report)

## ADDED Requirements

### Requirement: A bool that is not yes or no is a field error
A `bool` field sent with a text other than `on`, `true` and `false` (an empty
text, `1`, `maybe`, `On`) SHALL be a field error with the fixed text `is not
yes or no`, in the input and in a row, answered as a failure as a number that
does not parse: 422 with the form, the form's function SHALL NOT run, and the
text sent SHALL be shown again by a text-like input. A malformed value of a
declared scalar field SHALL be a field error for every scalar type; the shapes
that still answer a plain 400 are a malformed body, a name over 256 bytes, a
name or value that is not UTF-8, a name that is no field, a scalar or row
field given twice, `_shards` or `_resources` given twice, text for a file
field, and row indexes with a gap or out of range.

#### Scenario: A value that is no bool
- **WHEN** the body holds `Terms=`, `Terms=1`, `Terms=maybe` or `Terms=On`
- **THEN** the input decodes with the field error `is not yes or no` for `Terms`, and the answer is not an error (`internal/render` `TestDecodeForm`)

#### Scenario: A bool in a row
- **WHEN** the body holds `Items.0.Urgent=yes`
- **THEN** row 0 is kept and `Items.0.Urgent` is the field error `is not yes or no` (`internal/render` `TestDecodeRows`)

#### Scenario: The form answered 422
- **WHEN** a form with a select over `Yes` and a text input over `Agree`, both `bool`, receives `Yes=&Agree=maybe`, `Yes=1&Agree=on`, `Yes=true&Agree=1`
- **THEN** each answer is 422, the function does not run, the error `is not yes or no` shows at the field or fields concerned, the text input shows `maybe` or `1` as sent, and the select keeps the author's disabled placeholder or `true` (`ui` `TestFormBoolNotYesNo`)

### Requirement: A choice that must be made
A form's input struct, and a row of a row field, SHALL take fields of type
`*bool`, `*int` and `*float64` (a named type of the base too), to tell a choice
not made from one made: a pointer field SHALL be nil when its name is absent
from the submission or sent empty, with white space only too for a number;
another text SHALL follow the rule of the type it points to, a text that does
not parse being that type's field error, with the field nil, and `false` and
`0` being values. Other pointer types (`*string`, a pointer to a struct, a
slice or a pointer, a slice of pointers) SHALL be refused when the form is
created, at program start, with a message that names the field and what is
allowed. After `ui.Again` a nil field SHALL show nothing: no `value`, no
`checked`, no option marked, and the author's `selected` and `checked` SHALL
stay; a pointer to a value shows that value. A function's own check of nil
(`ui.Invalid`) SHALL come back at the field with the placeholder shown. A page
whose view reads the form's input (`f.Values`) when the input has a pointer
field SHALL have no view: the translation of the read stops, naming the form's
input, the field and its type, and saying to read the initial values from a
resource.

#### Scenario: Absent, empty and a text
- **WHEN** a body holds nothing, `Done=&Count=&Score=`, `Count=+&Score=%09`, `Done=true&Count=3&Score=0.5`, `Done=on`, or `Done=false&Count=0`
- **THEN** the first three leave every pointer field nil, the fourth gives `true`, `3` (a named `int` type) and `0.5`, the fifth `true`, the sixth pointers to `false` and `0` (`internal/render` `TestDecodePointers`)

#### Scenario: A row's pointer field
- **WHEN** a body holds `Items.0.Key=1&Items.1.Key=2&Items.1.Pick=false&Items.2.Key=3&Items.2.Pick=`
- **THEN** the rows are `1` with `Pick` nil, `2` with a pointer to `false`, `3` with nil (`internal/render` `TestDecodePointers`)

#### Scenario: A text that does not parse
- **WHEN** a body holds `Done=+`, or `Done=maybe&Count=x&Score=NaN`
- **THEN** the fields are nil with the errors `is not yes or no` for `Done`, and also `is not a whole number` for `Count` and `is not a number` for `Score` (`internal/render` `TestDecodePointers`)

#### Scenario: Another pointer type
- **WHEN** a form's input has a `*string`, a `**bool`, a `*struct`, a `*[]int` or a `[]*int` field, or a row has a `*string` field
- **THEN** `FormFields` and the row's check refuse it with a message that names the field and says that a field is a string, int, float64, bool, a pointer to an int, float64 or bool, and so on (`internal/render` `TestFormFields`, `TestRowFields`)

#### Scenario: The choice that must be made
- **WHEN** a form with a `*bool` field `PurchaseOnly`, whose select begins with a disabled placeholder the author selects, receives no body, `PurchaseOnly=`, `PurchaseOnly=maybe` and `PurchaseOnly=false`, and its function answers `ui.Invalid("PurchaseOnly", "choose one")` for nil
- **THEN** the first two are 422 with the placeholder selected and `choose one` at the field, the function having run once; the third is 422 with `is not yes or no` and the function not run; the fourth reaches the function with a pointer to `false` (`ui` `TestFormChoiceThatMustBeMade`)

#### Scenario: A page's select and radios
- **WHEN** a page has a select and radios over a `*bool`
- **THEN** a choice sent marks its option and checks its radio, an empty or malformed one keeps the placeholder, and a nil pointer after `ui.Again` leaves the placeholder (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

#### Scenario: A pointer field in a block in the browser
- **WHEN** a block has a select and radios over a `*bool` `Must`, and the submission sends `Must=`, `Must=true`, `Must=false`, `Must=maybe`, as sent and after `ui.Again`
- **THEN** the browser's markup equals the server's (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A view that reads a pointer input
- **WHEN** a page's view reads `f.Values(initial)` of a form whose input has a `*bool` field `PurchaseOnly`
- **THEN** the translation is refused with `choiceForm.Values of rejected.choiceInput, whose input has no JavaScript form (the field choiceInput.PurchaseOnly of type *bool)` followed by `: read the initial values from a resource` (`internal/transpile` `TestRejected`, `testdata/rejected/formvalues.go`)
