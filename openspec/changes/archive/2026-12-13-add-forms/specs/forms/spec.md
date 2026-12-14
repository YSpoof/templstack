## Purpose

Forms let an application take typed input through an ordinary HTML form that
works without JavaScript and is enhanced in place by the browser runtime.

## ADDED Requirements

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
- **WHEN** `T` has a field of type `[]struct{ Name string }` or a tagged field
- **THEN** the program panics at start, naming the form and the field

### Requirement: Fields map to the input struct
A field's name in the body SHALL be the exported Go field name; a field of a
nested struct SHALL be named `Outer.Inner`. A slice of `string`, `int` or
`float64` SHALL take every value of its name in order. Field types SHALL be
`string`, `int`, `float64`, `bool`, named types of those, such slices, and
nested structs of these, at most 8 levels deep.

#### Scenario: Nested and repeated
- **WHEN** the body is `Address.City=Lisbon&Tags=a&Tags=b`
- **THEN** the function receives `Address.City` `Lisbon` and `Tags` `[a b]`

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
A body SHALL be at most 1 MiB and hold at most 1000 name-value pairs, both
answered 413 beyond; a name SHALL be at most 256 bytes, answered 400 beyond.
The runtime SHALL check the same limits, from the shared table, before it
sends, and SHALL then send nothing and set `Failed()`.

#### Scenario: Too many fields
- **WHEN** a body holds 1001 pairs
- **THEN** the answer is 413 and the function does not run

#### Scenario: Checked in the browser
- **WHEN** an enhanced form would send 1001 pairs
- **THEN** no request is sent and `Failed()` is not empty

### Requirement: Where a form posts
`f.Attrs()` SHALL write `method="post"`, an `action` that is the page's path
and query with `_form=NAME` set (an existing `_form` replaced), and the
form's marker. A page URL SHALL answer `POST` when `_form` names a registered
form. In a shard rendered again the `action` SHALL be `?_form=NAME`. The
runtime SHALL post to the document's URL without hash with `_form` set.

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
the package whose code created it, as a procedure is. A submission whose
request did not run every middleware of that chain SHALL be answered 404
before its body is read, and the function SHALL NOT run. `f.Attrs()` of such
a form on a page whose request did not run that chain SHALL fail the render.

#### Scenario: Guarded form posted elsewhere
- **WHEN** `POST /about?_form=admin.purge` arrives for a form created in the package of `/admin`, which has middleware, and `/about` has none
- **THEN** the answer is 404 and the function does not run

#### Scenario: Guarded form on its page
- **WHEN** the form is submitted on `/admin`, with or without the runtime
- **THEN** it runs behind the middleware, whose redirect or refusal is the answer otherwise

#### Scenario: Form of an unguarded package
- **WHEN** a form created in a package without middleware is submitted on any page
- **THEN** it runs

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
type is `application/x-www-form-urlencoded` with no charset or `utf-8` (415
otherwise); these run before the page's middleware. Then the page function
names a page (404 otherwise); then the limits and the decoding.

#### Scenario: Unknown form
- **WHEN** `POST /signup?_form=nothing` arrives
- **THEN** the answer is 404

#### Scenario: Multipart
- **WHEN** a submission has `Content-Type: multipart/form-data`
- **THEN** the answer is 415 and the function does not run

#### Scenario: Path that names no page
- **WHEN** `POST /posts/abc?_form=edit` arrives and `/posts/{id}` takes an `int`
- **THEN** the answer is 404 and the function does not run

### Requirement: Success answers
When the function returns `nil`, a document submission SHALL be answered 303
with `Location` the destination of `cx.Redirect`, or without one the page's
URL without `_form`. A runtime submission (`X-Templstack-Request: 1`) SHALL be
answered 204 with `X-Templstack-Redirect` holding the same destination,
`Cache-Control: no-store` and no body. A destination the destination rule
refuses SHALL give a logged 500.

#### Scenario: Redirect without JavaScript
- **WHEN** the function calls `cx.Redirect("/welcome")` and returns `nil` for a document submission
- **THEN** the answer is 303 with `Location: /welcome`

