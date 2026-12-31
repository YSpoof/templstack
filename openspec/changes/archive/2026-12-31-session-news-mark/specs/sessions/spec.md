## ADDED Requirements

### Requirement: An application tells of its own session change
`ui.SessionChanged(w, r)` SHALL tell the browser that the answer changed the
visitor's session, for an application with a session of its own, which the
framework does not see; `ui.StartSession` and `ui.EndSession` tell of theirs
without it. It SHALL need no request record: `w` and `r` are those of any
handler or middleware. For a call of the runtime, a
request with `X-Templstack-Request: 1`, it SHALL set the header
`X-Templstack-Live: reconnect` and no cookie, also on a 3xx the handler writes
itself. For a navigation of the runtime, one with `X-Templstack-Navigate: 1`,
it SHALL set the header and add the mark ("The mark of a session change",
capability `live-shards`): of a navigation's answer the runtime reads only a
page of the generated handler and loads the address as a document after any
other, a 3xx among them. For any other request it SHALL set no header and add
the mark alone. The mark is one cookie:
`__Host-templstack-news=1; Path=/; Max-Age=600; Secure; SameSite=Lax` for a
request with TLS outside development mode, else `templstack-news=1; Path=/;
Max-Age=600; SameSite=Lax`, without `HttpOnly`, since the browser's script
reads it. `X-Forwarded-Proto` SHALL NOT be read: behind a proxy that ends TLS
the mark has the plain name. Called again for the same answer it SHALL add no
second mark. It writes to `w` at once, so what it set goes with the answer
whatever its status, 500 and above too (no test pins this); after the answer's header is written it
has no effect. In a middleware run by a live connection's checks, whose answer
goes nowhere, it tells nothing.

#### Scenario: A handler outside the framework
- **WHEN** a handler of an application's own mux ends its own session, calls it once or twice and answers 303, to a form's post, a link's get, a request with headers of another value and one with `X-Forwarded-Proto: https`, over plain HTTP and over TLS
- **THEN** each answer keeps the application's cookie and adds one mark, plain without TLS and `__Host-` with it, and no `X-Templstack-Live` (`ui` `TestSessionChangedOutsideTheFramework`)

#### Scenario: A call of the runtime
- **WHEN** the same handler answers a request with `X-Templstack-Request: 1`, over plain HTTP and over TLS
- **THEN** the 303 carries `X-Templstack-Live: reconnect` and no mark (`ui` `TestSessionChangedOutsideTheFramework`)

#### Scenario: A navigation of the runtime
- **WHEN** the same handler answers a request with `X-Templstack-Navigate: 1`, over plain HTTP and over TLS
- **THEN** the 303 carries `X-Templstack-Live: reconnect` and the mark of its connection (`ui` `TestSessionChangedOutsideTheFramework`)

#### Scenario: Development mode
- **WHEN** a request with TLS that is not the runtime's reaches it in development mode
- **THEN** the mark is `templstack-news` without `Secure` (`ui` `TestSessionChangedInDevelopment`)

### Requirement: A procedure or a form tells of the session change
`(*ui.Cx).SessionChanged()` SHALL be `ui.SessionChanged` for the request of
`cx`, for a procedure, a form's function and a resource's function, said when
the answer's header is written, as the request's cookies are. The answer is
the generated handler's own, which the runtime reads as a navigation's: for a
navigation it SHALL set the header and no mark. An answer of 500
or above, a panic's among them, and a page render that failed SHALL tell
nothing. A call inside the `fn` of `ui.OncePerRequest` SHALL stay with the
kept value, as that function's cookies do, and so is said with an answer of
500 or above too ("A value kept for one HTTP request"; no test pins this). Once the answer's header is written, as in a stream after its first
frame, and with a context of no request the framework serves, it SHALL do
nothing and SHALL NOT panic. Calls of it and of `ui.SessionChanged` in one
request SHALL add one mark.

