## ADDED Requirements

### Requirement: A form declares its time limit
`ui.NewForm` SHALL take an optional `ui.TimeLimit(d)` among its options. It
SHALL set how long the browser waits for the answer of a submission in place,
as "A form submission in place has a time limit" of `browser-runtime` says,
in whole milliseconds rounded down; for a submission with files it SHALL set
the wait for the answer once the body is sent, not the stall rule.
`ui.TimeLimit(ui.NoLimit)` SHALL lift it. A duration out of the range of
procedures' (1 ms to 2^31-1 ms, else `ui.NoLimit`) and a second
`ui.TimeLimit` SHALL panic at start-up with a message naming the form
(`ui: form "x": ...`), and the form SHALL NOT be registered. The limit SHALL
travel as the eighth member of the form's marker `data-ts-form` and of its
descriptor, in milliseconds or `-1` for `ui.NoLimit`, and nothing for the
default: a form without it writes neither, so a page rendered without it is as
it was. The runtime SHALL refuse a marker or a descriptor whose eighth member
is `0`, below `-1`, above 2^31-1 or not a whole number, and skip the form.

#### Scenario: Marker and descriptor of limited forms
- **WHEN** a form is declared with `ui.TimeLimit(2*time.Minute)`, another with `ui.TimeLimit(ui.NoLimit)` and a third without
- **THEN** the marker of the first ends with `120000`, the second with `-1`, and the third is its name alone; the descriptors read the same eighth member and the third has seven (`ui` `TestFormTimeLimitMember`)

#### Scenario: Out of range or twice
- **WHEN** a form is declared with `ui.TimeLimit(-time.Second)` or with two `ui.TimeLimit`
- **THEN** the program panics while starting, naming the form (`ui: form "x": ui.TimeLimit(-1s) is out of range`, `ui: form "x" is declared with 2 ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

#### Scenario: The server reads a descriptor of eight members
- **WHEN** a signal table holds the descriptors `["f",false,0,null,null,null,null]`, the same with `300` or `-1` as the eighth member, and the same with `0`, `-2`, `1.5`, `"300"` or a ninth member
- **THEN** the first three are accepted and the others refused, and a descriptor with `TimeLimit: 300` writes a marker of eight members (`internal/render` `TestFormDescriptorTimeLimit`)

#### Scenario: The browser reads descriptors and markers
- **WHEN** the browser reads the table's descriptors with `300`, `-1`, `0`, `-2`, `2^31`, `1.5`, `"300"` and `null` as the eighth member, and binds forms whose marker ends with `300`, `-1`, `0` and `-2`
- **THEN** `300` and `-1` are read and the others refused, a marker with `300` or `-1` binds and one with `0` or `-2` is skipped with a console error, and a form's marker is its entry with every list written before the limit (`browser` `limit.wire.test.mjs`: `a form descriptor of eight members holds a time limit`, `a form marker whose limit is 0 is malformed and skipped: 0 is no form's limit, -1 is none`, `a form's marker carries its limit last, with every list before it`)

## MODIFIED Requirements

### Requirement: Failed enhanced submission
Any other answer, a malformed 422 body, a network error, or an answer not read
whole within the form's time limit SHALL set `Failed()` as for procedures
(`status N`, `network`, `timeout`, `malformed response`, `stale page` for a
page of another build the visitor kept) and keep the errors shown; a redirect
destination the navigation refuses SHALL set `redirect refused`, and a
submission over the limits `too large`. A submission stopped by `f.Cancel()` or
by the release of its page (`form-uploads`) SHALL NOT set `Failed()`. A
`timeout` SHALL leave `Pending()` false and the visitor free to submit again,
and SHALL NOT be sent again by the runtime ("A form submission in place has a
time limit" of `browser-runtime`).

#### Scenario: Server failure
- **WHEN** the answer is 500
- **THEN** `Failed()` is `status 500` and the errors shown before stay

#### Scenario: Stopped by the visitor
- **WHEN** a handler calls `f.Cancel()` while the request is under way
- **THEN** `Failed()` stays empty and the errors shown before stay

#### Scenario: No answer within the limit
- **WHEN** a submission has no answer for 30 seconds
- **THEN** `Failed()` reads `timeout`, `Pending()` is false, one `templstack:error` with `{ kind: "form", name: "add", status: 0, reason: "timeout" }` is dispatched, and a second submit is sent (`browser` `form.limit.test.mjs`: `a submission without an answer fails with timeout at 30 s; a second submit is sent`)

### Requirement: Descriptors of the forms of a page in its table
A page's signal table SHALL carry member `d`, the descriptors of the forms
the render used and, while the browser renders views (in development, or
when the page data request is served, or for a route the browser renders
whatever the setting), of the forms the route's view reaches that are placed for
the render's request (the check of the server's render, `FormPlaced`, and of a
view navigation, `viewFormsPlaced`), each once, sorted by name, as `[NAME,
MULTIPART, LIMIT, DIRECT, SENSITIVE, SHARDS, RESOURCES]` with `null` for a list
the form does not declare, and a last member TIMELIMIT (`ui.TimeLimit`, "A form
declares its time limit") only for a form that declares one; the table's
reader SHALL read it back. A form of a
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
