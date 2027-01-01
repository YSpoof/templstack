# forms Specification

## Purpose

Forms let an application take typed input through an ordinary HTML form that
works without JavaScript and is enhanced in place by the browser runtime.

## Requirements

### Requirement: Declaring a form
`ui.NewForm(name, fn)` SHALL register a form whose function takes `*ui.Cx`
and a struct `T` and returns an `error`. Names SHALL follow the procedure name
rule and be unique among forms. A bad name, a nil function, a second form of
one name, or a `T` outside the field rule SHALL panic when the program starts,
with a message that names the form.

#### Scenario: Declared form
- **WHEN** a package declares `var signup = ui.NewForm("signup", fn)` with `T` a struct of a `string` and an `int`
- **THEN** the program starts and the form can be submitted

#### Scenario: Name used twice
- **WHEN** two forms are created with the name `signup`
- **THEN** the program panics at start and the message names `signup`

#### Scenario: Refused field type
- **WHEN** `T` has a field of type `[]struct{ Parts []struct{ Name string } }` or a tagged field
- **THEN** the program panics at start, naming the form and the field

#### Scenario: Form with rows
- **WHEN** `T` has a field `Items []struct{ Key int; Description string; Quantity int; Price float64 }`
- **THEN** the program starts and the form can be submitted

### Requirement: Fields map to the input struct
A field's name in the body SHALL be the exported Go field name; a field of a
nested struct SHALL be named `Outer.Inner`, a field of a row `Items.0.Inner`.
A slice of `string`, `int` or `float64` SHALL take every value of its name in
order. Field types SHALL be `string`, `int`, `float64`, `bool`, named types
of those, `*bool`, `*int` and `*float64` ("A choice that must be made"), such
slices, the file fields of `form-uploads`, slices of structs (rows), and nested
structs of these, at most 8 levels deep. A row's fields SHALL be scalars,
named scalars and those pointers only.

#### Scenario: Nested and repeated
- **WHEN** the body is `Address.City=Lisbon&Tags=a&Tags=b`
- **THEN** the function receives `Address.City` `Lisbon` and `Tags` `[a b]` (`internal/render` `TestDecodeForm`)

#### Scenario: Rows
- **WHEN** the body is `Items.0.Description=Pump&Items.0.Quantity=2&Items.1.Description=Hose`
- **THEN** the function receives `Items` with two rows, `Pump` with quantity 2 and `Hose` with quantity 0 (`internal/render` `TestDecodeRows`)

#### Scenario: Pointer fields in an input and in a row
- **WHEN** the input has `*bool`, `*int` and `*float64` fields, and a row has the same
- **THEN** `FormFields` accepts them, with no message (`internal/render` `TestFormFields`, `TestRowFields`)

### Requirement: Decoding of values
Only the request body SHALL give field values, never the query. An absent
field SHALL be its zero value. An `int` SHALL accept, after trimming ASCII
spaces, an optional `-` and decimal digits within 64 bits, leading zeros
allowed, and a `float64` an HTML valid floating-point number that is finite;
empty SHALL be 0 for both. A `bool` SHALL be true for `on` or `true` and false
for `false` or when absent.

#### Scenario: Number from a number input
- **WHEN** the body holds `Age=042`
- **THEN** the function receives `Age` 42

#### Scenario: Unchecked checkbox
- **WHEN** the body holds no `Terms`
- **THEN** `Terms` is false

#### Scenario: Value in the query
- **WHEN** the action's query holds `Email=x` and the body holds no `Email`
- **THEN** `Email` is empty

### Requirement: Typed numbers that do not parse
A number field whose text does not parse SHALL be a field error with a fixed
text (`is not a whole number` for an `int`, `is not a number` for a
`float64`), answered as a failure, and the function SHALL NOT run.

#### Scenario: Typed text where a number belongs
- **WHEN** the body holds `Age=abc`
- **THEN** the function does not run and the answer is a failure with the field error `is not a whole number` for `Age`

### Requirement: Malformed submissions are refused
A name that is no field path, a scalar or row field given twice, `_shards` or
`_resources` given twice, invalid UTF-8 in a name or a value, a name over 256
bytes, text for a file field, row indexes with a gap or out of range, or a
malformed body SHALL be answered 400 before the function runs. A value of a
declared scalar field that does not parse SHALL NOT be one of these: it is a
field error ("A bool that is not yes or no is a field error").

#### Scenario: Unknown field
- **WHEN** the body holds `Emial=a`
- **THEN** the answer is 400 and the function does not run (`internal/render` `TestDecodeFormRefused`)

#### Scenario: Scalar twice
- **WHEN** the body holds `Email=a&Email=b`
- **THEN** the answer is 400 and the function does not run (`internal/render` `TestDecodeFormRefused`)

#### Scenario: A row's field twice, a value that is not UTF-8, a gap in the rows
- **WHEN** the body holds `Items.0.Quantity=1&Items.0.Quantity=2`, `Items.0.Description=%ff`, or row indexes that skip one
- **THEN** each is refused and the function does not run (`internal/render` `TestDecodeRowsRefused`)

#### Scenario: A bool value that is no bool is not refused
- **WHEN** the body holds `Terms=yes` or `Terms=On`
- **THEN** the form is not answered 400: `Terms` is a field error (`internal/render` `TestDecodeForm`; `TestDecodeFormRefused` no longer holds `Terms=yes` or `Terms=On`)

### Requirement: Limits of a submission
A URL-encoded body SHALL be at most 1 MiB and hold at most 1000 name-value
pairs, both answered 413 beyond; a name SHALL be at most 256 bytes, answered
400 beyond. A multipart body has the limits of `form-uploads`. The runtime
SHALL check the same limits, from the shared table, before it sends, and
SHALL then send nothing and set `Failed()`.

#### Scenario: Too many fields
- **WHEN** a body holds 1001 pairs
- **THEN** the answer is 413 and the function does not run

#### Scenario: Checked in the browser
- **WHEN** an enhanced form would send 1001 pairs
- **THEN** no request is sent and `Failed()` is not empty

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

### Requirement: Cross-site submissions are refused
A form submission SHALL pass the cross-origin protection of protected
endpoints: a request the browser marks as cross-site gets 403, and one whose
`Origin` differs from its `Host` gets 403 unless `ui.TrustOrigin` admitted
its origin. No token or custom header SHALL be required.

#### Scenario: Cross-site form
- **WHEN** a page of another site posts a form to `/signup?_form=signup`
- **THEN** the answer is 403 and the function does not run

#### Scenario: Same-origin form without JavaScript
- **WHEN** the page `/signup` posts its own form with JavaScript off
- **THEN** the submission passes the check

### Requirement: Forms are guarded by their package's middleware
A form SHALL be attributed, when it is created, to the middleware chain of
the package whose code created it, as a procedure is, attached packages
included. A submission whose request did not run every middleware of that
chain SHALL be answered 404 before its body is read, and the function SHALL
NOT run. `f.Attrs()` of such a form on a page whose request did not run that
chain SHALL fail the render.

#### Scenario: Guarded form posted elsewhere
- **WHEN** `POST /about?_form=admin.purge` arrives for a form created in the package of `/admin`, which has middleware, and `/about` has none
- **THEN** the answer is 404 and the function does not run

#### Scenario: Guarded form on its page
- **WHEN** the form is submitted on `/admin`, with or without the runtime
- **THEN** it runs behind the middleware, whose redirect or refusal is the answer otherwise

#### Scenario: Form of an unguarded package
- **WHEN** a form created in a package of the tree without middleware is submitted on any page of the tree
- **THEN** it runs

#### Scenario: Form of an attached package
- **WHEN** `admin` attaches `features/ban`, which declares form `ban.reason`, and it is submitted on `/about`, which has no middleware
- **THEN** the answer is 404 and the function does not run

### Requirement: Submissions of another build are refused
A runtime submission (`X-Templstack-Request: 1`) whose `X-Templstack-Page`
names another build than the server's SHALL be answered `412 Precondition
Failed` with `X-Templstack-Page` naming the server's build and
`Cache-Control: no-store`, after the cross-site checks and before the form is
looked up, its body read or the page's middleware run (`add-build-check`). A
document submission carries no build and SHALL be served as before.

#### Scenario: Old page, in place
- **WHEN** a runtime submission carries `X-Templstack-Page: b1` and the server's build is `b2`
- **THEN** the answer is 412 with `X-Templstack-Page: b2`, the function does not run, and the runtime reloads the page

#### Scenario: Old page, without JavaScript
- **WHEN** a document submission of a page of an older build arrives
- **THEN** it is served against the current input type: a field the type no longer has is a 400

### Requirement: Requests are checked
After the cross-origin check, a submission SHALL be checked in this order
before the function runs: `_form` names a form (404 otherwise); the content
type is the form's (415 otherwise): `multipart/form-data` with a boundary for
a form with a file field, else `application/x-www-form-urlencoded` with no
charset or `utf-8`; these run before the page's middleware. Then the page
function names a page (404 otherwise); then the limits and the decoding.

#### Scenario: Unknown form
- **WHEN** `POST /signup?_form=nothing` arrives
- **THEN** the answer is 404

#### Scenario: Multipart
- **WHEN** a submission to a form without a file field has `Content-Type: multipart/form-data`
- **THEN** the answer is 415 and the function does not run

#### Scenario: URL-encoded to an upload form
- **WHEN** a submission to a form with a file field has `Content-Type: application/x-www-form-urlencoded`
- **THEN** the answer is 415 and the function does not run

#### Scenario: Path that names no page
- **WHEN** `POST /posts/abc?_form=edit` arrives and `/posts/{id}` takes an `int`
- **THEN** the answer is 404 and the function does not run

### Requirement: Success answers
When the function returns `nil`, a document submission SHALL be answered 303
with `Location` the destination of `cx.Redirect`, or else the page's URL
without `_form`. A runtime submission (`X-Templstack-Request: 1`) SHALL be
answered 204 with `X-Templstack-Redirect` holding the same destination, or
`X-Templstack-Stay` after `cx.Stay` (`1`, or `keep` with `ui.KeepValues`),
`Cache-Control: no-store` and no body.
A destination the destination rule refuses SHALL give a logged 500.

#### Scenario: Redirect without JavaScript
- **WHEN** the function calls `cx.Redirect("/welcome")` and returns `nil` for a document submission
- **THEN** the answer is 303 with `Location: /welcome`

#### Scenario: No destination named
- **WHEN** the function returns `nil` without `cx.Redirect` for a submission to `/signup?_form=signup`
- **THEN** the answer is 303 with `Location: /signup`

#### Scenario: Events of a submission in place
- **WHEN** the function calls `cx.Emit("app:saved", "x")` and succeeds
- **THEN** a runtime submission's 204 carries `X-Templstack-Emit`, dispatched after the destination is shown or at once after a stay, and a document submission's 303 carries none

#### Scenario: Runtime submission
- **WHEN** the function calls `cx.Redirect("/welcome")` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Redirect: /welcome` and `Cache-Control: no-store`

#### Scenario: Stay without JavaScript
- **WHEN** the function calls `cx.Stay()` and returns `nil` for a document submission to `/items?_form=add`
- **THEN** the answer is 303 with `Location: /items`

#### Scenario: Stay with the runtime
- **WHEN** the function calls `cx.Stay()` and returns `nil` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Stay: 1`, `Cache-Control: no-store`, no `X-Templstack-Redirect` and no body

#### Scenario: Stay keeping the values
- **WHEN** the function calls `cx.Stay(ui.KeepValues)` and returns `nil` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Stay: keep`; for a document submission it is the 303 to the page itself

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

### Requirement: Failure answers without JavaScript
When the function returns only errors made by `ui.Invalid` or `ui.Again`,
alone or joined with `errors.Join`, or decoding gave field errors, a document
submission SHALL be answered with the page rendered again in the same
request, status 422 and `Cache-Control: no-store`. The first message of a
field SHALL win. A redirect rendered by that page SHALL be the answer
instead.

#### Scenario: Taken email without JavaScript
- **WHEN** the function returns `ui.Invalid("Email", "is taken")` for a document submission
- **THEN** the answer is 422 holding the page, where `signup.Error("Email")` rendered `is taken`

#### Scenario: Redirect in the page rendered again
- **WHEN** the page rendered for a 422 renders `ui.Redirect("/signin")`
- **THEN** the redirect is the answer

#### Scenario: Shown again without JavaScript
- **WHEN** the function returns `ui.Again(in)` for a document submission
- **THEN** the answer is 422 holding the page, rendered with the input `in` and no error

### Requirement: Cookies of a submission
Cookies the function set SHALL be sent with a success and with a 422; an
answer with a 5xx status SHALL send none. A flash set by the function
(`flash-messages`) SHALL travel as a cookie only with a redirect answer or a
document answer whose render did not show it: the 422 and the stay answer of
a runtime submission carry it in `X-Templstack-Flash` instead.

#### Scenario: Cookie before a refusal
- **WHEN** the function sets a cookie and returns `ui.Invalid("Email", "is taken")`
- **THEN** the 422 carries the cookie

#### Scenario: Flash before a refusal
- **WHEN** the function sets a cookie, calls `ui.Flash(cx, "info", "x")` and returns `ui.Invalid("Email", "is taken")` for a runtime submission
- **THEN** the 422 carries the cookie, `X-Templstack-Flash` and no cookie `flash`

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

