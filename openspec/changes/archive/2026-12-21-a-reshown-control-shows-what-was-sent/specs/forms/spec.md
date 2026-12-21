## MODIFIED Requirements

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
starts with survives; an unbound `<textarea>` SHALL be untouched. A hidden
input SHALL be written as a text-like one except that it gets `value` only when
the text is not empty and no aria attributes; one with a `value` of its own
keeps that value whatever was sent. A radio's or a checkbox's `checked` that
its author writes SHALL be the field's initial state, not overwritten by what
was sent (requirements "The author's checked on a radio is its initial state"
and "The author's checked on a checkbox is its initial state"). A password or
file input, a text-like input with a `value` of its own and an element whose
`value` or `checked` a binding or a reactive attribute writes SHALL get none,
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
- **THEN** the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormSelectsCoherence`, whose cases also hold the controls of the scenarios below)

#### Scenario: A hidden input over each type
- **WHEN** a page writes a hidden input with `f.Field` over a `string` `S`, an `int` `N`, a `bool` `B` and a `*bool` `P`, none with a `value`, and one over `Fixed` with `value="true"`; the first render is shown, then a failed submission of `S=a&N=2&B=true&P=false&Fixed=false`, and the answer to `S=again&N=0&P=` after which the function returns `ui.Again` with `B` set to true
- **THEN** the first render writes no `value` on the first four; the browser's submission of it (`S=&N=&B=&P=&Fixed=true`) answers 422 with the error `is not yes or no` for `B`; the failure writes `value="a"`, `value="2"`, `value="true"` and `value="false"`, and `Fixed` keeps `value="true"`; after `ui.Again` they write `value="again"`, `value="0"`, `value="true"`, none for the nil `P`, and `Fixed` keeps its value (`ui` `TestHiddenInputs`)

#### Scenario: A multiple select
- **WHEN** a block has `<select multiple { f.Field("Tags")... }>` whose first option the author writes `selected`, and the submission sends `Tags=b`, or `Tags=a&Tags=b` and the function returns `ui.Again`
- **THEN** the options are not marked: the server's and the browser's markup keep `<option value="a" selected>` and `<option value="b">` (`internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Tags=b` and `Tags=a&Tags=b`)

#### Scenario: A row's pointer field in a block
- **WHEN** a block has a select over a `*bool` field of a row, `f.Field(f.Name("Rows", 0, "Pick"))`, with a disabled `Choose…` the author selects, and the submission sends `Rows.0.Pick=` or `Rows.0.Pick=true`, or, after `ui.Again`, `Rows.0.Pick=false` or `Rows.0.Pick=`
- **THEN** `true` marks `<option value="true" selected>yes` and `false` marks `<option value="false" selected>no`, a nil one keeps the placeholder, and the browser's markup equals the server's (`internal/coherence/blocks` `TestFormSelectsCoherence`, the four cases `Rows.0.Pick=`, `Rows.0.Pick=true`, `Rows.0.Pick=false` (again) and `Rows.0.Pick=` (again))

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
`selected` and a radio's `checked` stay; a pointer to a value SHALL show that
value as its type writes it, the zero value too (`false`, `0`). A hidden input
SHALL show the value as its type writes it under the same rules, none for a nil
pointer or a zero not sent. A checkbox the author writes `checked` on SHALL be
checked as the input holds it, whatever it was written as (requirement "The
author's checked on a checkbox is its initial state"): a `bool` true, a
`string` box whose `value` is the field's value, each box of a group whose
value the slice holds; one for a zero not sent, a nil pointer or an empty slice
SHALL be unchecked. A radio of a field the input holds at zero and the
submission did not send, or holds nil, keeps the author's `checked`.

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

#### Scenario: A checkbox after Again
- **WHEN** a page writes checkboxes `Keep` (a `bool`, `checked` by its author), `Locked` (written `disabled` and `checked`) and a group `Picks` over a slice whose box `a` the author checks, and `ui.Again` shows a submission that sent `Buy=true&Keep=true`, then one that sent `Picks=a&Picks=b`
- **THEN** the boxes checked are `Keep` and `Locked`, then `Locked`, `Picks` `a` and `Picks` `b`: `Keep` was not sent and is at its zero value, so it is unchecked, and the author's `checked` does not come back (`internal/templgen/pagetest` `TestMustFormCheckboxes`, the rows with `again`; `internal/coherence/blocks` `TestFormSelectsCoherence`, the case `Picks=a` after `ui.Again`, which checks `Lock` and `Picks=a`)

### Requirement: Field and ErrorFor are checked at generation
`templstack generate` SHALL refuse `Field` that is not a spread directly on
an `<input>`, `<select>` or `<textarea>`, given twice on one element, beside
an attribute it writes (`name`, `aria-invalid`, `aria-describedby`), on an
`<input>` whose `type` is not a constant, is written inside a condition or
is a reactive attribute, or on a checkbox or radio whose `value` is; a hidden
`<input>` over a `bool` field, a row's included, that writes its `value` in no
way that is always written, which would send `""`, no bool, on every
submission (a hidden input over a `*bool`, where `""` is nil, may go without
one); `ErrorFor` beside an `id`; and a constant path of either that names no
field. A hidden input over a `bool` SHALL write `value="true"`, `value="false"`
or `value={ expr }`, or be bound; none, one inside an `if` and `value?={ … }`
SHALL be refused with `a hidden <input> with f.Field() over a bool needs its
value, written outside a condition: write value="true" or value="false", the
value the form carries (without one it sends "", which is no bool)`. A checkbox
the generator cannot make a pair of `checked` and `disabled` for is refused
too (requirement "The author's checked on a checkbox is its initial state").

#### Scenario: Bad path
- **WHEN** a template writes `{ signUp.Field("Emial")... }`
- **THEN** generation fails with `SignUp has no field "Emial"`

#### Scenario: Attribute written twice
- **WHEN** a template writes `<input name="Name" { signUp.Field("Name")... }/>`
- **THEN** generation fails naming the `name` attribute

#### Scenario: Not a form control
- **WHEN** a template writes `<div { signUp.Field("Name")... }>`
- **THEN** generation fails naming `<input>`, `<select>` and `<textarea>`

#### Scenario: Reactive type
- **WHEN** a template writes `<input { f.Field("Password")... } { Attr("type", If(show.Get(), "text", "password"))... }/>`
- **THEN** generation fails: the type is not written as a constant

#### Scenario: Conditional type
- **WHEN** a template writes `<input if x { type="checkbox" } else { type="text" } { f.Field("A")... }/>`
- **THEN** generation fails: the type is written inside a condition

#### Scenario: A hidden input over a bool
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` without a `value`, the same with `if kind != "" { value="true" }`, with `value?={ kind != "" }`, and over a row's `bool` without one
- **THEN** generation fails for each with `a hidden <input> with signup.Field() over a bool needs its value, written outside a condition: write value="true" or value="false", the value the form carries (without one it sends "", which is no bool)`, at the position of the `Field` call (`internal/templgen` `TestErrors`, the case `formfields`, its lines `bad.templ:29:25`, `32:25`, `33:25` and `34:47`)

