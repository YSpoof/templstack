## ADDED Requirements

### Requirement: Attaching a stream to the live connection
A stream request with `X-Templstack-Attach: CONN.ID`, ID from 1 to 2^31−1,
SHALL first pass every check of a stream request (request checks, stale
build, tree, the stream's chain, argument decoding), then be answered 400
for another header form, 409 `X-Templstack-Attach: stale` when no open
connection has that id or its session is not the request's, and 409 `full`
when the connection holds 32 attached streams or ID is in use. Nothing
SHALL be attached before.

#### Scenario: Another visitor's connection
- **WHEN** a request whose session cookie is `s2` attaches to a connection whose connect carried `s1`
- **THEN** the answer is 409 `stale` and the stream's function does not run

#### Scenario: Refused by the stream's chain
- **WHEN** an attach request for a stream behind a sign-in middleware arrives without a session
- **THEN** the middleware's answer is the answer and nothing is attached

#### Scenario: Thirty-third stream
- **WHEN** a connection holds 32 attached streams and another attaches
- **THEN** the answer is 409 `full`

### Requirement: Start of an attached stream
Until the function's first frame, or 15 s without one, the attach request
SHALL be held and answer an end as a call does (redirect 204, `cx.Fail`
status, 500), freeing the ID. At start the connection SHALL receive
`["attach", ID, TYPE]` and then the frame, and the request SHALL answer 200
with an empty body, `X-Templstack-Attach: attached` and its cookies. A
cookie set after start SHALL panic, as after a direct stream's first frame.

#### Scenario: Values on the connection
- **WHEN** a restarting stream of `Pos` values attaches as ID 3 and sends two values
- **THEN** the attach answer is 200 `attached`, and the connection receives `["attach",3,"{Pos:i}"]`, `["value",3,{"Pos":"1"}]`, `["value",3,{"Pos":"2"}]`

#### Scenario: Redirect before a value
- **WHEN** an attached stream calls `cx.Redirect("/login")` and returns before sending
- **THEN** the attach answer is 204 with `X-Templstack-Redirect: /login`, the connection receives nothing, and ID can be attached again

### Requirement: Life of an attached stream
After start the function's context SHALL hold the values of the attach
request's context and SHALL be cancelled when the connection ends, a detach
names the stream, its duration is over, or the server shuts down. Its
frames SHALL keep their order under the connection's write lock and frame
deadline. It SHALL end with `["end", ID]` or `["fail", ID]`, logged and
told to the error hook as a direct stream after its first frame.

#### Scenario: Connection lost
- **WHEN** the live connection of a page with two attached streams ends
- **THEN** both functions' contexts are cancelled and no frame of them is written afterwards

#### Scenario: Shutdown
- **WHEN** the server shuts down while a connection holds an attached stream
- **THEN** the connection receives one `["shutdown"]` and the function's context is cancelled

#### Scenario: Value over its limit
- **WHEN** an attached stream sends a value whose attached frame exceeds its `ValueBytes`
- **THEN** `send` returns an error and the connection receives `["fail", ID]`

### Requirement: Detaching an attached stream
`POST /_templstack/live/detach` with the request checks of the live
connection, no chain, and the body `{"conn": CONN, "streams": [ID...]}`, at
most 32 ids and 1 KiB, SHALL cancel the named attached streams of that
connection and answer 204, whatever it found.

#### Scenario: Released handler
- **WHEN** the page releases the handler of an attached stream
- **THEN** a detach names its ID, the function's context is cancelled and the connection stays open

### Requirement: The descriptor of an attached stream travels once
An attached stream's value frames SHALL be `["value", ID, VALUE]` without the
type descriptor, which its `["attach", ID, TYPE]` frame carries once. A
direct stream's frames SHALL keep their form.

#### Scenario: Eight fields
- **WHEN** the eight-field value of the measured application is sent by a direct stream and by an attached stream as ID 3
- **THEN** the direct frame is 188 bytes and the attached frame 119