### Requirement: Other errors fail closed
An error not made by `ui.Invalid` or `ui.Again`, a mix of those and others,
an `Invalid` naming no field path of `T`, an `Again` of another type than
`T`, a message of `ui.Invalid` or an input of `ui.Again` that holds text that
is not valid UTF-8, `cx.Fail` with a status outside 400 to 599, or a panic
SHALL be a plain
500 without detail in the body, for a document submission too, logged with
the form's name. The error of such text SHALL name the field (`the error of
field "Note"`) or the place in the input (`the input shown again:
value.Note`) and SHALL NOT hold it. So SHALL an `ui.Invalid` message with such
text that a direct-upload hook (`Begin`, `Sign`, `Complete`) returns be a
logged 500, in place of the hook's 422. A field of the input that the page does
not give back, such as a sensitive one, SHALL NOT be checked. A 400 SHALL
carry no reason.

#### Scenario: Other error
- **WHEN** the function returns `errors.New("db down")`
- **THEN** the answer is 500, its body does not hold `db down`, and the log does

#### Scenario: Unknown field in Invalid
- **WHEN** the function returns `ui.Invalid("Emial", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Again of another type
- **WHEN** the function of a form of `Order` returns `ui.Again(Signup{})`
- **THEN** the answer is a logged 500

#### Scenario: A message or an input that is not UTF-8
- **WHEN** the function returns `ui.Invalid("Note", "secret\xff")`, or `ui.Again` with such text in `Note`, for a document submission and in place
- **THEN** each answer is a 500 without the text, and the hook is told once with kind `form`, the form's name and the place; a message made valid with `ui.ValidText` is answered 422 (`ui` `TestInvalidTextOfAForm`; `internal/render` `TestInvalidTextOfAFormOutcome`)

#### Scenario: A message of a direct upload's hook
- **WHEN** `Begin` returns `ui.Invalid("Cover", "bad\xff")`
- **THEN** the answer is 500 with `500 internal server error`, and the log names the direct upload's begin and `the error of field "Cover"` (`ui` `TestDirectBegin`)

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

### Requirement: Form methods are rewritten in templates
In a template `templstack generate` SHALL rewrite `f.Attrs()`, `f.Error(x)`,
`f.Values(v)` and `f.Field(x)` to `ref.FormRef(ctx, f)`,
`ref.FormError(ctx, f, x)`, `ref.FormValues(ctx, f, v)` and
`ref.FormField(ctx, f, x, ...)`, which read the render's context. The
methods themselves SHALL panic, naming the form and the ref form.

#### Scenario: Error read in Go code
- **WHEN** Go code outside a template calls `signup.Error("Email")`
- **THEN** it panics naming `ref.FormError(ctx, f, field)`

### Requirement: Enhanced submission
On a form with the marker, the runtime SHALL take the submit event after the
element's own handlers and send the fields of `FormData(form, submitter)`,
URL-encoded for a form without a file field and as `multipart/form-data` for
one with (`form-uploads`), with `X-Templstack-Request: 1`, to the page's own
origin, never using an answer that an HTTP redirect led to. It SHALL forget
fetched pages as a procedure call does.

#### Scenario: Same text as without JavaScript
- **WHEN** in a form without a file field a textarea holds a line break, or a file input a file `report.pdf`
- **THEN** the body holds the line break as CRLF and the file as `report.pdf`, as the browser's own submission does (`forms.json`, `entries`)

#### Scenario: Submitter value
- **WHEN** the visitor submits with `<button name="Plan" value="pro">`
- **THEN** the body holds `Plan=pro`

### Requirement: Submissions left to the browser
The runtime SHALL leave a submit to the browser when its default was
prevented, when the submitter has `formaction`, `formmethod`, `formenctype`
or `formtarget`, when the form's method is not `post`, or when the form has a
`target` other than `_self`.

#### Scenario: GET submitter
- **WHEN** the submitter has `formmethod="get"`
- **THEN** the runtime does not handle the submit

#### Scenario: Prevented by other code
- **WHEN** another listener prevents the submit's default
- **THEN** nothing is sent

#### Scenario: Own target
- **WHEN** the submitter has `formaction="/export"`
- **THEN** the browser submits the form itself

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

### Requirement: Redirect after an enhanced submission
On 204 with `X-Templstack-Redirect` the runtime SHALL clear the form's errors
and go to the destination as a redirected procedure call does, with
`Pending()` true, and a second submit ignored, until it is shown or, loaded
as a document, until the page is hidden (`pagehide`, so a page restored
from the back-forward cache is usable) or 30 seconds passed without it (a
204, a download, Stop); no input ends it. When another navigation takes the
redirect's place before its page was shown, both SHALL last until that one
ended, and the events of the answer SHALL NOT be dispatched ("A redirect
whose place another navigation takes", capability `procedures`). A
destination equal to the current URL SHALL replace the history entry.

#### Scenario: Redirect in place
- **WHEN** the answer is 204 with `X-Templstack-Redirect: /welcome`
- **THEN** `/welcome` is shown in place, one history entry is pushed, and `Pending()` stays true until then

#### Scenario: Double click
- **WHEN** the visitor clicks the submit button twice, or again once the redirect answer arrived, while the destination loads as a document
- **THEN** one submission is sent and the function runs once

#### Scenario: Submitted before the page is ready
- **WHEN** the form is submitted in place before the navigation module has loaded and the answer redirects to `/welcome`
- **THEN** `/welcome` loads as a document ("A redirect answer is never dropped" of client-navigation)

#### Scenario: A link while the destination is fetched
- **WHEN** a submission is redirected to `/b` and the visitor follows a link to `/c` before `/b` is shown
- **THEN** `Pending()` stays `true` until `/c` is shown, and the events of the answer are not dispatched (`browser/test/redirectSuperseded.test.mjs`: `<driver>, form: superseded by a link, pending until that page is shown`, `<driver>, form: the page of the navigation that took its place gets none of its events`)

### Requirement: Errors after an enhanced submission
On 422 the runtime SHALL replace the form's errors, keep the field values as
typed, and move focus to the first control of the form, in document order,
whose name has an error, when focus is in the form or on the body.

#### Scenario: Errors in place
- **WHEN** the visitor submits and the answer is 422 with an error for `Email`
- **THEN** the reactive text bound to `signup.Error("Email")` shows it, the typed values stay, and focus is on the `Email` input

#### Scenario: Focus moved away
- **WHEN** the visitor focused a search box outside the form before the 422 arrived
- **THEN** focus stays on the search box

### Requirement: Failed enhanced submission
Any other answer, a malformed 422 body, a network error, or an answer not read
whole within the form's time limit SHALL set `Failed()` as for procedures
(`status N`, `network`, `timeout`, `malformed response`, `stale page` for a
page of another build the visitor kept, `visitor changed` for the refusal of
another visitor's page, capability `browser-runtime`, "A refused act fails as
visitor changed") and keep the errors shown; a redirect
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

#### Scenario: Another visitor's page
- **WHEN** a form is refused, or not sent, because the page is of another visitor
- **THEN** `Failed()` is `visitor changed` and what was typed stays (`browser/test/visitor.test.mjs`: `a refused form fails as visitor changed, and nothing else happens`; `browser/e2e/visitor` `TestVisitorActRefused`: `form`)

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

### Requirement: Form placement is checked at generation
`templstack generate` SHALL refuse `f.Attrs()` anywhere but as a direct spread
on a `<form>` element, a form element with `Attrs` that also has `method`,
`action` or `enctype`, a second `Attrs` on one element, and a constant
argument of `f.Error` that is neither `""` nor a field path of `T`. A row's
field SHALL be a field path with its index (`Items.0.Price`); the row field
(`Items`), a row (`Items.0`) and a row's field without its index
(`Items.Price`) SHALL NOT.

#### Scenario: Attrs on a div
- **WHEN** a template writes `<div { signup.Attrs()... }>`
- **THEN** generation fails naming `<form>`

#### Scenario: Misspelled field
- **WHEN** a template writes `signup.Error("Emial")`
- **THEN** generation fails with a message that `Signup` has no field `Emial`

#### Scenario: Row's field with its index
- **WHEN** a template writes `order.Error("Items.0.Price")`
- **THEN** generation succeeds

#### Scenario: Row field
- **WHEN** a template writes `order.Error("Items")`
- **THEN** generation fails with a message that `Order` has no field `Items`

#### Scenario: Row
- **WHEN** a template writes `order.Error("Items.0")`
- **THEN** generation fails with a message that `Order` has no field `Items.0`

#### Scenario: Row's field without its index
- **WHEN** a template writes `order.Error("Items.Price")`
- **THEN** generation fails with a message that a row's field takes its index, as in `Items.0.Price`

### Requirement: Answers pinned by a shared table
The limits, the form of error keys, and each answer with the runtime's
reaction SHALL be listed in `browser/testdata/forms.json`, read by the Go
tests and the browser tests alike.

#### Scenario: Both sides read the table
- **WHEN** the table gains an answer case
- **THEN** the Go test checks the server writes it and the node test checks the runtime's reaction

### Requirement: Forms passed to components
A form passed to a component as a parameter of type `ui.Form[T]`, also in a
generic component or as a field of an options struct, SHALL behave as the
form's own variable:
`f.Error(name)`, `f.Pending()` and `f.Failed()` SHALL render on the server
and follow the form's state in the browser, in text, reactive attributes and
`Class` conditions. A field name that is not a constant SHALL NOT be checked
at generation; a name the form does not have SHALL read `""`.

#### Scenario: Shared field component after a failed document submission
- **WHEN** `templ Field(f ui.Form[SignUp], name, label, value string)` writes `{ Class("input", "input-error", f.Error(name) != "")... }`, `aria-invalid={ If(f.Error(name) != "", "true", "false") }` and `{ f.Error(name) }`, the page calls it for `Name` and `Email`, and a submission without JavaScript fails on `Email`
- **THEN** the answer is 422 and the `Email` input has `class="input input-error"` and `aria-invalid="true"` with its error text next to it, while the `Name` input has `class="input"` and `aria-invalid="false"`

#### Scenario: Shared field component after a submission in place
- **WHEN** the same form is submitted by the runtime and fails
- **THEN** the answer is 422 with the errors as JSON, and every expression of the component that reads `f.Error(name)` captures the form and the field's name, so it is evaluated again from those errors

#### Scenario: Form in an options struct
- **WHEN** a component takes `o FieldOptions` holding the form, the name and a signal, and writes `aria-invalid={ If(o.Form.Error(o.Name) != "", "true", "false") }`, `{ o.Form.Error(o.Name) }` and `{ Bind(o.Value)... }`
- **THEN** a failed submission without JavaScript renders the error state and text for that field, and each expression captures `o.Form` and `o.Name`, so it follows the form's errors in the browser

### Requirement: Staying on the page
`cx.Stay()` in a form's function SHALL make its success answer the stay
answer. `cx.Stay` and `cx.Redirect` SHALL each replace the other's choice:
the last call decides. A stay SHALL NOT change a failure: an error returned
after `cx.Stay` is answered as without it. `cx.Stay` called in a procedure or
a stream SHALL panic, naming `cx.Stay`.

#### Scenario: Redirect after a stay
- **WHEN** the function calls `cx.Stay()`, then `cx.Redirect("/done")`, and returns `nil` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Redirect: /done` and no `X-Templstack-Stay`

#### Scenario: Stay after a redirect
- **WHEN** the function calls `cx.Redirect("/done")`, then `cx.Stay()`, and returns `ui.Invalid("Name", "is taken")`
- **THEN** the answer is the failure, 422 with the error for `Name`

#### Scenario: Stay in a procedure
- **WHEN** a procedure calls `cx.Stay()`
- **THEN** the call is answered 500 and the log names `cx.Stay`

### Requirement: Keeping the values after a stay
`cx.Stay(ui.KeepValues)` SHALL make the success answer the stay answer that
keeps the controls' values (`X-Templstack-Stay: keep`). A later `cx.Stay`
SHALL replace an earlier one's option. Another value of `ui.StayOption`
SHALL panic, naming `cx.Stay`.

#### Scenario: Last option wins
- **WHEN** the function calls `cx.Stay(ui.KeepValues)`, then `cx.Stay()`, for a runtime submission
- **THEN** the answer carries `X-Templstack-Stay: 1`

#### Scenario: Unknown option
- **WHEN** the function calls `cx.Stay(ui.StayOption(7))`
- **THEN** the answer is a logged 500 whose log names `cx.Stay`

### Requirement: Staying in place after an enhanced submission
On 204 with `X-Templstack-Stay` `1` or `keep` and no `X-Templstack-Redirect`
header the runtime SHALL, in this order, clear the form's errors and
`Failed()`, reset the form's controls to their default values unless the
marker is `keep`, ask for the shards the answer names, end `Pending()`,
dispatch `templstack:flash` when the answer carries a flash
(`flash-messages`), then dispatch the answer's events on the window, and
SHALL NOT navigate or add a history entry.

#### Scenario: Dialog stays open
- **WHEN** a form in an open `<dialog>` is answered with the stay answer and `X-Templstack-Emit: [["app:added","Ann"]]`
- **THEN** the URL and the history do not change, the dialog stays open, the errors are empty, and `app:added` is dispatched with `Pending()` false

#### Scenario: Several entries in a row
- **WHEN** the visitor adds an item and the answer is the stay answer
- **THEN** the form's controls hold their default values again and the next submit sends a new request

#### Scenario: Values kept
- **WHEN** the visitor saves a dialog's form and the answer carries `X-Templstack-Stay: keep`
- **THEN** the controls hold what the visitor typed and the errors are empty

### Requirement: Malformed stay answers
A 204 with `X-Templstack-Stay` and any `X-Templstack-Redirect` header, the
empty one included, or with `X-Templstack-Stay` other than `1` and `keep`,
SHALL set `Failed()` to `malformed response` and change nothing else.

#### Scenario: Both headers
- **WHEN** a 204 carries `X-Templstack-Stay: 1` and `X-Templstack-Redirect: /x`
- **THEN** `Failed()` is `malformed response` and nothing navigates

#### Scenario: Empty redirect header beside the stay
- **WHEN** a 204 carries `X-Templstack-Stay: 1` and an empty `X-Templstack-Redirect`
- **THEN** `Failed()` is `malformed response` and nothing navigates

### Requirement: Refreshing shards after a stay
A stay answer to a runtime submission SHALL carry `X-Templstack-Refresh`
naming the shards of `cx.Refresh`, as a procedure's answer does, and the
runtime SHALL render every instance of each on the page again, as after a
procedure call. A redirect answer and the answer to a document submission
SHALL carry no `X-Templstack-Refresh`.

#### Scenario: List under the form
- **WHEN** a form's function calls `cx.Refresh(items)` and `cx.Stay()` for a runtime submission
- **THEN** the 204 carries `X-Templstack-Refresh: items`, the shard `items` is asked for again, and it is pending when the form's events are dispatched

#### Scenario: Refresh with a redirect
- **WHEN** a form's function calls `cx.Refresh(items)` and `cx.Redirect("/items")`
- **THEN** the 204 carries no `X-Templstack-Refresh`

#### Scenario: Refresh without JavaScript
- **WHEN** a form's function calls `cx.Refresh(items)` and `cx.Stay()` for a document submission
- **THEN** the 303 carries no `X-Templstack-Refresh`

### Requirement: Resetting a form's errors
`f.Reset()` in a handler SHALL clear the page's errors of form `f` and its
`Failed()`. It SHALL NOT change the values of the controls, nor stop a
submission under way: that submission's answer sets the state as usual. On
the server `Reset` SHALL do nothing.

#### Scenario: Dialog opened again
- **WHEN** a 422 showed `is taken` for `Email`, the visitor closes the dialog, and the handler of the button that opens it calls `add.Reset()`
- **THEN** `add.Error("Email")` and `add.Failed()` are empty and the typed values stay

#### Scenario: Reset on the server
- **WHEN** Go code on the server calls `add.Reset()`
- **THEN** nothing happens

### Requirement: An error goes away when its field is edited
On `input` or `change` from a control of a form with the marker whose `name`
has an error in the page's state of that form, the runtime SHALL remove that
error only; the other errors and the form-level error (`""`) SHALL stay.

#### Scenario: Typing in a field in error
- **WHEN** `Email` shows `is taken`, `Name` shows `is required`, and the visitor types in the `Email` input
- **THEN** `signup.Error("Email")` is empty and `signup.Error("Name")` is `is required`

#### Scenario: Field without an error
- **WHEN** the visitor types in a control whose name has no error
- **THEN** the form's errors do not change

#### Scenario: Checkbox
- **WHEN** `Terms` shows `must be accepted` and the visitor checks the box
- **THEN** `signup.Error("Terms")` is empty

### Requirement: Row names
The body name of a row's field SHALL be the path of the row field, the row's
index and the field's name, joined by dots: `Items.0.Description`. An index
SHALL be decimal, from 0 to 999, without leading zeros. Any other name of a
row field SHALL be no field path, answered 400 before the function runs: one
without an index, with an index that is not of this form, with an index
after a field that is no row field, or the row field's name alone.

#### Scenario: Leading zero
- **WHEN** the body holds `Items.01.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Index too high
- **WHEN** the body holds `Items.1000.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Row field without an index
- **WHEN** the body holds `Items.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Index after a struct
- **WHEN** `Customer` is a nested struct and the body holds `Customer.0.Name=Ann`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Placeholder in a name
- **WHEN** the body holds `Items.%23.Price=1`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Row field alone
- **WHEN** the body holds `Items=x`
- **THEN** the answer is 400 and the function does not run

### Requirement: Decoding of rows
Row N SHALL take the values whose names carry index N, each by the rule of
its field. The indexes of a row field SHALL run from 0 without a gap, else
400 before the function runs, and the slice SHALL hold one row per index
sent, in index order. An absent row slice SHALL be empty, not nil. A field of one row given twice
SHALL be 400; a number that does not parse a field error under its full path.

#### Scenario: Gap in the indexes
- **WHEN** the body holds `Items.0.Key=1&Items.0.Description=Pump&Items.2.Key=3&Items.2.Description=Hose`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Indexes not from 0
- **WHEN** the body is `Items.999.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Two row fields
- **WHEN** the input has row fields `Items` and `Order.Items` and the body holds `Items.0.Key=1&Items.1.Key=2&Order.Items.0.Key=7`
- **THEN** `Items` holds two rows and `Order.Items` one

#### Scenario: No rows
- **WHEN** the body holds no name of `Items`
- **THEN** `Items` is an empty slice, not nil, and the function runs

#### Scenario: Unchecked checkbox in a row
- **WHEN** a row has `Urgent bool` and the body holds `Items.0.Description=Pump&Items.0.Urgent=on&Items.1.Description=Hose`
- **THEN** row 0 is urgent and row 1 is not

#### Scenario: Field of a row given twice
- **WHEN** the body holds `Items.0.Quantity=1&Items.0.Quantity=2`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Number of a row that does not parse
- **WHEN** the body holds `Items.0.Description=Hose&Items.0.Quantity=abc`
- **THEN** the function does not run and the answer is a failure with the field error `is not a whole number` for `Items.0.Quantity`

### Requirement: Fields of a row
A row's struct SHALL follow the field rule of the input, and its fields SHALL
be `string`, `int`, `float64`, `bool` or named types of those. A row with a
struct, a slice, a file field, or no field, or whose longest name with the
index 999 exceeds 256 bytes, SHALL panic when the program starts, naming the
form and the field. A row field SHALL be accepted at any level of the input,
its row's struct counting as one of the 8 levels.

#### Scenario: Rows in a row
- **WHEN** a row has a field `Parts []struct{ Name string }`
- **THEN** the program panics at start, naming the form and `Items.Parts`

#### Scenario: File in a row
- **WHEN** a row has a field `Photo *multipart.FileHeader`
- **THEN** the program panics at start, naming the form and `Items.Photo`

#### Scenario: Name too long from some row on
- **WHEN** a row's leaf is named so that its name is 256 bytes for row 0 and 258 bytes for row 999
- **THEN** the program panics at start, naming the form and that leaf

#### Scenario: Rows in a nested struct
- **WHEN** `T` has `Order struct{ Items []Item }` and the body holds `Order.Items.0.Description=Pump`
- **THEN** the function receives one row in `Order.Items`

### Requirement: Errors of a row's field
A row's field SHALL take errors by its full path: `ui.Invalid` and
`f.Error` take `Items.1.Quantity`, the runtime's 422 body carries it, and the
runtime moves focus to the control of that name. An error key SHALL be up to
8 identifiers joined by dots, with at most one index between two of them,
at most 256 bytes. An `Invalid` naming the row field, a row, or a row's field
without its index SHALL be a logged 500.

#### Scenario: Error of a row with the runtime
- **WHEN** the function returns `ui.Invalid("Items.1.Quantity", "must be positive")` for a runtime submission
- **THEN** the answer is 422 with body `{"errors":{"Items.1.Quantity":"must be positive"}}`

#### Scenario: Focus on the row's field
- **WHEN** focus is in the form and the answer is 422 with an error for `Items.1.Quantity`
- **THEN** focus moves to the control named `Items.1.Quantity`

#### Scenario: Error without its index
- **WHEN** the function returns `ui.Invalid("Items.Quantity", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Error with a placeholder
- **WHEN** the function returns `ui.Invalid("Items.#.Quantity", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Error on the row field
- **WHEN** the function returns `ui.Invalid("Items", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Key with two indexes
- **WHEN** a 422 body holds the error key `Items.0.1.Quantity`
- **THEN** the runtime sets `Failed()` to `malformed response`

### Requirement: Row names in templates
`f.Name(rows, i, field)` SHALL return the body name of field `field` of row
`i` of the row field `rows`, on the server and in reactive expressions.
`templstack generate` SHALL refuse a constant `rows` that is no row field of
`T` and a constant `field` that is no field of its row. On the server `Name`
SHALL panic, naming the form, for an index outside 0 to 999 or a path that is
no row's field. In the browser `Name` SHALL panic for an index outside 0 to
999 too, with the server's message without the form's name, which the
expression does not hold (`ui: form: Name: row 1000 is outside 0 to 999`).
Whether a path is a row's field the browser SHALL NOT check: `templstack
generate` checks constant parts, else the server alone.

#### Scenario: Name of a row's field
- **WHEN** a template writes `name={ order.Name("Items", 2, "Price") }`
- **THEN** the control's name is `Items.2.Price`

#### Scenario: Misspelled row field
- **WHEN** a template writes `order.Name("Items", i, "Prize")`
- **THEN** generation fails with a message that the row of `Items` has no field `Prize`

#### Scenario: Index out of range
- **WHEN** a page renders `order.Name("Items", 1000, "Price")`
- **THEN** the render fails with a panic naming the form and the index

#### Scenario: Field component in a row
- **WHEN** a row loop renders `@Field(order, order.Name("Items", i, "Description"), "Description", item.Description)` with a field component that reads `f.Error(name)`
- **THEN** its error text follows the error of `Items.N.Description` of that row, on the server and in place

#### Scenario: Index out of range in the browser
- **WHEN** `f.Name("Items", n, "Price")` runs in Go and translated in the browser for `n` 0, 7, 999, 1000, -1 and the largest and smallest `int`
- **THEN** both give the same name, or panic with the same message but for the form's name (`internal/transpile` `TestFormNameRun`)

### Requirement: Row limit for templates
`ui.FormRows` SHALL be the row limit, 1000, for a template that clamps the
rows it renders from what the visitor sent, such as a shard's argument.

#### Scenario: Rows of a shard argument bounded
- **WHEN** a crafted shard request gives the rows' shard of `examples/form_rows` more keys or amounts than its 50 rows
- **THEN** the shard answers 400 before it renders a row, so no render reaches `ui.FormRows`

### Requirement: Showing the form again
`ui.Again(in)` returned by a form's function, alone or joined with
`ui.Invalid` errors, SHALL be a failure that shows the input `in` with the
joined errors, none when alone. A runtime submission SHALL get the 422 of
those errors, `{}` when none, logged in development as a warning naming the
form when none, once per form in a process; production logs nothing. Of several `Again` the first SHALL win. A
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
- **WHEN** the function returns `ui.Again(in)` alone for a runtime submission that asks for no values, in development
- **THEN** the answer is 422 with body `{"errors":{}}`, a warning naming the form is logged, the form's errors are cleared, and the controls keep their values

#### Scenario: Again with the runtime, repeated
- **WHEN** 100 runtime submissions of one form, asking for no values, each get `ui.Again(in)` alone, in production and in development
- **THEN** each answer is 422 with body `{"errors":{}}`, and the log holds no warning in production and one, naming the form, in development (`ui` `TestFormRowsRuntimeWarnsOnce`)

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

#### Scenario: A field no control shows
- **WHEN** the function of an `Again` fills `Token` and a sensitive `Secret`, of which the page renders no control, and the form is submitted as a document and in place with the header `X-Templstack-Values: 1`
- **THEN** member `o` of both 422 answers holds the text and the value of `Token` and `Secret` `""` with no text (`ui` `TestAgainFieldWithoutAControlTravels`)

### Requirement: Form errors written once per render
In a page or shard answer with a signal table, a form that the render's
markers capture SHALL be written in each marker as its name, and its errors,
as they were at the first capture, once in the table as `[NAME, ERRORS]`.
The browser SHALL keep one state per form name, created from the first
entry it reads, as it does for inline captures.

#### Scenario: Errors of many rows
- **WHEN** a page shows a failed submission whose fifty rows each have three markers that capture the form
- **THEN** the page holds the error map once, in the table, and every field shows its error

#### Scenario: Form state across a shard answer
- **WHEN** a shard answer's table holds the form with no errors while the page's form shows an error
- **THEN** the form's state stays the page's, as with an inline capture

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

### Requirement: Field attributes
`{ f.Field(path)... }` on an `<input>`, `<select>` or `<textarea>` SHALL
write `name` as the path and, while the render shows an error of that path
for the instance, `aria-invalid="true"` and `aria-describedby` naming the id
of `f.ErrorFor(path)`; without an error neither, nor on a hidden input. The
path follows `Error`'s naming, rows and `f.At(key)` included; one that names
no field SHALL panic, naming the form. `{ f.Field(path, ui.DescribedBy(ids...))...
}` SHALL name the elements that describe the field, a hint shown always, by
their ids: without an error it SHALL write `aria-describedby="HINTS"`, with
one `aria-invalid="true"` and `aria-describedby="HINTS ERRORID"`, the hints
first, the ids one by one in the order written, several options in the order
written, between single spaces; none on a hidden input. The marker
`data-ts-field` SHALL carry the hints as its 4th member, the ids between single
spaces, only when there are any; a marker of three members SHALL behave as
before. An id that is empty, holds ASCII whitespace (space, tab, line feed,
form feed, carriage return) or is not valid UTF-8 SHALL panic at the render,
naming the form and the id.

#### Scenario: No submission
- **WHEN** a page renders `<input { signUp.Field("Name")... }/>` on a GET
- **THEN** the input has `name="Name"` and no `value`, `aria-invalid` or `aria-describedby`

#### Scenario: Field with an error
- **WHEN** the page renders for a failed submission with an error for `Name`
- **THEN** the input has `aria-invalid="true"` and `aria-describedby` equal to the `id` that `signUp.ErrorFor("Name")` writes

#### Scenario: Another field's error
- **WHEN** the page renders for a failed submission whose only error is for `Age`
- **THEN** the `Name` input has no `aria-invalid` and no `aria-describedby`

#### Scenario: Computed path
- **WHEN** a template renders `{ f.Field(name)... }` with `name` `"Nme"`, no field of the input
- **THEN** the render panics naming the form and `Nme`

#### Scenario: A hint without an error
- **WHEN** a page renders a field with the hint `nameHint` on a GET, and the same with an instance `f.At("7")` and the hint `h<1>`
- **THEN** the control has ` name="Name" aria-describedby="nameHint"`, the second `aria-describedby="h&lt;1&gt;"`, and the marker holds the hints as its 4th member `["refForm.field",{}],"Name","ID","nameHint"` (`rx/ref` `TestFormFieldHints`, the rows `no error`, `an instance`)

#### Scenario: A hint with an error
- **WHEN** the page renders for a failed submission with an error for `Name`, the field written with the hints `nameHint` and `more`
- **THEN** the input has `aria-invalid="true"` and `aria-describedby="nameHint more ts:refForm.field:Name"`, and the marker's 4th member is `nameHint more`; a field with no error of its own keeps `aria-describedby="ageHint"` alone (`rx/ref` `TestFormFieldHints`, the rows `an error`, `another field's error`)

#### Scenario: A hidden input is described by nothing
- **WHEN** a hidden input, or one with its own value (kind `name`), is written with a hint
- **THEN** it has `name` alone (`rx/ref` `TestFormFieldHints`, the rows `hidden`, `name`)

#### Scenario: A bad id
- **WHEN** a render writes a field with a hint that is `""`, `a b`, or holds a tab, a line feed, a form feed, a carriage return or invalid UTF-8
- **THEN** it panics with `form "refForm.field": Field: ui.DescribedBy: ID is no id: write a text without whitespace`, ID quoted (`rx/ref` `TestFormFieldBadHint`)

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
- **THEN** `No` and `Count` show `false` and `0` in `FieldTexts`, `FieldText` and `FieldChecked`, and `Yes` and `Unset` show nothing and check nothing, and member `o` holds the texts of `No` and `Count` only (`internal/render` `TestAgainShowsAPointerField`)

#### Scenario: A pointer field in a page
- **WHEN** a page writes a select over a `*bool` with a disabled `Choose…` the author selects, and radios, and the submission sent `Buy=`, `Buy=true`, `Buy=false` or `Buy=maybe`, as sent and after `ui.Again`
- **THEN** the placeholder stays selected for `Buy=`, `Buy=maybe`, and after `ui.Again` for a nil field, `true` or `false` is marked and its radio checked for `Buy=true` and `Buy=false`, and after `ui.Again` for a pointer to `false` (`internal/templgen/pagetest` `TestMustFormShowsAPointer`)

#### Scenario: A checkbox after Again
- **WHEN** a page writes checkboxes `Keep` (a `bool`, `checked` by its author), `Locked` (written `disabled` and `checked`) and a group `Picks` over a slice whose box `a` the author checks, and `ui.Again` shows a submission that sent `Buy=true&Keep=true`, then one that sent `Picks=a&Picks=b`
- **THEN** the boxes checked are `Keep` and `Locked`, then `Locked`, `Picks` `a` and `Picks` `b`: `Keep` was not sent and is at its zero value, so it is unchecked, and the author's `checked` does not come back (`internal/templgen/pagetest` `TestMustFormCheckboxes`, the rows with `again`; `internal/coherence/blocks` `TestFormSelectsCoherence`, the case `Picks=a` after `ui.Again`, which checks `Lock` and `Picks=a`)

### Requirement: Error element ids
`{ f.ErrorFor(path)... }` SHALL write the `id` of the element that shows
the field's error, made of the form's name, the instance's key and the
path, without white space, the same in every render, and different for two
instances or two paths; and `aria-live="polite"`, unless the element has a
`role` or `aria-live` of its own. It SHALL panic, naming the form, for a
path that is no field of the input.

#### Scenario: Two instances
- **WHEN** a page renders `f.At("a").ErrorFor("Title")` and `f.At("a b").ErrorFor("Title")`
- **THEN** the two ids differ and neither holds a space

#### Scenario: Author's role
- **WHEN** a template writes `<p role="alert" { f.ErrorFor("Email")... }>`
- **THEN** the element has the id and no `aria-live`

### Requirement: Field and ErrorFor are checked at generation
`templstack generate` SHALL refuse `Field` that is not a spread directly on
an `<input>`, `<select>` or `<textarea>`, given twice on one element, beside
an attribute it writes (`name`, `aria-invalid`, `aria-describedby`), on an
`<input>` whose `type` is not a constant, is written inside a condition or
is a reactive attribute, or on a checkbox or radio whose `value` is; a hidden
`<input>` over a `bool` field, a row's included, that writes its `value` in no
way that is always written, or writes an empty one, which would send `""`, no
bool, on every submission (a hidden input over a `*bool`, where `""` is nil,
may go without one); `ErrorFor` beside an `id`; and a constant path of either
that names no field. A hidden input over a `bool` SHALL write `value="true"`,
`value="false"` or `value={ expr }`, or have its value bound (`{ Bind(s)... }`
of a string signal) or reactive (`{ Attr("value", …)... }`), the value then
being the signal's, which the author keeps `true` or `false`; none, a bare `value`,
`value=""`, one inside an `if` (the `else` branch's included) and
`value?={ … }` SHALL be refused with `a hidden <input> with f.Field() over a
bool needs a value written outside a condition: value="true" or
value="false", the value the form carries, or for a computed one value={
strconv.FormatBool(x) } (with none, or an empty one, it sends "", which is no
bool)`. A checkbox the generator cannot make a pair of `checked` and
`disabled` for is refused too (requirement "The author's checked on a
checkbox is its initial state").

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
- **THEN** generation fails for each with `a hidden <input> with signup.Field() over a bool needs a value written outside a condition: value="true" or value="false", the value the form carries, or for a computed one value={ strconv.FormatBool(x) } (with none, or an empty one, it sends "", which is no bool)`, at the position of the `Field` call (`internal/templgen` `TestErrors`, the case `formfields`, its lines `bad.templ:29:25`, `32:25`, `33:25` and `34:47`)

#### Scenario: A hidden input over a bool with a bare value or a value in each branch
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` with a bare `value`, and with `if kind != "" { value="true" } else { value="false" }`
- **THEN** generation fails for each with the same message, naming `value={ strconv.FormatBool(x) }` for a computed value (`internal/templgen` `TestErrors`, the case `formfields`, its lines `bad.templ:36:31` and `37:79`)

#### Scenario: A hidden input over a bool that writes its value
- **WHEN** a hidden input over a `bool` writes `value="true"` or `value={ kind }`, and one over a `*bool` writes none
- **THEN** generation accepts each (`internal/templgen` `TestErrors`, the case `formfields`: no error for its lines 30, 31 and 35)

#### Scenario: A hidden input over a bool with an empty value
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` with `value=""`
- **THEN** generation fails with the same message, at the position of the `Field` call (`internal/templgen` `TestErrors`, the case `formfields`, its line `bad.templ:38:34`)

#### Scenario: A hidden input over a bool bound to a bool signal
- **WHEN** a template writes a hidden `{ signup.Field("Agree")... }` over a `bool` beside `{ Bind(flag)... }` of a `bool` signal, which writes no `value`
- **THEN** generation fails with the same message (`internal/templgen` `TestErrors`, the case `formfields`, its line `bad.templ:40:25`)

#### Scenario: A hidden input whose value is bound or reactive
- **WHEN** a hidden input over a `bool` `Terms` writes `{ Bind(name)... }` of a string signal, or `{ Attr("value", name.Get())... }`, beside `{ signup.Field("Terms")... }`
- **THEN** generation accepts each and the value is the signal's (`internal/templgen` `TestGolden`, the case `formfields`, `testdata/golden/formfields/fields.templ`, `Bound`: the hidden inputs over `Terms`)

### Requirement: Field attributes follow errors in place
In the browser `aria-invalid` and `aria-describedby` of a control written by
`Field` SHALL follow the instance's errors, which start from those the page
rendered: set when its path gets an error from a 422 in place, removed when
the error goes (an edit of the control, a stay, `f.Reset()`, a later
answer). A control written with hints SHALL keep them: when an error appears
`aria-describedby` SHALL be `HINTS ID`, and when the error goes `HINTS`, never
removed. The hints SHALL be read once, from the 4th member of the control's
marker, which a block that renders again writes anew; a marker of three members
or four SHALL bind, and a marker whose 4th member is not a text of ids each
without ASCII whitespace between single spaces, or that has a 5th member,
SHALL be skipped with the console error `templstack: binding data-ts-field
skipped`.

#### Scenario: Error in place, then fixed
- **WHEN** a 422 in place carries an error for `Name`, then the visitor edits `Name`
- **THEN** the input gets `aria-invalid="true"` and `aria-describedby`, then loses both

#### Scenario: Page of a failed document submission
- **WHEN** the runtime starts on the 422 page of a document submission with an error for `Name`, and the visitor types in `Name`
- **THEN** the error text and the input's `aria-invalid` and `aria-describedby` go

#### Scenario: Hints stay described
- **WHEN** a field written with the hints `emailHint more` gets an error from a 422 in place, then an answer whose errors name another field, then a stay
- **THEN** its `aria-describedby` is `emailHint more`, then `emailHint more ts:signin:Email` with `aria-invalid="true"`, then `emailHint more` without `aria-invalid`, and after the stay `emailHint more` again; the field that has no hints has neither attribute (`browser/test/form.field.test.mjs`: `a field's hints stay in aria-describedby, the error's id after them while it shows`)

#### Scenario: A malformed marker
- **WHEN** a field's marker has a 4th member that is empty, holds two spaces, a leading space or a tab, is not a text, or a 5th member
- **THEN** the control is not bound and the console reports `templstack: binding data-ts-field skipped` for each (`browser/test/form.field.test.mjs`: `a malformed field marker is skipped`)

### Requirement: Declaring sensitive fields
`ui.Sensitive(paths...)`, an option of `ui.NewForm`, SHALL name fields that
are never given back. A path that is no field of the input, a row's field,
a file field, or one given twice, SHALL panic at start, naming the form.

#### Scenario: Unknown path
- **WHEN** a form of `SignIn` is created with `ui.Sensitive("Pasword")`
- **THEN** the program panics naming the form and `Pasword`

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

### Requirement: Field beside a binding
`Field` SHALL write no `value` or `checked` on an element with a binding
spread on it (`Bind`, `BindAt`, `BindField`, `BindGroup`), or with a
reactive `Attr` or `Attrs` named `value` (a text-like input) or `checked`:
it writes the name and the aria attributes only, as beside the element's
own `value` or `checked`.

#### Scenario: Bound text input after a failure
- **WHEN** a submission with `Email=ann` fails on `Email`, and the page writes `<input { f.Field("Email")... } { Bind(email)... }/>` with `email := State(ctx, "bound")`
- **THEN** the input has one `value`, `value="bound"`, beside `aria-invalid="true"`

#### Scenario: Bound checkbox
- **WHEN** a template writes `<input type="checkbox" { f.Field("Terms")... } { Bind(terms)... }/>`
- **THEN** only the binding writes `checked`

### Requirement: Sensitive controls written during a submission
The runtime SHALL record what each control of a sensitive field holds as a
submission's body is built. A control that holds something else when the
answer arrives (written again by the visitor or a script while the request
was in flight), or that was added since, SHALL be left as it is, with no
`input` or `change`.

#### Scenario: Token renewed during the submission
- **WHEN** a script writes a new token into a sensitive control while the submission is in flight, and the answer is a 422 in place or a stay that keeps the values
- **THEN** the control keeps the new token and gets no `input` or `change`

### Requirement: A binding beside Field is written once
`templstack generate` SHALL refuse `Field` on an `<input>` whose binding
(`Bind`, `BindAt`, `BindField`, `BindGroup`), or reactive `value` or
`checked`, is written inside a condition. What a binding writes SHALL be
decided by its type where the generator knows it: a bool binding writes
`checked`, so on a text input `Field` still writes `value`.

#### Scenario: Conditional binding
- **WHEN** a template writes `<input { f.Field("Name")... } if edit { { Bind(name)... } }/>`
- **THEN** generation fails: the binding is written inside a condition

#### Scenario: Bool binding on a text input
- **WHEN** a template writes `<input { f.Field("Name")... } { Bind(on)... }/>` with `on` a `Signal[bool]`
- **THEN** `Field` writes the text sent as `value` after a failed submission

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

### Requirement: formRender.js loads only where used
A module of generated code SHALL import `formRender.js` only when its source
calls `b.formAttrs`, `b.formField`, `b.errorFor`, `b.raw`, `$.formValues` or
`$.formAt`, once per table, counting only the tables of the keys served: an
application that writes none never loads it, and before it loads the builder
has none of those methods.

#### Scenario: Import only where used
- **WHEN** `exprs.js` is written for tables without and with those calls
- **THEN** it imports `formRender.js` once after `expr.js` for the second and not for the first

#### Scenario: Lazy methods
- **WHEN** the builder is created before and after `formRender.js` loads
- **THEN** it has no form method before; after, it has each, `b.raw` writes unescaped, and `$.formValues` and `$.formAt` run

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
keeps a form's values off the page"), nor SHALL a page carry `o` whose
password inputs the scan cannot name ("A password input found in the rendered
page is left out"). TEXTS SHALL be the texts sent for the
fields the form declares (a field or row that is not declared, and a row
beyond the ones the input holds, left out), as the controls show them, and
INPUT the input with the sensitive fields blank; no text of a password input,
however it is written, SHALL be in either; a stored file field and a file
field SHALL be in neither: the input SHALL travel without them, as every
struct does (`typed-values`), with its other fields. After `ui.Again` the
texts SHALL be the input's values as `Format` writes them, the zero value too
for a field the submission sent and none for a zero value of a field it did
not send, and none for a nil pointer field. The sensitive fields' values
SHALL appear nowhere in the page. An INPUT that cannot be encoded SHALL travel
as `null` beside the TEXTS, and the page SHALL still render. They are the submitter's own input, in the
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

#### Scenario: An input that cannot be encoded
- **WHEN** a form whose input has a field of a named pointer type fails with `Name` and that field, on a document submission and in place
- **THEN** member `o` holds both texts and the input `null`, and the page renders (`ui` `TestFormValuesUnencodableInput`)

### Requirement: Forms in a view or a block
A block or a view SHALL build with `{ f.Attrs()... }`, `{ f.Field(path)... }` and `{ f.ErrorFor(path)... }` of a form `f` that is a variable (a package form, a local `{{ rf := f.At(key) }}` or a parameter of a component), written by `b.formAttrs(f)`, `b.formField(f, path, kind, own)` and `b.errorFor(f, path, quiet)`, with `kind` and `own` as the server's `FormField` writes them for the element and `quiet` for an `ErrorFor` beside a `role` or `aria-live`. The path SHALL be a constant, or `f.Name(rows, i, field)` with constant rows and field. The browser's render SHALL equal the server's, payloads aside, on a normal render and on the page of a failed submission (the errors of the form and of an instance, the texts sent for each control, `f.Values` after `ui.Again`), for a control of every kind: text-like input, number, checkbox and radio with an own value, hidden input, select, textarea, a sensitive field and a password input, a row of a list by `f.Name`, and a form passed to a component. A block that writes a form's attributes, or calls a component that does, SHALL note the form's descriptor before it opens (`ref.UseForm`), so that the page's table carries it. A view's forms SHALL be captured as payloads are. The form's module (`formRender.js`) SHALL load only for a page whose view or blocks write a form.

#### Scenario: A block at several addresses
- **WHEN** a block that writes a form's attributes, controls, an error, a row's field, an instance and a form passed to a component renders at `/`, `/a/b?x=1&_form=old&y=%20`, `/a%7Cb/%C3%A9?q` and `//evil.example/x`
- **THEN** the browser's render equals the server's at each address (`Forms`)

#### Scenario: A page with forms, normally and after a failed submission
- **WHEN** a page writes a form with a control of every kind, the rows of one, an instance in a block, a form passed to a component and a form shown again with its input, and is rendered normally, after a failed submission of the form, of an instance, and after `ui.Again`
- **THEN** the view's render of the page region equals the server's each time (`/forms`)

#### Scenario: A descriptor for a block
- **WHEN** `ref.UseForm` gets a form, and when it gets anything else
- **THEN** the page's table carries the form's descriptor, and the second call panics

#### Scenario: In a browser
- **WHEN** a visitor navigates in place to `/join` (a page with a form), submits it with errors, then correctly
- **THEN** the form's action is `/join?_form=forms.join`, its module is loaded once, and only for `/join`; the errors show in place with `aria-invalid` and `aria-describedby`; the valid submission redirects with its flash

### Requirement: A view navigation writes a form's action for its destination
While a view navigation renders, the page's address for `formAction` SHALL be the destination's, not the address of the page left. An instance of a form (`f.At(key)`) in the browser SHALL start from the errors the page's table holds for it.

#### Scenario: A navigation to a page with a form
- **WHEN** the visitor navigates in place from `/` to `/join`
- **THEN** the form's action is `/join?_form=forms.join`

#### Scenario: An instance with errors
- **WHEN** a failed submission of the instance `x y` of a form is shown, and the view renders the page
- **THEN** the instance shows the errors of the table, as the server's page does (`POST /forms?q=1&_form=pages.profile&_key=x+y`)

### Requirement: What a form's spreads refuse in a view or a block
A block or a view that writes a form construct the browser cannot reproduce SHALL stop, naming the rewrite: a spread of `Attrs`, `Field` or `ErrorFor` of a form that is no variable, as `spreads the attributes of HELD.FORM, which is no variable: bind the form first, {{ rf := f.At(key) }}, or pass it as a parameter`; `Field` with a path the generator cannot follow, as `spreads f.Field(path) with a path the generator cannot follow: write a constant path, or f.Name with constant parts`; `Field` on a checkbox or radio whose constant value its field reads differently, as `spreads f.Field("X") on a checkbox or radio whose value "V" its field reads as C: write value="C", as a failed submission writes it back`; one whose value is of a type its field may read in another form, as `... whose value, of type T, its field of type U may read in another form: write a value of the field's type`; one of a `float64` field, as `... on a checkbox or radio of a field of type float64, whose values a failed submission writes back in a form the browser does not compare: use a string or an int field`. A page that stops so SHALL have no view and its verdict SHALL name the construct and its place.

#### Scenario: Each stop
- **WHEN** a block spreads `answers.Field("Agree")` on a checkbox with no value, `Field("Score")` on a checkbox of a `float64` field, `Field("Count")` on a checkbox of an `int` field whose value is a string, `Field(path)` with a variable path, the attributes of `held.Form`, and `Field("Picks")` on a checkbox of value `"01"` for an `int` field
- **THEN** the structure is rendered once on the server, each warning with the stop above, in that order (`forms.templ` of `TestWarnings`)

#### Scenario: A page's verdict
- **WHEN** a page writes a checkbox of a `bool` field without a value
- **THEN** `-explain` says `server: spreads profile.Field("Agree") on a checkbox or radio whose value "on" its field reads as true: write value="true", as a failed submission writes it back (at profilestop.templ:9:28)`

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

### Requirement: Paths through generic form helpers
A generic form helper (`templ Field[T any](f ui.Form[T], name string)`) that
spreads `f.Field(path)` or `f.ErrorFor(path)` SHALL leave the path to its
callers: each component SHALL carry a summary of the paths it leaves open, the
parameter that passes the path, a field of it (`o.Name`), or a constant, through
the helpers it calls, of its package and of other packages of the module. A
call that passes a form of a named input type SHALL resolve the path at the
call: a constant, `f.Name` with constant parts, or a struct literal's constant
field. A constant path the form's input lacks SHALL be a generation error that
names the call and the path, as the form's own spread does; any other path
SHALL stop the view or the block that makes the call (`spreads f(...) with a
path the generator cannot follow: write a constant path, or f.Name with constant
parts`), and a helper that spreads a path that is neither its parameter nor a
field of one SHALL stop its own. The generator follows a path through
components at most eight fields deep (`maxPathFields`): a component that passes
a field of a pointer field on to itself generates and ends, the path beyond the
bound being one the generator cannot follow, which stops the view as any such
path does (`stopFieldPath`). A pointer field a struct literal leaves out is a
path the generator cannot follow too, not `""`.

#### Scenario: Paths that build
- **WHEN** a view passes `"Email"` to a helper directly, through two levels of helpers, to a helper of another package and through one, `signUp.Name("Items", i, "Title")` for each row, `Opts{Name: "Email", Label: "E-mail"}` to a helper that spreads `o.Name`, and `"Email"` to a helper's select
- **THEN** the view builds and each helper's summary lists the open path it passes on (`internal/templgen` `TestHelperPaths`; blocks `internal/coherence/blocks` `TestHelperPathsCoherence`)

#### Scenario: A path the input lacks
- **WHEN** a template calls `errorOf(signUp, "Nope")`, `twice(signUp, "Items.Title")`, `kit.ErrorOf(signUp, "Items")`, a helper with a struct literal whose field names `"Nope"` or leaves it out, or `selectOf(signUp, "Items.0.Nope")`
- **THEN** generation fails once per call, at the call, with `errorOf(signUp, "Nope"): SignUp has no field "Nope": ErrorFor takes a field path such as "Email" or "Address.City"`, and for a row's field written without its index with `a row's field takes its index, as in "Items.0.Title"` (`internal/templgen` `TestHelperPaths`: the six errors of `bad.templ`)

#### Scenario: A path the generator cannot follow
- **WHEN** a view passes `computed()` to a helper, passes its own path parameter on to a helper of a concrete form, or calls a helper that assigns its path parameter
- **THEN** the view stops, with `spreads errorOf(signUp, computed()) with a path the generator cannot follow`, `spreads errorOf(f, path) with a path the generator cannot follow` and `writes parameter path` (`internal/templgen` `TestHelperPaths`: the verdicts of `Computed`, `Concrete`, `Assigned`)

#### Scenario: A recursive helper's path ends
- **WHEN** `Fields[T any](f ui.Form[T], c *Col)` spreads `f.Field(c.Name)` and, when `c.Next != nil`, calls `Fields(f, c.Next)`, and a page calls it with `&Col{Name: "Email"}`, which leaves the pointer field `Next` out
- **THEN** generation ends with no error (`internal/templgen` `TestRecursivePathEnds`, case `formPath`)

#### Scenario: A path of eight fields is followed, one of nine is not
- **WHEN** `Fields[T any](f ui.Form[T], c *Col)` spreads `f.Field(c.Name)` and calls itself with `c.Next`, and a page calls it with a chain of `&Col{Name: "Email", Next: ...}` that ends in `&Col{Name: "Nope"}` after one, eight and nine fields
- **THEN** generation reports `In has no field "Nope"` for the chains of one and of eight fields, and for the chain of nine it reports nothing, its name left to the render (`internal/templgen` `TestPathCutOff`, cases `1Fields`, `8Fields`, `9Fields`)

### Requirement: Only an executable script in templ.Raw is reported
The development check of the text `templ.Raw` writes in the browser SHALL
report a script element only when the HTML parser would run it, and SHALL
NOT report a data block: a script whose first `type` attribute, stripped of
ASCII white space and compared without case, is `application/ld+json` or
`application/json`. Every other script SHALL be reported: no `type`, an empty
one, `module`, `text/javascript`, `text/plain`, a type with a suffix or with a
character other than ASCII white space around it (a vertical tab, a no-break
space), a type written with a character reference, a `data-type` attribute, a
data block that is not the first `type`, and a tag that does not end. Text
that holds a data block followed by an executable script SHALL be
reported, also when the data block's own text holds `</script><script>`.
Nothing SHALL be reported in production, and the markup SHALL be written as it is.

#### Scenario: A data block is written and not reported
- **WHEN** `templ.Raw` writes `<script type="application/ld+json">{"name":"</script>"}</script>` in development
- **THEN** the text is written as it is and nothing is reported (`browser` `formRender.test.mjs`: `templ.Raw goes in unescaped; a script element is reported once in development`)

#### Scenario: What is executable and what is inert
- **WHEN** `executableScript` reads the sixteen texts of executable scripts (among them `<script>x()</script>`, `<script type="module">`, `<script type="\vapplication/json">`, a no-break space after the type, `application/&#106;son`, a data block followed by `<script>x()</script>`) and the thirteen of data blocks (among them `<SCRIPT TYPE=" Application/LD+JSON\n\t">`, single-quoted and unquoted types, `<script/type="application/json" id="d">`, an unterminated data block, a data block holding `<script>`)
- **THEN** it is true for each of the first and false for each of the second (`browser` `formRender.test.mjs`: `an executable script element is one whose type is no data block's, as the HTML parser decides`)

#### Scenario: Data blocks beside scripts
- **WHEN** `executableScript` reads a script before or after a data block, two data blocks of either type, and data blocks holding text that looks like a script
- **THEN** a script before a data block, after one, and after a data block and a paragraph is reported; two data blocks, of `application/json` and `application/ld+json`, are not; text that looks like a script in a data block's string is not reported where the block does not end in it (a JSON-escaped `\u003cscript\u003e`, `<\/script>`, an opening tag never closed, `<script type=module>x()`) (`browser` `formRender.dataBlocks.test.mjs`)

#### Scenario: A data block ends at the first closing tag
- **WHEN** a data block's string holds an unescaped `</script`, in any letter case, followed by `<script>x()</script>`, or by `<img src=x onerror=y()>`, or by nothing
- **THEN** the block ends there and what follows is read again: the `<script>` that follows is reported, the `<img>` (not a script element) and nothing are not (`browser` `formRender.dataBlocks.test.mjs`)

#### Scenario: A data block that does not end
- **WHEN** a data block is not closed and nothing follows it
- **THEN** it is not reported (`browser` `formRender.dataBlocks.test.mjs`)

#### Scenario: The check over-reports and never under-reports
- **WHEN** the text holds `<!--<script>` in a data block followed by `</script><script>x()</script>`, a `</scripty` inside a data block's string followed by a script, or a script inside an HTML comment
- **THEN** each is reported though a browser would not run it, which is the safe side: the check reports a script the browser would not run, never the reverse (`browser` `formRender.dataBlocks.test.mjs`)

### Requirement: A form post that got no answer is not sent again
A form submission whose request failed without an answer SHALL NOT be sent
again by the runtime, since it may have reached the server; the form SHALL
report the failure as `network`.

#### Scenario: Post without an answer
- **WHEN** a form's post fails without an answer
- **THEN** one request was sent and the form's error shows `network` (`browser` `networkChange.reads.test.mjs`)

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

### Requirement: A password field is written as no other control that shows what was sent
A field path written by `Field` both as a password input and as a control that
shows what was sent (a text-like or hidden input, a checkbox or radio, a
select, a textarea), in either order, in one render of a page that shows a
failed submission, SHALL panic with a message naming the form and the field:
`ui: form "NAME": Field: "PATH" is written as a password input and as a control
that shows what was sent, which would show the password: write a password field
as password inputs only`. A row's field SHALL count in any row (`Items.0.Qty`
and `Items.1.Qty` are one field), and a path written as a password input twice,
or another path beside it, SHALL NOT panic.

#### Scenario: Either order
- **WHEN** `Plan` is written as a text area, a select, a text input, a hidden input or a checkbox and then as a password input, as a password input and then as a text area or a text input, and `Items.0.Qty` as a text input and `Items.1.Qty` as a password input, in a render of a failed submission
- **THEN** each pair panics with the message above for the second path written (`rx/ref` `TestFormFieldRefusesAPasswordWrittenTwice`)

#### Scenario: Not twice
- **WHEN** a field is written as a password input twice, and another field as a text input
- **THEN** nothing panics (`rx/ref` `TestFormFieldRefusesAPasswordWrittenTwice`)

### Requirement: A bool that is not yes or no is a field error
A `bool` field sent with a text other than `on`, `true` and `false` (an empty
text, `1`, `maybe`, `On`) SHALL be a field error with the fixed text `is not
yes or no`, in the input and in a row, answered as a failure as a number that
does not parse: 422 with the form, the form's function SHALL NOT run, and the
text sent SHALL be shown again by a text-like input. A malformed value of a
declared scalar field SHALL be a field error for every scalar type; the shapes
that still answer a plain 400 are a malformed body, a name over 256 bytes, a
name or value that is not UTF-8, a name that is no field, a scalar or row
field given twice, `_shards` or `_resources` given twice, text for a file
field, and row indexes with a gap or out of range.

#### Scenario: A value that is no bool
- **WHEN** the body holds `Terms=`, `Terms=1`, `Terms=maybe` or `Terms=On`
- **THEN** the input decodes with the field error `is not yes or no` for `Terms`, and the answer is not an error (`internal/render` `TestDecodeForm`)

#### Scenario: A bool in a row
- **WHEN** the body holds `Items.0.Urgent=yes`
- **THEN** row 0 is kept and `Items.0.Urgent` is the field error `is not yes or no` (`internal/render` `TestDecodeRows`)

#### Scenario: The form answered 422
- **WHEN** a form with a select over `Yes` and a text input over `Agree`, both `bool`, receives `Yes=&Agree=maybe`, `Yes=1&Agree=on`, `Yes=true&Agree=1`
- **THEN** each answer is 422, the function does not run, the error `is not yes or no` shows at the field or fields concerned, the text input shows `maybe` or `1` as sent, and the select keeps the author's disabled placeholder or `true` (`ui` `TestFormBoolNotYesNo`)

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
(`ui.Invalid`) SHALL come back at the field with the placeholder shown. A
universal page whose view reads the form's input (`f.Values`) when the input has
a pointer field SHALL generate: an optional value travels as `null` or its
scalar (capability `typed-values`, requirement "Optional values travel"), so
the view shows what the server shows after a failed submission. An input that
does not travel (a field of type `int64`, a `*int64`, or any other type the
browser cannot hold) SHALL still fail generation, as any expression the browser
cannot run: the error names the form's input, the field and its type and gives
three ways out, to write its controls with `f.Field`, which gives back what was
sent, to read their initial values from a resource whose result the browser
holds, and to mark the page `//templstack:server`; `-explain` SHALL print the
same. A template's `switch` on such a field SHALL take `case nil`, compared as
Go does with nil, and SHALL refuse a `case` that names another optional value.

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
- **WHEN** a universal page reads `offerForm.Values(Offer{Title: "a"})` of a form whose input has a `*bool` field `Done` and writes a select over it with `Field`, and another page reads `sizedForm.Values(Sized{})` of an input with an `int64` field
- **THEN** the first generates, and a generated file decodes the input as `{Title:t,Done:?b}`; the second fails `templstack generate` with exit status 1, `app.templ:5:10: in page PKG.Page: has an expression the browser cannot run: sizedForm.Values of offer.Sized, whose input has no JavaScript form (the field Sized.Size of type int64): `, followed by `write its controls with f.Field`, `read their initial values from a resource` and `or mark the page //templstack:server`, and `-explain` names the field (`cmd/templstack` `TestPointerFormValuesIsUniversal`)

#### Scenario: A translation of a pointer input read
- **WHEN** the translation of a view meets `choiceForm.Values(choiceInput{})` of a form whose input has a `*int64` field (an optional value of a sized integer, no value) `PurchaseOnly`
- **THEN** it is refused with `choiceForm.Values of rejected.choiceInput, whose input has no JavaScript form (the field choiceInput.PurchaseOnly of type *int64)` (`internal/transpile` `TestRejected`, `testdata/rejected/formvalues.go`)

#### Scenario: A switch on a pointer field
- **WHEN** a page's template switches on `v.Done` of `offerForm.Values(Offer{})` with `case nil` and a `default`, and another switches with `case w.Done`, `w` being another read of the same input
- **THEN** the first generates and a generated file compares the tag with `=== null`; the second fails with `comparing two optional bools is not supported in a reactive expression: Go compares the pointers; compare each with nil, then their values` (`cmd/templstack` `TestPointerSwitchCases`)

### Requirement: The author's checked on a radio is its initial state
On a radio with `f.Field`, a `checked` the author writes (bare, `checked?={ cond }`
or inside an `if`) SHALL be the radio group's initial state: it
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

#### Scenario: A radio written checked?={ cond } or inside an if
- **WHEN** a block writes radios `free` with `checked?={ on }` and `pro` with `if !on { checked }`, both with `Choices.Field("Plan")`, for `on` true and false, rendered for no submission, for the failure of another form (`Email=a`), and for the failures that sent `Plan=pro`, `Plan=free`, `Plan=gold`, and `Yes=true` (a failure of this form that did not send `Plan`)
- **THEN** the checked radio is the author's (`free` for `on`, else `pro`) for the first, second and last, `pro`, `free` and none for the others, and the browser's markup equals the server's each time (`internal/coherence/blocks` `TestFormCheckedCoherence`); the generator writes both forms (`internal/templgen` `TestGolden`, the case `formfields`, `testdata/golden/formfields/fields.templ` `Checked`)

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

### Requirement: The application words a form's problems
Every field error the framework itself writes for a form because a value did
not decode SHALL be a `ui.Problem` with an English default, the text of its
`String()`: `ui.NotWholeNumber` (`is not a whole number`), `ui.NotNumber` (`is
not a number`) and `ui.NotYesNo` (`is not yes or no`) for values that do not
parse, and `ui.UploadNeedsScript`, `ui.UploadExpired`, `ui.UploadFailed` and
`ui.UploadTooLarge` for stored file fields (capability `direct-uploads`,
requirement "The application words the problems of stored files"), and
`ui.FormTooLarge` (`413 request body too large`) for a whole submission over
its form's limits, the body's size or the count of fields, which is no field's
error. A row's
field SHALL be worded under its full path (`Items.1.Quantity`), and a `*bool`,
`*int` or `*float64` field SHALL get the problem of its element.
`ui.ProblemText(fn func(cx *ui.Cx, field string, p ui.Problem) string)` SHALL set
ONE function for the whole process that words a problem for the request: `field`
is the path and `cx` is the one the form's function would get, so
`ui.FormName(cx.Request())` tells the form. The text SHALL be chosen on the
server, before the answer is written, and the 422 JSON of the runtime, the 422
page's `f.Error` and `uitest`'s `FormErrors()` SHALL carry the final text.
`""` from `fn` SHALL leave the English default for that field, and
`ui.ProblemText(nil)` SHALL restore every default. A form submission over its
form's limits SHALL be answered 413, `Cache-Control: no-store` and
`Content-Type: text/plain; charset=utf-8`, with the text `fn` returns for
`ui.FormTooLarge` and the field `""`, a document submission and one in place
alike, and the function SHALL not run; the text SHALL be written as plain text,
never as HTML. Without that text (no function set, `""` returned, a text that is
not valid UTF-8, or a panic of `fn`) the body SHALL be exactly `413 request body too large` and a line feed,
as before this problem existed. A text of `fn` that is not valid UTF-8 SHALL
count as a panic of `fn` does: the English text is used and the failure is
reported. The page in place SHALL keep reporting a
server's 413 as `Failed()` `status 413` and the runtime's own size check as
`too large`; the 413 of procedures, resources, shards and the direct-upload
hooks SHALL not be worded. A field error the
application wrote with `ui.Invalid` SHALL never reach `fn`. A panic in `fn`
SHALL be recovered: the English text is used for that field and the failure is
reported to `OnError`, a `Failure` of kind `form` with the form's name, the
panic and its stack, and the status of the answer, or status 0 where the
function words a direct form's stored field while a page renders (capability
`direct-uploads`, requirement "A page words a direct form as that form"), which
no answer carries. The `Failed()` reasons are
codes, not sentences, and SHALL stay as they are.

#### Scenario: English without a function
- **WHEN** no function is set and a submission sends `Agree=maybe` for a `bool`
- **THEN** each problem's `String()` is its English text, `FormTooLarge`'s being `413 request body too large`, and the 422 holds `is not yes or no` for `Agree`, whatever the request's cookies (`ui` `TestProblemDefaults`)

#### Scenario: A function words a problem for the request
- **WHEN** a function answers Portuguese for a request with the cookie `lang=pt` and `""` otherwise, and `Agree=maybe` is submitted with and without the cookie
- **THEN** the 422 holds the Portuguese text for the first and `is not yes or no` for the second, and the function was told the form `uiFormServe.yesNo`, the field `Agree` and `NotYesNo` each time (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: The page rendered again shows the text
- **WHEN** a document submission sends `Yes=maybe` and the request carries `lang=pt`
- **THEN** the answer is 422 and the page's `f.Error` for the field is the Portuguese text (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: A row's field and a pointer
- **WHEN** a row form is submitted with `Items.1.Quantity=abc`, and another form with `P=maybe` for a `*bool`
- **THEN** the function is called once with the field `Items.1.Quantity` and `NotWholeNumber`, the row shows the Portuguese text, and the `*bool` field `P` is worded as `NotYesNo` (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: An application's error never reaches the function
- **WHEN** the form's function fails a row with `ui.Invalid` (`must be positive`)
- **THEN** the page shows `must be positive` and the function was not called (`ui` `TestProblemTextWordsDecoding`)

#### Scenario: A submission over the limits is worded
- **WHEN** a function answers Portuguese for a request with the cookie `lang=pt` and `""` otherwise, and the edit form receives a body of 1 MiB and more of `Email` and, in another submission, 1001 fields, each as a document submission and in place, with and without the cookie
- **THEN** each answer is 413 with `Cache-Control: no-store` and `Content-Type: text/plain; charset=utf-8`, with the Portuguese text and a line feed for the requests with the cookie and `413 request body too large` and a line feed for the others, the form's function does not run, and the function was told the form `uiFormServe.edit`, the field `""` and `FormTooLarge` for each of the eight requests that reached it (`ui` `TestProblemTextWordsFormTooLarge`)

#### Scenario: Without a function the line is the same as before
- **WHEN** no function is set and a body over the limits is submitted, in place and as a document
- **THEN** the answer is 413 with exactly `413 request body too large` and a line feed, the plain text type and `no-store`, and the form's function does not run (`ui` `TestProblemTextWordsFormTooLarge`)

#### Scenario: A multipart submission that is too large
- **WHEN** a form with a file field is posted as multipart with a body above its upload limit, with more than 1000 parts, with text values above 1 MiB together, and with one text value above what the parser keeps in memory, as a document and in place, with `ui.ProblemText` set and without
- **THEN** each answers 413, `text/plain; charset=utf-8`, `no-store`, with the application's text for `FormTooLarge` and the field `""` when set and `413 request body too large` and a line feed without, and the form's function does not run (`ui` `TestProblemTextWordsFormTooLarge`)

#### Scenario: The text is plain text
- **WHEN** the function answers `<b>grande</b>` for `FormTooLarge`
- **THEN** the 413 body is `<b>grande</b>` and a line feed, with `Content-Type: text/plain; charset=utf-8` (`ui` `TestProblemTextFormTooLargePlain`)

#### Scenario: A panic of the function leaves the line
- **WHEN** the function panics and a body of more than 1000 fields is submitted
- **THEN** the answer is the 413 with exactly `413 request body too large` and a line feed, and `OnError` was told one failure of kind `form`, name `uiFormServe.edit` and status 413, with the panic `no words` and a stack (`ui` `TestProblemTextPanicFormTooLarge`)

#### Scenario: Empty text is the default, nil restores
- **WHEN** a function answers Portuguese for `N` and `""` for `Skip`, both sent as `x`, and later `ui.ProblemText(nil)` runs
- **THEN** the errors are `N`: Portuguese, `Skip`: `is not a whole number`; after `nil` every problem is English again (`ui` `TestProblemTextEmptyIsDefault`, `TestProblemTextWordsDecoding`)

#### Scenario: A panic while a page words a direct form
- **WHEN** the function panics while a page that places a direct form renders
- **THEN** the page renders without words for that form, and `OnError` was told one failure of kind `form` for each stored field worded, with the worded form's name and status 0 (`ui` `TestUploadTextsPanicIsTheWordedForms`)

#### Scenario: A panic in the function
- **WHEN** the function panics and a submission sends `Yes=maybe&Agree=maybe`
- **THEN** the answer is the 422 with `is not yes or no` for both fields, and `OnError` was told two failures of kind `form`, name `uiFormServe.yesNo` and status 422, each with the panic `no words` and a stack (`ui` `TestProblemTextPanicDecoding`)

#### Scenario: The test client shows the text
- **WHEN** `uitest` submits `Age=abc` in place and as a document to a form whose function words `NotWholeNumber`
- **THEN** `FormErrors()["Age"]` is the worded text and the page rendered again after the 422 contains it (`ui/uitest` `TestFormErrorsWordedProblems`)

#### Scenario: The exported names
- **WHEN** the exported names of package `ui` are listed
- **THEN** `Problem`, `ProblemText` and `FormTooLarge` are among them (`ui` `TestExportedNames`)

#### Scenario: A server's 413 in place fails the form
- **WHEN** an enhanced submission is answered 413, with a plain-text body (the application's own words) or with a JSON body shaped like `{"errors":{"Email":"x"}}`, on a page whose `Email` shows the error `kept`
- **THEN** the body is neither read as errors nor shown: `Failed()` is `status 413`, `Pending()` is false, the form's errors are as they were (`Email` still `kept`), and one `templstack:error` with detail `{ kind: "form", name: "signup", status: 413, reason: "status 413" }` reaches a listener on `document` (`browser/test/form.test.mjs`: `a submission answered 413 fails with status 413 and its body is neither read as errors nor shown`)

#### Scenario: A text of the function that is not UTF-8
- **WHEN** the function returns the byte `0xff` and a submission in place sends `Count=x`
- **THEN** the answer is 422 with `is not a whole number` for `Count`, and `OnError` was told one failure of kind `form`, the form's name and status 422, `ui: the text of ProblemText holds text that is not valid UTF-8`, without the text (`ui` `TestInvalidTextOfProblemText`)

### Requirement: A field's hints are written alike by the server and the browser
A render in the browser of `{ f.Field(path, ui.DescribedBy(ids...))... }`
SHALL write the same attribute bytes as the server, the `aria-describedby`
and the marker `data-ts-field` with its hints member, the ids escaped as an
attribute value is, for an instance, a row's field, a checkbox and an
error shown; and a hint that is no id SHALL throw there with the same
message the server panics with.

#### Scenario: The server's bytes
- **WHEN** the table `browser/testdata/formrender.json`, which the server writes, holds fields with hints `newPwHint`, `newPwHint` and `more` with an error, `rowHint-0` on a row's field with an error, `h&<1>` on an instance whose key is `k y`, `agreeHint` on a checkbox, and ids holding quotes and a control character
- **THEN** the browser writes the same bytes for each, and none for a hidden input given a hint (`ui` `TestFormRenderTable`; `browser/test/formRender.test.mjs`: `f.Field(path) is the server's`)

#### Scenario: The same panic
- **WHEN** the browser renders a field with a hint that is `""`, `a b`, or holds a tab, line feed, form feed, carriage return or a lone surrogate
- **THEN** it throws a `Panic` with the message `ui: form "uiFormRender.plain": Field: ui.DescribedBy: ID is no id: write a text without whitespace`, ID as JSON text (`browser/test/formRender.test.mjs`: `a hint of f.Field that is no id panics, as the server's does`)

### Requirement: DescribedBy is checked at generation
`templstack generate` SHALL read the options of `f.Field(path, options...)`
where they are written and SHALL refuse, with an error at the option: an
option that is not written inline as `ui.DescribedBy(...)` (a variable, a slice
spread `opts...`, the result of another function), `ui.DescribedBy` with no id
or with a spread (`ids...`), an id that is a constant and is empty, holds ASCII
whitespace or is not valid UTF-8 (`ui.DescribedBy: "a b" is no id: write a text without
whitespace`), and an option on a hidden `<input>`, with or without its own
`value`. An alias of the `ui` import and a dot import SHALL be accepted. An
`aria-describedby` written on the element beside `Field` SHALL still be
refused, and the message SHALL name `ui.DescribedBy` as the way to name the
elements that describe the field. A constant path SHALL be checked as for a
`Field` without options. A non-constant id (an expression, a parameter, a
state's `Get()`) SHALL be accepted and is checked when it renders. The rewrite
SHALL pass the ids after `Field`'s own arguments, in a template, a block the
browser renders again and a view, and SHALL remove an import of `ui` that only
`DescribedBy` used. A generic helper SHALL be allowed to call `Field(name,
option)` on a form whose type holds a type parameter, and a block with such a
call SHALL still build.

#### Scenario: What generation refuses
- **WHEN** a template writes `aria-describedby="hint"` beside `account.Field("Name")`, an option `opt`, `opts...`, `ui.DescribedBy(ids...)`, `ui.DescribedBy()`, `ui.DescribedBy("")`, `ui.DescribedBy("ok", "a b")`, `ui.DescribedBy("a\tb")`, and `ui.DescribedBy("h")` on a hidden input with and without a `value`
- **THEN** each is an error at its position with the text the golden holds, the first naming `ui.DescribedBy`, and the valid `ui.DescribedBy("fine")` on a text input is the only line without one (`internal/templgen` `TestErrors`, the case `formhints`, `testdata/errors/formhints/errors`)

#### Scenario: A hint written in a template
- **WHEN** a template writes hints as a constant id, two ids, an expression, an id in a loop, two options on one field, and, in a block the browser renders again, a parameter and a state's value
- **THEN** the generated code passes them after the path, kind and own value, `FormField(ctx, account, "Name", "value", "", "nameHint", "nameMore")`, and the block's function passes the same (`internal/templgen` `TestGolden`, the case `formhints`)

#### Scenario: The import of ui goes with its last use
- **WHEN** `ui` is imported under another name, or dot-imported, and only `DescribedBy` uses it
- **THEN** the generated file has no import of `ui`; where a parameter has the type `ui.Form[T]` the import stays (`internal/templgen` `TestGolden`, the cases `formhintsalias`, `formhintsdot`, `formhintstype`)

#### Scenario: A hint in a generic helper
- **WHEN** a generic helper `templ genericHinted[T any](f ui.Form[T], name string)` writes `f.Field(name, ui.DescribedBy("hint-" + name))`, called with a constant path, and another block writes `Signups.Field("Email", ui.DescribedBy("emailHint", name))`
- **THEN** both blocks build, and a non-constant path of a form whose input is known still stops its block (`internal/templgen` `TestBlockFormPaths`)

### Requirement: A failed submission shows optional values alike on the server and in the browser
Member `o`, of the table of a page that shows a failed submission and of the
422 answer to a submission in place, SHALL hold the form's input with `null` for a pointer field that is nil (a control
absent or empty) and the value of one made (`false`, `"0"`, `"1.5"`), and `null`
for a sensitive pointer field, as the view's `f.Values` decodes it.

#### Scenario: The input in member o
- **WHEN** a form with `Title`, `News *bool`, `Count *int`, `Rate *float64` and a sensitive `Pin *int` fails with every choice nil and a `Pin`, with `false`, `0` and `1.5`, and with `true` and `-1`
- **THEN** the member holds the input `{"Title":"a","News":null,"Count":null,"Rate":null,"Pin":null}`, `{"Title":"","News":false,"Count":"0","Rate":"1.5","Pin":null}` and `{"Title":"","News":true,"Count":"\u002d1","Rate":null,"Pin":null}` (`internal/render` `TestOutcomeMemberOptionalValues`)

### Requirement: A choice in the example
The sign-up example of `examples/forms` SHALL ask for a newsletter with a `*bool`
select that begins with a disabled placeholder the author selects: nothing sent
or `maybe` SHALL be refused at the field with the placeholder shown, `false` and
`true` choices the welcome names, and a failure for another field keeps the
choice made.

#### Scenario: The newsletter choice
- **WHEN** the example is submitted without `Newsletter`, in place, with `maybe`, with `false` and `true`, and with `Newsletter=false` and an age that fails
- **THEN** the first is 422 with the placeholder selected and `choose yes or no` at the field (in place, `Newsletter` is the one error), `maybe` is 422 with the placeholder, the choices are 303 with `Welcome, linus! Newsletter: no` and `Newsletter: yes`, and the last is 422 with `<option value="false" selected>no</option>` (`examples/forms` `TestNewsletter`)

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
- **THEN** its `action` is `/?save&_form=refForm.save` each time (`/?save&_form=refForm.save&_key=k+1` for the instance) and its marker ends with `,null,"/?save"]` (`rx/ref` `TestFormRefFixedAction`)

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

#### Scenario: A form at the address of a generated tree
- **WHEN** the form declared with the action `/note`, in the generated tree whose addresses end without a slash (`browser/e2e/formslash/plain`), and the one declared with `/note/`, in the tree whose addresses end in one (`slash`), each the action that is the page's address as its tree spells it, are submitted from `/` as a document and in place, and the page is got
- **THEN** the document submission answers 303 to the address and the in-place one 204 with the redirect to the address, the function ran once for each, the page's form renders `action="ADDRESS?_form=NAME"`, and in development no warning is logged (`ui/uitest` `TestFormActionAtTheTreesAddress`)

#### Scenario: A form beside the slash of a generated tree
- **WHEN** the form declared with the action `/note/`, in the tree whose addresses end without a slash, and the one declared with `/note`, in the tree whose addresses end in a slash, are submitted at their actions as a document and in place, and posted at the tree's address with `_form=NAME`, as a document and in place, and a name nothing declares is posted at that address the same way, in production and then in development
- **THEN** the post at the action's path answers 308 with `Location` the tree's address with `?_form=NAME` and the function ran no time; the post at the tree's address answers 404, equal to the unknown name's in status, every header but `Date` and body; in development one warning (`ui: the action of a form is not its page's address as the tree spells it`) names the form, its action and the tree's address, however many posts, and in production none is logged; the page renders the action as declared, with the final slash the tree does not spell (`ui/uitest` `TestFormActionBesideTheTreesSlash`)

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

### Requirement: A form post's failure is plain
A failure answered to a form post, a document's or the runtime's, and to any
request other than a `GET`, `HEAD` or view navigation SHALL be the plain answer
of its status with `Cache-Control: no-store`, never the error page, decided by
the same function as for a path that names no page ("An error answer follows
Accept" of `routing`). A form post to a page whose function ends in `NoPage` or
`ui.Fail(404)`, or that its guard refuses with `ui.ErrorPage(w, r, 404)`, SHALL
answer as a post to a path that names no page: the plain `404 page not found`,
alike in status, body and every header but `Date`. The runtime reports a
failed submission with the answer's status.

#### Scenario: A post to a page that names nothing
- **WHEN** a placed form is posted as a document and in place to `/hidden/nothing`, to a page its guard refuses with `ui.ErrorPage(404)`, to a page whose function ends in `NoPage` and to one that ends in `Fail(404)`, in a tree with an error page
- **THEN** the first answer is the plain `404 page not found\n` with `Cache-Control: no-store`, and the other three equal it in status, body and every header but `Date` (`ui` `TestFormPostToNoPageAnswersAsUnknown`)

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
A submission that sends such a name SHALL be refused with 400 before the
function runs, as a document and in place, and nothing of its value SHALL be in
the answer.

#### Scenario: The shared table
- **WHEN** each path of `browser/testdata/rowless.json` (`Users.0.Pin`, `Order.Users.12.Pin`, `Users.Pin`, `Users.00.Pin`, `Users.1000.Pin`, `Users.-1.Pin`, `Users.0.Pin.`, `users.0.Pin` and the others) is given to the server's and the browser's `rowless`
- **THEN** each gives the table's `rowless` (`internal/render` `TestRowlessFollowsTheSharedTable`; `browser` `form.test.mjs`: `rowless is the shared table's`)

#### Scenario: The controls of every row
- **WHEN** a form's marker lists `Users.Pin` as sensitive and the controls `Users.0.Pin`, `Users.7.Pin`, `Users.Pin` and `Users.0.Name` hold `typed`, and the submission is answered 422 in place
- **THEN** the three `Pin` controls are empty, `Users.0.Name` and the email input keep `typed` (`browser` `form.field.test.mjs`: `a sensitive row field's controls are emptied in every row after a 422 in place`)

#### Scenario: A hand-written name without an index
- **WHEN** a control is named `Users.Pin` and the server is asked whether `Users.Pin` is sensitive
- **THEN** the browser empties the control after a 422 in place as above, and `Sensitive("Users.Pin")` is false (`browser` `form.field.test.mjs`, the control `Users.Pin`; `internal/render` `TestSensitiveRowLeaf`)

#### Scenario: A name without an index is sent
- **WHEN** a form whose rows' `Pin` is written as a password input is sent `Users.Pin=hunter2`, as a document and in place
- **THEN** each answer is `400 bad request` without the value in body or headers, and the function does not run (`ui` `TestRowPasswordSentWithoutIndexIsRefused`)

#### Scenario: A row's single select in a render the browser makes
- **WHEN** a form whose descriptor lists `Users.Pin` renders single selects bound to `Users.0.Pin`, `Users.7.Pin` and `Users.0.Name`, the outcome holding a text for `Users.0.Name` alone
- **THEN** the two `Pin` selects mark nothing and keep the author's `selected`, and the `Name` select shows what was sent (`browser` `boundSelect.test.mjs`: `a sensitive row field's single select marks nothing and keeps the author's selected`)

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
shows its option of `""` if it has one, else, a single one, what the server's
page shows for a value no option holds (`client-reactivity`, "Initial content
of text areas and selects"), its signal `""`), and its signal SHALL follow, so that no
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

The runtime SHALL write an unbound control's live state only where it differs
from its author's, so that a control that already showed it follows a later
answer's default, except that it SHALL always write the value of an unbound
number, date, time, month, week or datetime-local input, and of any input the
browser reports as holding text its type does not take (`validity.badInput`),
so that no text the visitor typed stays on screen where the control's value
does not tell of it. The radio button or the single select's option that an
unbound control shows once it was given back SHALL NOT count as the visitor's
choice: a later answer or block render that marks another member SHALL move
the group or the select to it, until the visitor chooses again.

A control that was written keeps what it was given against a later default: a
text-like input, a textarea, a checkbox or a `multiple` select that had to be
changed (but a hidden input, whose value is its attribute and which so follows
a later answer's), and, changed or not, an input whose value is always written
and a `range` or `color` input without a `value`. Two single selects may not
follow a later mark: one with a `size` above 1 that went back to no option can
stay empty when the mark lands on the option the visitor had chosen, and one
whose `value` a signal writes one way keeps the option it was given.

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

#### Scenario: A hidden input
- **WHEN** hidden inputs of two sensitive fields, one still holding the `value` its author wrote and one a script wrote, and one of another field are answered 422 in place
- **THEN** the two sensitive ones are `""` and the third keeps its value (`browser` `form.field.test.mjs`: `a sensitive hidden input that holds what was sent is emptied after a 422 in place, an author's value too`)

#### Scenario: A choice given back follows a later mark
- **WHEN** a form in a shard holds a sensitive select and radio group, their
  author marking a member or none, untouched or changed by the visitor, the
  form is answered 422 in place or with a stay that keeps the values, and
  later answers of the shard move the mark, set one where none was or take it
  off, and back
- **THEN** each shows the member each answer marks, and without a mark the
  select its first enabled option and the group none (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`; `browser`
  `form.field.test.mjs`: `a sensitive select and radio group, changed, follow
  a later mark after …, until the visitor chooses` and its `untouched` rows)

#### Scenario: Chosen again after it was given back
- **WHEN** after the control was given back the visitor chooses another
  option, or clicks the radio button that shows already, and later answers
  mark others
- **THEN** the visitor's choice stays (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`, rows `SelectChosenAfter` and
  `RadioChosenAfter`; `browser` `form.field.test.mjs`, the same rows as above)

#### Scenario: An untouched control follows a later default
- **WHEN** a sensitive text input, textarea, checkbox and `multiple` select
  that the visitor never changed are answered 422 in place or with a stay that
  keeps the values, and a later answer changes their defaults
- **THEN** each shows the new default (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`; `browser`
  `form.field.test.mjs`: `a sensitive control that shows its author's is not
  written after …: it shows a later default`)

#### Scenario: A changed control keeps what it was given back
- **WHEN** the visitor had typed into a sensitive text input and textarea,
  checked a checkbox and chosen in a `multiple` select, the form is answered
  the same way, and a later answer changes their defaults
- **THEN** each keeps what it was given back (`browser/e2e`
  `TestSensitiveChoiceGivenBackIsNotTheVisitors`, rows `TextTyped`,
  `AreaTyped`, `BoxChanged`, `MultiChanged`)

#### Scenario: Nothing entered stays on screen
- **WHEN** a sensitive password input holds typed text, a number input
  `4111-22`, date, time, month, week and datetime-local inputs are half
  filled, and a text input holds text an input method is still composing, and
  the form is answered 422 in place or with a stay that keeps the values
- **THEN** each control shows on screen what it showed as the page loaded
  (`browser/e2e` `TestSensitiveChoiceGivenBackIsNotTheVisitors`)

#### Scenario: Written where the value may hide text
- **WHEN** sensitive number, date, time, month, week and datetime-local
  inputs, one whose type is written `NUMBER`, an email input the browser
  cannot take and a text input, all holding their author's value, are answered
  422 in place or with a stay that keeps the values
- **THEN** the value of each but the text input is written (`browser`
  `form.field.test.mjs`: `a sensitive control that may show text its value
  hides is written after …, though its value is its author's`)

#### Scenario: A bound select without an option of the empty text
- **WHEN** bound selects of a sensitive field, the signal's option marked by the server or one chosen by the visitor, with and without a disabled first option and an option of `""`, are answered 422 in place
- **THEN** each shows its option of `""` where it has one and else its first enabled option, never the one it was rendered with for that, and each signal is `""` (`browser/e2e` `TestBoundRowsSensitiveSelectShowsItsDefaultInTheBrowser`, rows `Marked`, `MarkedChosen`, `Placeholder`, `Empty`, `EmptyDisabled`, `EmptyChosen`)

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

#### Scenario: Past the time limit
- **WHEN** after a 422, of a document or in place, another submission runs past the form's time limit
- **THEN** `Failed()` is `timeout` and `f.Values` gives the failed submission (`browser` `form.values.test.mjs`: `a submission past the time limit keeps the values of the 422 before it`)

#### Scenario: A direct upload's hook
- **WHEN** after a 422, of a document or in place, a file is chosen for a direct upload, and its hook answers the next submission 422
- **THEN** the field shows the hook's error, the form is not submitted, and `f.Values` gives the initial values (`browser` `form.values.test.mjs`: `a direct upload hook's 422 gives f.Values the initial values again`)

#### Scenario: A local holds the values
- **WHEN** a block reads `f.Values` through a local `{{ v := f.Values(In{Name: "initial"}) }}` and through a call of its own, and the form is answered in place with `Name` `ann`
- **THEN** the block captures the local's value and shows `initial` for the local and `ann` for the call (`internal/templgen` `TestValuesHeldInALocal`)

### Requirement: A password input written by hand is sensitive
An `<input>` written inside the element that spreads `f.Attrs()`, in a branch
or a loop, among the children given to a component, or in a component of the
same package that it calls, whose parameters are followed to the call, whose
`type` generation sees to be `password` among its values ("What a hand-written
input registers and withholds"), the word in any case and with outer spaces,
SHALL register every `name` generation sees for it by the form's input type as
a password input written with `Field` is ("A password input is never given
back"): the field is sensitive in every form of that input. A `name` is a
constant, `f.Name` with constant parts (a row's field with its index), or a
component's parameter given one. A name that is no field of the input, an input
without a name, one outside the form's element and one in which generation sees
no `password` SHALL register nothing. A component of another package, also one
placed in the form, a method component, a component rendered as a value, what
another build compiles in place of a component's file, children given to a
component that writes the `<form>` itself, a shard inside the form and raw HTML
are not followed: the page's scan and the runtime cover a password input the
page renders. Where the generated code cannot name the form's input type
(generic, declared in a function, unexported in another package), nothing SHALL
be registered or withheld, `templstack generate` SHALL print a note that names
`ui.Sensitive`, and no block or view SHALL stop for the hand-written input, also
through a generic form helper; `f.Field` of a password input stops as before.

#### Scenario: What registers
- **WHEN** templates write password inputs by hand with a constant name, in a branch, with a type or a name that a condition chooses, in a loop by `f.Name`, in a component of the package, among a component's children, in two forms, in a generic form's component, and beside a spread or a bound `type` after a written `type="password"`, and others outside the form, of another type, without a name or with a name that is no field
- **THEN** each file registers the former's paths under its form's input type and none of the latter's (`internal/templgen` `TestLiteralPasswords`)

#### Scenario: A password among the values generation follows
- **WHEN** an input `Pin` takes `password`, in capitals or with outer spaces, among its types from a literal spread, one that writes its name too, a function, a local, a key added to attributes, attributes in a local or returned by a function, a closure that sets a function's local, or a component's parameter, also beside a spread of `f.Field`
- **THEN** each file registers `Pin`, withholds nothing and has no note (`internal/templgen` `TestLiteralTypes`, the rows `a literal's password`, `a literal's name and password`, `a function that may be password`, `a local that may be password`, `a closure sets the result`, `a component's password`, `attributes in a local, a password`, `a password added`, `attributes two returns give`, `attributes of one, a password`, `a password beside Field`)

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
Where an `<input>` in a form's element, read as above, may be a password input
that registering does not cover ("What a hand-written input registers and
withholds": a computed name, a type generation cannot read for certain with no
`password` read for certain, attributes passed in, a computed attribute name;
what the tag writes after a `name` and a `type` that are settled does not
count), the generated file SHALL withhold the values of every form of that input type
(`gen.WithholdValues`): the page of a failed submission SHALL carry no `o` for
them, also while the browser renders views, so the browser renders the initial
values again. The answer in place SHALL still carry `o`, without the fields
the runtime names. `templstack generate` SHALL print a note at each such
input, changing neither the exit status nor the other output; `templstack dev`
SHALL print a package's notes on its first generation and then only when they
differ from the last generation's. A registration
after `ui.Assets` ran, or of a value that is no nil pointer, SHALL panic. A form
whose input type the generated code cannot name has nothing to withhold by ("A
password input written by hand is sensitive").

#### Scenario: What withholds
- **WHEN** a form writes a password input with a computed name, an input whose type comes from another package's function, a reactive type alone, attributes passed in that write `type="password"`, attributes beside `Field` whose `type` cannot be followed, or a computed attribute name, and others whose written attributes settle a type other than password
- **THEN** the first ones generate `WithholdValues` for the input type with one note at each input, the attributes passed in also registering the input's name, and the others neither (`internal/templgen` `TestLiteralPasswords`)

#### Scenario: The note
- **WHEN** `templstack generate` reads a form with a password input of a computed name, and another package with a constant one
- **THEN** the exit status is 0 and standard error holds one note, at the input, which says first that the browser shows the form's initial values, not what was typed (`cmd/templstack` `TestWithheldValuesNote`)

#### Scenario: The page and the answer in place
- **WHEN** a form of a withheld input type fails on a document submission while the browser renders views, and in place with the header `1 Pin`, and another form fails too
- **THEN** the first page has no `o` and no password, the other form's page has `o`, the answer in place has `o` without `Pin`'s text, and a value that is no nil pointer panics (`ui` `TestWithheldValues`; that the runtime names the control: `browser` `form.values.test.mjs`, `a submission asks for the values and names the password controls the form's list does not`)

#### Scenario: A name known at run time, in a closed block
- **WHEN** a page's form has, in a closed block, a password input whose name a function gives, and fails with the default
- **THEN** the page holds neither the password nor `o`, and its HTML still shows the typed email and its error (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.loose`)

#### Scenario: The note in development
- **WHEN** `templstack dev` generates a package with such an input, generates it again unchanged, then after a second such input, then unchanged
- **THEN** the four generations print one note, none, two notes and none (`cmd/templstack` `TestWithheldValuesNoteOncePerDevRerun`)

#### Scenario: A registration after the start
- **WHEN** `gen.WithholdValues` runs after `ui.Assets` ran
- **THEN** it panics with `ui: gen.WithholdValues after ui.Assets: the generated code calls it from init, before the program serves` (`ui` `TestWithholdValuesAfterStart`)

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

The page SHALL be read as a browser reads it with scripting, where the content
of a `noscript` is raw text, and as one without, where it is markup. Comments,
declarations and tags SHALL end where the HTML parser ends them: a quote opens
a value only right after the `=` of an attribute's name, and `<!`, `<?` or a
`</` that no letter follows ends at the first `>`. A tag's name SHALL end at
white space, `/` or `>` only, with `A` to `Z` alone lowered, and an `=` where
an attribute's name starts SHALL be the name's first character. Of two
attributes of a name the first SHALL count, its character references read. The
placing of the signal table and the readers of markers SHALL cut a document
alike. No form's tag SHALL count in a `template`.

Where either reading finds that a browser may place a control of the page in
another form than the scan does, the page's forms are in doubt, and the rules
above on the form an input stands in do not apply: every password input of the
page SHALL withhold from every form, one too that only a third reading finds,
to which no element's content is raw text. This is so because a browser may
move an input into an earlier form, and a page the runtime fetches and adopts
gives an input to its nearest enclosing form element. The forms are in doubt
for: a form inside a form, or one never closed; a form's start or end tag, or
a `template`, in an `svg`, a `math` or a `select`, where a self-closing one of
these counts as left open; a start tag inside an element of an `svg` or a
`math` that holds HTML (`foreignObject`, `desc`, `annotation-xml`, `mi`, `mo`,
`mn`, `ms`, `mtext`); a CDATA section or a declaration in an `svg`, a `math`
or a `select`; a `<` in the content of a raw text element there; a `<script`
after `<!--` in a script's text; and a tag cut short. An `object`, an `applet`
or a `marquee` anywhere in the page, and a `td`, a `th` or a `caption` in a
`template`, SHALL put them in doubt too, as such an element may leave a marker
that keeps a formatting element open across forms.

Inside a form, a formatting element (`a`, `b`, `big`, `code`, `em`, `font`,
`i`, `nobr`, `s`, `small`, `strike`, `strong`, `tt`, `u`), an `svg` or a
`math`, every element that has an end tag SHALL be closed by it, in order:
an element closed otherwise, or an end tag that closes none, puts the forms in
doubt. A void element of HTML needs no end tag outside an `svg` or a `math`
only: in one, only a `/` ends an element at its start tag. The end tag of a `p`, `li`, `dt`, `dd` or `option` MAY be left out
where HTML allows it, in no formatting element. The forms are in doubt too for
a form in a formatting element, a formatting element in another of its name, a
start tag of HTML that closes the `svg` or `math` it stands in, and more than
512 elements open so. The end tag of a formatting element that closes none
puts them in doubt wherever it stands.

What a browser places as the scan does SHALL stay per form. A password input
written in raw `svg` counts for the form around it, although the browser makes
no control of it there.

The scan SHALL take time linear in the page. Where raw text elements that a
browser may read as markup nest deeper than 8, the scan SHALL stop there, and
as it cannot name the page's password inputs the page's table SHALL carry no
outcome: no submitted value of any field.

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

#### Scenario: A form's tag in svg or math
- **WHEN** a page writes a form's start or end tag in an `svg` or a `math`, one inside another or closed by the other's end tag, beside a password input `Pin` of another form or of none
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form left open in an svg`, `before the real form`, `a form in an svg`, `a form in a math`, `a form in an svg of an svg`, `an end tag of the other kind`, `an end tag in an svg`)

#### Scenario: HTML, a template or CDATA in an svg
- **WHEN** an `svg` is closed from inside its `foreignObject` or `desc`, holds a `template`, or holds a CDATA section that itself holds an end tag or a start tag
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `an svg closed in its own html`, `an svg closed in its desc`, `a template in an svg`, `a cdata section in an svg`, `a title after a cdata section`)

#### Scenario: Raw text of an svg
- **WHEN** a password input stands after markup in the `title` or `style` of an `svg`, or after a self-closing `title` there
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `an input in an svg's title`, `an input in an svg's style`, `an svg's title closed by the svg`)

#### Scenario: A form in a form or never closed
- **WHEN** a page holds a form inside a form or one never closed, also through a table left open
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form left open`, `a form in a form`, `a form of f in a form`, `a form in a table left open`)

#### Scenario: A select
- **WHEN** a `select` holds a form's start or end tag, a `template` or a `style` with an input
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form in a select`, `an end tag in a select`, `a template in a select`, `an input in a select's style`)

#### Scenario: Without scripting
- **WHEN** a `noscript` leaves a form, a comment, a `style`, an `svg` or a tag open, or holds a form's end tag, or stands in a `template`
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form left open in a noscript`, `an end tag in a noscript`, `a comment left open in a noscript`, `a style left open in a noscript`, `an svg left open in a noscript`, `a tag left open in a noscript`, `a noscript in a template`)

#### Scenario: A tag cut short
- **WHEN** the end of a `noscript`, or of a `style` in an `svg`, cuts a tag
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a tag cut by a noscript's end`, `a tag cut by an svg style's end`)

#### Scenario: A script in a script's comment
- **WHEN** a script holds `<!--<script></script>` before its own end
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a script in a script's comment`)

#### Scenario: Declarations and stray quotes
- **WHEN** a password input follows a declaration, an instruction or a broken end tag that holds `<title>` or a form's tag, or a tag with a quote after a stray `=`
- **THEN** `Pin` is left out of member `o` of the form `f`, in whose markup no such input stands as written, and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `after a tag in a declaration`, `after a tag in an instruction`, `after a tag in a broken end tag`, `a quote after a stray equals sign`)

#### Scenario: Where a tag ends
- **WHEN** tags hold `>` in quoted values, a quote after a stray `=`, in an unquoted value or in a name, and others have a value in quotes left open
- **THEN** each ends at the first `>` outside a value that the `=` of an attribute's name opened, and an open one takes the rest (`internal/render` `TestTagEnd`)

#### Scenario: What a browser places alike
- **WHEN** a form `g` with a password input `Pin` has before it, after it or in it an icon or a formula in `svg` or `math`, a `select`, a table that holds a form, form tags in `script`, `style`, `textarea`, `title`, `iframe` or a comment, a `noscript` or a `template` with a form, a script's comment or a doctype
- **THEN** `Pin` travels in member `o` of the form `f` each time (`internal/render` `TestPasswordInputsOfReadForms`)

#### Scenario: Raw svg
- **WHEN** a password input `Pin` stands in an `svg` in the form `f`, or in the form `f` after a form written in an `svg`
- **THEN** `Pin` of `f` does not travel (`internal/render` `TestPasswordInputsByForm`, `in an svg in the form` and `after a form written in an svg`)

#### Scenario: Inputs of hand-written components
- **WHEN** a method's component, a shard placed in the form, or children of the component that writes the `<form>` write a password input `Pin`, and the document's submission fails with `hunter2` in it
- **THEN** the 422 page holds no `hunter2`, and member `o` holds `Email` and an empty `Pin` (`ui` `TestPasswordInputsOfHandWrittenComponents`)

#### Scenario: Markup closed in order
- **WHEN** a form `g` with a password input `Pin` has before it, after it or in it formatting elements closed in order, an `svg` or a `math` in a link, blocks in a link, the end tags of `p`, `li`, `dt`, `dd` and `option` left out where HTML allows it, or controls in a formatting element
- **THEN** `Pin` travels in member `o` of the form `f` each time (`internal/render` `TestPasswordInputsOfReadForms`, the rows `formatting elements`, `an icon in a link`, `blocks in a link`, `ends left out`, `a control in a link`)

#### Scenario: A form directly in a table
- **WHEN** a form written directly in a `table` holds `Pin` in the table, or `Pin` follows `</table>`, before or after the form's end tag
- **THEN** `Pin` of `f` is withheld where the form is `f`, and where it is `g` and `Pin` follows `</table>`, and it travels where the form is `g` and closes in the table (`internal/render` `TestPasswordInputsByForm`, the rows `in a form in a table`, `in another in a table`, `after the table of a form in it`, `after the table of another in it`, `after the end tag of a form in it`)

#### Scenario: Elements closed out of order
- **WHEN** elements are closed out of order in a form `g` that holds `Pin`, or outside every form and formatting element before it
- **THEN** `Pin` of `f` is withheld for the first and travels for the second (`internal/render` `TestPasswordInputsByForm`, the rows `in a form of such elements`, `after an end tag in another element`, `after elements closed out of order`)

#### Scenario: An element of a form left open
- **WHEN** the form `f` ends while an element in it is open, and a form `g` written after it holds `Pin` as written
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `in an element of f left open`, `in one, g closed by its element`, `in one, g in a table`, `in one, an end tag the parser ignores`, `in one, a self-closing div`, `in one, an end tag after its element`)

#### Scenario: A form in a formatting element
- **WHEN** a form `g` stands in a `b` that opens again inside the form `f`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `in a format opened again in f`)

#### Scenario: A formatting element moves the input
- **WHEN** after the form `f` closed across an open element, a page holds `Pin` where the end tag of a formatting element, a second `a` or `nobr`, or an `svg` closed by HTML moves what was read, also in a `noscript`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `moved by an end tag`, `moved, g closed by a p`, `moved, a list item left open`, `moved, a self-closing div`, `moved by a second link`, `moved by a second nobr`, `moved, an end tag the parser ignores`, `moved, an end tag after its element`, `moved, the element opened again`, `moved, more than three alike`, `moved, an svg closed by html`, `moved, an svg closed by an end tag`, `moved, a self-closing svg`, `moved, an svg closed by an input`, `moved, a slash in a value in an svg`, `moved in a noscript`)

#### Scenario: More open elements than the scan follows
- **WHEN** a form `g` holds a `b` with more than 512 elements open in it before `Pin`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `elements deeper than the scan follows`)

#### Scenario: A doubt after the input
- **WHEN** a form `g` holds `Pin`, and only after it comes a form's tag in an `svg`, markup in an `svg`'s `title` or a form left open
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a form in an svg after it`, `markup in an svg's title after`, `a form left open after it`)

#### Scenario: A name a browser reads as another
- **WHEN** a form's end tag or a `title`'s tag holds a control byte after its name, or a tag is named `title` with `İ` for its `i`
- **THEN** `Pin` is left out of member `o` of the form `f` and `Code` travels (`internal/render` `TestPasswordInputsOfMisreadForms`, the rows `a control byte in a form's end tag`, `a control byte in a title's tag`, `a letter that lowers to an i`)

#### Scenario: Types and attributes named with an equals sign
- **WHEN** `Pin` has two `type` attributes, a `type` written with a character reference, or an attribute named `=type` or `==type` before its `type`
- **THEN** `Pin` of `f` is withheld from the form it counts for exactly when the first attribute named `type` reads `password` (`internal/render` `TestPasswordInputsByForm`, the rows `of two types, password first`, `of two types, password last`, `of a type with a reference`, `an attribute named =type`, `one named =type after a value`, `one named =type after a slash`, `one named =type of another`, `one named =type, no password`, `two equals signs before a name`)

#### Scenario: Names and attributes as a browser cuts them
- **WHEN** tags hold `/` between attributes, quotes, `<`, control bytes or a leading `=` in names, or names with white space or letters beyond ASCII
- **THEN** the attributes and the tag's name are those the HTML tokenizer reads (`internal/render` `TestAttributes`, `TestTagName`)

#### Scenario: The signal table in a page cut alike
- **WHEN** a page holds `</body>` in a declaration, or a control byte in the name of a `</body>` end tag or of a `title` start tag
- **THEN** the signal table is placed where a browser reads the body's end (`internal/render` `TestPlaceTable`, the rows `declaration`, `a control byte in the end tag's name`, `a control byte in a raw text element's name`)

#### Scenario: Raw text elements never closed
- **WHEN** a page holds 20000 `title` elements never closed, one in another to a browser, in an `svg`, in a page in doubt or after many open elements, before a password input `Pin`
- **THEN** each page is scanned within 2 s and its table carries no member `o` (`internal/render` `TestPasswordScanManyRawTexts`)

#### Scenario: Deeper than the scan reads
- **WHEN** raw text elements that are markup to a browser nest deeper than 8 around a comment or a quote in a `textarea` that hides `Pin` from the page's other readings, or after a quote in a script, and on another page one level less deep
- **THEN** the first pages' tables carry no member `o` and no notice of a value without a control is due, and the last carries `o` without `Pin` (`internal/render` `TestPasswordInputsDeeperThanRead`, the rows `a comment in a textarea`, `a quote in a textarea`, `after a quote in a script`, `less deep`)

#### Scenario: A formatting element in another of its name
- **WHEN** a page holds one of `a`, `b`, `big`, `code`, `em`, `font`, `i`, `nobr`, `s`, `small`, `strike`, `strong`, `tt`, `u` inside another of its name, both closed in order, before a form `g` with a password input `Pin`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a second NAME` for each of those names)

#### Scenario: A stray end tag of a formatting element
- **WHEN** the end tag of one of those names, which closes none, stands outside every form, before `g`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `an end tag of no NAME` for each of those names)

#### Scenario: HTML that closes an svg or a math
- **WHEN** an `svg` or a `math` holds a self-closing start tag of one of `b`, `big`, `blockquote`, `body`, `br`, `center`, `code`, `dd`, `div`, `dl`, `dt`, `em`, `embed`, `h1`, `h2`, `h3`, `h4`, `h5`, `h6`, `head`, `hr`, `i`, `img`, `li`, `listing`, `menu`, `meta`, `nobr`, `ol`, `p`, `pre`, `ruby`, `s`, `small`, `span`, `strong`, `strike`, `sub`, `sup`, `table`, `tt`, `u`, `ul`, `var`, `font` before `g`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `an svg closed by NAME` and `a math closed by NAME` for each of those names)

#### Scenario: A slash that closes no element
- **WHEN** a self-closing `div` stands in a form or a `b`, a self-closing `g` in an `svg` in a `select`, a `/` ends an unquoted value in an `svg` or a `math`, or a void element of HTML in an `svg` is left open, before `g`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a self-closing div in a form`, `a self-closing div in a format`, `a self-closing g in a select`, `a slash in a value in an svg`, `a slash in a value in a math`, `a void element of html in an svg, open`)

#### Scenario: One element closed out of order
- **WHEN** before `g`, a form, a formatting element, an `svg` or a `math` holds a list item left open in a `b`, an end tag out of order or without its start tag, or a cell or a row left open
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a list item left open in a format`, `a last list item left open in a format`, `an svg closed late`, `a math closed late`, `an end tag out of order in a form`, `an end tag out of order in a format`, `an end tag without its start tag`, `a cell left open in a form`, `a row left open in a form`, `a cell left open before another in a form`)

#### Scenario: A form in a format, and too many elements
- **WHEN** before `g`, a form stands in a `b`, or a `b` holds more than 512 open elements, each closed in order
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a form in a formatting element`, `more open elements than it holds`)

#### Scenario: An element that leaves a marker
- **WHEN** before `g`, a page holds an `object`, an `applet` or a `marquee`, in a `template` or not, or a `template` with a `td`, a `th` or a `caption`
- **THEN** `Pin` of `g` is left out of member `o` of the form `f`, and the table still carries `o` (`internal/render` `TestPasswordNestingInDoubt`, the rows `a cell in a template`, `a heading cell in a template`, `a caption in a template` and `an element NAME` and `an element NAME in a template` for `object`, `applet` and `marquee`)

#### Scenario: A marker keeps a formatting element open
- **WHEN** markup closed in order leaves a `b` in the parser's list of formatting elements, by an `object` a row closes or left in a `template`, or by a cell left in a `template`, and the form `f` closes before a form `g` with `Pin`
- **THEN** `Pin` does not travel (`internal/render` `TestPasswordInputsAfterMarkers`, the rows `an object a row closes`, `an object left in a template`, `a cell left in a template`, `a format left in a template`)

#### Scenario: Elements closed in order
- **WHEN** markup closes its elements in order, an `svg`'s by a `/` too, leaves out the end tags HTML allows outside a formatting element, or holds a void element of HTML, or an `image` or `source` with its end tag in an `svg`
- **THEN** the order of its elements is in no doubt and nothing stays open (`internal/render` `TestOpenElements`; `TestPasswordInputsOfReadForms`, the row `an image in an svg`)

### Requirement: Development tells of a value that travels without a control
In development the server SHALL log, once per form, the fields whose non-empty
text member `o` of a 422 page holds although the page renders no control of
that instance named so, a row's once without its index, with the form's name,
the advice to name a secret in `ui.Sensitive`, and no value. Production SHALL
NOT log it.

On a page whose forms are in doubt ("A password input found in the rendered
page is left out") a control of any form SHALL count as naming the field, so
the log may stay silent about a field that another form names.

#### Scenario: Once, in development
- **WHEN** a failed submission sends `Extra=x`, for which the page renders no control, in production, then in development with `Extra` empty, then twice with a value
- **THEN** one warning is logged, in development, naming `Extra` and the form and no value (`ui` `TestUnshownFieldsLogged`)

#### Scenario: What counts as a control
- **WHEN** a page renders no control, controls of another form, inputs, selects, textareas and buttons of the form's names, or a password input and an element that is no control
- **THEN** the unshown fields are all, all, none, and the two row fields, and none when `o` does not travel (`internal/render` `TestUnshownFields`)

### Requirement: Generation reads a hand-written input's type through constants
For an `<input>` in a form's element, read as "A password input written by hand
is sensitive" states, generation SHALL take as the input's types every value
its `type` may have, and SHALL follow to them: a constant in the tag; `if`
attributes in the tag, each branch; a constant expression; a call of a function
or method of the same package, through every `return`; a local variable of the
template or function, through its declaration and all its assignments; and a
parameter of a component called in the form, to the argument of that
`@comp(args)` call, also for a component that is exported or also used as a
value. The attributes spread on the input SHALL be followed the same way: a
`templ.Attributes` literal or one of an unnamed map type; a local variable that
holds them, with the keys added to it; a function of the package that returns
such; and `Join` of them.

A value SHALL be read for certain only where it is of the type `string` or an
untyped constant, is the same in every build (no function and no constant of a
file with build constraints), and is not the parameter of a component that
renders itself. A parameter is read for certain only where it is a `string`
passed on its own that the component never sets; the parameters of the
component that writes the form are not read. Where all values are read for
certain and none is `password`, compared without case and outer spaces, the
input SHALL be no password input: nothing registered, nothing withheld, no
note. Attributes that hold no `type` key SHALL leave the tag's own `type` in
force, and an input without one is a text input.

Only types are followed through functions and local variables: a `name` SHALL
be read only as a constant, as `f.Name` with constant parts, or through a
component's parameter. The registration is generated code: after an edit of a
function, a constant or a component that generation follows, `templstack
generate` has to run again. Of a type declared per build (an alias that each of
two constrained files declares) generation reads the methods of the build it
runs for, and another build may give another `type`.

#### Scenario: A constant, a function, a method
- **WHEN** an input's type is a constant of a literal spread, a string type of its own converted to `string`, a function, one that calls others, a function's local, a method, an embedded or a generic type's method, or a condition in the tag between a constant and a function, none of them `password`
- **THEN** nothing is registered or withheld and there is no note (`internal/templgen` `TestLiteralTypes`, the rows `the report's`, `a literal's constant`, `such a constant as a string`, `a function`, `a function that calls others`, `a function's local`, `a method`, `an embedded method`, `a generic method`, `a condition in the tag`)

#### Scenario: A local variable
- **WHEN** an input's type is a local of the template, set once more in a branch, with a constant or with a function of the package
- **THEN** nothing is registered or withheld and there is no note (`internal/templgen` `TestLiteralTypes`, the rows `a local`, `a local of a function`)

#### Scenario: A component's parameter
- **WHEN** the form calls a component that writes `type={ typ }` with a function that returns no `password`, and with one that may return it
- **THEN** the first registers nothing and the second registers the input's name, neither withholds (`internal/templgen` `TestLiteralTypes`, the rows `a component's`, `a component's password`)

#### Scenario: An exported component, or one also used as a value
- **WHEN** the form calls, with `text`, a component that is exported, also held in a variable, passed on or used as a function value, and only renders such a value
- **THEN** nothing is registered or withheld (`internal/templgen` `TestLiteralTypes`, the rows `an exported component's`, `the report's, in an exported component`, `a component also in a variable`, `a component also passed on`, `a component also a function value`, `a component only in a variable`; `TestLiteralTypesOfOtherBuilds`, the rows `a component a Go file does not call`, `a component a Go file calls`)

#### Scenario: A password passed to such a component
- **WHEN** the form calls an exported component, or one also used as a value, with `password`
- **THEN** the input's name is registered and nothing is withheld (`internal/templgen` `TestLiteralTypes`, the rows `an exported component's password`, `a password of one also a value`)

#### Scenario: Attributes held, returned or joined
- **WHEN** the spread attributes are a local, spread on two inputs, a local with a `type` key added, returned by a function, built up by a function, a local of `templ.Attributes` given an unnamed map, or two of them joined, none with `password`
- **THEN** nothing is registered or withheld and there is no note (`internal/templgen` `TestLiteralTypes`, the rows `attributes in a local`, `a key added`, `attributes of a function`, `attributes a function grows`, `a map literal`, `attributes joined`, `beside Field`)

#### Scenario: Attributes without a type
- **WHEN** an input's spread attributes hold no `type`, with no `type` in the tag, and with `type="password"` written after the spread
- **THEN** the first is a text input, the second registers its name, and neither withholds (`internal/templgen` `TestLiteralTypes`, the rows `no type in them`, `no type in them, the tag's own`)

#### Scenario: Constants of every build
- **WHEN** an input's type is a constant declared from another, or repeated in its group, another package's constant written as a literal, or a constant of the component
- **THEN** the values are not withheld and there is no note (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `constants of every build`, `another package's constant`, `a constant of the component`)

#### Scenario: A page with a type a function gives
- **WHEN** a page's form writes an input with `{ templ.Attributes{"type": dateType(false)}... }`, `dateType` returning `date` or `text`, and fails on a document submission with the default
- **THEN** member `o` holds the other values and the descriptor lists no sensitive field (`internal/templgen/pagetest` `TestLiteralPasswordsWithheld`, the form `pagetest.typed`)

### Requirement: A type generation cannot follow may be a password's
An input's `type` SHALL count as one generation cannot read for certain, and so
as one that may be `password`, when any value it may have cannot be followed or
is not certain, among them: another package's function; a function literal or
an interface's method; a function that calls itself or names its result; a
parameter of a Go function; a package variable; a field; a variable set from
several results, by an operator such as `+=` or by a `range`; a variable whose
address is taken or that has a method called on it; a value computed at run
time; a parameter of a component that the component sets, that takes `...`, of
the component that writes the form, or of a component that renders itself,
directly, as a value or through other functions of the package; attributes
passed to a component; a key that is no constant, or whose value cannot be
followed; a map that another variable or function also holds; attributes of any
other type than `templ.Attributes` or an unnamed map, which list their own,
`templ.OrderedAttributes` among them; a value of a string type of its own, which
templ prints by its `String` method; a function or a constant of a file that
only some builds compile, and a constant of another package declared from other
constants; and a `type` bound to a signal with `Attr` or `Attrs`, whatever the
tag writes first. A `name` bound so is not read for certain either. What
generation sees of such a value is a guess. For a component that renders
itself, directly or through other functions of the package, the arguments that
the calls within that cycle give its parameters SHALL be guesses too, for the
`type` and for the `name`.

#### Scenario: Functions that cannot be followed
- **WHEN** an input's type comes from a function that calls itself, one with a named result, a function literal, a parameter of a function, another package's function or an interface's method
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a function that calls itself`, `a named result`, `a function literal`, `a parameter of a function`, `another package's`, `an interface's method`)

#### Scenario: Variables that cannot be followed
- **WHEN** an input's type is a package variable, a field, a local of two results, one added to with `+=`, one set through its address or by a pointer method, a `range`'s, a local a `range` sets, or a local set from a call with itself
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a package variable`, `a field`, `a local of two results`, `a local added to`, `a local by its address`, `a local by a pointer method`, `a range's`, `a local a range sets`, `a local set from itself`)

#### Scenario: Parameters that are not read
- **WHEN** a component sets its `typ` parameter, to a computed value, to a constant or to itself, takes `...`, or the component that writes the form takes the type as its own parameter
- **THEN** the form's values are withheld and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a component's, set there`, `a component's parameter set`, `a component's arguments`, `a form component's own parameter`; `TestLiteralParameterSetToItself`)

#### Scenario: A component that renders itself
- **WHEN** the form calls, with `text`, a component that calls itself and never passes `password`
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the row `one that never passes a password`)

#### Scenario: What a component passes itself
- **WHEN** the form calls, with `text`, a component that calls itself, two that call one another, entered from either of them, one that renders itself as a value, or one that a helper function renders in it, and within that cycle `password` is passed as the type, also beside another `name`
- **THEN** each name seen is registered and the form's values are withheld with a note (`internal/templgen` `TestLiteralTypes`, the rows `a component that calls itself`, `two components that call another`, `a password two pass on`, `a password two pass on, from the other`, `a component that renders itself as a value`, `a component that a helper renders in it`, `a name one passes itself`)

#### Scenario: Attributes that cannot be followed
- **WHEN** an input's attributes get a key from a package variable or a key that is no constant, are held by another variable too, passed to a function, copied into, deleted from, cloned, passed to a component, are `templ.OrderedAttributes`, or give `type` a number, a bool or a pair
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a key added that is not constant`, `a key not constant added`, `attributes another name holds`, `attributes passed on`, `attributes copied into`, `attributes deleted from`, `attributes cloned`, `attributes passed in`, `attributes in order`, `a number`, `a bool`, `a pair`)

#### Scenario: Types that print or list themselves
- **WHEN** an input's type or name is a value of a string type with a `String` method, or its attributes are a map type with methods, also in a local, returned by a function or behind an interface
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a string type that prints itself`, `such a constant`, `such a function`, `such a component's`, `such a type in a map`, `such a name`, `a map that lists itself`, `such a map in a local`, `such a map of a function`, `such a map of a map literal`, `such a map behind an interface`)

#### Scenario: A bound type
- **WHEN** an input writes `type="text"` and then binds `type` to a signal with `Attr`, `Attrs` or `Join`
- **THEN** the form's values are withheld, nothing is registered and there is a note (`internal/templgen` `TestLiteralTypes`, the rows `a type bound after the tag's own`, `one of Attrs`, `one joined`)

#### Scenario: What only some builds compile
- **WHEN** an input's type is a function of a file for one system or with a build constraint, a constant of such a file, a constant that rests on it, or another package's constant declared from other constants
- **THEN** the form's values are withheld and there is a note (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a function of a system's file`, `a function of a tagged file`, `a constant of a tagged file`, `a constant that rests on it`, `another package's, of others`)

