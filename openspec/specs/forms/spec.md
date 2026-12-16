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
of those, such slices, the file fields of `form-uploads`, slices of structs
(rows), and nested structs of these, at most 8 levels deep.

#### Scenario: Nested and repeated
- **WHEN** the body is `Address.City=Lisbon&Tags=a&Tags=b`
- **THEN** the function receives `Address.City` `Lisbon` and `Tags` `[a b]`

#### Scenario: Rows
- **WHEN** the body is `Items.0.Description=Pump&Items.0.Quantity=2&Items.1.Description=Hose`
- **THEN** the function receives `Items` with two rows, `Pump` with quantity 2 and `Hose` with quantity 0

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
A name that is no field path, a scalar name given twice, a bool value other
than `on`, `true` or `false`, invalid UTF-8 or a malformed body SHALL be
answered 400 before the function runs.

#### Scenario: Unknown field
- **WHEN** the body holds `Emial=a`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Scalar twice
- **WHEN** the body holds `Email=a&Email=b`
- **THEN** the answer is 400 and the function does not run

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
form-level error, `Cache-Control: no-store`, and no submitted value.

#### Scenario: Taken email with the runtime
- **WHEN** the function returns `ui.Invalid("Email", "is taken")` for a runtime submission
- **THEN** the answer is 422 with body `{"errors":{"Email":"is taken"}}`

### Requirement: Other errors fail closed
An error not made by `ui.Invalid` or `ui.Again`, a mix of those and others,
an `Invalid` naming no field path of `T`, an `Again` of another type than
`T`, `cx.Fail` with a status outside 400 to 599, or a panic SHALL be a plain
500 without detail in the body, for a document submission too, logged with
the form's name. A 400 SHALL carry no reason.

#### Scenario: Other error
- **WHEN** the function returns `errors.New("db down")`
- **THEN** the answer is 500, its body does not hold `db down`, and the log does

