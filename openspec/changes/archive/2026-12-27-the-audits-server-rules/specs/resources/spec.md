## ADDED Requirements

### Requirement: A refused body is told without more than a little of it
A 400 for a body of a framework endpoint that does not decode (a procedure
call, a resource, a shard, a live connection and its detach, a stream's
attach, a page data request and a view navigation) SHALL say what did not
decode, quoting at most 40 characters of a text the client sent; a well-formed
shard instance or signal identity, at most 67 characters, SHALL be quoted
whole.

Malformed arguments of a procedure or a resource SHALL be told only as `the
body is not a JSON array`. Other malformed JSON, of a shard or live connection
request, of the rest of a resource request and of the object a procedure with
`ui.Refreshes` gets, SHALL be told by its cause and its offset. A detach body
of another form SHALL get one fixed text that says the form expected and
quotes nothing.

The text of an error the framework did not make of the body, such as what the
body's reader failed with, SHALL NOT be sent: the 400 SHALL say `the body
could not be read` in its place, or, where arguments were being read, `the
body is not a JSON array`.

#### Scenario: Long names and numbers
- **WHEN** a shard gets a signal identity of 5000 digits, a member twice under a name of 5000 bytes or a syntax error below it, a live connection a name of 5000 bytes twice, and a detach an unknown member of 500 bytes
- **THEN** each answers 400 saying why, holding at most 40 characters of the name or the digits (`ui` `TestRefusalQuotesAtMostFortyCharacters`)

#### Scenario: A body that cannot be read
- **WHEN** a live connection's body arrives late and a detach's ends early
- **THEN** both answer `400 bad request: the body could not be read`, which names no address (`ui` `TestRefusalOfUnreadBodyHoldsNoAddress`)

## MODIFIED Requirements

### Requirement: Statuses of a page whose resource fails
A read SHALL end the render at the `Get` when the function fails: with
`cx.Redirect(to)` as `ui.Redirect(to)` does, with `cx.Fail(status)` for 400
to 599 as `ui.Fail(status)` does, and with a returned error, a panic or
`cx.Fail` of another status as a failed render (500, error page, logged with
kind `page`, the resource named in the error or its stack). A shard's render
again SHALL answer as its own redirect or failure.

A read in a render whose argument holds text that is not valid UTF-8, in a
string, behind an optional value, in a slice's element or in a field of a
struct that travels, SHALL end the render with status 400 without running the
resource's function. A field that never travels, a file or a stored file, is
not read for this.

#### Scenario: Redirect
- **WHEN** a page's resource calls `cx.Redirect("/signin")`
- **THEN** the answer is a 303 to `/signin` and the components after the read do not render

#### Scenario: Chosen status
- **WHEN** a page's resource calls `cx.Fail(404)`
- **THEN** the answer is 404 with the nearest error page, and nothing is logged

#### Scenario: Returned error
- **WHEN** a page's resource returns an error
- **THEN** the answer is a 500 and the failure is logged with kind `page`, naming the resource

#### Scenario: An argument that is not UTF-8
- **WHEN** a page passes the query value of `?q=%ff` to a resource
- **THEN** the page answers 400 with its error page, a warning naming the resource and the argument's position (not its value) is logged, and the function does not run

#### Scenario: Text behind an optional value
- **WHEN** an argument is `"\xff"` behind a `*string`, alone, as a struct's field, in a row or in a slice, or a named string type holds it
- **THEN** encoding the arguments fails with the error of text that is not UTF-8, so two such arguments never share a memo key, and optional text that is UTF-8 encodes (`internal/render` `TestEncodeArgsOptionalTextNotUTF8`)

#### Scenario: A field that never travels
- **WHEN** a struct argument holds a file and a stored file whose names are not UTF-8 beside a title that is
- **THEN** the arguments encode without them (`internal/render` `TestEncodeArgsLeavesOutWhatNeverTravels`)