#### Scenario: A name a function gives
- **WHEN** a password input's `name` is a call of a function of the package that returns a constant
- **THEN** the name is not followed: nothing is registered and the form's values are withheld with a note (`internal/templgen` `TestLiteralPasswords`, the row `a computed name`)

### Requirement: An input's name and type are the first that the tag writes
The `name` and the `type` of a hand-written input SHALL be the first of each
that the tag writes, in the order templ renders them, attribute names in any
case: constant attributes, their character references decoded; the keys of a
spread `templ.Attributes`, sorted; and the `name` of `f.Field` where it is
spread. What templ escapes, a value of an expression or of a spread, SHALL NOT
be decoded. One that is written only under a condition, or that may come from
one of several attributes, SHALL NOT settle it: a later one counts too.
Attributes that generation cannot read, and a key that is no constant, before
the first MAY carry either. A `name` or a `type` bound to a signal SHALL count
as not read whatever the tag wrote before it.

#### Scenario: The tag and a spread
- **WHEN** a spread writes `type` or `name` before, and after, the tag's own
- **THEN** the one written first counts (`internal/templgen` `TestLiteralTypes`, the rows `a password before the tag's type`, `a password after the tag's type`, `a text before the tag's password`, `a name before the tag's own`, `a name after the tag's own`)