#### Scenario: Unknown field in Invalid
- **WHEN** the function returns `ui.Invalid("Emial", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Again of another type
- **WHEN** the function of a form of `Order` returns `ui.Again(Signup{})`
- **THEN** the answer is a logged 500

### Requirement: Reading errors and values
`f.Error(field)` SHALL give the message for the field (`""` the form-level
one) of the submission the render shows, or `""`. `f.Values(initial)` SHALL
give the input of a failed submission of `f` that the render shows, the one
`ui.Again` gave or else the decoded one, its file fields and sensitive
fields cleared, else `initial`. `f.Pending()` SHALL be false and
`f.Failed()` empty on the server. Outside a failed submission of `f` the
errors SHALL be empty.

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
204, a download, Stop); no input ends it. A destination equal to the current URL SHALL replace the
history entry.

#### Scenario: Redirect in place
- **WHEN** the answer is 204 with `X-Templstack-Redirect: /welcome`
- **THEN** `/welcome` is shown in place, one history entry is pushed, and `Pending()` stays true until then

#### Scenario: Double click
- **WHEN** the visitor clicks the submit button twice, or again once the redirect answer arrived, while the destination loads as a document
- **THEN** one submission is sent and the function runs once

#### Scenario: Submitted before the page is ready
- **WHEN** the form is submitted in place before the navigation module has loaded and the answer redirects to `/welcome`
- **THEN** `/welcome` loads as a document ("A redirect answer is never dropped" of client-navigation)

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
Any other answer, a malformed 422 body, or a network error SHALL set
`Failed()` as for procedures (`status N`, `network`, `malformed response`,
`stale page` for a page of another build the visitor kept)
and keep the errors shown; a redirect destination the navigation refuses
SHALL set `redirect refused`, and a submission over the limits `too large`.
A submission stopped by `f.Cancel()` or by the release of its page
(`form-uploads`) SHALL NOT set `Failed()`.

#### Scenario: Server failure
- **WHEN** the answer is 500
- **THEN** `Failed()` is `status 500` and the errors shown before stay

#### Scenario: Stopped by the visitor
- **WHEN** a handler calls `f.Cancel()` while the request is under way
- **THEN** `Failed()` stays empty and the errors shown before stay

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
SHALL panic, naming the form, for an index outside 0 to 999 or a path that
is no row's field.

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
those errors, `{}` when none, logged as a warning naming the form when none,
once per form in a process. Of several `Again` the first SHALL win. A
`cx.Redirect` SHALL win over it; a `cx.Stay` SHALL NOT change it.

#### Scenario: Row added without JavaScript
- **WHEN** the visitor, JavaScript off, submits two rows with the button `<button name="Add" value="true" formnovalidate>` and the function returns `ui.Again(in)` with an empty row appended
- **THEN** the page comes back with 422, three rows, the two rows' text, and no error

#### Scenario: Again with the runtime
- **WHEN** the function returns `ui.Again(in)` alone for a runtime submission
- **THEN** the answer is 422 with body `{"errors":{}}`, a warning naming the form is logged, the form's errors are cleared, and the controls keep their values

#### Scenario: Again with the runtime, repeated
- **WHEN** 100 runtime submissions of one form each get `ui.Again(in)` alone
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
no field SHALL panic, naming the form.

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

### Requirement: Values written by Field
After a failed submission of the instance `Field` SHALL write what was sent
for the field: `value` with the text sent on a text-like input, `checked`
on a checkbox or radio whose own `value` (`on` without one) was sent under
the field's name. A password or file input, a `<select>`, a `<textarea>`
and an element with its own `value` or `checked` SHALL get none, nor any
control of a sensitive field.

#### Scenario: Text kept
- **WHEN** a submission with `Name=Ann&Address.City=` fails
- **THEN** the `Name` input has `value="Ann"` and the `Address.City` input has no `value`

#### Scenario: Zero and a number that does not parse
- **WHEN** a submission with `Age=0`, then one with `Age=abc`, fails
- **THEN** the `Age` input has `value="0"`, then `value="abc"` beside `is not a whole number`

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

### Requirement: Values written by Field after Again
When `ui.Again` replaced the input, `Field` SHALL write the input's value
instead: `value` with a string as it is or a number in its shortest form,
none for the zero value, and `checked` when the option's value decodes to
the field's value other than the zero value, or to one of a slice's.

#### Scenario: Row added
- **WHEN** the function returns `ui.Again(in)` with `in.Items[2].Qty` 4
- **THEN** the input of `Items.2.Qty` has `value="4"`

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
is a reactive attribute, or on a checkbox or radio whose `value` is; `ErrorFor` beside an `id`; and
a constant path of either that names no field.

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

### Requirement: Field attributes follow errors in place
In the browser `aria-invalid` and `aria-describedby` of a control written by
`Field` SHALL follow the instance's errors, which start from those the page
rendered: set when its path gets an error from a 422 in place, removed when
the error goes (an edit of the control, a stay, `f.Reset()`, a later
answer).

#### Scenario: Error in place, then fixed
- **WHEN** a 422 in place carries an error for `Name`, then the visitor edits `Name`
- **THEN** the input gets `aria-invalid="true"` and `aria-describedby`, then loses both

#### Scenario: Page of a failed document submission
- **WHEN** the runtime starts on the 422 page of a document submission with an error for `Name`, and the visitor types in `Name`
- **THEN** the error text and the input's `aria-invalid` and `aria-describedby` go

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
After a 422 in place or a stay that keeps the values, the runtime SHALL
empty the form's controls of that name that still hold what was submitted
and send each `input` and `change`, so a signal bound to one follows.
Answers in place never carry values.

#### Scenario: Password after a failure
- **WHEN** a submission of `Email=a@b&Password=hunter2` to a form with `ui.Sensitive("Password")` fails
- **THEN** `f.Values(init).Password` is `""`, `Email` is `a@b`, and the page holds no `hunter2`

#### Scenario: Password in place
- **WHEN** the same submission is answered 422 in place
- **THEN** the password input is empty and the email input keeps `a@b`

#### Scenario: Bound password
- **WHEN** the password input is bound to a signal, plain, lazy or debounced, and the answer is a 422 in place
- **THEN** the signal is `""` and the answer's error for `Password` shows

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
