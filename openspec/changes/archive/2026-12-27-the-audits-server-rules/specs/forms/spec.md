## ADDED Requirements

### Requirement: A URL-encoded body is decoded as the visitor sent it
The URL-encoded body of a submission to a page of a route tree SHALL be
decoded from the bytes the visitor sent, also when the page's middleware read
them first (`r.FormValue`, `r.ParseForm`, the bytes), through `r.Body` or
through a reader it put in its place, and SHALL be refused and bounded as it
is without the middleware.

A reader a middleware left in the body's place that still gives bytes SHALL be
decoded as it is: a middleware that replaces the body with other bytes must
hand it on unread, and a wrapped body only partly read is decoded from its
rest. An error of such a reader SHALL refuse the submission, never take it for
an empty one.

#### Scenario: A middleware reads the body
- **WHEN** a route tree's middleware calls `r.PostFormValue` or `r.ParseForm`, drains or partly reads `r.Body`, or wraps it and then drains or parses it
- **THEN** the function gets the input of the whole body and the answer is the 303; an unknown field, a scalar twice and a bad escape are 400 and a body over the bound 413, without running the function, and nothing is logged about a handler before the page (`ui` `TestFormBodyReadByMiddleware`)

#### Scenario: A reader that fails
- **WHEN** a middleware leaves in the body's place a reader whose first read fails and whose next ones end it
- **THEN** the answer is 400 and the function does not run (`ui` `TestFormBodyReaderFailsOnce`)

### Requirement: A URL-encoded body read before the page is refused
A URL-encoded submission whose body reads empty while the request declares a
length above 0, or `r.PostForm` holds pairs, was read by a handler before the
page that the framework did not see (a wrapper around a page mounted by hand,
or around the route handler). It SHALL be answered 400 before the function
runs, with an answer that says nothing of the handler, and logged at ERROR
with a message that says a handler before the page read the form's body and
how to serve the page, `OnError` hearing `Failure{Kind: "form", Status: 400}`.
It SHALL never be decoded from `r.PostForm`.

A body of unknown length (chunked) read without a parse cannot be told from an
empty submission, and SHALL be served as one. A wrapper that gives the body
back SHALL have it decoded as sent.

#### Scenario: Read by a wrapper
- **WHEN** a wrapper around a page mounted by hand or around the route handler calls `r.PostFormValue` or drains the body before the page, the body valid, refused by the form, or with no valid pair
- **THEN** the answer is 400, the function does not run and the error is logged (`ui` `TestFormBodyReadBeforeThePage`)

#### Scenario: An empty submission
- **WHEN** the wrapper reads a body of length 0
- **THEN** the function runs and the answer is the 303 (`ui` `TestFormBodyReadBeforeThePage`)

#### Scenario: Unknown length
- **WHEN** a request of unknown length is drained by the wrapper, and another is parsed by it
- **THEN** the first is served as an empty submission, the second is answered 400 and logged (`ui` `TestFormBodyReadBeforeThePage`)

#### Scenario: A body given back
- **WHEN** a wrapper reads the body and puts a reader of the same bytes in its place, the body valid or with an unknown field
- **THEN** the first runs the function with its input and the second is the 400 of an unknown field, and nothing is logged about a handler before the page (`ui` `TestFormBodyReadBeforeThePage`)

### Requirement: A form on an address too long for a submission
Where the page's address, without `_form`, `_key` and `_long`, counts over
4096 bytes, its path as escaped and, where one remains, `?` and the query, in
which a space, a control character, a backslash, a `#` and each byte outside
ASCII count as three, a form's action SHALL be `?_long=1&_form=NAME` (and
`&_key=KEY`), on the server and in the browser alike.

A submission whose URL carries `_long`, whatever its value, or whose URL
without the framework's pairs is over 4096 bytes SHALL be answered 414,
unlogged, before its body is read or its function runs, whether it goes to
that action or to the document's URL. `_long` SHALL be a reserved query name
of a form's address, as `_form` and `_key` are.

The server SHALL read the address once per render, however many forms the page
has, and the actions of a page's forms SHALL NOT repeat a long address.