#### Scenario: The keys of one spread
- **WHEN** a spread holds `name` and `NAME`, `TYPE` and `nAmE`, or `name` beside a key that is no constant
- **THEN** the first by the sorted keys counts, names are matched in any case, and the last registers `Pin` and withholds (`internal/templgen` `TestLiteralTypes`, the rows `two names of one spread`, `keys of any case`, `a name beside a key not constant`)

#### Scenario: Where f.Field is spread
- **WHEN** attributes with a `name` are spread before, and after, `f.Field` on a password input
- **THEN** before it both names are registered, the spread's and `Field`'s, and after it `Field`'s alone (`internal/templgen` `TestLiteralTypes`, the rows `a name before Field`, `a name in a local before Field`, `a name after Field`, `a name in a local after Field`)

#### Scenario: Attributes that cannot be read, beside f.Field
- **WHEN** attributes that generation cannot read are spread before, and after, `f.Field` on a password input
- **THEN** `Pin` is registered for both, and only the first withholds the values (`internal/templgen` `TestLiteralTypes`, the rows `unreadable attributes before Field`, `unreadable attributes after Field`)

#### Scenario: One that may be there
- **WHEN** a key `name` is added to attributes under a condition, before the tag's own `name`, or a condition in the tag chooses the name or the type
- **THEN** each of the names is registered (`internal/templgen` `TestLiteralTypes`, the rows `a name that may be there`; `TestLiteralPasswords`, the rows `a name in a condition`, `a type in a condition`)

