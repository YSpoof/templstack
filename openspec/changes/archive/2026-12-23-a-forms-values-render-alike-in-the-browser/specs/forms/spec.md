## MODIFIED Requirements

### Requirement: Failure answers to the runtime
For a runtime submission the same failure SHALL be answered 422 with
`application/json` holding `{"errors": {FIELD: MESSAGE}}`, `""` naming the
form-level error, `Cache-Control: no-store`, and no submitted value,
unless the runtime asks for what the failure gives back ("A submission in
place asks for what a failure gives back"): the body then holds member `o`
beside `errors`. A 422 that a hook of a direct upload answers SHALL hold
`errors` alone.

#### Scenario: Taken email with the runtime
- **WHEN** the function returns `ui.Invalid("Email", "is taken")` for a runtime submission that asks for no values
- **THEN** the answer is 422 with body `{"errors":{"Email":"is taken"}}`

#### Scenario: Not asked
- **WHEN** a submission in place without `X-Templstack-Values` is refused
- **THEN** the body is `{"errors":{"Name":"is taken"}}`, with no member `o` (`ui` `TestFormValuesAsked`)

### Requirement: Reading errors and values
`f.Error(field)` SHALL give the message for the field (`""` the form-level
one) of the submission the render shows, or `""`. `f.Values(initial)` SHALL
give the input of a failed submission of `f` that the render shows, the one
`ui.Again` gave or else the decoded one, its file fields and sensitive
fields cleared, else `initial` whole, its file fields and sensitive fields
included. `f.Pending()` SHALL be false and
`f.Failed()` empty on the server. Outside a failed submission of `f` the
errors SHALL be empty.
In the browser `f.Values` and `f.Field` SHALL give what the server's page of
the same state gives ("The browser renders a failed submission as the server's
page does"). A value that did not parse SHALL be zero in `f.Values`, `nil` for
a pointer, and the text sent in `Field`, on the server and in the browser
alike. A text has no limit of its own: a submission over the form's limits is
refused whole (413) and gives nothing back.

#### Scenario: Edit form
- **WHEN** a page renders `{{ v := edit.Values(Profile{Name: user.Name}) }}` on a GET
- **THEN** `v.Name` is the user's name

#### Scenario: Values after failure
- **WHEN** the same page renders for a failed submission with `Name=Ann`
- **THEN** `v.Name` is `Ann`

#### Scenario: Another form on the page
- **WHEN** a page holds forms `a` and `b` and `a` failed
- **THEN** `b.Error("X")` is empty and `b.Values(init)` is `init`

#### Scenario: Rows after failure
- **WHEN** a page renders for a failed submission of three rows whose second has `Items.1.Description=Hose&Items.1.Quantity=abc`
- **THEN** `v.Items` holds three rows, the second with `Description` `Hose` and `Quantity` 0, and `f.Error("Items.1.Quantity")` is `is not a whole number`

#### Scenario: Values given by Again
- **WHEN** the function appends an empty row to two submitted rows and returns `ui.Again(in)`
- **THEN** `v.Items` holds three rows in the page rendered again

#### Scenario: File field in the input of Again
- **WHEN** a form with `Avatar *multipart.FileHeader` receives a file and its function returns `ui.Again(in)`
- **THEN** `f.Values(init).Avatar` is `nil` in the page rendered again

#### Scenario: The initial value is given whole
- **WHEN** a page of a form with a text field, a stored file field and a sensitive field renders `f.Values(initial)` with every field set, on a GET
- **THEN** the page shows the text, the stored file's reference and name, and the sensitive field as set in the initial value (`ui` `TestFormValuesOfAFormWithFilesAndSecrets`)

#### Scenario: The shown fields after a refusal
- **WHEN** a submission with `Title` `invalid` (`ui.Invalid`) or `again` (`ui.Again`), a sensitive `Pass` `hunter2` and a stored file token is refused, and the page renders again
- **THEN** the answer is 422 and `f.Values(initial)` gives the `Title` sent, with the stored file and the sensitive field zero, though the function got all three (`ui` `TestFormValuesOfAFormWithFilesAndSecrets`)

#### Scenario: A value that did not parse
- **WHEN** a submission of `Age=9223372036854775808&Rate=1e&Seats=x&Agree=maybe` fails, `Seats` a `*int`
- **THEN** `f.Values` gives `Age` 0, `Rate` 0, `Seats` nil and `Agree` false, and `Field` writes the four texts as sent, on the server's 422 page and in the browser after the answer in place (`browser/testdata/formvalues.json`, `refused numbers: Values gives zero or nil, Field the text as sent`: `ui` `TestFormValuesTable`; `browser/test/form.values.test.mjs`: `after a 422 in place f.Values and f.Field give what the server's page gives (formvalues.json)`)

#### Scenario: A submission over the limits
- **WHEN** a submission in place that asks for values sends a text longer than the form's body limit
- **THEN** the answer is 413 and holds nothing of the text (`ui` `TestFormValuesAsked`)

### Requirement: Showing the form again
`ui.Again(in)` returned by a form's function, alone or joined with
`ui.Invalid` errors, SHALL be a failure that shows the input `in` with the
joined errors, none when alone. A runtime submission SHALL get the 422 of
those errors, `{}` when none, logged as a warning naming the form when none,
once per form in a process. Of several `Again` the first SHALL win. A
`cx.Redirect` SHALL win over it; a `cx.Stay` SHALL NOT change it. Where the
failure travels to the browser (member `o`, of the page's table or of the
answer in place), the input `in` SHALL travel whole, also a field no control
shows, but for sensitive fields, password inputs, stored file fields and file
fields: what the function puts in it is shown to the submitter. In place,
only what the browser renders from `f.Values` and `f.Field` shows that input,
and the warning of an `Again` alone SHALL say so.

#### Scenario: Row added without JavaScript
- **WHEN** the visitor, JavaScript off, submits two rows with the button `<button name="Add" value="true" formnovalidate>` and the function returns `ui.Again(in)` with an empty row appended
- **THEN** the page comes back with 422, three rows, the two rows' text, and no error

#### Scenario: Again with the runtime
- **WHEN** the function returns `ui.Again(in)` alone for a runtime submission that asks for no values
- **THEN** the answer is 422 with body `{"errors":{}}`, a warning naming the form is logged, the form's errors are cleared, and the controls keep their values

#### Scenario: Again with the runtime, repeated
- **WHEN** 100 runtime submissions of one form, asking for no values, each get `ui.Again(in)` alone
- **THEN** each answer is 422 with body `{"errors":{}}`, and the log holds one warning naming the form

#### Scenario: Again with an error
- **WHEN** the function returns `errors.Join(ui.Again(in), ui.Invalid("Items.0.Price", "is required"))` for a document submission
- **THEN** the page comes back with 422, the input `in`, and the error for `Items.0.Price`

#### Scenario: First Again wins
- **WHEN** the function returns `errors.Join(ui.Again(a), ui.Again(b))` for a document submission
- **THEN** the page is rendered with the input `a`

#### Scenario: Redirect before Again
- **WHEN** the function calls `cx.Redirect("/orders")` and returns `ui.Again(in)` for a document submission
- **THEN** the answer is 303 with `Location: /orders`

#### Scenario: Again after a stay
- **WHEN** the function calls `cx.Stay()` or `cx.Stay(ui.KeepValues)` and returns `ui.Again(in)`
- **THEN** the answer is the failure, not the stay answer

#### Scenario: Row removed in the middle without JavaScript
- **WHEN** the visitor, JavaScript off, removes the second of three rows and the function returns `ui.Again(in)` without it
- **THEN** the page comes back with the two rows named `Items.0` and `Items.1`, and sending its fields again is no gap

#### Scenario: Button left to the browser
- **WHEN** the runtime runs and the visitor clicks `<button name="Add" value="true" formmethod="post" formnovalidate>`
- **THEN** the runtime does not handle the submit, the browser posts the form, and the page comes back with the row added

#### Scenario: The function's input travels
- **WHEN** the function raises the `Age` sent as `041` by one, sets a sensitive `Secret`, and returns `ui.Again(in)` joined to an error
- **THEN** the page's `f.Values` and member `o` of the answer in place hold `Age` 42 and the text `42`, and `Secret` `""` with no text (`browser/testdata/formvalues.json`, `ui.Again joined to an error: the function's input, its secrets left out`: `ui` `TestFormValuesTable`)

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
`input` and `change`, so a signal bound to one follows. An answer in place
SHALL never carry what was sent for them.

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

#### Scenario: The answer in place that carries values
- **WHEN** a submission in place that asks for values sends `Name=ann&Secret=hunter2`, `Secret` sensitive
- **THEN** member `o` holds the text of `Name`, the input with `Secret` `""`, and `hunter2` is nowhere in the answer (`browser/testdata/formvalues.json`, `a sensitive field`: `ui` `TestFormValuesTable`)

### Requirement: The outcome of a failed submission in the page's table
The page of a failed submission SHALL carry member `o`, `[NAME, KEY, TEXTS,
INPUT]`, where the browser may render what the failure gives back: where the
render writes a binding, a block or a derived value that captures the form and is from a table
whose translated code, or that of a component it calls, calls `f.Values` or
writes `f.Field`; on a page the browser renders (`ssr=false`) whose view
reaches the form; and while the browser renders views. It goes by the table,
not by the expression. Any other page SHALL NOT carry `o`, a page without a
failure SHALL never carry it, and no page SHALL carry the values of a form
for which the generator withholds them ("An input the generator cannot read
keeps a form's values off the page"). TEXTS SHALL be the texts sent for the
fields the form declares (a field or row that is not declared, and a row
beyond the ones the input holds, left out), as the controls show them, and
INPUT the input with the sensitive fields blank; no text of a password input,
however it is written, SHALL be in either; a stored file field and a file
field SHALL be in neither: the input SHALL travel without them, as every
struct does (`typed-values`), with its other fields. After `ui.Again` the
texts SHALL be the input's values as `Format` writes them, the zero value too
for a field the submission sent and none for a zero value of a field it did
not send, and none for a nil pointer field. The sensitive fields' values
SHALL appear nowhere in the page. They are the submitter's own input, in the
answer to their own request, which is `no-store`.

#### Scenario: A failed submission
- **WHEN** `f` fails with `Title` `t<`, `Password` `hunter2`, `Count` `3x`, `Agree`, `Tags` and an item
- **THEN** the table holds the texts of `Title`, `Count`, `Agree`, `Tags` and `Items.0.Name`, the input with `Password` `""`, the reader reads it back, and `hunter2` appears nowhere; with the default, where nothing reads it, nothing

#### Scenario: Again
- **WHEN** the outcome has no texts, as after `ui.Again`, and the submission sent `Yes`, `Count` and `Plan` but not `Other`
- **THEN** the texts are the input's values formatted: `false`, `0` and `pro`, none for `Other` (`internal/render` `TestAgainShowsAFieldSentAtItsZeroValue`; `internal/coherence/blocks` `TestFormSelectsCoherence`)

#### Scenario: A stored file
- **WHEN** the form has a stored file field and a file field, and fails with `Title` `t`
- **THEN** the texts and the input hold `Title` alone, the reference and the file name are in no text, and the input is not `null`: `"o":[["f","",{"Title":["t"]},{"Title":"t"}]]` (`internal/render` `TestOutcomeMemberLeavesStoredOut`; `browser/testdata/signaltable.json`, `failed submission of a form with a stored file field: the input without it`)

#### Scenario: A 422 page
- **WHEN** a sign-in form whose page renders nothing from the failure in the browser fails with the email `a@b` and the password `hunter2`, with the default and with views on
- **THEN** the first page holds no `"o":`; the second holds `"o":[["uiFormField.signIn","",{"Email":["a@b"]},{"Email":"a@b","Password":"","Again":false}]]` and no `hunter2`

#### Scenario: Where the default setup reads it
- **WHEN** with the default, a page whose binding is from a table that reads `f.Values`, or from one that calls a component of a table that does, and one whose table reads only errors, fail a sign-in with `Password=hunter2`, and are loaded without a failure
- **THEN** the 422 pages of the first two carry `o` without `hunter2`, that of the third and the three pages without a failure carry none (`ui` `TestOutcomeInTheDefaultSetup`)

#### Scenario: What a table reads
- **WHEN** tables call `$.formValues`, `b.formField` or `b.formBound`, or call a component of a table that does, in a circle too, or read only `f.error`, and a component's table is registered after its caller's
- **THEN** all but the last kind count as reading the failure, and the later registration is seen (`ui` `TestReadsOutcome`)

#### Scenario: The pages that carry it
- **WHEN** a render of a failed submission, and one without a failure, has a binding of this form that reads it, a binding of another form, a view in the browser that reaches the form, one that reaches another, a view the server navigates, or nothing
- **THEN** `o` is written for the failed renders with a binding of this form or a browser view that reaches it, and for no other (`internal/render` `TestOutcomeMemberWhereItIsRead`)

#### Scenario: A derived value alone reads it
- **WHEN** a page of which only a derived value reads `f.Values`, no text or block capturing the form, fails with the default, on the page and in place, and the state the derived value also reads changes
- **THEN** the browser's text equals the server's 422 page's with that state, and a fresh page carries no `o` (`internal/coherence/pages` `TestDerivedValues`; `/derivedvalues` in `TestPagesCoherence`)

### Requirement: A password input is never given back
A field written on an `<input type="password" { f.Field(path)... }/>` SHALL
take the kind `password` (in Go and in the browser's `b.formField`, which write
for it what the kind `""` writes: no `value`, whether anything was sent), and be
sensitive in every form of that input, with `ui.Sensitive` or without, and a
row's field so written in every row, whatever control another template writes
it with ("A row's password field is sensitive in every row"). Each
generated file's `init` SHALL register, by the form's input type
(`gen.RegisterPasswords`), the paths of the password inputs its templates write, with `Field` or by hand ("A
password input written by hand is sensitive"), also through components that take the form or the path as parameters,
resolved at their calls and also for a branch the render does not take and for a
row's field in every row. A form of that input, created before or after the
registration, SHALL treat them as sensitive from start-up: member `o` of a 422
page's table and of the answer in place, `f.Values` and the form's descriptor
SHALL follow. A registered
path the input lacks SHALL panic telling to generate again. The render SHALL
still keep out of member `o` a password input it writes that no registration
names (`FormOutcome.NotePassword`), one the finished page holds ("A password
input found in the rendered page is left out") and one the runtime names ("A
submission in place asks for what a failure gives back"). A password input the generator cannot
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

#### Scenario: A registered row password in the answer in place
- **WHEN** a submission in place that asks for values sends `Items.0.Pin=hunter2` and `Items.1.Pin=hunter2`, `Items.0.Pin` registered, beside each row's `Title`
- **THEN** member `o` holds the texts of the titles, the input with each `Pin` `""`, and `hunter2` is nowhere in the answer (`browser/testdata/formvalues.json`, `rows, a sensitive field in each`: `ui` `TestFormValuesTable`)

### Requirement: Password inputs of method components and of controls shown as text
A password input written in a method component SHALL be registered as one
written in a function component. The registration SHALL name the input type
itself, so a type declared inside a function is not marked by the package-level
type of the same name, and a registration made once `ui.Assets` ran SHALL
panic. A name that any password input of a form had SHALL be a password's for that
form (each instance its own) as long as the page lives, a row's in every row.
The runtime SHALL note it when it binds the form, when a render inserts or
changes an element, when the focus or an input reaches the form, and as the
form is sent. It SHALL name these to the server ("A submission in place asks
for what a failure gives back") and give every control of such a name what its
author wrote (nothing, when the author wrote no `value`) after a 422 in place
or a stay that keeps the values, whatever its `type` is at submission, also
one a render put in the place of the password input.

#### Scenario: A method component
- **WHEN** a method component writes `<input type="password" { f.Field("Password")... }/>` in a branch the render does not take, and the form's handler refuses a submission
- **THEN** the outcome holds no value of the field (`internal/templgen/pagetest` `TestMethodPasswordsRegistered`)

#### Scenario: A local type and a late registration
- **WHEN** a function declares a type named as a registered package-level input type, and when passwords are registered after `ui.Assets` ran
- **THEN** the local type's form is not marked (`ui` `TestRegisteredPasswordsLocalType`) and the late registration panics (`ui` `TestRegisterPasswordsAfterStart`)

#### Scenario: A password shown as text
- **WHEN** a control bound as a password input has its type switched to `text` and the submission is answered 422 in place, or stays keeping the values
- **THEN** the control is emptied and `input` and `change` fire (`browser` `form.field.test.mjs`: `a password input shown as text is emptied after …`)

#### Scenario: Added later, then shown as text
- **WHEN** a password input is added to a bound form, is typed in or only takes the focus, is switched to `text`, and the form is answered 422 in place
- **THEN** the submission names `Pin` in `X-Templstack-Values` and the control is emptied (`browser` `form.passwords.test.mjs`: `a password input added later, typed in, then shown as text is withheld and emptied`, `one shown as text before anything is typed is too: the focus that comes first notes it`)

#### Scenario: Added later and never touched, and a text input
- **WHEN** a password input added later holds a `value` and is sent untouched, and in another form a text input added later is typed in
- **THEN** the first is named in the header, the second is not and keeps its text (`browser` `form.passwords.test.mjs`: `one added later with a value and never touched is noted as the form is sent`, `a text input is not: what was typed stays`)

#### Scenario: A block writes a text input in its place
- **WHEN** a block writes `Pin`, or `Users.0.Pin`, as a password input or as a text input, and the text input typed in is another element, after a password input the form held from the start or one shown only meanwhile and never touched
- **THEN** the header is `1` and that name, and the control is emptied after the 422 (`browser` `form.passwords.test.mjs`: `Pin: a text input a block writes in place of the password input is a password's`, `Pin: so is one after a password input the block showed only meanwhile, never touched`, and both for `Users.0.Pin`)

#### Scenario: Another row and another name
- **WHEN** `Users.0.Pin` was a password input, and text inputs `Users.3.Pin` and `Users.0.Name` are added and typed in
- **THEN** the header is `1 Users.0.Pin`, `Users.3.Pin` is emptied and `Users.0.Name` keeps its text (`browser` `form.passwords.test.mjs`: `a row's name noted in one row is a password's in every row, and another name is not`)

### Requirement: A failed submission shows optional values alike on the server and in the browser
Member `o`, of the table of a page that shows a failed submission and of the
422 answer to a submission in place, SHALL hold the form's input with `null` for a pointer field that is nil (a control
absent or empty) and the value of one made (`false`, `"0"`, `"1.5"`), and `null`
for a sensitive pointer field, as the view's `f.Values` decodes it.

#### Scenario: The input in member o
- **WHEN** a form with `Title`, `News *bool`, `Count *int`, `Rate *float64` and a sensitive `Pin *int` fails with every choice nil and a `Pin`, with `false`, `0` and `1.5`, and with `true` and `-1`
- **THEN** the member holds the input `{"Title":"a","News":null,"Count":null,"Rate":null,"Pin":null}`, `{"Title":"","News":false,"Count":"0","Rate":"1.5","Pin":null}` and `{"Title":"","News":true,"Count":"\u002d1","Rate":null,"Pin":null}` (`internal/render` `TestOutcomeMemberOptionalValues`)

### Requirement: Forms and raw HTML in a render the browser makes
The builder of a render in the browser SHALL write, once `formRender.js` is
loaded, `{ f.Attrs()... }` (`formAttrs`: `method="post"`, the action, the
`enctype` of a multipart form and the marker `data-ts-form`), `{ f.Field(path)...
}` (`formField`, with the generator's kind: `value`, `hidden`, `checked`, `name`
or empty), `{ f.ErrorFor(path)... }` (`errorFor`: `aria-live="polite"` and the
id, the id alone when quiet) and `@templ.Raw(s)` (`raw`: `s` unescaped), byte
for byte as the server's templ code writes them, and the translated
`f.Values(initial)` (`$.formValues`) and `f.At(key)` (`$.formAt`). A form
without a descriptor in the page's table SHALL fail the render. A field SHALL
show, while its instance shows an error for its path, `aria-invalid` and
`aria-describedby`; while the form holds a failed submission (member `o` of the page's table, or
of the last 422 answered in place) it SHALL give back what was sent: `value` from the first text sent (a hidden
input only when it is not empty), `checked` where the texts sent hold the
element's own value; `f.Values` SHALL give back the input of that submission,
decoded as the type, else the initial values. `f.At` SHALL refuse, with a
panic naming the form, a key that is not 1 to 128 bytes of UTF-8 without
control characters, and an instance that has a key already. A `<script>`
element in `templ.Raw` SHALL be reported once in development, never in
production: it runs on a first load, never after a render in the browser. The
marker of a form SHALL grow only as far as the form needs, as the server's
`FormDescriptor.Marker` writes it. The generator writes `b.formAttrs`,
`b.formField`, `b.errorFor`, `b.raw`, `$.formValues` and `$.formAt` for the
constructs of "Forms in a view or a block" and "templ.Raw in a view or a
block" (`page-views`).

#### Scenario: The server's markup
- **WHEN** the browser writes `f.Attrs()`, `f.Field(path)` of each kind and `f.ErrorFor(path)` for the forms of `formrender.json`
- **THEN** each equals the server's, which `ui/formrender_test.go` writes (`UPDATE_GOLDEN=1`)

#### Scenario: A view navigation's address
- **WHEN** a form's attributes are written in a view navigation to `/next?a=1` while `/on/screen` is shown
- **THEN** the action is `/next?a=1&_form=NAME`

#### Scenario: A form without a descriptor
- **WHEN** a render writes the attributes of a form the table carries no descriptor of
- **THEN** it fails with `no descriptor`

#### Scenario: Errors shown
- **WHEN** the instance shows errors for `Title`
- **THEN** its field has `aria-invalid="true"`, `aria-describedby` and a marker that carries the errors, and a field with no error has none of them

#### Scenario: A failed submission's controls
- **WHEN** the page shows a failed submission that sent `Title`, `Agree=on` and `Tags=x,y`
- **THEN** the controls give back `value`, `checked` and `checked` for the matching own values, a hidden input without a text has none, and `f.Values` gives back the input

#### Scenario: f.At and its refusals
- **WHEN** `f.At` is given `a b/é` or 128 bytes, or `""`, 129 bytes, a control character, `U+0085` or a lone surrogate, or an instance with a key
- **THEN** the first two bind the instance, and each of the others panics naming the form; `U+2028` is no control character

#### Scenario: Raw HTML
- **WHEN** `templ.Raw` writes markup with a script element, in production and in development, twice
- **THEN** the markup is written as it is, production says nothing, and development reports it once

#### Scenario: The marker's growth
- **WHEN** a form has no direct fields, no sensitive fields, no shards and no resources, is multipart, has an instance key, or declares shards or resources
- **THEN** its marker is `[NAME]`, `[NAME, LIMIT]`, `[NAME, LIMIT, KEY]` or the longer form up to `[NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES]`, as the server's

#### Scenario: Field and Values after a 422 in place
- **WHEN** each case of `browser/testdata/formvalues.json` is answered in place with its `o`
- **THEN** `formField` writes the first text sent of each field as `value`, none where there is none, and `f.Values` gives the case's input (`browser/test/form.values.test.mjs`: `after a 422 in place f.Values and f.Field give what the server's page gives (formvalues.json)`)

## ADDED Requirements

### Requirement: A submission in place asks for what a failure gives back
Once the application's code renders a form or its values in the browser
(`formRender.js` loaded), and only then, the runtime SHALL send with a
submission in place the header `X-Templstack-Values`: `1`, then, separated by
spaces, the names that password inputs of the form have had ("Password inputs
of method components and of controls shown as text") and that its list of
sensitive fields does not name, a row's once for all rows. To a refused submission whose
header starts with `1` the server SHALL answer with member `o` beside
`errors`, as the table of a 422 page writes it, the key of an instance
included, without the named fields, a row's in every row; to any other
header, and to none, with `errors` alone. The header SHALL only withhold: it
is read after the function ran and changes neither the function's input nor
the errors. A name that is no field of the form SHALL be left aside. A
document submission SHALL NOT be affected by the header. The answer SHALL be
`no-store`. A 422 whose `o` is not the one outcome the server writes, or is
another form's or instance's, SHALL fail the submission with `malformed
response`, showing none of its errors or values.

#### Scenario: The header
- **WHEN** forms without password inputs and with them (a sensitive one, a row's sensitive one, one typed `PassWord`, one a toggle made text, a row's second, and names that are empty or no path) are submitted
- **THEN** the headers are `1` and `1 Pass Items.0.Code` (`browser` `form.values.test.mjs`: `a submission asks for the values and names the password controls the form's list does not`)

#### Scenario: No code that renders forms
- **WHEN** `formRender.js` is not loaded and a form is submitted and answered 422
- **THEN** no `X-Templstack-Values` is sent and the errors show (`browser` `form.values.test.mjs`: `without formRender.js a submission asks for no values`)

#### Scenario: Names the server withholds
- **WHEN** a submission in place names `Pass` and `Items.0.Code`, which no list of the form names, and sends `hunter2` in them, in a second row's `Code` too
- **THEN** member `o` holds neither a text nor a value of them (`browser/testdata/formvalues.json`, `password controls the form's list does not name, one in a row`: `ui` `TestFormValuesTable`)

#### Scenario: Names that are none, an instance, and a document
- **WHEN** the header names fields the input lacks, a rows field, a path without its index and one of 300 bytes, for the instance of key `k 1`, and a document submission carries the header
- **THEN** `o` carries the key `k 1` and no sensitive text, and the document's answer is the page (`ui` `TestFormValuesAsked`)

#### Scenario: A malformed outcome
- **WHEN** a 422 carries an `o` of another form or key, with texts that are no lists, of two elements, empty, an object, `null` or a string
- **THEN** `Failed()` reads `malformed response`, no error shows and `f.Values` gives the initial value (`browser` `form.values.test.mjs`: `an answer whose values are malformed, or another form's, is a malformed response`)

### Requirement: The browser renders a failed submission as the server's page does
After a 422, what a template reads from the form's values (`f.Values`,
`f.Field`) and the browser renders SHALL equal what the server's 422 page of
the same state shows, on that page and after an answer in place, with the
default setup as with views on and in development. An expression or a block
that calls them SHALL follow each answer in place, the errors and the values
changing together. A local that holds the result (`{{ v := f.Values(in) }}`)
is the server's value and SHALL NOT change in the browser.

The form SHALL hold the failed submission until an answer shows another state:
an edit, `f.Reset()`, a submission under way, and one that fails without an
answer of the form (network, timeout, 500) SHALL keep it; another 422 SHALL
show the new one, and a 422 without `o` none; a stay, with `ui.KeepValues`
too, and a redirect SHALL give the initial values, and so SHALL a 422 of a
direct upload's hook, the form itself not being submitted. With
`ui.KeepValues` after a 422 page, a control the visitor did not change holds
the submitted value in its `value` attribute only: when a block renders it
again it shows the initial value, as a load of the page would; a control they
changed, or one no block renders again, keeps its text.

#### Scenario: Server and browser render alike
- **WHEN** a form with a text, a number, a sensitive field and rows with a password fails in three ways, as a document and in place, and blocks and texts over `f.Values` and `f.Field` are rendered in the browser again, after a state changed or a block was inserted, with the default, with views on and in development
- **THEN** their content equals the server's 422 page's with those states, a fresh page carries no `o`, and no answer holds the password (`internal/coherence/pages` `TestFailedValues`; `/failedvalues` in `TestPagesCoherence`)

#### Scenario: What reads the values follows each answer
- **WHEN** a form is refused with `ann`, then with `bob`, then stays
- **THEN** a text over the error and `f.Values` shows the initial value, then `is taken:ann`, `is short:bob` and the initial value again, with no state in between (`browser` `form.values.test.mjs`: `what reads the values follows each answer, with its errors`)

#### Scenario: States after a failure
- **WHEN** after a 422, of a document or in place, comes an edit, `f.Reset()`, a submission under way, a network error, a 500, a 422 without values, a stay, a stay that keeps the values, or a redirect
- **THEN** `f.Values` gives the failed submission for the first five and the initial value for the other four (`browser` `form.values.test.mjs`: the tests `… after a 422 page: f.Values gives …` and `… after a 422 in place: f.Values gives …`)

#### Scenario: Kept values after a 422 page
- **WHEN** a 422 page is submitted again, answered with a stay that keeps the values, and a block then renders two of its controls again, one of which the visitor had changed
- **THEN** before the block all three controls keep their text, `f.Field` writes no `value`, and after it the changed one keeps its text, the unchanged one is empty and the one not rendered keeps the submitted value (`browser` `form.values.test.mjs`: `after a 422 page and a stay that keeps the values, a control rendered again shows the initial value unless the visitor changed it`)

### Requirement: A password input written by hand is sensitive
An `<input>` whose type may be `password`, the word in any case, with a
constant `name` (a constant, or `f.Name` with constant parts, a row's field
with its index), written inside the element that spreads `f.Attrs()`, in a
branch or a loop, among the children given to a component, or in a component
of the same package that it calls, whose parameters are followed to the call,
SHALL register that name by the form's input type as a password input written
with `Field` is ("A password input is never given back"): the field is
sensitive in every form of that input. A name that is no field of the input,
an input without a name, one outside the form's element and one of another
type SHALL register nothing. A component of another package, a method
component, children given to a component that writes the `<form>` itself, a
shard inside the form and raw HTML are not followed. Where the generated code
cannot name the form's input type (generic, declared in a function,
unexported in another package), nothing SHALL be registered or withheld,
`templstack generate` SHALL print a note that names `ui.Sensitive`, and no
block or view SHALL stop for the hand-written input, also through a generic
form helper; `f.Field` of a password input stops as before.

#### Scenario: What registers
- **WHEN** templates write password inputs by hand with a constant name, in a branch, with a type or a name that a condition chooses, in a loop by `f.Name`, in a component of the package, among a component's children, in two forms, in a generic form's component, and beside a spread or a bound `type` after a written `type="password"`, and others outside the form, of another type, without a name or with a name that is no field
- **THEN** each file registers the former's paths under its form's input type and none of the latter's (`internal/templgen` `TestLiteralPasswords`)

#### Scenario: Nowhere in the 422 page
- **WHEN** a page whose form writes `Pin` by hand, rows' `Pin` through a component and `Hidden` in a closed block fails on a document submission with `hunter2` in each, with the default
- **THEN** the page holds no `hunter2`, member `o` holds the other values, and the descriptor lists `Hidden`, `Pin` and `Users.Pin` as sensitive (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.literal`)

#### Scenario: An input type that cannot be named
- **WHEN** a form of a generic input type writes password inputs by hand, with constant names or a computed one, itself or through a generic form's component
- **THEN** nothing is registered or withheld and one note at each says that it cannot be registered, names the input type and `ui.Sensitive` (`internal/templgen` `TestLiteralPasswords`, the rows `an input type without a name`, `a computed name there`, `a generic form's, of such a type`)

#### Scenario: A block that calls such a form
- **WHEN** a block calls a generic form with a hand-written password input, with a form of a named input type and with one of a generic type
- **THEN** generation gives no warning of a stopped block for either (`internal/templgen` `TestLiteralPasswordOfUnnamedTypeBuilds`)

### Requirement: An input the generator cannot read keeps a form's values off the page
Where an `<input>` in a form's element, read as above, has a name and may be a
password input, and its type, or its name, is one the generator cannot read (a
computed expression, attributes passed in, a computed attribute name; a
computed name alone beside `f.Field`, which gives the name, does not count),
the generated file SHALL withhold the values of every form of that input type
(`gen.WithholdValues`): the page of a failed submission SHALL carry no `o` for
them, also while the browser renders views, so the browser renders the initial
values again. The answer in place SHALL still carry `o`, without the fields
the runtime names. `templstack generate` SHALL print a note at each such
input, changing neither the exit status nor the other output. A registration
after `ui.Assets` ran, or of a value that is no nil pointer, SHALL panic. A form
whose input type the generated code cannot name has nothing to withhold by ("A
password input written by hand is sensitive").

#### Scenario: What withholds
- **WHEN** a form writes a password input with a computed name, an input with a computed type, a reactive type alone, attributes passed in, attributes beside `Field` that write `type="password"`, or a computed attribute name, and others whose written attributes settle a type other than password
- **THEN** the first ones generate `WithholdValues` for the input type with one note at each input, the others neither (`internal/templgen` `TestLiteralPasswords`)

#### Scenario: The note
- **WHEN** `templstack generate` reads a form with a password input of a computed name, and another package with a constant one
- **THEN** the exit status is 0 and standard error holds one note, at the input, saying that every form of that input type keeps its values from the browser on the page of a failed submission (`cmd/templstack` `TestWithheldValuesNote`)

#### Scenario: The page and the answer in place
- **WHEN** a form of a withheld input type fails on a document submission while the browser renders views, and in place with the header `1 Pin`, and another form fails too
- **THEN** the first page has no `o` and no password, the other form's page has `o`, the answer in place has `o` without `Pin`'s text, and a value that is no nil pointer panics (`ui` `TestWithheldValues`; that the runtime names the control: `browser` `form.values.test.mjs`, `a submission asks for the values and names the password controls the form's list does not`)

#### Scenario: A name known at run time, in a closed block
- **WHEN** a page's form has, in a closed block, a password input whose name a function gives, and fails with the default
- **THEN** the page holds neither the password nor `o` (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.loose`)

### Requirement: A password input found in the rendered page is left out
Before the page of a failed submission writes its table, the server SHALL scan
the finished HTML for password inputs, however they were written (by hand, by
Go code, in raw HTML, the type in any case and the name escaped, one inside
`noscript` too), and leave each named field, a row's in every row, out of
member `o`, without a panic when the render showed it otherwise. A password
input SHALL withhold from the form it stands in, told by the name in the form
element's marker, any instance of it, and not from another form. One that
stands in no form of the framework (outside a form, in a form without a marker
of the page's token), in a `<template>`, or that carries a `form` attribute
SHALL withhold from every form. The other values SHALL travel. A field that
only this scan or the runtime's header finds is real in the server's
`f.Values` and withheld from the browser's: written with `f.Field` or with a
constant `name` in the form, both sides agree, and the template must not write
it back. A control that was never a password input on the page, in a form for
which generation could register nothing, still travels: `ui.Sensitive` covers
it.

#### Scenario: Raw HTML
- **WHEN** a form's page holds, through `templ.Raw`, `<INPUT TYPE='PassWord' name="P&#105;n">` and a password input inside `noscript`, and fails with `hunter2` in both fields
- **THEN** the page holds no `hunter2` and member `o` holds the other values (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.raw`)

#### Scenario: A field shown otherwise too
- **WHEN** a page shows `Pin` with `Field` as a text control and holds, outside every form, a password input of `Pin` by hand, with a password input of a name that is no field and one inside a comment
- **THEN** `Pin` is left out of member `o` without a panic, and the fields of the other two travel (`ui` `TestPasswordFoundAfterField`)

#### Scenario: Where the input stands
- **WHEN** a password input `Pin` stands in the form `f`, in an instance of it, in another form, in another's `noscript`, outside every form, in a form without a marker or with a forged or broken one, with a `form` attribute, in forms nested as the HTML parser reads them, or in a `<template>`
- **THEN** `Pin` of `f` travels only where the input stands in another marked form, and `Code` always does (`internal/render` `TestPasswordInputsByForm`)

#### Scenario: Two forms that share a field name
- **WHEN** a page holds a form with a password input `Code` and another with a text input `Code`, and each fails
- **THEN** the second's `o` holds `Code`, the first's holds neither its text nor its value (`ui` `TestPasswordInputOfAnotherForm`)

### Requirement: Development tells of a value that travels without a control
In development the server SHALL log, once per form, the fields whose non-empty
text member `o` of a 422 page holds although the page renders no control of
that instance named so, a row's once without its index, with the form's name,
the advice to name a secret in `ui.Sensitive`, and no value. Production SHALL
NOT log it.

#### Scenario: Once, in development
- **WHEN** a failed submission sends `Extra=x`, for which the page renders no control, in production, then in development with `Extra` empty, then twice with a value
- **THEN** one warning is logged, in development, naming `Extra` and the form and no value (`ui` `TestUnshownFieldsLogged`)

#### Scenario: What counts as a control
- **WHEN** a page renders no control, controls of another form, inputs, selects, textareas and buttons of the form's names, or a password input and an element that is no control
- **THEN** the unshown fields are all, all, none, and the two row fields, and none when `o` does not travel (`internal/render` `TestUnshownFields`)
