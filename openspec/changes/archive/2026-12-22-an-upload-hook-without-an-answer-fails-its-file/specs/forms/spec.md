## MODIFIED Requirements

### Requirement: A gate tells the form a POST addresses
`ui.FormName(r)` SHALL return the name a `POST` asks for in the `_form` of its
query, the first value, read as the framework reads it, from the method and the
query alone and never from the body, and `""` for any other request: a `GET`,
a `HEAD`, a `POST` without `_form` or with an empty one, except for the request
a page hands `ui.ProblemText`'s function while it words a direct form's fields
(requirement "A page words a direct form as that form" of `direct-uploads`),
for which it SHALL return that form's name whatever the method and the query. A `POST` of a direct
upload's hook (`_upload`) that carries `_form` SHALL get that name; one
without `_form` names no form, the framework answers it before any middleware,
and `FormName` returns `""`. A page data request that is sent with `_form` SHALL
get the name too, though the framework serves it as a data request and runs
no form: a gate then refuses more than it must, never less. A gate that admits
a public page by its path SHALL use it to admit only that page's own forms,
because a form is submitted to any page whose request ran the middleware of the
form's package ("Forms are guarded by their package's middleware"): admitting
a path admits every form its chain covers. The framework does not check that
the page shows the form.

#### Scenario: The name of a POST
- **WHEN** `FormName` is asked about `POST /login?_form=a`, `POST /login?_form=a&_form=b` and `POST /login?_upload=begin&_form=a`
- **THEN** each is `a` (`ui` `TestFormNameOfRequest`)

#### Scenario: Requests that address no form
- **WHEN** `FormName` is asked about `GET` and `HEAD` of `/login?_form=a`, `POST /login`, `POST /login?_form=` and `POST /login?_upload=begin`
- **THEN** each is `""` (`ui` `TestFormNameOfRequest`)

#### Scenario: A page data request without a form name
- **WHEN** `FormName` is asked about a page data request (`POST /login` with the data header set) whose query carries no `_form`
- **THEN** it is `""` (`ui` `TestFormNameOfRequest`)

#### Scenario: The body is not read
- **WHEN** `FormName` is asked about a `POST` whose body holds `_form=body`
- **THEN** the body is unread and `r.Form` unset (`ui` `TestFormNameOfRequest`)

#### Scenario: The form a page words
- **WHEN** a page words the stored file fields of `formsDirect` for a function that calls `FormName(cx.Request())`, on a request `POST /x?_form=formsDirectNoSign`, and `FormName` is then asked about that request itself
- **THEN** the function is told `formsDirect` for each field and the request's own answer is still `formsDirectNoSign` (`ui` `TestFormNameOutsideTheWording`, `TestUploadTextsNameTheirForm`)