#### Scenario: No destination named
- **WHEN** the function returns `nil` without `cx.Redirect` for a submission to `/signup?_form=signup`
- **THEN** the answer is 303 with `Location: /signup`

#### Scenario: Events of a submission in place
- **WHEN** the function calls `cx.Emit("app:saved", "x")` and succeeds
- **THEN** a runtime submission's 204 carries `X-Templstack-Emit`, dispatched after the destination is shown, and a document submission's 303 carries none

#### Scenario: Runtime submission
- **WHEN** the function calls `cx.Redirect("/welcome")` for a runtime submission
- **THEN** the answer is 204 with `X-Templstack-Redirect: /welcome` and `Cache-Control: no-store`

### Requirement: The page's own URL as the destination
The default destination SHALL be the page's URL without `_form`, its query's
bytes that the destination rule refuses percent-encoded, worked out before the
function runs. When it is longer than the destination rule allows, the
submission SHALL be answered 414, unlogged, and the function SHALL NOT run.

#### Scenario: Raw backslash in the page's query
- **WHEN** the function returns `nil` without `cx.Redirect` for a submission to `/search?q=a\b&_form=edit`, the backslash sent raw
- **THEN** the answer is 303 with `Location: /search?q=a%5Cb`

#### Scenario: Page URL too long for a destination
- **WHEN** a submission arrives whose URL without `_form` is longer than 4096 bytes
- **THEN** the answer is 414, nothing is logged and the function does not run

### Requirement: Failure answers without JavaScript
When the function returns only errors made by `ui.Invalid`, alone or joined
with `errors.Join`, or decoding gave field errors, a document submission SHALL
be answered with the page rendered again in the same request, status 422 and
`Cache-Control: no-store`. The first message of a field SHALL win. A redirect
rendered by that page SHALL be the answer instead.

#### Scenario: Taken email without JavaScript
- **WHEN** the function returns `ui.Invalid("Email", "is taken")` for a document submission
- **THEN** the answer is 422 holding the page, where `signup.Error("Email")` rendered `is taken`

#### Scenario: Redirect in the page rendered again
- **WHEN** the page rendered for a 422 renders `ui.Redirect("/signin")`
- **THEN** the redirect is the answer

### Requirement: Cookies of a submission
Cookies the function set SHALL be sent with a success and with a 422; an
answer with a 5xx status SHALL send none.

#### Scenario: Cookie before a refusal
- **WHEN** the function sets a cookie and returns `ui.Invalid("Email", "is taken")`
- **THEN** the 422 carries the cookie

### Requirement: Failure answers to the runtime
For a runtime submission the same failure SHALL be answered 422 with
`application/json` holding `{"errors": {FIELD: MESSAGE}}`, `""` naming the
form-level error, `Cache-Control: no-store`, and no submitted value.

#### Scenario: Taken email with the runtime
- **WHEN** the function returns `ui.Invalid("Email", "is taken")` for a runtime submission
- **THEN** the answer is 422 with body `{"errors":{"Email":"is taken"}}`

### Requirement: Other errors fail closed
An error not made by `ui.Invalid`, a mix of both, an `Invalid` naming no field
path of `T`, `cx.Fail` with a status outside 400 to 599, or a panic SHALL be
a plain 500 without detail in the body, for
a document submission too, logged with the form's name. A 400 SHALL carry no
reason.

#### Scenario: Other error
- **WHEN** the function returns `errors.New("db down")`
- **THEN** the answer is 500, its body does not hold `db down`, and the log does

#### Scenario: Unknown field in Invalid
- **WHEN** the function returns `ui.Invalid("Emial", "x")`
- **THEN** the answer is a logged 500

### Requirement: Reading errors and values
`f.Error(field)` SHALL give the message for the field (`""` the form-level
one) of the submission the render shows, or `""`. `f.Values(initial)` SHALL
give the decoded input of a failed submission of `f` that the render shows,
else `initial`. `f.Pending()` SHALL be false and `f.Failed()` empty on the
server. Outside a failed submission of `f` the errors SHALL be empty.

