## ADDED Requirements

### Requirement: A password input is never given back
A field written on an `<input type="password" { f.Field(path)... }/>` SHALL
take the kind `password` (in Go and in the browser's `b.formField`, which write
for it what the kind `""` writes: no `value`, whether anything was sent), and be
sensitive in every form of that input, with `ui.Sensitive` or without. Each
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
runtime SHALL empty every password input, the type in any case, after a 422 in
place or a stay that keeps the values, `ui.Sensitive` or not, and not a control
whose type a visitor made text.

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

### Requirement: formField and errorFor refuse a path outside the grammar
`b.formField(f, path, kind, value)` and `b.errorFor(f, path, bool)` of the
browser's builder SHALL throw, as the server's `Field` and `ErrorFor` panic, for
a path that is no field path (the grammar the server's `ValidFieldPath` reads):
an empty path, one with a colon, a space or a trailing dot, a digits-only row
without a field, a name that begins with a digit, `__proto__`, `constructor`,
a path with a control character, one longer than 256 bytes, or a quote. The
message SHALL read `Field: PATH is no field of the input` (or `ErrorFor:`), and no
name, id or marker SHALL be written from it, so a path that is data (a
component's parameter) never writes the id of another instance's field. A
nested path with a row (`Items.1.Title`) SHALL give the id `ts:NAME:Items.1.Title`.

#### Scenario: Paths outside the grammar
- **WHEN** `formField` of kind `value` or `checked`, and `errorFor`, are given `""`, `title`, `K:Title`, `Title `, `a b`, `Title.`, `Items.1`, `1.Title`, `__proto__`, `constructor`, `Title\u0000`, a path of 257 bytes or `T"x`
- **THEN** each throws `Field: ... is no field of the input` or `ErrorFor: ... is no field of the input`, and `errorFor` of `Items.1.Title` writes ` id="ts:uiFormRender.plain:Items.1.Title"` (`browser` `formRender.test.mjs`: `a path that is no field path fails the render, as the server's panics`)

## MODIFIED Requirements

### Requirement: Descriptors of the forms of a page in its table
A page's signal table SHALL carry member `d`, the descriptors of the forms
the render used and, while the browser renders views (in development, or
when the page data request is served, or for a route the browser renders
whatever the setting), of the forms the route's view reaches that are placed for
the render's request (the check of the server's render, `FormPlaced`, and of a
view navigation, `viewFormsPlaced`), each once, sorted by name, as `[NAME,
MULTIPART, LIMIT, DIRECT, SENSITIVE, SHARDS, RESOURCES]` with `null` for a list
the form does not declare; the table's reader SHALL read it back. A form of a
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