#### Scenario: A procedure
- **WHEN** a procedure calls it twice and then returns, redirects, fails with 403 or panics
- **THEN** the answers of 200, 204 and 403 carry `X-Templstack-Live: reconnect` and the 500 does not, none with a mark (`ui` `TestSessionChangedInAProcedure`)

#### Scenario: A form
- **WHEN** a form's function calls it and redirects, or returns an error that answers 500, submitted by the runtime and by the browser, with and without TLS
- **THEN** the runtime's 204 carries the header, the browser's 303 the mark of its connection, and each 500 neither (`ui` `TestSessionChangedInAForm`)

#### Scenario: A resource read by a page
- **WHEN** a resource that calls it is read by a page, loaded as a document and fetched for navigation in place
- **THEN** the document carries the mark, and the navigation's answer the header and no mark (`ui` `TestSessionChangedInAResource`)

#### Scenario: Said both ways
- **WHEN** one request calls `cx.SessionChanged` and `ui.SessionChanged`
- **THEN** its answer has one mark (`ui` `TestSessionChangedBothWays`)

#### Scenario: A stream before its first value
- **WHEN** a stream calls it and then sends its first value
- **THEN** the answer carries `X-Templstack-Live: reconnect` and no mark (`ui` `TestSessionChangedTooLate`)

#### Scenario: Too late
- **WHEN** a stream calls it after its first value, and it is called with a context of no request
- **THEN** nothing is told and nothing panics (`ui` `TestSessionChangedTooLate`)

## MODIFIED Requirements

### Requirement: Failed answers carry no cookies
Cookies set during a page render that failed (an error, a panic, `ui.Fail`, a
page function that names no page) SHALL NOT be sent; the error page's own and
those a middleware set before the page SHALL. An answer with a 5xx status
SHALL carry none of the cookies set through the framework, but those a kept
`fn` of `ui.OncePerRequest` set (Requirement: A value kept for one HTTP
request) and the mark `ui.SessionChanged` added to the answer's header
("An application tells of its own session change"). The deletion of the session's cookie by `ui.EndSession` SHALL be sent
with any answer.

#### Scenario: Sign-out that fails
- **WHEN** a procedure sets `theme`, calls `ui.EndSession(cx)` and panics
- **THEN** the 500 answer carries the session cookie's deletion and nothing else

#### Scenario: Failed render
- **WHEN** a component sets a cookie and a later component of the page fails
- **THEN** the 500 answer carries no `Set-Cookie`

#### Scenario: Error page after a refusal
- **WHEN** a page sets a cookie and fails with `ui.Fail(403)`, and its error page sets another
- **THEN** the 403 answer carries the error page's cookie only

#### Scenario: Failed procedure
- **WHEN** a procedure sets a cookie and panics
- **THEN** the 500 answer carries no `Set-Cookie`