#### Scenario: At the limit
- **WHEN** the address counts 4096 or 4097 bytes, plain, with a backslash or beside the framework's pairs, in a route tree or a page mounted by hand, and the form is submitted to its action and to the document's URL
- **THEN** the first action is the whole address and the submission succeeds; the second is the short one and both submissions are answered 414 without reading the body or running the function (`ui` `TestFormActionOfALongAddressIsRefusedAsTheAddressIs`)

#### Scenario: Both sides
- **WHEN** the cases of `browser/testdata/formaction.json` at the limit run through the server and the browser
- **THEN** both give the case's action (`internal/render` `TestFormActionTable`; `browser` `formAction.test.mjs`: `the action is the server's for each case of formaction.json`, `a long path or query pair gives the action, as on the server`)

#### Scenario: Many forms, a long address
- **WHEN** a page of 200 forms has a query of 1 MiB
- **THEN** the actions together hold at most 4096 bytes and the pairs of each form (`internal/render` `TestFormActionOfALongAddressIsBounded`)

#### Scenario: One reading
- **WHEN** several forms of one render are written
- **THEN** the query is read once (`rx/ref` `TestFormRefReadsTheQueryOnce`)

#### Scenario: A submission in place
- **WHEN** the document's URL carries `_long`, written by a link, or is longer than 4096 bytes
- **THEN** the runtime posts to that URL without `_long` (`browser` `formAction.test.mjs`: `a submission in place goes to the document's URL without _long`)

## MODIFIED Requirements

### Requirement: The page's own URL as the destination
The default destination SHALL be the page's URL without `_form`, `_key` and
`_long`, its query's bytes that the destination rule refuses percent-encoded,
worked out before the function runs. When it is longer than the destination
rule allows, 4096 bytes, the submission SHALL be answered 414, unlogged, and
the function SHALL NOT run.

A submission SHALL be answered 400, unlogged, before the body is read or the
function runs, when the page's URL, its path as escaped, starts with two
slashes or is an absolute `http` or `https` URL (as a handler without a mux
that cleans paths, or one that rewrote the path, leaves it), or when the
request line is in absolute form without a path; one that is also too long, or
carries `_long`, gets the 414. Every other page URL, an empty or relative path
and one with a colon included, SHALL be served, and where the destination rule
refuses its default destination, that destination alone is refused, after the
function, as any destination the rule refuses.

#### Scenario: Raw backslash in the page's query
- **WHEN** the function returns `nil` without `cx.Redirect` for a submission to `/search?q=a\b&_form=edit`, the backslash sent raw
- **THEN** the answer is 303 with `Location: /search?q=a%5Cb`

#### Scenario: Page URL too long for a destination
- **WHEN** a submission arrives whose URL without `_form` is longer than 4096 bytes
- **THEN** the answer is 414, nothing is logged and the function does not run

#### Scenario: A page URL of another origin
- **WHEN** a page served without a mux gets a submission to `//evil.example/edit?_form=NAME`, as a document or from the runtime
- **THEN** the answer is 400 with no destination, the function does not run and the address is not logged (`ui` `TestFormPageURLNoDestination`)

#### Scenario: A rewritten path
- **WHEN** a handler leaves the page the path `//evil.example/edit`, `https://evil.example/edit`, `http://evil.example`, `javascript:alert(1)`, `x:y` or `12:30`
- **THEN** the first three are answered 400 without running the function, the others run it and get the 500 of a refused destination, and none sends a destination (`ui` `TestFormPageURLOfAnotherOrigin`)

#### Scenario: A relative path with a colon
- **WHEN** a page behind `http.StripPrefix` is left the path `12:30`, and the function returns `ui.Invalid` or calls `cx.Redirect("/done")`
- **THEN** the answers are the 422 and the 303 of any page (`ui` `TestFormPageURLOfAnotherOrigin`)

#### Scenario: A page without a path
- **WHEN** a page behind `http.StripPrefix` whose path is left empty gets a submission
- **THEN** a failure, `cx.Redirect` and `cx.Stay` answer as on any page, and a success without a destination is a logged 500 after the function (`ui` `TestFormPageWithoutAPath`)

#### Scenario: A request line in absolute form without a path
- **WHEN** a page served without a mux gets `POST http://example.com?_form=NAME`
- **THEN** the answer is 400, the function does not run and nothing is logged (`ui` `TestFormAbsoluteFormWithoutAPath`)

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
- **THEN** `No` and `Count` show `false` and `0` in `FieldTexts`, `FieldText` and `FieldChecked`, and `Yes` and `Unset` show nothing and check nothing, and member `o` holds the texts of `No` and `Count` only (`internal/render` `TestAgainShowsAPointerField`)