#### Scenario: Character references in a constant attribute
- **WHEN** the tag writes `type="&#112;assword"` or `name="P&#105;n"`, also beside `f.Field`
- **THEN** they are read as `password` and `Pin`, and `Pin` is registered (`internal/templgen` `TestLiteralTypes`, the rows `a type of character references`, `a name of character references`, `such a type beside Field`)

#### Scenario: References that templ escapes
- **WHEN** an expression or a spread gives `"&#112;assword"` as a type, or `"P&#105;n"` as a name
- **THEN** they are not decoded: nothing is registered or withheld (`internal/templgen` `TestLiteralTypes`, the rows `references templ escapes`, `a name of references templ escapes`)

### Requirement: What a hand-written input registers and withholds
For an input that may have a `name`, with the values of its `type` as
generation sees them:

- the `type` read for certain and no `password` among its values: nothing SHALL
  be registered or withheld, whatever its name;
- `password` read for certain, and the `name` read for certain: the name SHALL
  be registered and nothing withheld, also where another value of the `type` is
  not certain;
- `password` among the values, and the `name` not read for certain: every
  `name` seen that is a field SHALL be registered and the values withheld;
- the `type` not read for certain and `password` seen only as a guess: every
  `name` seen that is a field SHALL be registered and the values withheld;
