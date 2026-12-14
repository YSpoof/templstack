# Spec Delta

## Purpose

Lets an event handler in the browser call a Go function on the server and use
its result, without the application defining an API.

## ADDED Requirements

### Requirement: Declaring a procedure
`ui.NewProc0` to `ui.NewProc3` SHALL create a procedure from a unique name and
a function that takes `*ui.Cx` and zero to three arguments and returns one
value. Arguments and result SHALL be values of the reactive vocabulary:
`bool`, `int`, `float64`, `string`, structs and slices of those, or named
types of these. Creating two procedures with the same name SHALL panic at
start-up.

#### Scenario: Declared at package level
- **WHEN** a package declares `var double = ui.NewProc1("math.double", func(cx *ui.Cx, n int) int { return n * 2 })`
- **THEN** the program has an endpoint for `math.double`

#### Scenario: Duplicate name
- **WHEN** two procedures are created with the name `math.double`
- **THEN** the program panics while starting, naming the procedure

### Requirement: Calling from a handler
`Call` on a procedure inside an event handler SHALL send the arguments to the
server, run the function there with a context for that request, and give the
handler the result. Statements after the call SHALL run after the result has
arrived. Values SHALL arrive exactly: an `int` above 2^53 and any `float64`
including not-a-number SHALL be unchanged.

#### Scenario: Result used
- **WHEN** a handler runs `count.Set(double.Call(count.Get()))` with `count` holding `21`
- **THEN** the server function receives `21` and `count` holds `42` afterwards

#### Scenario: Large integer
- **WHEN** a procedure returns `9007199254740993`
- **THEN** the handler receives `9007199254740993`

### Requirement: Failures
When the request fails, the server function panics, or the server rejects the
request, the handler SHALL stop at the call, the failure SHALL be reported in
the browser's console, and the rest of the page SHALL keep working. The
response SHALL NOT reveal the panic's message.

#### Scenario: Panic on the server
- **WHEN** a procedure panics
- **THEN** the response has status 500 without the panic text, the statements after the call do not run, and other handlers still work

### Requirement: Requests are checked
The endpoint SHALL accept only `POST` with a JSON body, with the header
`X-Templstack-Request: 1`, and SHALL reject a request whose `Sec-Fetch-Site`
header is present and is neither `same-origin` nor `none`. Arguments that do
not match the function's types or count SHALL be rejected with status 400
before the function runs. The body size SHALL be limited.

#### Scenario: Missing header
- **WHEN** a request arrives without `X-Templstack-Request`
- **THEN** the response has status 403 and the function does not run

#### Scenario: Wrong argument type
- **WHEN** a request gives text where the function takes an `int`
- **THEN** the response has status 400 and the function does not run

### Requirement: Structs and slices as arguments and results
A procedure SHALL take and return structs and slices of value types. They
SHALL travel as typed values, be decoded strictly by the function's types,
and arrive exactly as sent.

#### Scenario: Struct argument and result
- **WHEN** a handler calls `save.Call(form.Get())` with `form` a `Signal[Profile]` and the procedure returns the stored `Profile`
- **THEN** the server receives the struct field by field and the handler receives the returned struct

#### Scenario: Slice argument with a forged element
- **WHEN** a request gives a string element where the procedure takes `[]int`
- **THEN** the response has status 400 and the function does not run

### Requirement: Origin compared with Host
A procedure request whose `Sec-Fetch-Site` header is absent SHALL be refused
with status 403 when its `Origin` differs from the request's host, unless
the application trusted that origin with `ui.TrustOrigin`. A trusted origin
SHALL NOT admit a request that the browser marks as cross-site.

#### Scenario: Foreign origin
- **WHEN** a request without `Sec-Fetch-Site` carries `Origin: https://evil.example` to a server at `app.example`
- **THEN** the response has status 403 and the function does not run

#### Scenario: Behind a proxy that rewrites Host
- **WHEN** the application called `ui.TrustOrigin("https://app.example")` and a request from that origin arrives with the proxy's internal host
- **THEN** the function runs

### Requirement: Types checked at start-up
A procedure whose argument or result type cannot travel as a typed value
SHALL be reported when the program starts: creating it SHALL panic with a
message naming the procedure and the type.

#### Scenario: Map argument
- **WHEN** a package declares a procedure that takes a `map[string]int`
- **THEN** the program panics while starting, naming the procedure and `map[string]int`

### Requirement: Results are well-formed text
A string in a procedure result that is not valid UTF-8 SHALL be sent with
each invalid byte sequence replaced by U+FFFD, as in pages.

#### Scenario: Invalid bytes in a result
- **WHEN** a procedure returns a string holding the byte `0xff`
- **THEN** the handler receives U+FFFD in its place

### Requirement: Status codes of the endpoint
The call endpoint SHALL answer 404 for an unknown name, 405 with
`Allow: POST` for another method (a preflight too, with no CORS headers),
415 for another content type and 413 for a body over the limit.

#### Scenario: Unknown name
- **WHEN** a call names a procedure that was never created
- **THEN** the response has status 404

#### Scenario: Preflight
- **WHEN** an `OPTIONS` request arrives for a procedure
- **THEN** the response has status 405, `Allow: POST`, and no CORS headers

#### Scenario: Form body
- **WHEN** a call is sent with `application/x-www-form-urlencoded`
- **THEN** the response has status 415

#### Scenario: Body too large
- **WHEN** a call body is over the limit
- **THEN** the response has status 413

### Requirement: Answers are not cached
Every answer of the call endpoint SHALL carry `Cache-Control: no-store`.

#### Scenario: Successful call
- **WHEN** a call succeeds
- **THEN** the response carries `Cache-Control: no-store`

### Requirement: What the log holds
When a procedure panics, the log SHALL hold the panic and SHALL NOT hold the
arguments of the call.

#### Scenario: Panic with arguments
- **WHEN** a procedure called with the text `secret` panics
- **THEN** the log names the panic and does not contain `secret`

### Requirement: Call on the server
`Call` on a procedure on the server SHALL panic with a message that names the
procedure.

#### Scenario: Call in a render
- **WHEN** server code calls `save.Call(1)`
- **THEN** it panics and the message names `save`