#### Scenario: Edit form
- **WHEN** a page renders `{{ v := edit.Values(Profile{Name: user.Name}) }}` on a GET
- **THEN** `v.Name` is the user's name

#### Scenario: Values after failure
- **WHEN** the same page renders for a failed submission with `Name=Ann`
- **THEN** `v.Name` is `Ann`

#### Scenario: Another form on the page
- **WHEN** a page holds forms `a` and `b` and `a` failed
- **THEN** `b.Error("X")` is empty and `b.Values(init)` is `init`

### Requirement: Form methods are rewritten in templates
In a template `templstack generate` SHALL rewrite `f.Attrs()`, `f.Error(x)`
and `f.Values(v)` to `ref.FormRef(ctx, f)`, `ref.FormError(ctx, f, x)` and
`ref.FormValues(ctx, f, v)`, which read the render's context. The methods
themselves SHALL panic, naming the form and the ref form.

#### Scenario: Error read in Go code
- **WHEN** Go code outside a template calls `signup.Error("Email")`
- **THEN** it panics naming `ref.FormError(ctx, f, field)`

### Requirement: Enhanced submission
On a form with the marker, the runtime SHALL take the submit event after the
element's own handlers and send the fields of `FormData(form, submitter)`
URL-encoded, with `X-Templstack-Request: 1`, to the page's own origin, never
following an HTTP redirect. It SHALL forget fetched pages as a procedure call
does.

#### Scenario: Same text as without JavaScript
- **WHEN** a textarea holds a line break, or a file input a file `report.pdf`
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
A submit of a form while a submission of it is pending SHALL be ignored, its
default prevented.

#### Scenario: Double click
- **WHEN** the visitor submits twice before the answer
- **THEN** one request is sent

### Requirement: Redirect after an enhanced submission
On 204 with `X-Templstack-Redirect` the runtime SHALL clear the form's errors
and go to the destination as a redirected procedure call does, with
`Pending()` true until it is shown; a destination equal to the current URL
SHALL replace the history entry.

#### Scenario: Redirect in place
- **WHEN** the answer is 204 with `X-Templstack-Redirect: /welcome`
- **THEN** `/welcome` is shown in place, one history entry is pushed, and `Pending()` stays true until then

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

#### Scenario: Server failure
- **WHEN** the answer is 500
- **THEN** `Failed()` is `status 500` and the errors shown before stay

### Requirement: Form state per page
Errors, pending and failed state SHALL be held per page and form name and
shared by every expression that reads them. The page's state SHALL start from
the errors the server rendered. A shard response SHALL NOT change the page's
form state, and bindings in its new content SHALL show the page's state.

#### Scenario: Two reads
- **WHEN** an error text and an `aria-invalid` attribute both read `signup.Error("Email")`
- **THEN** both update from one answer

#### Scenario: Start from a 422 page
- **WHEN** a page rendered for a failed document submission starts the runtime
- **THEN** the form's state holds the rendered errors and nothing is rewritten

### Requirement: Form placement is checked at generation
`templstack generate` SHALL refuse `f.Attrs()` anywhere but as a direct spread
on a `<form>` element, a form element with `Attrs` that also has `method`,
`action` or `enctype`, a second `Attrs` on one element, and a constant
argument of `f.Error` that is neither `""` nor a field path of `T`.

#### Scenario: Attrs on a div
- **WHEN** a template writes `<div { signup.Attrs()... }>`
- **THEN** generation fails naming `<form>`

#### Scenario: Misspelled field
- **WHEN** a template writes `signup.Error("Emial")`
- **THEN** generation fails with a message that `Signup` has no field `Emial`

### Requirement: Answers pinned by a shared table
The limits, the form of error keys, and each answer with the runtime's
reaction SHALL be listed in `browser/testdata/forms.json`, read by the Go
tests and the browser tests alike.

#### Scenario: Both sides read the table
- **WHEN** the table gains an answer case
- **THEN** the Go test checks the server writes it and the node test checks the runtime's reaction