#### Scenario: A hidden input over a bool that writes its value
- **WHEN** a hidden input over a `bool` writes `value="true"` or `value={ kind }`, and one over a `*bool` writes none
- **THEN** generation accepts each (`internal/templgen` `TestErrors`, the case `formfields`: no error for its lines 30, 31 and 35)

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
- **THEN** it is not marked and keeps the author's `selected`, as sent and after `ui.Again`, on the server and in the browser's block alike (`internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Tags=b` and `Tags=a&Tags=b`, which compare the two and expect `<option value="a" selected>a</option> <option value="b">b</option>`)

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
(`ui.Invalid`) SHALL come back at the field with the placeholder shown. A universal
page whose view reads the form's input (`f.Values`) when the input has a
pointer field, which the browser cannot hold, SHALL fail generation, as any
expression the browser cannot run: the error names the form's input, the field
and its type and gives three ways out, to write its controls with `f.Field`,
which gives back what was sent, to read their initial values from a resource
whose result the browser holds, and to mark the page `//templstack:server`;
`-explain` SHALL print the same; the page that writes its controls with `Field`
alone SHALL generate.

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
- **WHEN** a universal page reads `offerForm.Values(Offer{Title: "a"})` of a form whose input has a `*bool` field `Done`, and the same page writes its controls with `Field` alone
- **THEN** the first fails `templstack generate` with exit status 1, `app.templ:5:10: in page PKG.Page: has an expression the browser cannot run: offerForm.Values of offer.Offer, whose input has no JavaScript form (the field Offer.Done of type *bool): `, followed by `write its controls with f.Field`, `read their initial values from a resource` and `or mark the page //templstack:server`, and `-explain` names the field; the second generates (`cmd/templstack` `TestPointerFormValuesIsNotUniversal`)

