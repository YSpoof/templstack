## ADDED Requirements

### Requirement: A form declares the address it posts to
`ui.NewForm` SHALL take an optional `ui.Action(path)` among its options. The
form's `action` SHALL then be `path` with `_form=NAME` (and `_key=KEY` for an
instance, `f.At(key)`) appended as `f.Attrs()` appends them, on every render
alike and with the same bytes: the server's page whatever its address, a
shard rendered again, an error page (the not-found page included), the page's
view rendered in the browser, and a render outside HTTP. A form without the
option SHALL be as it was. A submission SHALL be answered as for any form:
without `cx.Stay` and without a redirect the destination SHALL be `path`
without `_form` and `_key` (`/?save` stays `/?save`), a submission without
JavaScript SHALL answer 303 to it, and one that fails SHALL render the page at
`path` with status 422 and the errors in it; in place a failure SHALL answer
the 422 with its errors as data, and `cx.Stay` SHALL answer a stay.
`uitest` and the browser SHALL build the action as the server does (the
shared table `browser/testdata/formaction.json`).

#### Scenario: The action on every render
- **WHEN** a form declared with `ui.Action("/?save")` is rendered for the page `/posts/3?x=1`, for the path `/missing/path`, as a shard rendered again, outside HTTP, and as the instance `k 1`
- **THEN** its `action` is `/?save&_form=refForm.save` each time (`/?save&_form=refForm.save&_key=k+1` for the instance) and its marker ends with `,0,"/?save"]` (`rx/ref` `TestFormRefFixedAction`)

#### Scenario: A form without the option
- **WHEN** a form declared without `ui.Action` is rendered
- **THEN** its marker and its descriptor have no ninth member, and its marker is its name alone when it has no other setting (`internal/render` `TestFormDescriptorAction`; `rx/ref` `TestFormRefFixedAction`)

#### Scenario: The not-found page
- **WHEN** the not-found page of a tree renders the form declared with `ui.Action("/?save")` for `GET /missing/path?q=1`
- **THEN** the answer is 404 and the form's action is `/?save&_form=uiAction.save` (`ui` `TestActionOnTheNotFoundPage`)

#### Scenario: The browser's render writes it
- **WHEN** a view renders in the browser at `/missing/path?a=1` the attributes of a form declared with `ui.Action("/?save")` and a time limit of 2 s, and the server renders that form, its instance `k 1` and a form declared with `ui.Action("/q?a='b\"c")`
- **THEN** the browser writes ` action="/?save&amp;_form=uiAction.save" data-ts-form="TOKEN [&#34;uiAction.save&#34;,0,&#34;&#34;,[],[],[],[],2000,&#34;/?save&#34;]"`, and the server's bytes equal those of the shared fixture (`browser` `formRender.test.mjs`: `a fixed action is written whatever the address`; `ui` `TestFormRenderTable` with `browser/testdata/formrender.json`)

