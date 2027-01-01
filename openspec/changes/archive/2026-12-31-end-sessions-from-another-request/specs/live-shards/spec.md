## ADDED Requirements

### Requirement: Connections of sessions ended from another request
`ui.EndSessions(ids ...string)` SHALL end with `["reconnect"]` every live
connection of this process whose session id is among `ids`, an id being what
`ui.StartSession` and `ui.Session` return, in the secure form of the cookie
and in the plain one. A connection's session is the one of "A connection
bound to its session"; while its checks run, the one its request's cookie
carried as it arrived. A connection SHALL also end when a session that a chain
of its checks started (a renewal in middleware) is ended, whether the call
comes before or after the connection is registered, and the session its
request carried SHALL keep counting after it opened under another. It SHALL be callable from any goroutine, inside a
request or outside one, and SHALL NOT wait for a page. It SHALL end no
connection of another session and none without a session, and SHALL ignore an
empty id, an id without a connection, a repeated id and a call without ids. It
SHALL change no cookie and nothing in the application's store: a connection
made afterwards with a cookie of an ended session is checked like any other,
and it is the guards that refuse a session the application deleted.

A connection still at its checks SHALL get `["reconnect"]` right after its
open frame and end, and one that then keeps none of the names it listed SHALL
be answered without any frame, as for "Other connections of a changed
session". Its answer, and that of a names update still at its checks, SHALL
carry no `X-Templstack-Session`, and such an update SHALL be answered 409.

The call reaches this process only: an application with several replicas
calls it in each. It cannot reach a connection of an application with a
session cookie of its own, which has no session the server knows.

#### Scenario: Sessions ended outside any request
- **WHEN** two connections of one session, one of a second, one of a third and one without a session are open, and `ui.EndSessions` is called with the ids of the first two, an empty id and the first id again
- **THEN** the three connections of the first two sessions receive `["reconnect"]` and end, and the other two stay open (`ui` `TestEndSessions`)

#### Scenario: Values that end nothing
- **WHEN** `ui.EndSessions` is called without an id, and with an empty id, the id of a session without a connection and a session's token
- **THEN** no connection receives a frame (`ui` `TestEndSessions`)

#### Scenario: The session is left as it was
- **WHEN** a page connects again with the cookie of a session `ui.EndSessions` named, whose guards still admit it
- **THEN** the new connection stays open (`ui` `TestEndSessions`)

#### Scenario: The id a sign-in returned
- **WHEN** a sign-in over the secure form, and one over a `ui.PlainHTTP` listener, returns `ui.Session`'s id, a page connects with the cookie and the id is given to `ui.EndSessions`
- **THEN** the connection receives `["reconnect"]` and ends (`ui` `TestEndSessionsOfSignIn`)

#### Scenario: Ended while a connection is at its checks
- **WHEN** `ui.EndSessions` names the session of a connection whose chain is running
- **THEN** the connection receives its open frame, then `["reconnect"]`, and ends (`ui` `TestEndSessionsDuringChecks`)

#### Scenario: Beside connects and sign-outs
- **WHEN** several goroutines call `ui.EndSessions` while connections of the named sessions connect and leave and sign-outs run
- **THEN** every open connection of a named session receives `["reconnect"]` and ends, and one of another session stays open (`ui` `TestEndSessionsConcurrent`)

#### Scenario: A session started in the connection's own checks
- **WHEN** a chain of a live connection's checks starts a session and that id is passed to `ui.EndSessions`, in the chain itself or from another goroutine after the connection opened, or the carried id is passed after it opened under the new one
- **THEN** the connection gets `["reconnect"]` and ends; a session started after the connection was released binds nothing (`ui` `TestEndSessionsStartedInChain`, `TestEndSessionsStartedAfterRelease`)