- the `type` not read for certain and no `password` seen: nothing SHALL be
  registered and the values withheld.

An input that certainly has no name SHALL register and withhold nothing.

The `name` that `f.Field` gives a password input SHALL be exempt from these
rules, since `f.Field` registers it itself or stops the block, unless its path
depends on the build target, such as a constant of a file with build
constraints: that path SHALL be registered and the values withheld ("A
password path of the build target withholds its values").

#### Scenario: Password and name read for certain
- **WHEN** an input has a `password` that generation reads for certain beside a value it cannot read, or a written `type="password"` and then a bound `type`
- **THEN** the name is registered and nothing is withheld (`internal/templgen` `TestLiteralTypes`, the rows `a password or what is unreadable`, `a bound type of a password`; `TestLiteralPasswords`, the row `a reactive type, a binding`)

#### Scenario: A password whose name is not read
- **WHEN** a password input's name is computed, bound, beside a key that is no constant, or of a string type of its own
- **THEN** the values are withheld, and the names seen are registered (`internal/templgen` `TestLiteralTypes`, the rows `a computed name, a followed type`, `a bound name of a password`, `a name beside a key not constant`, `a name of a string type of its own`)

#### Scenario: A name that only some builds compile
- **WHEN** a password input's name, or a row's by `f.Name`, is a constant of a file with a build constraint
- **THEN** `Pin`, or `Rows.0.Pin`, is registered and the values are withheld (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a name of a tagged file`, `a row's name of a tagged file`)

#### Scenario: A password seen as a guess
- **WHEN** `password` is of a string type of its own, passed to a component in such a type or in attributes, given to a component that renders itself or sets the parameter, or added to attributes that another variable holds
- **THEN** the name is registered and the values are withheld (`internal/templgen` `TestLiteralTypes`, the rows `a password of a string type of its own`, `such a password of a component`, `a password in attributes passed in`, `a password of one that calls itself`, `a password of one that sets it`, `attributes seen by another name`)

#### Scenario: A password that only some builds compile
- **WHEN** an input's type is `password` by a constant or a function of a file with a build constraint
- **THEN** `Pin` is registered and the values are withheld (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a password of a tagged file`, `a tagged function's password`)

#### Scenario: The path of f.Field on a password input
- **WHEN** `f.Field` on a password input takes a constant of a file with a build constraint, and then a constant of every build
- **THEN** both register `Pin`, and only the first withholds the values, with one note that names the constant (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a tagged file's name of Field`, `a name of Field in every build`)

#### Scenario: No name, or no field
- **WHEN** a password input has no name, or a name that is no field of the input
- **THEN** nothing is registered or withheld (`internal/templgen` `TestLiteralPasswords`, the rows `no name`, `a name that is no field`)

### Requirement: The notes about hand-written password inputs say first what a visitor sees
The note at an input that withholds the values, since generation cannot read its name or its type, SHALL read, `FORM` being the
form as the spread writes it and `TYPE` its input type without the package:
`after a failed submission the browser shows the form's initial values, not
what was typed, wherever it renders FORM.Values or FORM.Field itself on the 422
page (the HTML the server sent, and a submission in place, still show what was
typed): this <input> may be a password input, since generation cannot read its
name or its type, so no form of the input type TYPE, FORM among them, sends its
values with that page; write it with FORM.Field(path) and a constant type, before any
attributes that generation cannot read, or
give it a constant name (or f.Name with constant parts) and a type that is a
constant or that generation can follow to constants (docs/formfields.md, "A
password input written by hand"); name a password's field in ui.Sensitive in any case`. A path of `f.Field` that depends on the build target has, in place of this note, the one of "A password path of the build target withholds its values"; an input with both causes has both.

The note of a password input whose form's input type the generated code cannot
name SHALL read: `after a failed submission the browser shows this field empty,
not what was typed, wherever it renders FORM.Values itself, if the 422 page
holds the input as a password input, and may be sent what was typed if it does
not (a closed block): WHAT, written by hand, cannot be registered, since the
generated code cannot name its form's input type, TYPE (generic, declared in a
function, or unexported in another package); name its field in ui.Sensitive`,
`WHAT` being `the password input "PATH"`, or `an input that may be a
password's` where generation cannot read its name or type.

Where `TYPE` is a type parameter, the first note SHALL name, in place of `the
input type TYPE`, `the input types that the component NAME is called with (its
type parameter TYPE)`, and the second SHALL add `, a type parameter of the
component NAME` after `TYPE`. Where generation cannot tell which form the input
is in, the second SHALL say `the form's values` and name no type.

#### Scenario: The two notes
- **WHEN** `f`, of the input type `In`, has a password input of a computed name, and `k`, of the input type `Gen[int]`, has a password input `Pin` and one of a computed name
- **THEN** the three notes read as above, with `f` and `In`, then `k`, `Gen[int]` and `the password input "Pin"`, then `an input that may be a password's` (`internal/templgen` `TestWithheldNoteText`)

#### Scenario: The note as the command prints it
- **WHEN** `templstack generate` reads a form `f` of the input type `In` with a password input of a computed name
- **THEN** standard error holds the file, line and column, `note:` and the first note, and the exit status is 0 (`cmd/templstack` `TestWithheldValuesNote`)

#### Scenario: A generic form component
- **WHEN** a component with the type parameter `T` writes a form `h` with a password input of a computed name, and another is called with a form that the call does not show
- **THEN** the first note names `the input types that the component open is called with (its type parameter T), h among them`, and the second says `the form's values` and names no type (`internal/templgen` `TestWithheldNoteGeneric`)

#### Scenario: A path of the build target
- **WHEN** a password input of its form takes its path from a constant of a tagged file, by `f.Field`, by `f.Name` or through a component, and another also spreads attributes generation cannot read before `f.Field`
- **THEN** each of the first has one note, which names the constant, and the last has that note and the one above (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a tagged file's name of Field`, `a tagged file's row of Field`, `such a name passed on`, `such a name after attributes`)

### Requirement: A form's state given to a component as a value is warned
An argument of a component call that is a string, a boolean or a number
computed from a form's `Error`, `Pending` or `Failed` SHALL be a generation
warning at the read, also for a component nested in an argument: `READ is read
once here: a component given GIVEN does not show a later LATER of a form
submitted in place; pass the form (templ Field[T any](f ui.Form[T], ...)) and
read it in the component`, GIVEN and LATER being `the text` and `error`, `the
flag` and `pending state`, or `the text` and `failure`. The form itself as an
argument, a read inside a function literal and the arguments of `@Text` and
`@Effect`, which follow the form, SHALL NOT warn. Generation SHALL still
succeed. The warning SHALL NOT be made in a function whose markup the browser
never renders, and in a component, a layout or a `csr=false` page that other
markup places its text SHALL go on with `; nothing to do where every page that
shows it is marked csr=false (no form is submitted in place there)`, as
"A value read once is not warned where the browser renders nothing"
(capability `templ-integration`) says.

#### Scenario: A form's error, pending state and failure as arguments
- **WHEN** a component calls `@Field("Name", form.Error("Name"))`, `@Flag(form.Pending())` or `@Field("Name", form.Failed())`
- **THEN** each warns at the read, naming the text and the error, the flag and the pending state, or the text and the failure, and ending with the clause of the form (`internal/templgen` `TestFormReadAsArgument`)

#### Scenario: A read inside another expression or a nested component
- **WHEN** the argument is `form.Error("Name") != ""` or `strings.ToUpper(form.Error("Name"))`, or the call is `@Wrap(Field("Name", form.Error("Name")))`
- **THEN** the warning is made at the read (`TestFormReadAsArgument`)

#### Scenario: What follows the form
- **WHEN** the form itself is given to a component, the read is inside a function literal, or it is an argument of `@Text` or `@Effect`
- **THEN** no warning is made (`TestFormReadAsArgument`)

#### Scenario: Not a failure
- **WHEN** `templstack generate` finds a form's error given to a component as text
- **THEN** it prints the warning and exits 0 (`cmd/templstack` `TestFormArgumentWarningDoesNotFail`)

#### Scenario: A form's read where nothing is submitted in place
- **WHEN** a `csr=false` page, or an unexported component that only such pages place, gives `form.Error("")` to a component
- **THEN** no warning is made for it (`internal/templgen` `TestReadOnceOnPages`, `TestReadOnceInComponents`)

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

### Requirement: A constant value and input type are read as the browser decodes them
Wherever `templstack generate` compares or registers a constant attribute
value, such as the own `value` of a checkbox or radio and the `type` of an
`<input>`, it SHALL read it as the browser decodes it: character references
are decoded, and a named reference without its `;` followed by `=`, a letter or
a digit stays as written. So after a failed submission the box or radio whose
decoded value was sent SHALL be checked, not one for the text as written, on
the server and in a block the browser renders; the `checked` an author writes
on a box or radio whose `type` is written with references SHALL be its initial
state as on any other; and an input whose decoded `type` is `password` SHALL
NOT be given its text back.

#### Scenario: Values written with character references
- **WHEN** boxes `value="R&amp;D"`, `value="a&copy=b"` and `value="plain"`, a radio `value="&quot;x&#34;"` and an input `type="passwor&#100;"` are written with `f.Field`, and failed submissions, with `ui.Again` and without, send `R&D`, `a&copy=b`, `"x"` and `hunter2`, or `R&amp;D`, `plain` and `&quot;x&#34;`
- **THEN** the first checks the first two boxes and the radio, the second checks `plain` alone, and no page holds `hunter2` (`internal/templgen/pagetest` `TestOwnValueWithReferences`)

#### Scenario: In a block
- **WHEN** the browser renders a block with a box `value="R&amp;D"` on a failed submission that sent `R&D`
- **THEN** the box is written `checked` (`internal/templgen` `TestOwnValueWithReferencesInBlock`)

#### Scenario: A type written with character references
- **WHEN** a box `type="check&#98;ox"` and a radio `type="r&#97;dio"` with their author's `checked`, and a second such radio, are rendered first, after a failure that sent only the second radio, and after one that sent what the author checked
- **THEN** the box and the first radio are checked, then only the second radio, then the box and the first radio (`internal/templgen/pagetest` `TestOwnInitialsWithReferences`)

### Requirement: A password path of the build target withholds its values
A constant path of a password input's `f.Field` (the path, or a part of
`f.Name` other than the row's index) that depends on the build target (as
"A constant the generator folds is the same on every target" of capability
`expression-translation` has it) SHALL be registered as this build has it, and
the values of the form's input type SHALL be withheld, wherever the input
stands: in its form's element, outside it, or in a component that takes the
path, or the form too. Generation SHALL succeed, with one note at the constant
for this cause, however often it is passed on. The note SHALL start `after a
failed submission the browser shows the form's initial values, not what was
typed, wherever it renders them itself on the 422 page: no form of this input
type sends its values with that page, since this path of a password input may
name another field on the server: `, SHALL name the constant, and SHALL end
`; f.Values on the server may still give the password on another target: name
the field in ui.Sensitive, with a constant that is the same on every target`.

Limit: `f.Values` withholds by the registered path alone, so on a server of
another target it may give the password that "A password input is never given
back" withholds; `ui.Sensitive` closes that.

#### Scenario: A constant of the target
- **WHEN** a password input, outside a form's element, takes a constant of a file for one system, its join with another, an `f.Name` with such a field, or a component parameter given one, also twice, with a form of a type parameter, or among the children of a component that writes the form
- **THEN** generation succeeds, the path is registered, the values are withheld and there is one note, while a constant of every target withholds nothing and has no note (`internal/templgen` `TestTargetConstantInPasswordPath`)