#### Scenario: Both sides build the same action
- **WHEN** each fixed case of `browser/testdata/formaction.json` (`/`, `/?save`, `/a/b?x=1&y` with the key `7 8`, `/caf%C3%A9/`, `/p?`, `/q?a='b"c`) is built by the server's `FixedFormAction` and the browser's `fixedAction`
- **THEN** both give the case's action (`internal/render` `TestFormActionTable`; `browser` `formAction.test.mjs`: `a fixed action is the server's for each fixed case of formaction.json`)

#### Scenario: Where the visitor goes
- **WHEN** a form declared with `ui.Action("/?save")` is submitted with valid values at `/?save&_form=uiAction.save` without JavaScript and in place, and at `/?_form=uiAction.save` without JavaScript
- **THEN** the first answers 303 with `Location: /?save`, the second 204 with `X-Templstack-Redirect: /?save`, and the third 303 with `Location: /` (`ui` `TestActionOneAddress`)

#### Scenario: A failure without JavaScript and in place
- **WHEN** the function answers `ui.Invalid("Email", "is bad")` to a submission at the action
- **THEN** without JavaScript the answer is 422 with the page holding `<p>is bad</p>`, and in place it is 422 with `{"errors":{"Email":"is bad"}}` (`ui` `TestActionOneAddress`)

#### Scenario: A stay
- **WHEN** the function calls `cx.Stay()` for a submission in place at the action
- **THEN** the answer is 204 with the stay header `1` (`ui` `TestActionOneAddress`)

#### Scenario: uitest posts where the browser does
- **WHEN** the target of `/other?x=1` and of `/missing` (and the instance `k 1`) is asked for the form declared with `ui.Action("/?save")`, and of `/a` for one declared with `ui.Action("/")`
- **THEN** the targets are `/?save&_form=uiAction.save`, `/?save&_form=uiAction.save&_key=k+1` and `/?_form=uiAction.direct` (`ui` `TestActionFormTarget`)

### Requirement: An action is checked when the form is created
`ui.Action(path)` SHALL take a local path in its canonical spelling and a
form SHALL be given at most one. Creating a form SHALL panic, naming it
(`ui: form "NAME": ui.Action("PATH") ...`), for a path that is not a local
path that starts with one `/` (printable ASCII without a space or a
backslash, no scheme, host or user, at most 4096 bytes), that holds a
fragment, that does not parse as a URL or whose query does not parse, that is
not the canonical spelling of its path (such as a lower-case escape, a
repeated slash, a `.` or `..` segment, a character a browser escapes), that has a `.` or `..` segment once escapes are read,
that holds `{` or `}` (an address, not a page pattern), that lies below
`/_templstack/`, or whose query sets `_form`, `_key` or `_upload`, and for
`ui.Action` given twice (`ui: form "NAME": ui.Action is given 2 times`). A
canonical path and query SHALL be accepted, beside `ui.Sensitive` and
`ui.TimeLimit`.

#### Scenario: Not a local path
- **WHEN** a form is declared with `ui.Action` of `""`, `save`, `//evil.example/`, `/\evil.example/`, `https://evil.example/`, `/a b`, or `/` followed by 4096 bytes
- **THEN** creating it panics with `ui: form "NAME": ui.Action(...) is no local path that starts with one /` (`ui` `TestActionRefused`)

#### Scenario: A fragment
- **WHEN** a form is declared with `ui.Action("/a#b")`
- **THEN** creating it panics saying the path holds a fragment (`ui` `TestActionRefused`)

#### Scenario: A path or query that does not parse
- **WHEN** a form is declared with `ui.Action("/a%zz")` or `ui.Action("/?a=%zz")`
- **THEN** creating it panics saying it does not parse (`ui` `TestActionRefused`)

#### Scenario: Not the canonical spelling
- **WHEN** a form is declared with `ui.Action` of `/a%2fb`, `/a//b`, `/a/./b`, `/a/../b` or `/a"b`
- **THEN** creating it panics saying the path is not the canonical spelling, and the message writes the canonical one (`ui` `TestActionRefused`)

#### Scenario: A dot segment written escaped
- **WHEN** a form is declared with `ui.Action("/a/%2E%2E/b")`
- **THEN** creating it panics saying it has a `.` or `..` segment (`ui` `TestActionRefused`)

#### Scenario: A page pattern
- **WHEN** a form is declared with `ui.Action` of `/{id}`, `/a%7Bb` or `/?q={x}`
- **THEN** creating it panics saying it holds `{` or `}` (`ui` `TestActionRefused`)

#### Scenario: The framework's files
- **WHEN** a form is declared with `ui.Action("/_templstack/x")`
- **THEN** creating it panics saying it lies below `/_templstack/` (`ui` `TestActionRefused`)

#### Scenario: A query the framework writes
- **WHEN** a form is declared with `ui.Action` of `/?_form=x`, `/?a=1&_key=1` or `/?%5Fupload`
- **THEN** creating it panics saying the query sets `_form`, `_key` or `_upload` (`ui` `TestActionRefused`)

#### Scenario: Given twice
- **WHEN** a form is declared with `ui.Action("/")` and `ui.Action("/a")`
- **THEN** creating it panics with `ui.Action is given 2 times` (`ui` `TestActionRefused`)

#### Scenario: Canonical paths are accepted
- **WHEN** a form is declared with `ui.Action` of `/`, `/?save`, `/a/b/`, `/caf%C3%A9`, `/a?x=1&y` or `/a(b)!$&'*+,;=:@~`, with `ui.Sensitive("A")` and `ui.TimeLimit(time.Second)`
- **THEN** creating it does not panic (`ui` `TestActionRefused`)

