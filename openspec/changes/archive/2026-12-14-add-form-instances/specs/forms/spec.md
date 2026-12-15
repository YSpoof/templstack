## ADDED Requirements

### Requirement: Form instances
`f.At(key)` SHALL return the instance of form `f` with `key`, of type
`Form[T]`, on which everything a form offers works: `Attrs`, `Error`,
`Values`, `Pending`, `Failed`, `Reset`, the progress reads, a capture, a
component argument, a form in a shard. The form itself SHALL be the instance
with the empty key: a page that never calls `At` SHALL produce the markup,
requests and answers it did before instances.

#### Scenario: One form per row
- **WHEN** a list renders `{{ rf := rename.At(row.ID) }}` and `<form { rf.Attrs()... }>` for each of three rows
- **THEN** each row's form is its own instance, with its own errors and pending state

#### Scenario: Keyless form unchanged
- **WHEN** a page renders a form without `At`
- **THEN** its action, marker, captures, signal table, requests and answers are those it had before instances

### Requirement: Keys of instances
A key SHALL be 1 to 128 bytes of valid UTF-8 without control characters.
`At` SHALL panic, naming the form, for a key outside that rule and when
called on an instance that already has a key.

#### Scenario: Bad key
- **WHEN** a template calls `rename.At("")`, or `rename.At("a\nb")`, or `rename.At` with 129 bytes
- **THEN** it panics naming the form

#### Scenario: Key twice
- **WHEN** code calls `rename.At("1").At("2")`
- **THEN** it panics naming the form

### Requirement: The key of a submission
A submission of a keyed instance SHALL carry `_key=KEY` in its URL after
`_form=NAME`, the same without JavaScript and in place; a keyless one SHALL
carry no `_key`. An existing `_key` of the page's URL SHALL be replaced or,
for a keyless form, removed, as `_form` is. After `_form` names a form, a
`_key` that is empty, given twice or breaks the key rule SHALL be answered
400 before the page's middleware, and the function SHALL NOT run.

#### Scenario: Action of an instance
- **WHEN** `/list?page=2` renders `<form { rename.At("7").Attrs()... }>`
- **THEN** the action is `/list?page=2&_form=rename&_key=7`

#### Scenario: Forged key
- **WHEN** `POST /list?_form=rename&_key=%00` arrives
- **THEN** the answer is 400 and the function does not run


### Requirement: The key is input
The server SHALL use the key of a submission only to match the outcome to
the instance. The form's function SHALL read it with `cx.FormKey()`, `""`
for a keyless submission; it is visitor-controlled, as any input.

#### Scenario: Key read by the function
- **WHEN** the instance with key `7` is submitted
- **THEN** `cx.FormKey()` in the form's function is `7`

### Requirement: Failure per instance without JavaScript
The page rendered again for a failed document submission SHALL show the
errors and the values of `f.Values` only on the instance whose name and key
the submission carried; every other instance of the form SHALL render as on
a GET.

#### Scenario: Error on one row
- **WHEN** row 2 of three rows, each holding `rename.At(row.ID)`, is submitted without JavaScript and its function returns `ui.Invalid("Title", "is required")`
- **THEN** the page rendered again shows `is required` on row 2 only

### Requirement: Wire forms of an instance
A keyed instance SHALL be written so that no reader can take it for a
keyless form: its marker `[NAME, LIMIT, KEY]` (LIMIT 0 for a URL-encoded
form) beside `[NAME]` and `[NAME, LIMIT]`; its capture `[NAME, KEY, ERRORS]`
beside `[NAME, ERRORS]`; in a signal table its entry `[NAME, KEY, ERRORS]`,
once per name and key, and its reference `[NAME, KEY]` beside the name.

#### Scenario: Marker of an instance
- **WHEN** `rename.At("7")` of a form without a file field is spread on a `<form>`
- **THEN** its marker is `["rename",0,"7"]`

#### Scenario: Forged table
- **WHEN** a signal table's `f` holds `["rename","1",{}]` twice, or `["rename",1,{}]`
- **THEN** the browser and the Go test readers refuse the table whole

#### Scenario: Table of instances
- **WHEN** a page captures `rename`, `rename.At("1")` and `rename.At("2")`
- **THEN** its table's `f` holds `["rename",{}]`, `["rename","1",{}]` and `["rename","2",{}]`

## MODIFIED Requirements

### Requirement: Where a form posts
`f.Attrs()` SHALL write `method="post"`, an `action` that is the page's path
and query with `_form=NAME` set (an existing `_form` replaced), and the
form's marker; a keyed instance adds `_key=KEY` ("The key of a submission").
A page URL SHALL answer `POST` when `_form` names a registered form. In a
shard rendered again the `action` SHALL be `?_form=NAME` (and `&_key=KEY`).
The runtime SHALL post to the document's URL without hash with `_form` set,
and `_key` as the action has it.

#### Scenario: Action of a page with a query
- **WHEN** `/search?q=go` renders `<form { signup.Attrs()... }>`
- **THEN** the form has `method="post"` and `action="/search?q=go&_form=signup"`

#### Scenario: Path that would name another host
- **WHEN** a page served without a mux that cleans paths renders a form for `GET //evil.example/x`
- **THEN** the action is `?_form=NAME`, never `//evil.example/x?...`

#### Scenario: Form in a layout
- **WHEN** a layout holds a sign-in form and the visitor submits it on `/about`
- **THEN** the submission goes to `/about?_form=signin`

### Requirement: The page's own URL as the destination
The default destination SHALL be the page's URL without `_form` and `_key`,
its query's bytes that the destination rule refuses percent-encoded, worked
out before the function runs. When it is longer than the destination rule
allows, the submission SHALL be answered 414, unlogged, and the function
SHALL NOT run.

#### Scenario: Raw backslash in the page's query
- **WHEN** the function returns `nil` without `cx.Redirect` for a submission to `/search?q=a\b&_form=edit`, the backslash sent raw
- **THEN** the answer is 303 with `Location: /search?q=a%5Cb`

#### Scenario: Page URL too long for a destination
- **WHEN** a submission arrives whose URL without `_form` is longer than 4096 bytes
- **THEN** the answer is 414, nothing is logged and the function does not run

### Requirement: One submission at a time
A submit of a form instance while a submission of that instance is pending
SHALL be ignored, its default prevented. Another instance of the same form
SHALL submit meanwhile.

#### Scenario: Double click
- **WHEN** the visitor submits twice before the answer
- **THEN** one request is sent

#### Scenario: Two rows at once
- **WHEN** the visitor submits row 1 and, before its answer, row 3, each holding its own instance of one form
- **THEN** both requests are sent, and only the submitting row is pending

### Requirement: Form state per page
Errors, pending and failed state SHALL be held per page, form name and key,
and shared by every expression that reads them. The page's state SHALL start
from the errors the server rendered. A shard response SHALL NOT change the
page's form state, and bindings in its new content SHALL show the page's
state.

#### Scenario: Two reads
- **WHEN** an error text and an `aria-invalid` attribute both read `signup.Error("Email")`
- **THEN** both update from one answer

#### Scenario: Start from a 422 page
- **WHEN** a page rendered for a failed document submission starts the runtime
- **THEN** the form's state holds the rendered errors and nothing is rewritten

#### Scenario: Errors on the submitting instance
- **WHEN** the in-place submission of row 2's instance is answered 422 with errors
- **THEN** row 2's `Error` reads show them and rows 1 and 3 show none
