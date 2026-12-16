## ADDED Requirements

### Requirement: A held attach request outlasts the write timeout
A held attach request SHALL clear the server's `WriteTimeout`, as a direct
stream does; the end of its answer SHALL have a frame's write deadline.

#### Scenario: Silent stream
- **WHEN** a server with a `WriteTimeout` of 200 ms holds an attach request whose stream sends its first value after 400 ms
- **THEN** the request answers 200 `attached` and the value reaches the connection

### Requirement: The request of an attached stream
`cx.Request()` of an attached stream SHALL carry the stream's context: not
done while the stream runs, done when it is detached or its connection
ends.

#### Scenario: After the attach answered
- **WHEN** an attached stream reads `cx.Request().Context()` after its attach request answered, and is later detached
- **THEN** the context is not done while it runs, and done once detached

### Requirement: An attached stream aborted after its start
A function that panics with `http.ErrAbortHandler` after its attached
stream began SHALL end it with `["fail", ID]`.

#### Scenario: Abort after a value
- **WHEN** an attached stream sends a value and panics with `http.ErrAbortHandler`
- **THEN** the connection receives `["fail", ID]`