### Requirement: A form with an action is served at its address alone
A submission of a form with an action, and an upload hook of it
("Hook requests are form requests" of `direct-uploads`), SHALL be served at
the path of `path` alone, compared as the escaped path of the request, which
a route tree has made canonical. At any other path, one that names a page
and one that names none, it SHALL answer as a form name nothing declares
answers, with the same status, body and headers but `Date`, before the form's
function and without running it, in place and without JavaScript. The query
of `path` SHALL be kept and not compared. The form's package's middleware
SHALL still have run at `path`: a form of a guarded directory whose action
names a page outside the guard SHALL answer there as an unknown name, and at
a page inside the guard a visitor the guard refuses SHALL get what an
unknown name gets there, one it admits SHALL be served. The page at `path`
SHALL be the page's address exactly as the tree spells it, with its final
slash in a tree whose addresses end in one: an action beside it SHALL answer
as an unknown name, and in development a warning (`ui: the action of a form
is not its page's address as the tree spells it, so its submissions get 404:
write that one`) naming the form, its action and the address SHALL be logged
once per form, where the request is refused or where the tree redirects the
post to its own spelling, and none without development mode. An action whose
path names no page SHALL answer 404, and in development a warning (`ui: the
action of a form names no page, so its submissions get 404: give ui.Action
the address of a page that serves the form`) SHALL be logged once per form,
and none without development mode. Another spelling of the action's path
SHALL get the redirect of the tree to the canonical one, where the post is
served. A form without an action posted at a path that names no page SHALL
answer as an unknown name does.

#### Scenario: Another path answers as an unknown name
- **WHEN** the form declared with `ui.Action("/?save")` is posted, in place and without JavaScript, at `/other`, `/other?save`, `/missing` and `/other/`, and a name nothing declares is posted at the same addresses
- **THEN** each answer is 404 with the status, body and headers but `Date` of the unknown name's, and the function ran no time (`ui` `TestActionOneAddress`)

#### Scenario: The action's query is not compared
- **WHEN** the same form is posted at `/?_form=uiAction.save`, the query `save` left out
- **THEN** it is served and the destination is `/` (`ui` `TestActionOneAddress`)

#### Scenario: The not-found page's form works at the action
- **WHEN** the form of the not-found page is posted in place at `/?save` and at `/missing/path`
- **THEN** the first is served (204) and the second answers 404 (`ui` `TestActionOnTheNotFoundPage`)

#### Scenario: An upload hook
- **WHEN** the `begin` hook of the form declared with `ui.Action("/")` and `ui.Direct` is posted at `/other` and at `/`
- **THEN** at `/other` it answers as an unknown name does, with the same status, body and headers, and at `/` it is not answered 404 (`ui` `TestActionUploadHooks`)

#### Scenario: A guarded form
- **WHEN** a form of a guarded directory is declared with the action `/pub`, a page outside the guard, and posted there, and another with `/hidden/x`, a page inside it, and posted there by a visitor the guard refuses and by one it admits
- **THEN** the first answers as an unknown name; the second answers as an unknown name for the refused visitor and 204 for the admitted one; the function ran only for the admitted one (`ui` `TestActionOfAGuardedForm`)

#### Scenario: Beside the tree's final slash
- **WHEN** the form declared with `ui.Action("/sa")` is posted at `/sa/?_form=...`, the tree's address of its page, and the form declared with `ui.Action("/sb/?x=1")` at `/sb?x=1&_form=...`, twice each, in development and not
- **THEN** each answer equals an unknown name's 404, and in development one warning per form names the form, its declared action and the tree's address, and none is logged otherwise (`ui` `TestActionBesideTheTreesSlash`)

#### Scenario: Where the tree redirects the post
- **WHEN** a post at `/sa?_form=...` passes the checks and the tree redirects it with 308 to `/sa/?_form=...`, in development
- **THEN** the redirect is written and the warning is logged once with the address `/sa/` (`ui` `TestActionSlashRedirectWarns`)

#### Scenario: An action that names no page
- **WHEN** the form declared with `ui.Action("/nowhere")` is posted twice at `/nowhere`, in development, and the form declared with `ui.Action("/?save")` at `/missing`
- **THEN** both answers are 404, one warning names the form `uiAction.nowhere`, and the post at another path than the action's logs none (`ui` `TestActionNamesNoPage`)