#### Scenario: A pointer field in a page
- **WHEN** a page writes a select over a `*bool` with a disabled `Choose…` the author selects, and radios, and the submission sent `Buy=`, `Buy=true`, `Buy=false` or `Buy=maybe`, as sent and after `ui.Again`
- **THEN** the placeholder stays selected for `Buy=`, `Buy=maybe`, and after `ui.Again` for a nil field, `true` or `false` is marked and its radio checked for `Buy=true` and `Buy=false`, and after `ui.Again` for a pointer to `false` (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

#### Scenario: A checkbox after Again
- **WHEN** a page writes checkboxes `Keep` (a `bool`, `checked` by its author), `Locked` (written `disabled` and `checked`) and a group `Picks` over a slice whose box `a` the author checks, and `ui.Again` shows a submission that sent `Buy=true&Keep=true`, then one that sent `Picks=a&Picks=b`
- **THEN** the boxes checked are `Keep` and `Locked`, then `Locked`, `Picks` `a` and `Picks` `b`: `Keep` was not sent and is at its zero value, so it is unchecked, and the author's `checked` does not come back (`internal/templgen/pagetest` `TestMustFormCheckboxes`, the rows with `again`; `internal/coherence/blocks` `TestFormSelectsCoherence`, the case `Picks=a` after `ui.Again`, which checks `Lock` and `Picks=a`)

### Requirement: Where a form posts
`f.Attrs()` SHALL write `method="post"`, an `action` that is the page's path
and query with `_form=NAME` set (an existing `_form`, `_key` and `_long`
removed; an address too long for a submission: requirement "A form on an
address too long for a submission"), and the form's marker; a keyed instance
adds `_key=KEY` ("The key of a submission"). A page URL SHALL answer `POST`
when `_form` names a registered form. In a shard rendered again the `action`
SHALL be `?_form=NAME` (and `&_key=KEY`). The runtime SHALL post to the
document's URL without hash and without `_long` with `_form` set, and `_key`
as the action has it. A form declared with `ui.Action` SHALL be the exception
to all of this: its action is the same on every render (requirement "A form
declares the address it posts to").

#### Scenario: Action of a page with a query
- **WHEN** `/search?q=go` renders `<form { signup.Attrs()... }>`
- **THEN** the form has `method="post"` and `action="/search?q=go&_form=signup"`

#### Scenario: Path that would name another host
- **WHEN** a page served without a mux that cleans paths renders a form for `GET //evil.example/x`
- **THEN** the action is `?_form=NAME`, never `//evil.example/x?...`

#### Scenario: Form in a layout
- **WHEN** a layout holds a sign-in form and the visitor submits it on `/about`
- **THEN** the submission goes to `/about?_form=signin`

### Requirement: A form's action in a render the browser makes
`formAction.js` SHALL build the action of a form from the address the page is
at (`location.pathname` and `location.search`, or a view navigation's
destination) as the server's `FormAction` writes it for the request of the
same address, byte for byte: the path as the request holds it, as Go escapes
it again; the query's pairs as written, empty pairs and the pairs of keys
`_form`, `_key` and `_long` (compared unescaped, a plus a space) removed; then
`_form=NAME` and, for an instance, `_key=KEY`, the key query-escaped; a
fragment never. A target that would name another host (`//...`) or a shard's
own request (a decoded path that starts with `/_templstack/`) SHALL give an
action of the query alone, `?_form=NAME`. An address too long for a submission
SHALL give `?_long=1&_form=NAME` (requirement "A form on an address too long
for a submission"). A malformed escape SHALL never throw. The cases are
`browser/testdata/formaction.json`, read by both sides.

#### Scenario: Every case of the table
- **WHEN** each case of `formaction.json` runs through the server's `FormAction` and the browser's `formAction`
- **THEN** both give the case's action

#### Scenario: A browser's location
- **WHEN** a target is not marked raw
- **THEN** it is what a browser's `location` holds for that address

#### Scenario: An empty search
- **WHEN** the address has an empty search
- **THEN** it has no query

### Requirement: A form's action follows the address shown
Once a page is bound, after a swap of the page region alone or of the body,
after a change of URL state that rewrites the address without showing a page,
and once the address of a redirect replaces the one asked for, the runtime
SHALL write the `action` of each form of the document that has the framework's
marker and no `ui.Action`, in the layouts and in the page region alike, as the
server writes it for the address now shown, so that a submit the browser makes
itself posts to that address. The forms in elements kept across the
navigation, one that waited for a Component island's content included, in
`<template>` content and in open shadow trees SHALL be written too; those in a
closed shadow tree cannot be reached. It SHALL write only over an `action` the
server wrote, for the address shown before or now, behind a stripped path
prefix, in a shard (`?_form=NAME`) or on an address too long for a submission
(`?_long=1&_form=NAME`), or the runtime itself wrote last. An `action` the
server wrote with the address's query SHALL stay the server's where only the
address the browser shows is over the limit, the server having measured a
shorter one (a stripped path prefix, an address a script replaced before the
page was bound). The first time it meets a form, an `action` SHALL count as
the server's when its path is the address's, or that path without a prefix,
and its query ends with the form's own `_form=NAME` (and `&_key=KEY`),
whatever the query holds before. Any other `action` is a script's and SHALL
stay until a render writes the form again; a form without one, a form with
`ui.Action` and a form without the framework's marker SHALL be left as they
are.

#### Scenario: A region swap
- **WHEN** a layout holds a form, an instance of it, a form with `ui.Action` and a hand-written form, and a navigation from `/a` to `/b`, then to `/b?x=%22&_form=old&&y=1`, replaces the page region alone
- **THEN** the layout's nodes stay; the form's and the instance's actions are those of `/b`, then of `/b?x=%22&y=1`, each ending with its own `_form` (and `_key`); the other two forms are unchanged (`browser/test/navigate.formAction.test.mjs`: `a region swap writes the kept forms' actions for the address shown`)

#### Scenario: A link that changes URL state alone
- **WHEN** a link changes only a key of URL state the page follows
- **THEN** nothing is fetched and the actions of the layouts' and the region's forms are those of the new address (`browser/test/navigate.formAction.test.mjs`: `a change of URL state alone writes the actions of the layouts' and the region's forms`)

#### Scenario: A write of URL state
- **WHEN** a signal of URL state is written to the address, with the navigation installed or before
- **THEN** the actions are those of the new address (`browser/test/navigate.formAction.test.mjs`: `a write of URL state to the address writes the actions`, `a write of URL state before the navigation is installed writes the actions`)

#### Scenario: Actions left alone
- **WHEN** the address goes from `/a?q=1` to `/b?q=2#top` with forms whose action is `/a?q=1&_form=app.out`, `?_form=app.out`, `/elsewhere` or another form's name, forms with a malformed or empty marker, and a marked form without an `action`
- **THEN** the first two get `/b?q=2&_form=app.out` and the others are unchanged (`browser/test/navigate.formAction.test.mjs`: `an action the server did not write is left alone`)

#### Scenario: An action a script wrote
- **WHEN** a script sets the `action` of a layout's form to `/other?_form=app.out`, or to the address the visitor goes to next, before or after the runtime wrote it, and region swaps and a change of URL state follow
- **THEN** each keeps the script's value, and a form no script touched is written each time (`browser/test/navigate.formActionKept.test.mjs`: `an action a script wrote stays, with the form's own _form too; the runtime's own is written again`)

#### Scenario: A script cleaned the address before the page was bound
- **WHEN** the server wrote `/a?utm=1&_form=app.out` into a layout's form, a script replaced the address by `/a` before the runtime bound the page, another form's `action` was then `/other?utm=1&_form=app.out`, and a navigation to `/b` replaces the page region alone
- **THEN** the first form gets `/b?_form=app.out` and the other is unchanged; an `action` a script writes to the first form afterwards, with the page's path and the form's own `_form`, stays (`browser/test/navigate.formActionKept.test.mjs`: `the server's action stays the server's when a script cleaned the address before the page was bound; one to another path is the script's`)

#### Scenario: A stripped path prefix
- **WHEN** a page at `/app/a` holds a form whose `action` the server wrote for `/a` and one whose `action` names `/x`, and the address becomes `/app/a?tab=z`
- **THEN** the first gets `/app/a?tab=z&_form=app.out` and the second is unchanged (`browser/test/navigate.formActionKept.test.mjs`: `the server's action under a path prefix the address has is the server's`)

#### Scenario: A form in a kept element
- **WHEN** an element with `Keep()` that holds a form is carried across a swap of the body, or waits out of the document for a Component island whose first answer takes it
- **THEN** the form's `action` is the one of the page on screen (`browser/test/navigate.formActionKept.test.mjs`: `a form in an element kept across a swap of the body gets the new page's address`, `a form in a kept element that waits for a Component island gets the page's address`; `browser/e2e` `TestKeepAcrossNavigationInTheBrowser`)

#### Scenario: Templates and shadow trees
- **WHEN** a layout holds forms in a `<template>`, in one nested in it, in an open shadow tree, in one nested in it, in a `<template>` of a shadow tree and in a closed shadow tree, and the address changes by a region swap and by URL state
- **THEN** all but the closed tree's get the address shown (`browser/test/navigate.formActionKept.test.mjs`: `the forms in templates and in open shadow trees follow the address, nested ones too; a closed tree is not reached`)

#### Scenario: A redirect
- **WHEN** `/r?tab=z` answers a redirect to `/b?tab=z` and a layout's block that shows the URL state `tab` writes its form again meanwhile, under the History driver and the Navigation API driver, with and without precommit handlers
- **THEN** the form's `action` is `/b?tab=z&_form=app.out` (`browser/test/navigate.formActionKept.test.mjs`: `a form a layout's block writes during a redirect gets the redirect's address`)

#### Scenario: The browser's own submit
- **WHEN** in headless Chrome, after navigations that kept the layout and a write of URL state, the visitor presses a button of a layout's form that has `formtarget`, by the server's render and by the page's view, under each driver
- **THEN** the actions on screen were those the server renders for the address shown, and the form's function runs at that address with `_form` added (`internal/browsercases` `TestLayoutFormFollowsTheAddress`: `apiServer`, `apiView`, `historyServer`, `historyView`)

#### Scenario: Only the address shown is over the limit
- **WHEN** the server wrote an action with its query for an address of 4096 bytes, shown 4 bytes longer under a path prefix or replaced by a longer one before the page was bound, or wrote `?_long=1&_form=app.out`, and the address changes
- **THEN** each is written for the new address, and an action that names another path or another form stays (`browser/test/navigate.formActionKept.test.mjs`: `the server's action is the server's where only the browser's address is over the limit`)

### Requirement: An action is checked when the form is created
`ui.Action(path)` SHALL take a local path in its canonical spelling and a form
SHALL be given at most one. Creating a form SHALL panic, naming it (`ui: form
"NAME": ui.Action("PATH") ...`), for a path that is not a local path that
starts with one `/` (printable ASCII without a space or a backslash, no
scheme, host or user, at most 4096 bytes), that holds a fragment, that does
not parse as a URL or whose query does not parse, that is not the canonical
spelling of its path (such as a lower-case escape, a repeated slash, a `.` or
`..` segment, a character a browser escapes), that has a `.` or `..` segment
once escapes are read, that holds `{` or `}` (an address, not a page pattern),
that lies below `/_templstack/`, or whose query sets `_form`, `_key`,
`_upload` or `_long`, and for `ui.Action` given twice (`ui: form "NAME":
ui.Action is given 2 times`). A canonical path and query SHALL be accepted,
beside `ui.Sensitive` and `ui.TimeLimit`.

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
- **WHEN** a form is declared with `ui.Action` of `/?_form=x`, `/?a=1&_key=1`, `/?%5Fupload` or `/x?_long=1`
- **THEN** creating it panics saying the query sets `_form`, `_key`, `_upload` or `_long` (`ui` `TestActionRefused`)

#### Scenario: Given twice
- **WHEN** a form is declared with `ui.Action("/")` and `ui.Action("/a")`
- **THEN** creating it panics with `ui.Action is given 2 times` (`ui` `TestActionRefused`)

#### Scenario: Canonical paths are accepted
- **WHEN** a form is declared with `ui.Action` of `/`, `/?save`, `/a/b/`, `/caf%C3%A9`, `/a?x=1&y` or `/a(b)!$&'*+,;=:@~`, with `ui.Sensitive("A")` and `ui.TimeLimit(time.Second)`
- **THEN** creating it does not panic (`ui` `TestActionRefused`)