#### Scenario: A translation of a pointer input read
- **WHEN** the translation of a view meets `choiceForm.Values(choiceInput{})` of a form whose input has a `*bool` field `PurchaseOnly`
- **THEN** it is refused with `choiceForm.Values of rejected.choiceInput, whose input has no JavaScript form (the field choiceInput.PurchaseOnly of type *bool)` followed by `: write its controls with f.Field, which gives back what was sent, and read their initial values from a resource whose result the browser holds, or mark the page //templstack:server` (`internal/transpile` `TestRejected`, `testdata/rejected/formvalues.go`, whose expectation names the form's input, the field and its type)

## ADDED Requirements

### Requirement: The author's checked on a radio is its initial state
On a radio with `f.Field`, a `checked` the author writes SHALL be the radio group's initial state: it
SHALL be written after `Field`'s attributes, and only while the render knows no
text sent for the field. Once a failed submission sent a text for the field,
only the radio whose own `value` equals it SHALL be checked, as sent whatever
the field's type, and none SHALL be for a text no radio holds, so that the
browser, which shows the last checked radio of a name, never shows the author's
later radio and a second submission sends what the visitor chose; over a
`*bool` the field is then nil. A field the submission did not send, and, after
`ui.Again`, a field held at its zero value that was not sent or nil, SHALL keep
the author's `checked`. The server, the view and a block the browser renders
SHALL write the same markup.

#### Scenario: What a radio group shows
- **WHEN** a group of two radios `pro` and `team`, `team` the author's `checked`, is written with a form's `Field("Plan")` and rendered first, after a failure that did not send `Plan` (only `Name`), after one that sent `Plan=pro`, one that sent `Plan=team` and one that sent `Plan=gold`
- **THEN** the radios checked are `team`, `team`, `pro`, `team` and none (`rx/ref` `TestCheckedInitialRef`)

#### Scenario: A page's radios over a pointer
- **WHEN** a page writes two radios over a `*bool` `Buy`, the later `false` the author's `checked`, and the submission sent nothing, `Buy=`, `Buy=true`, `Buy=false` or `Buy=maybe`, as sent, and after `ui.Again` `Buy=` (nil), `Buy=false` and `Buy=true`
- **THEN** the radios checked are `false`, none, `true`, `false` and none; after `ui.Again` `false` (the author's, for the nil field), `false` and `true` (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

#### Scenario: Radios in the browser
- **WHEN** a radio's `checkedInitial` runs for the field of a form that shows no outcome, another field's text, `Plan=pro` and `Plan=` sent
- **THEN** it writes ` checked` for the first two and nothing for the other two, and nothing when the author's condition is false (`browser/test/boundSelect.test.mjs`: `a form's radio keeps the author's checked while nothing was sent for its field`); a block with radios over `Must` renders the same markup on the server and in the browser for every case (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A radio in Chrome
- **WHEN** a document has two radios of one name both checked, and `/choose` is loaded, then a document submission checks the radio `buyYes` with a value no radio holds (`zz`), then one with the value `true`
- **THEN** the browser shows only the last of the two checked radios of the document (`r2`); the first render checks the author's `buyNo`; after the failure no radio is checked for `zz`, and only `buyYes` for `true` (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtests `values no option holds` and `a later and an earlier option`)

### Requirement: The author's checked on a checkbox is its initial state
On a checkbox with `f.Field`, a `checked` the author writes SHALL be written after `Field`'s attributes, and
only while the page shows no outcome of THIS form instance: a first render, or
the failure of another form or another instance. Once the page shows one, a
failed submission or `ui.Again`'s, `Field` alone SHALL decide the box, as sent:
checked when its name was sent with its own `value` (a `bool` box, a `string`
box with a `value`, each box of a group over a slice), after `ui.Again` when
the input holds it; a box that was not sent SHALL be unchecked, so a box the
visitor unchecked stays unchecked and a second submission does not send it.
The author's `checked` SHALL NOT come back for a row that is gone, a sensitive
field or `ui.Again` with a zero value not sent. A box written `disabled`, or
`disabled?={ cond }` true in this render, sends nothing the visitor chose and
SHALL keep the author's `checked`. The condition of `disabled?={ cond }` is
evaluated twice, so it SHALL be a variable, a field or a constant; `templstack generate` SHALL refuse a `disabled` written inside a
condition (`if`) and any other condition, with `a checkbox with a form's Field
and checked of its own writes disabled outside a condition: disabled?={ cond }`
and `a checkbox with a form's Field and checked of its own takes the condition
of disabled?={ cond } twice: write a variable, a field or a constant there`. A
`disabled` that a spread writes SHALL NOT be seen: the box counts as enabled.
The server, the view and a block the browser renders SHALL write the same
markup. A checkbox without a `checked` of its own SHALL be written as before:
checked when sent.

#### Scenario: What a checkbox shows
- **WHEN** a checkbox `Terms` whose author writes `checked` is rendered first, after the failure of another form, after a failure of its form that sent `Name` alone, and after one that sent `Terms=true`; and the same with the checkbox written `disabled`, first and after the failure that sent `Name` alone
- **THEN** it is checked, checked, unchecked and checked; and the disabled one is checked both times (`rx/ref` `TestCheckboxInitialRef`)

#### Scenario: A page's checkboxes
- **WHEN** a page writes `Keep` (a `bool`) and a group `Picks` (`a` the author's `checked`, `b`) over a slice, and `Locked` written `disabled`, all `checked` by the author and with `f.Field`, rendered first, after the failure of another form (`Plan=pro`), after a failure that sent `Buy=true`, one that sent `Buy=true&Keep=true&Picks=b`
- **THEN** the boxes checked are `Keep`, `Locked` and `Picks` `a` for the first two; `Locked` alone for the third; `Keep`, `Locked` and `Picks` `b` for the fourth, so that the author's `a` is unchecked once the group was not sent (`internal/templgen/pagetest` `TestMustFormCheckboxes`)

#### Scenario: Checkboxes in the browser
- **WHEN** a block with checkboxes `Keep` and `Lock` (written `disabled`) and a group `Picks`, all `checked` by the author, is rendered on the server and in the browser for no submission, for the failure of another form (`Email=a`), for `Keep=true&Picks=b`, for `Picks=a` after `ui.Again` and for every other submission of the block's cases
- **THEN** the boxes checked are `Keep`, `Lock` and `Picks` `a`; the same; `Keep`, `Lock` and `Picks` `b`; `Lock` and `Picks` `a`; and `Lock` alone for every other case, and the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A checkbox's browser rule
- **WHEN** the block's `checkboxInitial` runs for a form that shows no outcome, one that shows an outcome with no text, one that sent `Terms`, and with the box disabled for the first and the second
- **THEN** it writes ` checked` for no outcome and for a disabled box in either, nothing for the other two, and nothing for the author's condition false (`browser/test/boundSelect.test.mjs`: `a form's checkbox keeps the author's checked while the page shows no outcome of its form, or while written disabled`)

#### Scenario: A box that cannot be paired with its disabled
- **WHEN** a template writes a checkbox with `checked` and `f.Field` beside `if kind != "" { disabled }`, `disabled?={ len(kind) > 0 }`, `disabled?={ show.Get() }`, `disabled`, or `disabled?={ locked }`
- **THEN** generation fails for the first with `writes disabled outside a condition: disabled?={ cond }` and for the second and third with `takes the condition of disabled?={ cond } twice: write a variable, a field or a constant there`, and accepts the fourth and the fifth (`internal/templgen` `TestErrors`, the case `formcheckbox`)

#### Scenario: A box the visitor unchecked, in Chrome
- **WHEN** `/choose` is loaded, whose `Keep` checkbox the author checks, the visitor unchecks it and submits the form, whose function refuses every submission on another field, and then submits again as the page shows it
- **THEN** the first render has the box checked, the failure page has it unchecked, and neither submission sent `Keep` (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `a checkbox the visitor unchecked stays unchecked`)