#### Scenario: No warning in production
- **WHEN** the same post is made without development mode
- **THEN** the answer is 404 and nothing is logged (`ui` `TestActionNamesNoPageQuietInProduction`)

#### Scenario: Another spelling of the path
- **WHEN** the form declared with `ui.Action("/other")` is posted at `/%6Fther?_form=...` in a tree with the rules of `ui.Rules`
- **THEN** the answer is 307 to `/other?_form=uiAction.other`, where the post is served with 204 (`ui` `TestActionOtherSpelling`)

#### Scenario: A known form at a path that names no page
- **WHEN** a form without an action and a name nothing declares are posted at `/missing`, in place and without JavaScript, in a tree with error pages and in one without
- **THEN** the two answers are alike in status, body and headers but `Date` (`ui` `TestKnownFormAtAPathThatNamesNoPage`)

### Requirement: The marker and the descriptor carry the action
The marker `data-ts-form` of a form declared with `ui.Action` SHALL be
`[NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS, RESOURCES, TIMELIMIT, ACTION]`
and its descriptor in the page's table `[NAME, MULTIPART, LIMIT, DIRECT,
SENSITIVE, SHARDS, RESOURCES, TIMELIMIT, ACTION]`: the action is the ninth
member, as declared, after the time limit, which is `0` for the default only
before an action. A form without an action SHALL write neither, byte for
byte as before. The server SHALL accept a descriptor of nine members whose
time limit is `0`, `-1` or from 1 to 2^31-1 and whose action is a path of
the page's origin (starts with one `/`, no backslash, no `#`, printable ASCII
without a space), and refuse the others, a descriptor of eight members whose
eighth is `0` among them.

#### Scenario: Marker and descriptor with an action
- **WHEN** the descriptors of forms with the actions `/` and `/?save` (the second with the limit `-1`, multipart, limit 9, key `k`) are written, and those of forms without an action
- **THEN** the markers are `["f",0,"",[],[],[],[],0,"/"]` and `["f",9,"k",[],[],[],[],-1,"/?save"]`, the descriptors `["f",false,0,null,null,null,null,0,"/"]` and `["f",true,9,null,null,null,null,-1,"/?save"]`, and the forms without an action `["f"]`, `["f",0,"k",[],[],["s"],[],300]` and `["f",false,0,null,null,null,null]` as before (`internal/render` `TestFormDescriptorAction`)

#### Scenario: The server reads a descriptor of nine members
- **WHEN** a table holds descriptors whose eighth and ninth members are `0,"/"`, `300,"/a/b?x=1"`, `-1,"/"` and `2147483647,"/"`; `0` alone; `-2,"/"`, `2147483648,"/"`, and `0` with `""`, `a`, `//evil.example/`, `/\evil.example/`, `https://evil.example/`, `/a#b`, `/a b`, `1` or a tenth member
- **THEN** the first four are accepted and every other is refused, and `2147483647` alone is accepted and `2147483648` alone refused (`internal/render` `TestFormDescriptorAction`)

#### Scenario: The browser reads a descriptor of nine members
- **WHEN** the browser reads a table whose descriptor ends with `0,"/?save"`, `-1,"/"`, `2^31-1,"/"` or `2^31-1`, and one that ends with `2^31,"/"`, `2^31`, `0`, `0,"//evil.test/"`, `0,"/\evil.test"`, `0,"https://evil.test/"`, `0,"/a#b"`, `0,5`, `-2,"/"` or `0,"/",1`
- **THEN** the first four are read and each of the others makes the table malformed (`browser` `formRender.test.mjs`: `a descriptor's action is a same-origin path`)

#### Scenario: The marker's shape
- **WHEN** the browser checks the markers `[...,limit,action]` of nine members with `limit` `0`, `-1` or `300` and an action `/`, `/?save`, `/a/b?x=1&y` or `/caf%C3%A9/`, and with an action `""`, `save`, `//evil.test/`, `/\evil.test/`, `https://evil.test/`, `/a#b`, `/a b`, a tab, `/é`, `1`, `null` or a path of 4097 bytes, a limit `0` of eight members, `-2`, and a tenth member
- **THEN** the first are markers and the others are not (`browser` `formAction.test.mjs`: `a marker of nine members carries a same-origin action`)

