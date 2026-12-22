## MODIFIED Requirements

### Requirement: Sensitive fields are never given back
A sensitive field SHALL be its zero value in `f.Values` after a failed
submission, `ui.Again` included, and `Field` SHALL write no value for it.
After a 422, on the server's page and in place alike, a control of that name
SHALL show what its author wrote, never what was sent (requirement "A control
of a sensitive field shows what its author wrote after a 422"). After a stay
that keeps the values, the runtime SHALL give the same state to the form's
controls of that name that still hold what was submitted, with one difference:
a checkbox written with `Field` gets its author's `checked`, as a page that
shows no outcome writes it. It SHALL send each control whose state changed
`input` and `change`, so a signal bound to one follows. Answers in place never
carry values.

#### Scenario: Password after a failure
- **WHEN** a submission of `Email=a@b&Password=hunter2` to a form with `ui.Sensitive("Password")` fails
- **THEN** `f.Values(init).Password` is `""`, `Email` is `a@b`, and the page holds no `hunter2`

#### Scenario: Password in place
- **WHEN** the same submission is answered 422 in place
- **THEN** the password input is empty and the email input keeps `a@b`

#### Scenario: Bound password
- **WHEN** the password input is bound to a signal, plain, lazy or debounced, and the answer is a 422 in place
- **THEN** the signal is `""` and the answer's error for `Password` shows

#### Scenario: A stay that keeps the values
- **WHEN** the same submission is answered with a stay that keeps the values
- **THEN** the password input is empty and the email input keeps `a@b` (`browser` `form.field.test.mjs`: `a sensitive control is emptied after a stay that keeps the values`)

#### Scenario: A checkbox written with Field after a stay and after a 422
- **WHEN** a checkbox of a sensitive field written with `Field`, its author's `checked`, unchecked by the visitor, is answered with a stay that keeps the values, and another such checkbox with a 422 in place
- **THEN** the first is checked and the second unchecked (`browser` `form.field.test.mjs`: `a sensitive checkbox written with Field keeps its author's checked after a stay, unchecked after a 422`)

### Requirement: A password input is never given back
A field written on an `<input type="password" { f.Field(path)... }/>` SHALL
take the kind `password` (in Go and in the browser's `b.formField`, which write
for it what the kind `""` writes: no `value`, whether anything was sent), and be
sensitive in every form of that input, with `ui.Sensitive` or without, and a
row's field so written in every row, whatever control another template writes
it with ("A row's password field is sensitive in every row"). Each
generated file's `init` SHALL register, by the form's input type
(`gen.RegisterPasswords`), the paths of the password inputs its templates
write, also through components that take the form or the path as parameters,
resolved at their calls and also for a branch the render does not take and for a
row's field in every row. A form of that input, created before or after the
registration, SHALL treat them as sensitive from start-up: member `o` of a 422
page's table, `f.Values` and the form's descriptor SHALL follow. A registered
path the input lacks SHALL panic telling to generate again. The render SHALL
still keep out of member `o` a password input it writes that no registration
names (`FormOutcome.NotePassword`). A password input the generator cannot
follow (a path from a call it cannot resolve) SHALL stop its block or view. The
runtime SHALL give every password input, the type in any case, what its author
wrote (nothing, when the author wrote no `value`) after a 422 in place or a
stay that keeps the values, `ui.Sensitive` or not, and not a control whose type
a visitor made text.

#### Scenario: An unmarked password in the 422 page
- **WHEN** a form whose `Password` no `ui.Sensitive` names, written as `<input type="password" { f.Field("Password")... }/>`, is submitted with `Email=a@b&Password=hunter2` and fails
- **THEN** the server-rendered 422 page has `name="Email" value="a@b"` and no `hunter2`, and, while the browser renders views, member `o` holds no `hunter2` either (`ui` `TestAud3OutcomeEchoesAnUnmarkedPassword`)

#### Scenario: A registered path, before and after
- **WHEN** `gen.RegisterPasswords` names `Password` and `Users.0.Pin` for an input type, one form of it is created before the registration and one after, and the page writes no password input at all
- **THEN** each 422 page holds neither `hunter2` nor `pin0` in member `o`, the descriptor lists `Password` among the sensitive fields, and a field `ui.Sensitive` names stays as it is (`ui` `TestRegisteredPasswordsAreSensitive`)

#### Scenario: A path the input lacks
- **WHEN** a registration names `Nope` for an input type that has no such field
- **THEN** it panics with a message that holds `generate again` (`ui` `TestRegisteredPasswordsAreSensitive`)

#### Scenario: The outcome's member
- **WHEN** an outcome of a form with a password in its rows is written, with the passwords noted by the render (`NotePassword`, `Password` and `Users.1.Pin`) or registered (`SetPassword`), or again with no texts
- **THEN** the member holds the texts of the other fields and the input with the passwords `""` in every row, the input the outcome holds is unchanged, and a path that names no field is refused by `SetPassword` (`internal/render` `TestOutcomeMemberLeavesPasswordsOut`)

#### Scenario: What the generator registers
- **WHEN** a package writes password inputs in a branch not rendered, through `f.Name` with a row, in a helper of its own package and one of another, and in a helper whose path it cannot follow
- **THEN** its file registers `Login: Password` and `SignUp: Code, Password, Secret, Users.0.Pin`, four spreads take the kind `password`, the helper's own file registers none, and the view of the page that cannot follow the path stops with `writes a password input with secretField(signUp, computed()), whose path the generator cannot follow` (`internal/templgen` `TestPasswordInputsRegistered`)

#### Scenario: After a 422 in place
- **WHEN** a form whose `Password` no `ui.Sensitive` names is answered 422 in place, the control's type written `PassWord`
- **THEN** the password input is empty and the email input keeps its text; a control whose type is `text` keeps its text (`browser` `form.field.test.mjs`: `a password input is emptied after a 422 in place without ui.Sensitive`)

#### Scenario: Nowhere, end to end
- **WHEN** a password is submitted and refused, in place and by a document submission, while the browser renders views
- **THEN** the 422 page holds it in no control and no table, the input is empty after the answer in place, and no history state or snapshot holds it (`browser/e2e` `TestPasswordNeverGivenBack`)

### Requirement: Password inputs of method components and of controls shown as text
A password input written in a method component SHALL be registered as one
written in a function component. The registration SHALL name the input type
itself, so a type declared inside a function is not marked by the package-level
type of the same name, and a registration made once `ui.Assets` ran SHALL
panic. The runtime SHALL remember, when it binds a form, which controls are
password inputs, and give them what their author wrote (nothing, when the
author wrote no `value`) after a 422 in place or a stay that keeps the values
whatever their `type` is at submission.

#### Scenario: A method component
- **WHEN** a method component writes `<input type="password" { f.Field("Password")... }/>` in a branch the render does not take, and the form's handler refuses a submission
- **THEN** the outcome holds no value of the field (`internal/templgen/pagetest` `TestMethodPasswordsRegistered`)

#### Scenario: A local type and a late registration
- **WHEN** a function declares a type named as a registered package-level input type, and when passwords are registered after `ui.Assets` ran
- **THEN** the local type's form is not marked (`ui` `TestRegisteredPasswordsLocalType`) and the late registration panics (`ui` `TestRegisterPasswordsAfterStart`)

#### Scenario: A password shown as text
- **WHEN** a control bound as a password input has its type switched to `text` and the submission is answered 422 in place, or stays keeping the values
- **THEN** the control is emptied and `input` and `change` fire (`browser` `form.field.test.mjs`: `a password input shown as text is emptied after …`)

### Requirement: A form's multiple select shows what was sent
A `<select multiple>` with a form's `Field` and no binding, whose `multiple` is
written outside a condition (`multiple`, `multiple="multiple"`), SHALL, once the
page shows an outcome of that form instance (a failed submission, or the input
`ui.Again` replaced it with) and its field is not sensitive (a row's field the
form's list of sensitive fields names without its index, in every row), mark `selected`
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

#### Scenario: A sensitive row field marks nothing in any row
- **WHEN** a select, a multiple select and a textarea of `Users.0.Pin` and `Users.1.Pin`, a field of a row that a password input registers as sensitive, each with `b` as its author's selected option, and a text input of `Users.0.Name`, are rendered for a failure that sends `Users.0.Pin=a` and `Users.1.Pin=pinsecret1`, and after `ui.Again`, on the server and in the browser
- **THEN** each select keeps `b` selected and marks nothing else, the textarea keeps its author's text, `Users.0.Name` shows what was sent, no text sent for `Pin` is in the page or in member `o`, and the browser's markup equals the server's (`internal/coherence/blocks` `TestFormRowSecretsCoherence`)

#### Scenario: A sensitive row field's multiple select in the browser
- **WHEN** the browser's builder is bound to `Users.0.Pin`, `Users.7.Pin` and `Users.0.Name` of a form whose descriptor lists `Users.Pin` as sensitive, after a failure, and renders a multiple select with the options `a` and `b` (the author selects `b`)
- **THEN** for the two `Pin` paths `b` keeps its `selected` and `a` is not marked, and for `Users.0.Name`, a field that was not sent, no option is selected (`browser` `boundSelect.test.mjs`: `a sensitive row field's multiple select keeps the author's selected in every row`)

### Requirement: Descriptors of the forms of a page in its table
A page's signal table SHALL carry member `d`, the descriptors of the forms
the render used and, while the browser renders views (in development, or
when the page data request is served, or for a route the browser renders
whatever the setting), of the forms the route's view reaches that are placed for
the render's request (the check of the server's render, `FormPlaced`, and of a
view navigation, `viewFormsPlaced`), each once, sorted by name, as `[NAME,
MULTIPART, LIMIT, DIRECT, SENSITIVE, SHARDS, RESOURCES]` with `null` for a list
the form does not declare, and a last member TIMELIMIT (`ui.TimeLimit`, "A form
declares its time limit") only for a form that declares one, and for a form
declared with `ui.Action` the member TIMELIMIT, `null` for the default, then
ACTION ("The marker and the descriptor carry the action"), and for a form whose
direct uploads declare a hook limit a tenth member HOOKLIMIT after them, their
`null`s standing for the default and for none ("A form's direct uploads declare
how long their hooks wait" of `direct-uploads`); the table's reader SHALL read
it back; SENSITIVE SHALL name a sensitive field of a row once, without its
row's index (`Users.Pin`), as the marker's does ("A row's password field is
sensitive in every row"). A form of a
package behind middleware that did not run for the request, written in a branch
the render does not take, SHALL have no descriptor, in the document and in the
page a refused view navigation falls back to, so its name, upload limit, stored
and sensitive field paths and what it refreshes stay behind its middleware. An
error page's table, the one of a page that refused its visitor (`ui.Fail`),
failed or named no page, SHALL carry nothing of its route's view: no descriptor
of the forms that page's view reaches. A form noted while the table is paused
SHALL not count. The first load of a page and the frame document of a view
navigation SHALL hold it while views navigate, and no page SHALL hold `d` with
the default setting. A view's handles SHALL name each form as its capture,
`[NAME, {}]` or `[NAME, KEY, {}]`, which the browser decodes as a form's, and
the view's forms SHALL be recorded, each once, sorted.

#### Scenario: Forms noted and the view's
- **WHEN** a render notes forms `b`, `a`, `b` and the route's view reaches `c` and `a`
- **THEN** member `d` holds `a` and `b` while the browser renders no view, and `a`, `b` and `c` with its descriptors while it does; a render with no form noted holds none

#### Scenario: A route the browser renders
- **WHEN** the render's route is one the browser renders whatever the setting
- **THEN** the view's forms are written in member `d`

#### Scenario: The first load and the frame answer
- **WHEN** a view that holds `uiFormRender.plain` and `uiFormRender.upload` is loaded and navigated to, and then the default is set
- **THEN** both answers hold `"d":[["uiFormRender.plain",false,0,null,null,null,null],["uiFormRender.upload",true,1048576,null,null,null,null]]`, and a page under the default holds none

#### Scenario: A view's handles
- **WHEN** a view's handles are an instance of a form, a resource, and two forms
- **THEN** the payload is `[["uiFormRender.secret","x",{}],"uiResourceTest.how",["uiFormRender.plain",{}],["uiFormRender.secret",{}]]` and the view's forms are `uiFormRender.plain` and `uiFormRender.secret`

#### Scenario: The table's members together
- **WHEN** a page reads a live resource, has a view with a form and shows a failed submission
- **THEN** one table holds `r`, `l`, `d` and `o`, the reader reads each back, and it matches `browser/testdata/tablemembers.json`

#### Scenario: A form behind middleware that did not run
- **WHEN** a view reaches a guarded form `secret` whose middleware did not run for the request, and a form `plain` that is placed
- **THEN** the document's table holds `"d":[["uiFormRender.plain",false,0,null,null,null,null]]` and no `uiFormRender.secret`, also in the page a refused view navigation falls back to, and a form whose middleware ran keeps its descriptor (`ui` `TestViewFormDescriptorNeedsPlacement`, `TestPageCarriesNoDescriptorOfAnUnplacedForm`)

#### Scenario: An error page
- **WHEN** a page whose view reaches `uiFormRender.secret` answers with `ui.Fail` or names no page, while the browser renders views
- **THEN** the error page's table holds no descriptor of `uiFormRender.secret`, and the page itself, rendered, holds it (`ui` `TestErrorPageCarriesNothingOfTheRoutesView`)

#### Scenario: A row's sensitive field in the descriptor
- **WHEN** a form whose input has `Email` as a sensitive field and `Users.0.Pin` set as a password (`SetPassword`) has its descriptor and marker written
- **THEN** both list `["Email","Users.Pin"]` as the sensitive fields (`internal/render` `TestSensitiveRowLeaf`), and a form registered with `Password` and `Users.0.Pin` lists `["Password","Users.Pin"]` (`ui` `TestRegisteredPasswordsAreSensitive`)

## ADDED Requirements

### Requirement: A row's password field is sensitive in every row
A field of a row written as a password input SHALL be sensitive in every row,
for every control that writes it (a text input, a textarea, a select, a
multiple select, radios, a checkbox), also for a row past the rows sent.
`FormOutcome.Sensitive(path)` SHALL be true exactly where the outcome refuses
the path's text: for a sensitive field, and for a row's sensitive field at any
valid index; it SHALL be false for a path that names no field and for a
malformed path, `Users.Pin` without an index included. The form's list of
sensitive fields (`SensitiveFields`), its descriptor's SENSITIVE and its
marker's SHALL name a row's sensitive field once, without its index
(`Users.Pin`), sorted: a field's name, never a value; a form without a
sensitive field of a row SHALL have the bytes of before. After a failure and
after `ui.Again`, no text sent for such a field SHALL be in the 422 body, in
member `o`, in a control or in `f.Values`.

#### Scenario: Sensitive at any index
- **WHEN** `Sensitive` is asked of `Email` (sensitive), `Password`, `Users.0.Pin`, `Users.7.Pin`, `Users.999.Pin`, `Users.0.Name`, `Users`, `Users.Pin`, `Users.00.Pin`, `Users.1000.Pin`, `Users..Pin`, `Users.0.Pin.`, `Users.0.Pin.0` and `""`, with `Users.0.Pin` registered as a password input
- **THEN** it is true for `Email`, `Users.0.Pin`, `Users.7.Pin` and `Users.999.Pin` alone, and the outcome's `field` gives none of the true ones back (`internal/render` `TestSensitiveRowLeaf`)

#### Scenario: The list names a row's field once
- **WHEN** the sensitive fields of that form are listed, and its descriptor and marker written
- **THEN** each lists `["Email","Users.Pin"]` (`internal/render` `TestSensitiveRowLeaf`, `TestOutcomeMemberLeavesPasswordsOut`)

#### Scenario: A row's password written as text inputs
- **WHEN** a page writes `Users.0.Pin` and `Users.1.Pin`, registered as password inputs, as text inputs, and the submission `Email=taken` (then `Email=again`, answered with `ui.Again`) with `Users.0.Pin=pin0` and `Users.1.Pin=pin1` fails
- **THEN** each answer is 422, its body (with member `o`) holds neither `pin0` nor `pin1`, and it shows `f.Values` rows as `[{Name:n Pin:} {Name:m Pin:}]`, and the real form's descriptor lists `["Users.Pin"]` (`ui` `TestRegisteredRowPasswordIsSensitive`)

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

#### Scenario: The shared table
- **WHEN** each path of `browser/testdata/rowless.json` (`Users.0.Pin`, `Order.Users.12.Pin`, `Users.Pin`, `Users.00.Pin`, `Users.1000.Pin`, `Users.-1.Pin`, `Users.0.Pin.`, `users.0.Pin` and the others) is given to the server's and the browser's `rowless`
- **THEN** each gives the table's `rowless` (`internal/render` `TestRowlessFollowsTheSharedTable`; `browser` `form.test.mjs`: `rowless is the shared table's`)

#### Scenario: The controls of every row
- **WHEN** a form's marker lists `Users.Pin` as sensitive and the controls `Users.0.Pin`, `Users.7.Pin`, `Users.Pin` and `Users.0.Name` hold `typed`, and the submission is answered 422 in place
- **THEN** the three `Pin` controls are empty, `Users.0.Name` and the email input keep `typed` (`browser` `form.field.test.mjs`: `a sensitive row field's controls are emptied in every row after a 422 in place`)

#### Scenario: A hand-written name without an index
- **WHEN** a control is named `Users.Pin` and the server is asked whether `Users.Pin` is sensitive
- **THEN** the browser empties the control after a 422 in place as above, and `Sensitive("Users.Pin")` is false (`browser` `form.field.test.mjs`, the control `Users.Pin`; `internal/render` `TestSensitiveRowLeaf`)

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