#### Scenario: A gate admits a public page's own form only
- **WHEN** a gate at the root admits `/login` by its path and, for a `POST` there, only the forms its list names (`uiFormNameTest.login`), and `POST /login?_form=uiFormNameTest.close` (a form of the signed-in pages), the upload hook `POST /login?_upload=begin&_form=uiFormNameTest.direct` and `POST /login?_form=uiFormNameTest.login` arrive
- **THEN** the first two answer 403 from the gate, no function runs and no upload begins, and the third answers 303 and its function runs (`ui` `TestFormNameGate`)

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
descriptor, in whole milliseconds from 1 to 2^31-1, `0` for `ui.NoLimit` (no
payload carries a negative number: "A payload in an HTML comment is JSON after
unescaping" of `page-rendering`), and nothing for the default: a form without
it writes neither, so a page rendered without it is as it was. The runtime and
the server's reader of a table SHALL read `0` as no limit, which sets no timer,
and SHALL refuse a marker or a descriptor whose eighth member is below 0,
above 2^31-1 or not a whole number, and the runtime SHALL skip the form; a `null` SHALL be read as the default
only before a ninth member, the action of a form declared with `ui.Action`
(requirement "The marker and the descriptor carry the action"), and before a
tenth, the hook limit of its direct uploads ("A form's direct uploads declare
how long their hooks wait" of `direct-uploads`), where the limit is as strict
otherwise.

#### Scenario: Marker and descriptor of limited forms
- **WHEN** a form is declared with `ui.TimeLimit(2*time.Minute)`, another with `ui.TimeLimit(ui.NoLimit)` and a third without
- **THEN** the marker of the first ends with `120000`, the second with `0`, and the third is its name alone; the descriptors read the same eighth member and the third has seven (`ui` `TestFormTimeLimitMember`)

#### Scenario: Out of range or twice
- **WHEN** a form is declared with `ui.TimeLimit(-time.Second)` or with two `ui.TimeLimit`
- **THEN** the program panics while starting, naming the form (`ui: form "x": ui.TimeLimit(-1s) is out of range`, `ui: form "x" is declared with 2 ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

#### Scenario: The server reads a descriptor of eight members
- **WHEN** a signal table holds the descriptors `["f",false,0,null,null,null,null]`, the same with `300`, `0` or `2147483647` as the eighth member, and the same with `-1`, `-2`, `2147483648`, `1.5`, `"300"` or a ninth member that is no action
- **THEN** the first four are accepted and the others refused, and a descriptor with `TimeLimit: 300` writes a marker of eight members (`internal/render` `TestFormDescriptorTimeLimit`)

#### Scenario: The browser reads descriptors and markers
- **WHEN** the browser reads the table's descriptors with `300`, `0`, `-1`, `-2`, `2^31`, `1.5`, `"300"` and `null` as the eighth member, and binds forms whose marker ends with `300`, `0`, `-1` and `-2`
- **THEN** `300` and `0` are read and the others refused, a marker with `300` or `0` binds and one with `-1` or `-2` is skipped with a console error, and a form's marker is its entry with every list written before the limit (`browser` `limit.wire.test.mjs`: `a form descriptor of eight members holds a time limit`, `a form marker whose limit is negative is malformed and skipped: 0 is none`, `a form's marker carries its limit last, with every list before it`)

#### Scenario: No limit in a table comment
- **WHEN** a table comment holds the descriptors of a form declared with `ui.TimeLimit(ui.NoLimit)`, one with `300` and one without a limit
- **THEN** the comment's text holds no `-` and is JSON, the descriptors end with `0`, `300` and the seventh member, the server's reader takes it, the marker of the first has `0` as its eighth member, and the browser reads the first as no limit, the second as 300 ms and the third as the default (`internal/render` `TestFormLimitInComment`; `browser` `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`)

### Requirement: The marker and the descriptor carry the action
The marker `data-ts-form` of a form declared with `ui.Action` SHALL be
`[NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES, TIMELIMIT, ACTION]`
and its descriptor in the page's table `[NAME, MULTIPART, LIMIT, DIRECT,
SENSITIVE, SHARDS, RESOURCES, TIMELIMIT, ACTION]`: the action is the ninth
member, as declared, after the time limit, which is `null` for the default
(only before an action), `0` for `ui.NoLimit` and never a negative number. A
form without an action SHALL write neither, byte for byte as before. Both
sides SHALL accept a marker and a descriptor of nine members whose time limit
is `null` or from `0` to 2^31-1 and whose action is a path of the page's
origin (starts with one `/`, no backslash, no `#`, printable ASCII without a
space), and refuse the others, a marker or a descriptor of eight members
whose eighth is `null` among them. A tenth member, the hook limit of the form's
direct uploads ("A form's direct uploads declare how long their hooks wait" of
`direct-uploads`), follows the action, which is `null` there for none, as the
time limit is before an action: a marker or a descriptor of ten members is
accepted on both sides as that requirement says, and one of eleven refused. The
runtime SHALL wait the default for a `null`, set no timer for a `0`, and never
set a timer of 0 ms.

#### Scenario: Marker and descriptor with an action
- **WHEN** the descriptors of forms with the actions `/` (the default limit), `/?save` (`ui.NoLimit`, multipart, limit 9, key `k`) and `/a` (300 ms) are written, and those of forms without an action
- **THEN** the markers are `["f",0,"",[],[],[],[],null,"/"]`, `["f",9,"k",[],[],[],[],0,"/?save"]` and `["f",0,"",[],[],[],[],300,"/a"]`, the descriptors `["f",false,0,null,null,null,null,null,"/"]`, `["f",true,9,null,null,null,null,0,"/?save"]` and `["f",false,0,null,null,null,null,300,"/a"]`, and the forms without an action `["f"]`, `["f",0,"k",[],[],["s"],[],300]` and `["f",false,0,null,null,null,null]` as before (`internal/render` `TestFormDescriptorAction`)

#### Scenario: The limit before an action, declared
- **WHEN** forms are declared with `ui.Action("/open"), ui.TimeLimit(ui.NoLimit)`, with `ui.Action("/")` alone and with `ui.Action("/?save"), ui.TimeLimit(2*time.Second)`, and a page's table comment holds descriptors with an action and each limit
- **THEN** their markers and descriptors end with `0,"/open"]`, `null,"/"]` and `2000,"/?save"]`, and the comment and each marker escaped as one are JSON (`ui` `TestActionTimeLimitWire`; `internal/render` `TestCommentPayloadsStayJSON`)

#### Scenario: The server reads a descriptor of nine members
- **WHEN** a table holds descriptors whose eighth and ninth members are `null,"/"`, `0,"/"`, `300,"/a/b?x=1"` and `2147483647,"/"`; `null` alone; `"/"` alone; `-1,"/"`, `-2,"/"`, `2147483648,"/"`, and `0` with `""`, `a`, `//evil.example/`, `/\evil.example/`, `https://evil.example/`, `/a#b`, `/a b`, `1` or a tenth and an eleventh member
- **THEN** the first four are accepted and every other is refused, and `2147483647` alone is accepted and `2147483648` alone refused (`internal/render` `TestFormDescriptorAction`)

#### Scenario: The browser reads a descriptor of nine members
- **WHEN** the browser reads a table whose descriptor ends with `null,"/?save"`, `0,"/"`, `2^31-1,"/"` or `2^31-1`, and one that ends with `-1,"/"`, `2^31,"/"`, `2^31`, `null`, `null,"//evil.test/"`, `null,"/\evil.test"`, `null,"https://evil.test/"`, `null,"/a#b"`, `null,5`, `-2,"/"`, `null,"/",-1` or `null,"/",1,2`, and ones that end with `null,"/",1` and `null,null,0` (a hook limit)
- **THEN** the first four and the last two are read and each of the others makes the table malformed (`browser` `formRender.test.mjs`: `a descriptor's action is a same-origin path`)

#### Scenario: The marker's shape
- **WHEN** the browser checks the markers `[...,limit,action]` of nine members with `limit` `null`, `0` or `300` and an action `/`, `/?save`, `/a/b?x=1&y` or `/caf%C3%A9/`, and with a limit `-1`, `-2`, `1.5`, `2^31`, `"300"` or none, with an action `""`, `save`, `//evil.test/`, `/\evil.test/`, `https://evil.test/`, `/a#b`, `/a b`, a tab, `/é`, `1`, `null` or a path of 4097 bytes, a limit `null` of eight members, and markers of ten members `[...,null,ACTION,HOOKLIMIT]` with an action `/` or `null` and a hook limit `1`, with an action `//evil.test/`, `https://evil.test/`, `save` or `""` before it, with a hook limit `-1`, `1.5`, `2^31`, `"1"`, `null` or none, and a marker of eleven members
- **THEN** the first are markers and the others are not, a limit `0` of eight members is one, a marker of ten members is one when its action, as in nine members, is `null` or a path of the page's origin and its tenth is a whole number from 0 to 2^31-1, and the eleventh member is refused (`browser` `formAction.test.mjs`: `a marker of nine members carries a same-origin action`; `form.direct.test.mjs`: `a direct marker binds; a malformed one is skipped`)

#### Scenario: A render in the browser writes the entry
- **WHEN** the descriptor `["f",false,0,null,null,null,null,null,"/"]` and `["f",true,9,null,["P"],null,null,0,"/a"]` (key `k`) are written as markers
- **THEN** the entries are `["f",0,"",[],[],[],[],null,"/"]` and `["f",9,"k",[],["P"],[],[],0,"/a"]` (`browser` `formRender.test.mjs`: `a fixed action is written whatever the address`)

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
it back. A form of a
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