### Requirement: Cookie flags
Every cookie set by the framework SHALL have `Path=/`, `HttpOnly`,
`SameSite=Lax` and no `Domain`. Outside development mode it SHALL also have
`Secure` and its name the prefix `__Host-`. In development mode
(`TEMPLSTACK_DEV=1`), and for a request without TLS that `ui.PlainHTTP` let
through, it SHALL have neither. The mark of a session change is the
exception: it has its own flags and name ("An application tells of its own
session change").

#### Scenario: Production
- **WHEN** a program without `TEMPLSTACK_DEV` sets `theme`
- **THEN** the header is `__Host-theme=...; Path=/; HttpOnly; Secure; SameSite=Lax`

#### Scenario: Development over plain http
- **WHEN** a program with `TEMPLSTACK_DEV=1` sets `theme`
- **THEN** the cookie is named `theme` and has no `Secure`

#### Scenario: Declared plain HTTP
- **WHEN** a program without `TEMPLSTACK_DEV` sets `theme` in a request without TLS through `ui.PlainHTTP(h, "lan.example")`
- **THEN** the header is `theme=...; Path=/; HttpOnly; SameSite=Lax`

### Requirement: Cookie names and values
A value SHALL be percent-encoded when set and decoded when read; a value that
does not decode, that is not the encoding the framework writes, or that is not
UTF-8 SHALL read as `""`. A name that is not an HTTP token, a name that starts
with `__Host-` or `__Secure-` in any case, the reserved names `session`,
`flash` and `templstack-news`, or a name (its prefix included) and encoded
value over 4000 bytes together SHALL panic with a message that names the
cookie; `ui.Cookie` SHALL refuse the same names.

#### Scenario: Any text
- **WHEN** a cookie is set to `a; b=é`
- **THEN** `ui.Cookie` reads `a; b=é` back

#### Scenario: Malformed value
- **WHEN** the request's cookie holds `%zz`
- **THEN** `ui.Cookie` reads `""`

#### Scenario: Reading the session's cookie
- **WHEN** `ui.Cookie(ctx, "session")` is called
- **THEN** it panics naming the reserved name

#### Scenario: Reserved name
- **WHEN** `ui.SetCookie(ctx, "session", "x", 0)` is called
- **THEN** it panics naming the reserved name

#### Scenario: Flash's cookie
- **WHEN** `ui.SetCookie(ctx, "flash", "x", 0)` or `ui.Cookie(ctx, "flash")` is called
- **THEN** it panics naming the reserved name and `ui.Flash`

#### Scenario: The news mark's name
- **WHEN** `ui.SetCookie(ctx, "templstack-news", "1", 0)` or `ui.Cookie(ctx, "templstack-news")` is called, in and outside development mode
- **THEN** it panics, saying that the name is reserved for the news of a session change and naming `ui.SessionChanged` (`ui` `TestSessionNewsNameReserved`)

### Requirement: Cookie form per request
The form of the cookies, plain or secure (`__Host-` and `Secure`), SHALL be
decided per request, and every framework cookie of the request (those of
`ui.SetCookie` and `ui.Cookie`, the session's, the flash's) SHALL be written
and read under the name it gives: a request in one form never reads the
cookie of the other. The mark of a session change is none of them: its name
follows the request's connection alone ("An application tells of its own
session change"), and the browser reads it under both.

#### Scenario: Declared plain HTTP, request with TLS
- **WHEN** a program without `TEMPLSTACK_DEV` sets `theme` in a request with TLS through `ui.PlainHTTP(h, "lan.example")`
- **THEN** the header is `__Host-theme=...; Path=/; HttpOnly; Secure; SameSite=Lax`

#### Scenario: Session over plain HTTP
- **WHEN** a sign-in through `ui.PlainHTTP` without TLS calls `ui.StartSession`, a later request carries the cookie `session`, and a sign-out calls `ui.EndSession`
- **THEN** the later request's `ui.Session` returns the id, and the sign-out deletes `session`, also when it fails after the call

#### Scenario: The same token gives another session id in the plain form
- **WHEN** a program without `TEMPLSTACK_DEV` gets a token as `session` through `ui.PlainHTTP` without TLS, and the same token as `__Host-session` through `ui.Hosts` with TLS
- **THEN** `ui.Session` returns two different ids, and in each form the id `ui.StartSession` returned is the one `ui.Session` reads on the next request

#### Scenario: Two listeners in one program
- **WHEN** one program serves `ui.Hosts(web.Handler(), "example.com")` over TLS and `ui.PlainHTTP(lan.Handler(), "192.168.1.5:8081")` over plain HTTP
- **THEN** the first sets `__Host-theme` with `Secure` and the second `theme` without it

#### Scenario: A cookie of the other form
- **WHEN** a request through `ui.PlainHTTP` without TLS carries only `__Host-theme`, or a request through `ui.Hosts` carries only `theme`, outside development mode
- **THEN** `ui.Cookie(ctx, "theme")` returns ""
