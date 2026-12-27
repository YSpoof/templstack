## MODIFIED Requirements

### Requirement: Statuses of a page whose resource fails
A read SHALL end the render at the `Get` when the function fails: with
`cx.Redirect(to)` as `ui.Redirect(to)` does, with `cx.Fail(status)` for 400
to 599 as `ui.Fail(status)` does, and with a returned error, a panic or
`cx.Fail` of another status as a failed render (500, error page, logged with
kind `page`, the resource named in the error or its stack). A consumer read
(`ref.Consumed`) whose result holds text that is not valid UTF-8 SHALL end the
render as a returned error does; a read the browser does not follow SHALL NOT
(capability `typed-values`, "Text that does not travel as a value is shown
with U+FFFD"). A shard's render again SHALL answer as its own redirect or
failure.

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

#### Scenario: A result that is not UTF-8
- **WHEN** a page makes a consumer read of a resource that returns the byte `0xff` in a string
- **THEN** the answer is 500, the hook is told with kind `page` and `ui: resource "NAME": value holds text that is not valid UTF-8`, and neither holds the text (`ui` `TestInvalidTextFailsThePage`; `internal/render` `TestInvalidTextOfAResource`)

### Requirement: The resource endpoint's answer
The answer SHALL be 200 `application/json` with `Cache-Control: no-store`
and one item per set, in order: `[TYPE, VALUE]` for a result, `[STATUS]`
for a chosen status, `[500]` for a returned error, a panic, a refused write
or a result that holds text that is not valid UTF-8 (logged with kind
`resource` and the name). Each set SHALL run with a
Cx of its own. A redirect SHALL end the request: the sets after it SHALL
NOT run, and the answer SHALL be the redirect answer of a call.

#### Scenario: A deadline mid-batch
- **WHEN** a middleware's deadline passes while the second of three sets runs, the client still there
- **THEN** the answer is 503 and the third set does not run

#### Scenario: Results
- **WHEN** the body is `[["1"],["2"]]` for a resource that returns its argument as text
- **THEN** the answer is `[["t","1"],["t","2"]]`

#### Scenario: One set fails
- **WHEN** the second of three sets calls `cx.Fail(404)`
- **THEN** the answer is 200 with the first and third results and `[404]` between them

#### Scenario: A result that is not UTF-8
- **WHEN** the second of two sets returns text that is not valid UTF-8, at the endpoint, and a riding set of a procedure's answer does
- **THEN** that set's item is `[500]`, the other sets and the procedure's result stand, and the hook is told with kind `resource`, the name, status 500 and no text of the result (`ui` `TestInvalidTextFailsTheEndpoint`)
