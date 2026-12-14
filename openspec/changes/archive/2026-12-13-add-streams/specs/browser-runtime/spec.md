## ADDED Requirements

### Requirement: Reading a stream
`Each` SHALL pass each value of the stream to its function, in order,
decoded strictly as a result is, and SHALL resolve after the `["end"]`
frame, so the statements after `Each` run when the stream has ended.

#### Scenario: Rows appended
- **WHEN** a handler runs `feed.Each("a", func(r Row) { rows.Set(Append(rows.Get(), r)) }); done.Set(true)` and three rows arrive
- **THEN** `rows` gains the rows in order, and `done` is set after the third

### Requirement: Back-pressure
The runtime SHALL not read the next part of the body before the function
has returned for every value already read.

#### Scenario: Slow function
- **WHEN** the function of `Each` is still running
- **THEN** the runtime has not asked the body for more data

### Requirement: Stream failures
A `["fail"]` frame, a malformed frame, a value of another type than the
first, a line over the frame limit, a body that ends without a last frame,
data after it, or a status other than 200 or 204 SHALL be a failure: the
request is aborted, `Failed()` gives a short text, the handler stops at
`Each`, and the failure is reported. A function that throws SHALL abort the
request and stop the handler with its error.

#### Scenario: Failure frame
- **WHEN** a stream sends one value and then `["fail"]`
- **THEN** the function got the value, `Failed()` is `stream failed`, and the statements after `Each` do not run

#### Scenario: Cut off
- **WHEN** a stream's body ends after a value frame
- **THEN** the handler stops and `Failed()` is `stream failed`

### Requirement: Streams end with their page part
A stream SHALL be aborted, without a report, when the handler's part of the
page is released, by navigation in place too, and when a call policy drops
or replaces it.

#### Scenario: Navigation away
- **WHEN** a stream is under way and the visitor follows a link that is shown in place
- **THEN** the request is aborted and the server's `send` returns an error

#### Scenario: Latest stream
- **WHEN** `Each` of a stream declared with `ui.Latest` runs again while the first runs
- **THEN** the first request is aborted and its function gets no more values

### Requirement: Stream redirects and pending state
A stream answered with a redirect SHALL be followed as a call's redirect.
`Pending()` SHALL be `true` while a stream runs.

#### Scenario: Redirect
- **WHEN** a stream answers 204 with `X-Templstack-Redirect: /login`
- **THEN** the runtime follows `/login` and the handler stops without a report
