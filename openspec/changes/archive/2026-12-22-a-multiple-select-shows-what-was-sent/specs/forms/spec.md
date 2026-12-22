## ADDED Requirements

### Requirement: A form's multiple select shows what was sent
A `<select multiple>` with a form's `Field` and no binding, whose `multiple` is
written outside a condition (`multiple`, `multiple="multiple"`), SHALL, once the
page shows an outcome of that form instance (a failed submission, or the input
`ui.Again` replaced it with) and its field is not sensitive, mark `selected`
each option whose value is among the texts the page shows for its field, none
when none was sent, so a second save sends what the visitor chose. The texts
SHALL be those the page shows for the field (`Values written by Field`): as
sent, after a failed submission; after `ui.Again` the values of the slice, as
`Format` writes each, whether or not the submission sent the field. An option
without a `value` SHALL be compared by its text, collapsed as HTML does; an
option SHALL be compared as the options of a select that is not `multiple` are,
exactly as written, and every option that holds a text sent SHALL be marked, a
duplicate value on each. The `selected` its author writes (plain,
`selected?={ … }` or in a conditional attribute) SHALL be the form's initial
state and SHALL stay while the page shows no outcome of the form instance (a
first render, the failure of another form or another instance), for a sensitive
field, which marks nothing, on an option written `disabled` (or
`disabled?={ cond }` true in that render), which sends nothing the visitor
chose, and on every option of a select written `disabled` (or
`disabled?={ cond }` true in that render), beside the options that hold a text
sent; otherwise it SHALL give way to the texts, so that an option the visitor
unselected stays unselected. The `disabled` of the select SHALL be read only
where one of its options writes `selected` of its own, once, by the rule of the
`disabled` of a checkbox with `checked` of its own (requirement "The author's
checked on a checkbox is its initial state"): written outside a condition, and
a condition that is safe to evaluate again; else `templstack generate` SHALL
fail with the text shared with the checkbox and the option, and nothing is
read, nor refused, in a select none of whose options writes `selected`. The
options of the select SHALL follow the rules and the refusals of the options of
a single select with a binding or a form's Field, whose texts say `a select
with a binding or a form's Field` (requirement "An option whose value the
generator cannot follow", capability `client-reactivity`), and the limit of its
blocks: an option a block inside the select renders is not marked. A select
whose `multiple` a condition writes (`multiple?={ cond }`, `if cond { multiple }`)
SHALL NOT be marked, and a multiple select bound with `Bind`, `BindAt` or
`BindField` SHALL stay as it is, unbound. An option a child component makes SHALL
be marked when it spreads `OptionValue`, and a `selected` written inside the
component SHALL stay, as in a single select. The server, the view and a block
the browser renders SHALL write the same markup, and a template without a
multiple select with a form's `Field` SHALL generate the same bytes as before.

#### Scenario: Every text sent is marked
- **WHEN** a page writes a multiple select over `Tags` whose option `a` and the option without a `value`, `c d`, inside an `<optgroup>`, the author selects, with options `b` and `e`, and a second over `Nums []int` whose `2`, among `1`, `2` and `3` written by a `for`, the author selects; rendered for no submission, for the failure of another form (`Plan=pro`), and for failures that send `Tags=b&Tags=c+d&Tags=e&Nums=1&Nums=3`, `Tags=zz&Nums=x`, `Nums=2`, and, after `ui.Again`, `Tags=e&Nums=3&Nums=1` and nothing
- **THEN** the selected options are `a`, `c d` and `2` for the first two; `b`, `c d`, `e` and `1`, `3`; none and none; none and `2`; `e` and `1`, `3`; and none and none; no option is selected twice (`internal/templgen/pagetest` `TestFormMultipleSelectMarksEveryTextSent`)

#### Scenario: A document submission
- **WHEN** two multiple selects of one form, `Tags` (the author selects `a` and `c`) and `Nums` (the author selects `2`), are shown first, then after a failed document submission that sends `Tags=b&Tags=c&Nums=1&Nums=3`, `Tags=b&Tags=zz`, `Nums=2` and nothing
- **THEN** the first render selects `a`, `c` and `2`, and the 422 pages select `b`, `c`, `1`, `3`; `b`; `2`; and none (`ui` `TestFormMultipleSelectShowsWhatWasSent`)

#### Scenario: Values, texts and duplicates, as the browser writes them
- **WHEN** a block with `Tags` options `a` (the author's), `b`, `b again` (value `b`), one whose text an expression writes over two lines (`c\n  d`), one of the empty value and two a component makes, is rendered on the server and in the browser for no submission and for `Tags=b`, `Tags=` and `Tags=c+d&Tags=e&Tags=a&Plan=e&Secret=b`, editable and not
- **THEN** the options marked, apart from the author's disabled option `x` and the component's `f`, are `a`; both `b`; the one of the empty value; and `a`, `c d` and `e`; and the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormMultiplesCoherence`, the cases `Tags=b`, `Tags=` and `Tags=c+d&Tags=e&Tags=a&Plan=e&Secret=b`)

#### Scenario: The author's selected while the page shows no outcome
- **WHEN** the select above is rendered for no submission, and with `Yes=true` (a failure of its form that did not send `Tags`)
- **THEN** the first marks the author's `a`, `x` and `f`; the second marks the author's disabled `x` and the component's `f` only: `a` gave way and no option is marked by the field; the browser's markup equals the server's both times (`internal/coherence/blocks` `TestFormMultiplesCoherence`, the cases `none` and `Yes=true`)

#### Scenario: A disabled option and a select written disabled
- **WHEN** a multiple select over `Tags` is written `disabled?={ locked }` with the options `a` (the author selects it), `b` and a disabled `x` (the author selects it), and is rendered for no submission, for the failures that send `Pick=q&Tags=b` and `Nums=1` (no `Tags`), and, after `ui.Again` with `Tags` set to `[b]`, for `Nums=1`, for `locked` false and true
- **THEN** for `locked` false it marks `a` and `x`, `b` and `x`, `x` alone and `b` and `x`; for `locked` true `a` and `x`, `a`, `b` and `x`, `a` and `x` and `a`, `b` and `x` (`internal/templgen/pagetest` `TestFormMixedSelects`)

#### Scenario: A disabled select in the browser
- **WHEN** a block has a select over `Tags` with the options `a` (the author's) and `b` written `disabled`, another written `disabled?={ !s.Editable }`, and is rendered on the server and in the browser for `Editable` true and false, for no submission and for the failures `Yes=true`, `Tags=b` and `Tags=`
- **THEN** the select written `disabled` marks `a` for every outcome, and `b` too when `Tags=b` was sent; the other, when editable, marks `a` for no submission and, once an outcome shows, the texts alone (none for `Yes=true`, `b` for `Tags=b`, none for `Tags=`), and when not editable marks as the first; the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormMultiplesCoherence`)

#### Scenario: A sensitive field marks nothing
- **WHEN** a multiple select over a field the form names sensitive has `a` as its author's option, rendered for a failure that sends `Secret=b`, on the server and in the browser
- **THEN** `a` stays selected and `b` is not, and the browser's markup equals the server's (`internal/coherence/blocks` `TestFormMultiplesCoherence`, the case `Tags=c+d&Tags=e&Tags=a&Plan=e&Secret=b`)

#### Scenario: A sensitive field whose form's attributes stand outside the block
- **WHEN** forms render in the browser, the route has no view, the `<form>` stands outside a block and the block holds a multiple select of a sensitive field with an author-selected option, and the submission fails
- **THEN** the block notes the form, so the page's table carries the form's descriptor, and the server and the browser both keep the author's `selected` and mark nothing (`internal/coherence/blocks` `TestFormSecretsCoherence`)

#### Scenario: An option both sent and kept writes selected once
- **WHEN** an option that its author selected is among the texts sent and is disabled, or stands in a select written disabled
- **THEN** the option carries `selected` once, on the server and in the browser (`internal/coherence/blocks` `TestFormMultiplesCoherence`; `internal/templgen/pagetest` `TestFormMixedSelects`; `browser/test/boundSelect.test.mjs`)

#### Scenario: A multiple written by a condition
- **WHEN** a select over `Tags` is written `multiple?={ s.Editable }` and another `if s.Editable { multiple }`, each with the author's `a`, and a failure sends `Tags=b`
- **THEN** neither is marked: both keep the author's `a` only, on the server and in the browser (`internal/coherence/blocks` `TestFormMultiplesCoherence`, the case `Tags=b`)

#### Scenario: Options a component makes
- **WHEN** a component writes `<option { OptionValue("e")... }>e</option>` and `<option value="f" selected>f</option>`, a multiple select and a single one over `Plan` place it, and a failure sends `Tags=c+d&Tags=e&Tags=a&Plan=e`
- **THEN** the multiple select marks the component's `e` and keeps its `f`, and so does the single select (`e` and `f`), and the browser's markup equals the server's (`internal/coherence/blocks` `TestFormMultiplesCoherence`, the case `Tags=c+d&Tags=e&Tags=a&Plan=e&Secret=b`)

#### Scenario: What the render and the browser's block keep
- **WHEN** the render marks the options of a multiple select whose texts are `b` and `c` (a duplicate `b` too), one disabled, one whose texts the page does not give back, one that was sent none, and a single select after them
- **THEN** it marks each option among the texts, and the author's `selected` gives way (`Matched`) only for an enabled select given its texts, none sent included, while the disabled one keeps it and the one not given marks nothing; the single select marks the first match only; and the browser's `openMultiple`, `chosen` and `multipleInitial` do the same, for no outcome, for another field's, for the texts sent, and for the disabled select or option (`internal/render` `TestChooseInAMultipleSelect`; `browser/test/boundSelect.test.mjs`: `a form's multiple select marks every option sent; its author's selected holds while the page shows no outcome`, `a disabled form's multiple select, or a disabled option, keeps its author's selected beside the options sent`)

#### Scenario: A disabled that cannot be read twice
- **WHEN** a template writes `<select multiple { prefs.Field("Tags")... }>` whose option `a` is selected by its author, beside `if kind != "" { disabled }`, `disabled?={ len(kind) > 0 }`, `disabled?={ show.Get() }`, `disabled` and `disabled?={ locked }`; a select whose option `a` is not selected, beside `disabled?={ can(ctx, "edit") }`; an option `a` selected by its author beside `disabled?={ can(ctx, "x") }` and another beside `if locked { disabled }`; and an option `a` not selected beside `disabled?={ can(ctx, "x") }`
- **THEN** generation fails at the first, the second and the third select, with `a checkbox with checked of its own, or an option with selected of its own and its multiple select, with a form's Field, writes disabled outside a condition: disabled?={ cond }` for the `if` (select and option) and with `a checkbox with checked of its own, or an option with selected of its own and its multiple select, with a form's Field, evaluates the condition of disabled?={ cond } twice, so it calls nothing there: write {{ ro := can(ctx, "edit") }} before the element and disabled?={ ro }` for a condition that calls; at the option beside `disabled?={ can(ctx, "x") }` with the second text and at the one beside `if locked { disabled }` with the first; and it accepts `disabled`, `disabled?={ locked }`, and the two with nothing selected, whatever their `disabled` (`internal/templgen` `TestErrors`, the case `formmultiple`, its errors at `bad.templ:7:19`, `8:19`, `9:19`, `13:73` and `14:73`, none for its lines 10, 11, 12 and 15)

#### Scenario: Options a select with a form's Field cannot follow
- **WHEN** a multiple select over `Tags` and a single select over `One`, both with a form's `Field`, hold an option with `value={ n }` of a `float64`, one whose text is `{ kind } { kind }`, one whose text is `{ label(kind) }` and one whose value is written in an `if`
- **THEN** generation fails at each of the eight with the text of the option of `a select with a binding or a form's Field`, whose `value` of the wrong type adds the way out `value={ int(v) } for another integer type, a string you format for any other` (`internal/templgen` `TestErrors`, the case `formmultiple`, its errors at `bad.templ:16:62` to `23:44`)

#### Scenario: A template without a multiple form select
- **WHEN** the goldens of the generator's cases are generated again
- **THEN** their bytes are those they held before this change, a multiple select bound with `Bind` is left as written, and the case's warning for a `value={ … }` that reads state says `an option's value in a select with a binding or a form's Field is written once` (`internal/templgen` `TestGolden`, case `boundselect`; `TestWarnings`, case `boundselect`)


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
SHALL write the same bytes. A `<select multiple>` with `f.Field` SHALL be
marked by the rule of requirement "A form's multiple select shows what was
sent", not by this one. A `<textarea>` that the template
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
- **WHEN** a block has `<select multiple { f.Field("Tags")... }>` whose first option, `a`, the author writes `selected`, with options `b`, `c d` (no value) and `e`, and a second one over `Nums []int` whose option `2` the author selects, rendered for no submission, for the failure of another form (`Email=a`), for a failure that sends `Tags=b`, and for `Tags=a&Tags=b` with the function returning `ui.Again`
- **THEN** the first two mark the author's `a`, `c d` and `2`; the third marks `b` alone in `Tags` and none in `Nums`; the last marks `a` and `b`; the server's and the browser's markup are equal each time (`internal/coherence/blocks` `TestFormSelectsCoherence`, the cases `Tags=b` and `Tags=a&Tags=b` and the cases with no submission and with `Email=`)

#### Scenario: A row's pointer field in a block
- **WHEN** a block has a select over a `*bool` field of a row, `f.Field(f.Name("Rows", 0, "Pick"))`, with a disabled `Choose…` the author selects, and the submission sends `Rows.0.Pick=` or `Rows.0.Pick=true`, or, after `ui.Again`, `Rows.0.Pick=false` or `Rows.0.Pick=`
- **THEN** `true` marks `<option value="true" selected>yes` and `false` marks `<option value="false" selected>no`, a nil one keeps the placeholder, and the browser's markup equals the server's (`internal/coherence/blocks` `TestFormSelectsCoherence`, the four cases `Rows.0.Pick=`, `Rows.0.Pick=true`, `Rows.0.Pick=false` (again) and `Rows.0.Pick=` (again))

### Requirement: Values written by Field after Again
When `ui.Again` replaced the input, `Field` SHALL write the input's value
instead: `value` with a string as it is or a number or a `bool` in its shortest
form (`true`, `false`), `checked` when the option's value decodes to the field's
value, or to one of a slice's, and on a `<select>` that is not `multiple` the
first option whose value equals the value as `Format` writes it (a `bool`
field's `true` or `false`), under the rule of "Values written by Field" for
the author's `selected`. The
zero value SHALL show only for a field the submission SENT (`0`, `false`: the
visitor's "No" stays chosen, in a text input too); for a field it did not send
the zero value shows nothing: no `value`, no `checked`, and a select keeps the
author's `selected`. A field not sent whose value is not zero shows its value.
A slice field SHALL show its values whether or not the submission sent it, an
empty slice none: each option of a `<select multiple>` whose value is among
them, as `Format` writes each (a number in its shortest form), is marked
(requirement "A form's multiple select shows what was sent").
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

#### Scenario: A multiple select after Again
- **WHEN** after `ui.Again` a submission that sent `Tags=e&Nums=3&Nums=1` is shown, and one that sent nothing, to a page with two multiple selects over `Tags` and `Nums`; and a submission that sent `Yes=true` whose function set `Tags` to `[b]`, to a page whose select over `Tags` has the options `a` (the author's), `b` and a disabled `x` (the author's)
- **THEN** the first marks `e` in `Tags` and `1` and `3` in `Nums`, the second none, and the third marks `b` (and keeps the disabled `x`), though `Tags` was not sent; a block of such selects writes the same markup on the server and in the browser (`internal/templgen/pagetest` `TestFormMultipleSelectMarksEveryTextSent`, the cases with `ui.Again`; `TestFormMixedSelects`, the cases of `Nums=1` again; `internal/coherence/blocks` `TestFormMultiplesCoherence`, the case `again Tags=[b] not sent`)

#### Scenario: A pointer field after Again
- **WHEN** after `ui.Again` the input holds `*bool` fields `No` pointing to `false`, `Yes` nil though the submission sent it, `Unset` nil, and `Count` a `*int` pointing to `0`
- **THEN** `No` and `Count` show `false` and `0` in `FieldSent`, `FieldText` and `FieldChecked`, and `Yes` and `Unset` show nothing and check nothing, and member `o` holds the texts of `No` and `Count` only (`internal/render` `TestAgainShowsAPointerField`)

#### Scenario: A pointer field in a page
- **WHEN** a page writes a select over a `*bool` with a disabled `Choose…` the author selects, and radios, and the submission sent `Buy=`, `Buy=true`, `Buy=false` or `Buy=maybe`, as sent and after `ui.Again`
- **THEN** the placeholder stays selected for `Buy=`, `Buy=maybe`, and after `ui.Again` for a nil field, `true` or `false` is marked and its radio checked for `Buy=true` and `Buy=false`, and after `ui.Again` for a pointer to `false` (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

#### Scenario: A checkbox after Again
- **WHEN** a page writes checkboxes `Keep` (a `bool`, `checked` by its author), `Locked` (written `disabled` and `checked`) and a group `Picks` over a slice whose box `a` the author checks, and `ui.Again` shows a submission that sent `Buy=true&Keep=true`, then one that sent `Picks=a&Picks=b`
- **THEN** the boxes checked are `Keep` and `Locked`, then `Locked`, `Picks` `a` and `Picks` `b`: `Keep` was not sent and is at its zero value, so it is unchecked, and the author's `checked` does not come back (`internal/templgen/pagetest` `TestMustFormCheckboxes`, the rows with `again`; `internal/coherence/blocks` `TestFormSelectsCoherence`, the case `Picks=a` after `ui.Again`, which checks `Lock` and `Picks=a`)

### Requirement: The author's selected in a form's select is its initial state
On an option of a select that is not `multiple`, with `f.Field`, a `selected`
the author writes (plain, `selected?={ … }` or in a conditional attribute) SHALL be the form's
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
`docs/formfields.md`). A `<select multiple>` with `f.Field` follows requirement
"A form's multiple select shows what was sent", whose options follow the
rules of this one for their value and their refusals.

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
- **WHEN** a page writes a select with `f.Field("Pick")` whose option `p` the author selects, a multiple select with `f.Field("Tags")`, and the single select again, and a failure sends `Pick=q&Tags=b`
- **THEN** each single select marks `p` and `q` (the author's `p` stays, `q` is the text sent, the browser showing `q`), whatever the multiple select between them marks (`internal/templgen/pagetest` `TestFormMixedSelects`, the case `Pick=q&Tags=b`; `internal/render` `TestChooseInAMultipleSelect`)

### Requirement: The author's checked on a checkbox is its initial state
On a checkbox with `f.Field`, a `checked` the author writes (bare, `checked?={ cond }`
or inside an `if`) SHALL be written after `Field`'s attributes, and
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
evaluated twice, so it SHALL be any expression that calls nothing: constants,
identifiers, field selectors, unary operators (`!`, `-`), binary operators
(comparisons, `&&`, `||`, arithmetic), index expressions, a dereference
`*p` and conversions to a basic type, over operands that are themselves such.
A call (a function, a method, `len(…)` of a non-constant), a channel receive
and a function literal SHALL be refused. `disabled` SHALL be read over all the
attributes of the checkbox, those of the conditional that writes its `checked`
included. `templstack generate` SHALL refuse a `disabled` written inside a
condition (`if`), also the one that writes `checked`, and any condition that
calls something, with `a checkbox with checked of its own, or an option with
selected of its own and its multiple select, with a form's Field, writes
disabled outside a condition: disabled?={ cond }` and `a checkbox with checked
of its own, or an option with selected of its own and its multiple select, with
a form's Field, evaluates the condition of disabled?={ cond } twice, so it
calls nothing there: write {{ ro := can(ctx, "edit") }} before the element and
disabled?={ ro }`; the same rule and the same two texts hold for the `disabled`
of an option with `selected` of its own and of its multiple select, with a
form's Field (requirement "A form's multiple select shows what was sent"). A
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
- **WHEN** a template writes a checkbox with `checked` and `f.Field` beside `if kind != "" { disabled }`, `disabled?={ len(kind) > 0 }`, `disabled?={ show.Get() }`, `disabled`, `disabled?={ locked }`, `if locked { checked disabled }`, `disabled?={ !locked || kind == "" }`, `disabled?={ *held }` (a `*bool`) or `disabled?={ can(ctx, "edit") }`
- **THEN** generation fails for the first and the sixth with `a checkbox with checked of its own, or an option with selected of its own and its multiple select, with a form's Field, writes disabled outside a condition: disabled?={ cond }`, and for the second, the third and the ninth with `a checkbox with checked of its own, or an option with selected of its own and its multiple select, with a form's Field, evaluates the condition of disabled?={ cond } twice, so it calls nothing there: write {{ ro := can(ctx, "edit") }} before the element and disabled?={ ro }`, and accepts the fourth, the fifth, the seventh and the eighth (`internal/templgen` `TestErrors`, the case `formcheckbox`, its errors at `bad.templ:7:46`, `8:46`, `9:46`, `12:38` and `15:46`, none for its lines 10, 11, 13 and 14)

#### Scenario: Which expressions are evaluated twice
- **WHEN** the generator asks of an expression whether it may be evaluated twice: identifiers and selectors (`a`, `s.Editable`, `ps.Editable`), unary and binary operators (`!s.Editable`, `(a && !b)`, `a || b`, `n == 0`, `-n > 2`, `n*2+1 >= n%3`), a dereference (`*p`, `*s.P`), indexes (`m["x"]`, `s.N[n+1] == 0`), a constant, a conversion to a basic type (`B(a)`, `bool(B(a)) != b`, `string(rune(n)) == "x"`) and a constant `len("abc") == n`; and `can("edit")`, `!can("edit")`, `a && can("edit")`, `s.Locked()`, `len(s.N) > 0`, `m[name()]`, `<-ch`, a function literal called, `*ptr()` and `F(nil)(a)`
- **THEN** it answers yes for the first group and no for the second (`internal/templgen` `TestTwiceSafe`)

#### Scenario: A checkbox locked by an operator, in the browser
- **WHEN** a block with a checkbox `Keep`, written `checked disabled?={ !s.Editable }`, is rendered on the server and in the browser with `Editable` true and false, each for no submission, for `Keep=true` and for `Yes=true` (a submission without `Keep`)
- **THEN** the browser's markup equals the server's each time, `disabled` is written exactly when the box is not editable, and the box is checked unless the page shows the submission without `Keep` and the box is editable (`internal/coherence/blocks` `TestFormLocksCoherence`)

#### Scenario: A box the visitor unchecked, in Chrome
- **WHEN** `/choose` is loaded, whose `Keep` checkbox the author checks, the visitor unchecks it and submits the form, whose function refuses every submission on another field, and then submits again as the page shows it
- **THEN** the first render has the box checked, the failure page has it unchecked, and neither submission sent `Keep` (`browser/e2e/freshload` `TestSelectShowsTheLastSelected`, the subtest `a checkbox the visitor unchecked stays unchecked`)

#### Scenario: A checkbox written checked?={ cond } or inside an if
- **WHEN** a block writes checkboxes `Keep` with `checked?={ on }` and `Lock` with `if on { checked }`, both with `Choices.Field(...)`, for `on` true and false, rendered for no submission, for the failure of another form (`Email=a`), for a failure that sent `Keep=true&Lock=true&Plan=pro`, one that sent `Plan=free` and one that sent `Keep=true&Plan=gold` (a failure of this form that sent only some of the fields)
- **THEN** the boxes checked are, for `on` true, `Keep` and `Lock` for the first two renders and, for the failures, `Keep` and `Lock`, none and `Keep`; for `on` false, none for the first two and the same as for `on` true for the failures (the boxes sent); the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormCheckedCoherence`); the generator writes both forms (`internal/templgen` `TestGolden`, the case `formfields`, `testdata/golden/formfields/fields.templ` `Checked`)

#### Scenario: A receive or a function literal inside an operand
- **WHEN** the generator asks whether `a && <-ch`, `<-ch || a`, `n == <-chi`, `string(rune(<-chi))`, `a && func() bool { return b }()`, `!func() bool { return a }()`, `func(x int) int { return x }(n) == 1` and `m[func() string { return "x" }()]` may be evaluated twice
- **THEN** it answers no for each, as for a receive or a call alone (`internal/templgen` `TestTwiceSafe`)