#### Scenario: A render in the browser writes the entry
- **WHEN** the descriptor `["f",false,0,null,null,null,null,0,"/"]` and `["f",true,9,null,["P"],null,null,-1,"/a"]` (key `k`) are written as markers
- **THEN** the entries are `["f",0,"",[],[],[],[],0,"/"]` and `["f",9,"k",[],["P"],[],[],-1,"/a"]` (`browser` `formRender.test.mjs`: `a fixed action is written whatever the address`)

## MODIFIED Requirements

### Requirement: Where a form posts
`f.Attrs()` SHALL write `method="post"`, an `action` that is the page's path
and query with `_form=NAME` set (an existing `_form` replaced), and the
form's marker; a keyed instance adds `_key=KEY` ("The key of a submission").
A page URL SHALL answer `POST` when `_form` names a registered form. In a
shard rendered again the `action` SHALL be `?_form=NAME` (and `&_key=KEY`).
The runtime SHALL post to the document's URL without hash with `_form` set,
and `_key` as the action has it. A form declared with `ui.Action` SHALL be
the exception to all of this: its action is the same on every render
(requirement "A form declares the address it posts to").

#### Scenario: Action of a page with a query
- **WHEN** `/search?q=go` renders `<form { signup.Attrs()... }>`
- **THEN** the form has `method="post"` and `action="/search?q=go&_form=signup"`

#### Scenario: Path that would name another host
- **WHEN** a page served without a mux that cleans paths renders a form for `GET //evil.example/x`
- **THEN** the action is `?_form=NAME`, never `//evil.example/x?...`

#### Scenario: Form in a layout
- **WHEN** a layout holds a sign-in form and the visitor submits it on `/about`
- **THEN** the submission goes to `/about?_form=signin`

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
is `0`, below `-1`, above 2^31-1 or not a whole number, and skip the form; a
`0` SHALL be read as the default only before a ninth member, the action of a
form declared with `ui.Action` (requirement "The marker and the descriptor
carry the action"), where the limit is as strict otherwise.

#### Scenario: Marker and descriptor of limited forms
- **WHEN** a form is declared with `ui.TimeLimit(2*time.Minute)`, another with `ui.TimeLimit(ui.NoLimit)` and a third without
- **THEN** the marker of the first ends with `120000`, the second with `-1`, and the third is its name alone; the descriptors read the same eighth member and the third has seven (`ui` `TestFormTimeLimitMember`)

#### Scenario: Out of range or twice
- **WHEN** a form is declared with `ui.TimeLimit(-time.Second)` or with two `ui.TimeLimit`
- **THEN** the program panics while starting, naming the form (`ui: form "x": ui.TimeLimit(-1s) is out of range`, `ui: form "x" is declared with 2 ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

#### Scenario: The server reads a descriptor of eight members
- **WHEN** a signal table holds the descriptors `["f",false,0,null,null,null,null]`, the same with `300` or `-1` as the eighth member, and the same with `0`, `-2`, `1.5`, `"300"` or a ninth member that is no action
- **THEN** the first three are accepted and the others refused, and a descriptor with `TimeLimit: 300` writes a marker of eight members (`internal/render` `TestFormDescriptorTimeLimit`)

#### Scenario: The browser reads descriptors and markers
- **WHEN** the browser reads the table's descriptors with `300`, `-1`, `0`, `-2`, `2^31`, `1.5`, `"300"` and `null` as the eighth member, and binds forms whose marker ends with `300`, `-1`, `0` and `-2`
- **THEN** `300` and `-1` are read and the others refused, a marker with `300` or `-1` binds and one with `0` or `-2` is skipped with a console error, and a form's marker is its entry with every list written before the limit (`browser` `limit.wire.test.mjs`: `a form descriptor of eight members holds a time limit`, `a form marker whose limit is 0 is malformed and skipped: 0 is no form's limit, -1 is none`, `a form's marker carries its limit last, with every list before it`)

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
declared with `ui.Action` the member TIMELIMIT, `0` for the default, then
ACTION ("The marker and the descriptor carry the action"); the table's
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
