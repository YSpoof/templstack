# sessions Specification

## Purpose

Cookies and sessions let server code remember a visitor across requests, with
safe cookie flags and a session token whose data the application stores.

## Requirements

### Requirement: Server code sets cookies
`ui.SetCookie(ctx, name, value, maxAge)` SHALL set a cookie on the answer of
the request that `ctx` belongs to, from a page, layout, error page or other
component (its `ctx`), a shard, a procedure or form handler (`*ui.Cx` is a
`context.Context`), and an endpoint or middleware of a generated handler.
`maxAge` 0 SHALL make a cookie without `Max-Age`; a negative `maxAge` SHALL
delete it; a positive one SHALL be its `Max-Age`, rounded up to whole seconds,
at most 400 days.

#### Scenario: Cookie from a component
- **WHEN** a component of a page calls `ui.SetCookie(ctx, "theme", "dark", 365*24*time.Hour)`
- **THEN** the page's answer carries a `Set-Cookie` for `theme`

#### Scenario: Cookie from a procedure
- **WHEN** a procedure calls `ui.SetCookie(cx, "theme", "dark", 0)`
- **THEN** the call's answer carries the cookie without `Max-Age`

#### Scenario: Cookie from middleware
- **WHEN** a middleware of a generated route handler calls `ui.SetCookie(r.Context(), "next", "/admin", 0)` and redirects
- **THEN** the redirect, the 303 of a document load and the 204 answer of the runtime alike, carries the cookie

### Requirement: Cookie functions need a request
`ui.SetCookie`, `ui.Cookie`, `ui.StartSession`, `ui.Session` and
`ui.EndSession` called with a context of no request the framework serves SHALL
panic with a message that names the function. `ui.SetCookie` called after the
answer's header was written SHALL panic.

#### Scenario: Outside a request
- **WHEN** `ui.SetCookie(context.Background(), "a", "b", 0)` is called
- **THEN** it panics naming `ui.SetCookie`

#### Scenario: After the header
- **WHEN** an endpoint writes its header and then calls `ui.SetCookie`
- **THEN** it panics

### Requirement: Server code reads cookies
`ui.Cookie(ctx, name)` SHALL return the decoded value of the request's
cookie of that name under the current mode's naming, or `""` when it is
missing or does not decode. A cookie set earlier in the same request SHALL be
returned instead.

#### Scenario: Read back in the same request
- **WHEN** code of a request sets `theme` to `dark` and later code of the same request reads `ui.Cookie(ctx, "theme")`
- **THEN** it gets `dark`

### Requirement: Cookies reach the answer
Cookies set during a request SHALL be sent with its answer, once per name
with the last value: with a page, a redirect answer, a procedure result, a
shard response, a form submission's answer, and an endpoint's own answer. A
flash (`flash-messages`) SHALL be the exception: a new one SHALL be sent as a
cookie only as `flash-messages` says, with a redirect answer or for the next
render.

#### Scenario: Cookie with a redirect
- **WHEN** a page render sets `theme` and renders `ui.Redirect("/")`
- **THEN** the 303 carries the cookie

#### Scenario: Sign-out by procedure
- **WHEN** a procedure calls `ui.EndSession(cx)` and `cx.Redirect("/")`
- **THEN** the 204 answer carries the deletion

#### Scenario: Flash with a procedure result
- **WHEN** a procedure sets `theme`, calls `ui.Flash(cx, "info", "x")` and returns a result without a redirect
- **THEN** the 200 carries `theme`, no cookie `flash`, and the flash in `X-Templstack-Flash`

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

### Requirement: Starting a session
`ui.StartSession(ctx, maxAge)` SHALL make a new token of 32 random bytes,
base64url without padding, set it in the reserved session cookie with the
cookie flags and `maxAge`, and return the session's id: the lower-case
hexadecimal SHA-256 of the token. It SHALL never reuse a token the request
carried.

#### Scenario: Sign-in
- **WHEN** a form handler calls `ui.StartSession(cx, 30*24*time.Hour)`
- **THEN** the answer sets the session cookie and the returned id is 64 hexadecimal characters that differ from the token

#### Scenario: Fixation
- **WHEN** a request carries a session cookie chosen by an attacker and the handler calls `ui.StartSession`
- **THEN** the new cookie holds a different token

### Requirement: Reading the session
`ui.Session(ctx)` SHALL return the id of a session started in this request,
`""` after `ui.EndSession` in this request, else the id of the request's
session cookie, else `""`. A cookie that is not 43 base64url characters SHALL
give `""`. Procedures, shards rendered again and form submissions SHALL see
the id of their own request's cookie.

#### Scenario: Malformed cookie
- **WHEN** the session cookie holds `abc`
- **THEN** `ui.Session(ctx)` is `""`

#### Scenario: Same visitor in a procedure
- **WHEN** a signed-in page calls a procedure that reads `ui.Session(cx)`
- **THEN** it gets the same id as the page's render

### Requirement: Ending a session
`ui.EndSession(ctx)` SHALL delete the session cookie on the answer.

#### Scenario: Sign-out
- **WHEN** a form handler calls `ui.EndSession(cx)` and redirects
- **THEN** the 303 deletes the session cookie and `ui.Session(cx)` is `""` afterwards in that request

### Requirement: Session-dependent pages are not stored
A page whose request called `ui.Session`, `ui.StartSession` or `ui.EndSession`,
in its render or in a middleware before it, SHALL answer `Cache-Control:
private, no-store`, replacing a `Cache-Control` the application set before.
A failure the framework answers SHALL be `no-store` instead
("Every failure answer is no-store" of `routing`).
Any other answer whose request read the session SHALL carry `Cache-Control:
private, no-store` when it sets no `Cache-Control` itself; a middleware's own
refusal is such an answer.

#### Scenario: Public cache set by a middleware
- **WHEN** a middleware sets `Cache-Control: public, max-age=600` and the page reads the session
- **THEN** the answer carries `Cache-Control: private, no-store` only

#### Scenario: Guarded by the session
- **WHEN** a middleware reads `ui.Session(r.Context())` and hands the request on to a page that does not
- **THEN** the page's answer carries `Cache-Control: private, no-store`

#### Scenario: Signed-in page
- **WHEN** a layout reads `ui.Session(ctx)` to show the user's name
- **THEN** the page's answer carries `Cache-Control: private, no-store`

#### Scenario: Endpoint that reads the session
- **WHEN** an endpoint calls `ui.Session(r.Context())` and writes JSON without a `Cache-Control`
- **THEN** the answer carries `Cache-Control: private, no-store`, and one that sets its own keeps it

#### Scenario: Middleware's own answer
- **WHEN** a middleware reads the session and answers 403 itself
- **THEN** the answer carries `Cache-Control: private, no-store`

#### Scenario: Page without the session
- **WHEN** a page never reads the session
- **THEN** its answer keeps `Cache-Control: private, no-cache`

#### Scenario: A failed page that read the session
- **WHEN** a page reads the session and its render fails
- **THEN** the answer carries `Cache-Control: no-store` only (`ui` `TestSessionPagesAreNotStored`)

#### Scenario: A refused form that read the session
- **WHEN** a form's function reads the session and returns `ui.Invalid` for a document submission
- **THEN** the 422 page carries `Cache-Control: no-store` only (`ui` `TestFormFailureOfASession`)

### Requirement: Cookies follow the host name, not the listener
A cookie the framework sets SHALL be bound to the host name only, never to a
port or listener: every listener of one host name, whatever its port, SHALL
receive and may overwrite it. The documentation SHALL require one host name
per listener.

#### Scenario: Two ports of localhost
- **WHEN** in development mode a visitor starts a session through `web.Handler()` on `localhost:8080`, then opens a page of `lan.Handler()` on `localhost:8081`
- **THEN** `ui.Session` on the second listener reads the session started on the first

#### Scenario: Attributes of a cookie
- **WHEN** a handler on port 8081 sets `theme` outside development mode
- **THEN** the `Set-Cookie` header carries no `Domain` and nothing that names the port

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

### Requirement: A value kept for one HTTP request
`ui.OncePerRequest[T](ctx, key, fn)` SHALL return the value kept under `key` for
the HTTP request `ctx` belongs to, calling `fn` and keeping its result on the
first call for `key` in that request: every later call, in any run of any
chain of the request, SHALL return it without calling `fn`. Another key SHALL
keep its own value, another HTTP request SHALL never share one, and a nil of an
interface type SHALL be kept too. Calls for one key SHALL wait for each
other, also from two goroutines of one request, so `fn` runs once. A call for
a key from inside that key's own `fn`, directly or through the `fn` of another
key, SHALL panic with `ui.OncePerRequest: fn called OncePerRequest for its own
key K: it would wait for itself` instead of waiting. `fn` SHALL be free to call
`ui.SetCookie`, whose cookies go out once with the request's answer, whatever
its status, and SHALL stay with the kept value: a run that fails after `fn`
returned, whose own cookies are dropped (a live connection's check that
panics, whose audience fails or whose chain answers 500 or above), and an
answer of 500 or above as a whole (a page render that fails, a resource
endpoint or a procedure that fails) SHALL still send them, since every later
call returns the value without setting them again. A cookie set outside `fn`
SHALL be dropped from such an answer, but for a deletion of the session's
cookie. When `fn` panics nothing SHALL be kept, and a later call SHALL call
`fn` again. A resource's function MAY call it: it keeps a value and writes
nothing to the answer. A context of no request the framework serves SHALL
panic with `ui.OncePerRequest: the context belongs to no request the framework
serves`, a nil or not comparable key with `ui.OncePerRequest: the key T is nil
or not comparable`, and a call for a key already kept with another type with
`ui.OncePerRequest: the key K keeps a value of type A in this request, not B`.

#### Scenario: Kept per request
- **WHEN** two requests each call `OncePerRequest` twice for one key, once with a context derived from the first, and once for another key
- **THEN** `fn` runs once per key and request, and every call for a key returns the first call's result, a nil error included (`ui` `TestOncePerRequestKeeps`)

#### Scenario: Many goroutines
- **WHEN** 16 goroutines call it for one key, and when a second goroutine calls it while the first runs `fn`
- **THEN** `fn` runs once and all get its result (`ui` `TestOncePerRequestConcurrent`, `TestOncePerRequestTwoGoroutinesWait`)

#### Scenario: A panic of fn
- **WHEN** `fn` panics, and a later call's `fn` sets a cookie
- **THEN** the panic reaches the caller, the later `fn` runs and its cookie goes out once (`ui` `TestOncePerRequestPanicKeepsNothing`)

#### Scenario: Misuse
- **WHEN** it is called with `context.Background()`, a nil key, a slice key, or a key kept as `int` asked for `string`
- **THEN** it panics with the message above (`ui` `TestOncePerRequestPanics`)

#### Scenario: A resource's function
- **WHEN** a page data request reads a resource whose function calls it for the key the root middleware kept, and when the resource's endpoint is called without such a middleware, with two sets
- **THEN** the sets get the middleware's value, and without it the value the first set kept, its `fn` run once (`ui` `TestOncePerRequestInAResource`)

#### Scenario: A token refresh
- **WHEN** a root middleware refreshes an expired access token at a provider that revokes a used refresh token, with and without `OncePerRequest`, on a page data request, a view navigation and a call that carries a resource, and on two requests
- **THEN** without it the provider is asked twice, the second run fails and the answer clears the cookies (but a rider's); with it the provider is asked once per request, every run hands on one identity and nothing is cleared (`ui` `TestTokenRefreshOncePerRequest`, `TestTokenRefreshTwoRequests`)

#### Scenario: A run rolled back after fn
- **WHEN** a root middleware keeps a token refresh with `OncePerRequest` and a later run of a live connect fails, its audience function panicking or its chain panicking, and when every run of the connect fails so it keeps no item
- **THEN** the cookies the refresh set still go out once with the connection's answer, a cookie set outside `fn` does not, and the provider was asked once (`ui` `TestLiveConnectFailedRunKeepsTheRefresh`, `TestKeptCookiesOnARefusedLiveConnect`)

#### Scenario: Another key inside fn
- **WHEN** `fn` calls `OncePerRequest` for another key
- **THEN** it works, and each key keeps its own value (`ui` `TestOncePerRequestOtherKeyInsideFn`)

#### Scenario: Its own key inside fn
- **WHEN** `fn` calls `OncePerRequest` for its own key, directly, or through the `fn` of another key that calls back for the first
- **THEN** the inner call panics naming the first key, nothing is kept for either, and a later call for the first key runs `fn` again (`ui` `TestOncePerRequestSameKeyInsideFnPanics`, `TestOncePerRequestOwnKeyThroughAnother`)

#### Scenario: A page render that fails
- **WHEN** a middleware sets a cookie inside `OncePerRequest` and another straight, and the page's render panics, and for the same page that renders
- **THEN** the failed render answers 500 with the kept cookie only, and `fn` ran once; the page that renders answers 200 with both cookies, the kept one once (`ui` `TestMiddlewareRunsFailedRenderCookies`)

#### Scenario: A failed endpoint after a kept refresh
- **WHEN** a root middleware refreshes a token inside `OncePerRequest` and sets another cookie outside it, and a resource endpoint's chain then answers 500, or a procedure panics
- **THEN** the 500 carries the refresh's cookies only, and the provider was asked once (`ui` `TestKeptCookiesOnAFailedAnswer`)

### Requirement: A page answered as a document load sets no cookie of its render
The short answer to a navigation in place that the runtime loads as a document
("A flash survives a navigation shown as a document", capability
`flash-messages`) SHALL carry none of the cookies the page's render set, a
session `ui.StartSession` started included, as the document load renders the
page again: those a middleware set before the page and those of a
`ui.OncePerRequest` function SHALL stay. A render SHALL NOT start a session:
sessions are started by a procedure or a form's function.

#### Scenario: A render's cookie
- **WHEN** a page whose render sets the cookie `seen` is requested as a navigation naming another head digest
- **THEN** the 204 answer carries no `Set-Cookie` (`ui` `TestFlashSurvivesNavigationToAnotherHead`)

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

### Requirement: A guard says that a request came without a session
`ui.SessionGone(w, refresh)` SHALL set the header `X-Templstack-Session` of
`w` to `gone`, or to `gone refresh` when `refresh` is true, and SHALL do
nothing else: it writes no status and no body. The framework SHALL NOT set
`gone` or `gone refresh` without a guard's call: no status and no redirect makes
it. Its own value of that header is `changed`, for a page of another visitor
("An act of another visitor's page is refused", "A read of another visitor's
page is served and marked"), which SHALL NOT replace a guard's word. An
ordinary answer SHALL carry the header as the guard set it, whatever the
guard answers with: the answer to a shard, a resource or a procedure, its
`http.Redirect` turned into the runtime's redirect answer (204 with
`X-Templstack-Redirect`) included, and a page's error page or redirect,
answered as a document or to a navigation in place, whatever its status, a
5xx included; a guard that writes nothing leaves the empty 200 with it. What
the answers of the live connection carry is in capability `live-shards`.

A guard that answers a 5xx, as for a session store that fails, or that hides
a page's existence behind a 404, is not to call it: the framework SHALL NOT
take the header back from an ordinary answer.

#### Scenario: The call
- **WHEN** `ui.SessionGone` is called with `refresh` false, and with it true
- **THEN** the writer's header is `X-Templstack-Session: gone`, and `gone refresh`, and no answer was written (`ui` `TestSessionGoneHeader`)

#### Scenario: Runtime requests
- **WHEN** the middleware of a shard, a resource or a procedure calls it and then answers with `http.Error`, a 303, `ui.ErrorPage` or the framework's plain error answer, each with status 401 or 303
- **THEN** the answer carries the guard's value, and the 303 is answered 204 with `X-Templstack-Redirect: /login` (`ui` `TestSessionGoneEndpoints`)

#### Scenario: A page's guard
- **WHEN** a page's middleware calls `ui.SessionGone(w, true)` and then answers an error page or a 303, to a document request or a navigation in place
- **THEN** the answer carries `gone refresh` (`ui` `TestSessionGonePages`)

#### Scenario: Nothing written
- **WHEN** a shard's middleware calls `ui.SessionGone(w, false)` and returns without writing or handing on
- **THEN** the answer is an empty 200 with `gone`, and the shard did not run (`ui` `TestSessionGoneNothingWritten`)

#### Scenario: No call
- **WHEN** the same guards answer without calling it
- **THEN** no answer carries `X-Templstack-Session` (`ui` `TestSessionGoneEndpoints`, `TestSessionGonePages`)

### Requirement: A request of a page is compared with its request's visitor
The server SHALL compare the tag a request of the runtime sends in
`X-Templstack-Visitor` with the visitor of that request, once the middleware
chain handed the request on and before anything of its body is decoded or its
function runs. A request the chain answers itself SHALL NOT be compared: the
guard's answer stands. A header that is absent, empty, `?`, given twice or not
16 lower-case hexadecimal digits SHALL be compared with nothing.

A tag SHALL be compared with its own kind alone, which its first digit tells
(capability `snapshots`, "Pages name their visitor"):

- a session's tag names another visitor when the chain left a session, the one
  it started or else the one the cookie carried, and the tag is not that
  session's; but the tag of the carried session is the page's own where
  `ui.RenewSession` made the session left from it;
- a name's tag names another visitor when the request's last
  `ui.SnapshotVisitor` gave a name that is not empty and differs.

A request with no visitor of the tag's kind, as after `ui.EndSession`, SHALL
pass. The comparison guards visitors against their own old page; it is no
authorization.

#### Scenario: Each kind with its own
- **WHEN** pages of a session's tag and of a name's tag ask with the same, another, no or an ended session, with chains that start, renew or end a session or give a name
- **THEN** only a session left that is neither the page's nor renewed from it, or a non-empty name that differs, makes the page another visitor's (`ui` `TestOtherVisitor`)

#### Scenario: A header of another form
- **WHEN** the header is absent, `""`, `?`, of 15 or 17 digits, upper case, no hexadecimal, with a line feed or given twice
- **THEN** the act runs and nothing is said (`ui` `TestCallVisitor`, `TestStreamVisitor`, `TestFormVisitor`, `TestDirectHookVisitor`)

### Requirement: An act of another visitor's page is refused
An act is a procedure call, a stream declared without `ui.Restart`, a form
submission by the runtime and the upload hooks `begin`, `sign` and `complete`.
An act of another visitor's page SHALL be answered `412 Precondition Failed`
with the text `412 precondition failed: the page is of another visitor; reload
it`, `Content-Type: text/plain; charset=utf-8`, `Cache-Control: no-store` and
`X-Templstack-Session: changed`, and no `X-Templstack-Page`. Its function SHALL
NOT run and its body SHALL NOT be decoded. The cookies the chain set SHALL go
with the answer. For a form, the comparison follows the page check: a path that
names no page stays 404.

Where a guard set `X-Templstack-Session` (`ui.SessionGone`) and handed the act
on, the header SHALL keep the guard's word.

#### Scenario: Another tab signed in
- **WHEN** A's page calls a procedure after B signed in in the same browser
- **THEN** the answer is the refusal and the function did not run (`ui` `TestVisitorJoinAnotherSignsIn`; `browser/e2e/visitor` `TestVisitorActRefused`: `procedure`, `form`)

#### Scenario: Each kind of act
- **WHEN** a call, a stream, a form or an upload hook is sent from another session's page, with a good body and with one that does not decode
- **THEN** each is refused and nothing runs, while the page's own runs and a bad body is 400 (`ui` `TestCallVisitor`, `TestStreamVisitor`, `TestFormVisitor`, `TestDirectHookVisitor`)

#### Scenario: Every kind of act behind a chain that names
- **WHEN** a call, a stream and a form of a page named `a` ask a chain that names `b` and sets a cookie
- **THEN** each is refused, runs nothing and carries the chain's cookie (`ui` `TestVisitorNamedByTheChain`)

#### Scenario: On the wire
- **WHEN** a chain sets a public `Cache-Control`, starts a session and hands on a call of another session's page
- **THEN** the client gets 412, the refusal's text, `Cache-Control: no-store` alone, the session's cookie, `changed` and no build (`ui` `TestVisitorRefusalOnTheWire`)

#### Scenario: One refusal for the server and the browser
- **WHEN** acts of a name's page and of a session's page are refused
- **THEN** status, text, type and headers are those of the row `visitor` of `browser/testdata/protocol.json` (`ui` `TestVisitorSharedAnswer`)

#### Scenario: A guard's word
- **WHEN** a guard refuses the request itself, or says the session is gone and hands on
- **THEN** its refusal is the answer in the first case, and in the second the act is answered 412 with `gone` or `gone refresh` (`ui` `TestVisitorGuardsWordWins`, `TestVisitorJoinGuardsWord`)

#### Scenario: A middleware that signs in another person
- **WHEN** middleware starts a session in place of the one a page is of, as for a person an identity proxy newly names
- **THEN** the act it ran for is refused, the first one too, and the next (`ui` `TestVisitorJoinSwapByMiddleware`; `browser/e2e/visitor` `TestVisitorSwappedByMiddleware`)

### Requirement: A read of another visitor's page is served and marked
A read is a shard request, a resource request, a stream declared with
`ui.Restart` (direct or attached), the live connection's request, an update of
its names and the upload hook `abort`. A read of another visitor's page SHALL
be answered as any other, with the rights of the visitor it runs for, and SHALL
carry `X-Templstack-Session: changed`, unless a guard that handed the request
on set that header. The live connection's request and a names update SHALL be
compared after the checks of every listed name, and a names update answered 409
because its checks started or ended a session SHALL carry the word too. Where
capability `live-shards` takes the header off such an answer, it takes off
this word as well.

#### Scenario: Each kind of read
- **WHEN** a shard, a resource, a restarting stream, direct or attached, or a live connect is sent from another session's page
- **THEN** each is answered as usual and marked, and the page's own is not (`ui` `TestShardVisitor`, `TestResourceVisitor`, `TestRestartVisitor`, `TestLiveConnectVisitor`)

#### Scenario: Shard, resource and restarting stream
- **WHEN** they ask from a page named `a` behind a chain that names `b`
- **THEN** each is answered 200 with `changed`, and from a page of the same name or of a session without it (`ui` `TestVisitorNamedByTheChain`)

#### Scenario: The live connection
- **WHEN** a connect or a names update is sent from another visitor's page
- **THEN** it is answered as usual and carries `changed` (`ui` `TestVisitorNeverAdoptsAnother`: `read: live connection`, `read: names update`; `TestLiveNamesVisitor`)

#### Scenario: A names update refused for a changed session
- **WHEN** the checks of an update renew the session
- **THEN** the 409 says `changed` to another visitor's page only (`ui` `TestLiveNamesVisitorConflict`)

#### Scenario: Another tab signed in
- **WHEN** A's page asks for its shard after B signed in
- **THEN** it gets B's content, marked (`ui` `TestVisitorJoinAnotherSignsIn`; `browser/e2e/visitor` `TestVisitorReadMarks`)

### Requirement: A name is checked where the item's chain gives it
A name's tag SHALL be compared only with a name the chains of that request
gave. An item whose chain gives no name, such as a procedure of a package
outside the route tree, SHALL NOT be compared. In development mode the server
SHALL log once per item, naming its kind and name, that it is not checked, when
a page with a name's tag asks for one whose chain did not call
`ui.SnapshotVisitor`; not outside development mode, not for a chain that gave
`""`, and not for the live connection or a names update.

#### Scenario: An item without a name
- **WHEN** in development mode a named page twice asks for a procedure, a stream, a form, a shard or a resource whose chain names no one
- **THEN** it is served and the warning is logged once for the item (`ui` `TestVisitorUncheckedWarning`)

#### Scenario: Nothing to say
- **WHEN** the chain gives the page's name or `""`, the page's tag is a session's or `""`, or the mode is not development
- **THEN** no warning is logged (`ui` `TestVisitorUncheckedWarning`)

### Requirement: Renewing a session for the same person
`ui.RenewSession(ctx, maxAge)` SHALL start a new session as `ui.StartSession`
does, a new token, cookie and id, and SHALL be the application's word that the
person is the one the request arrived with: where the session it replaces, the
one `ui.Session` gives, is the one the cookie carried or one `ui.RenewSession`
made from it in this request, the new one counts as renewed from the carried
one. Over a session `ui.StartSession` started in the same request it SHALL
replace that session and declare nothing. It SHALL panic when `ui.Session`
gives `""`, naming `ui.StartSession`, for a negative `maxAge`, and in a
resource's function. It does not look the session up: the application does.

A session `ui.StartSession` starts over another SHALL count as another
person's, a renewal the application did not declare included.

#### Scenario: A renewal
- **WHEN** a request with a session calls `ui.RenewSession` with 30 days
- **THEN** it returns a new 64-digit id that `ui.Session` gives, and the answer sets one cookie with another token (`ui` `TestRenewSession`)

#### Scenario: Nothing to renew
- **WHEN** the request carries no session or no token, or ended its session
- **THEN** it panics with `ui.RenewSession: the request has no session to renew` (`ui` `TestRenewSession`)

#### Scenario: A first visit
- **WHEN** one middleware starts a session and a later one renews what `ui.Session` gives
- **THEN** the act runs for a page of no one, which is told the last session's tag, and is refused for another session's page (`ui` `TestRenewSessionStartedInTheRequest`)

#### Scenario: Renewals and other sessions in one chain
- **WHEN** a chain renews twice, renews and then starts another, or starts another and renews that
- **THEN** only the first keeps the carried session's page its own (`ui` `TestOtherVisitor`)

### Requirement: An answer to a part of a page tells its new visitor
A page SHALL be told a new tag, in `X-Templstack-Visitor` of an answer below 500
to its runtime `POST` that sent that header once, in two cases only:

- the header was `""`, the cookie carried no session and the request signed
  someone in: the tag of the session the answer leaves, or, where the request
  called `ui.SnapshotVisitor`, the tag of the name it gave last, if the request
  had arrived with no name;
- the header was the tag of the session the cookie carried, and the session the
  answer leaves was renewed from it (`ui.RenewSession`): the new one's tag.

So a session `ui.StartSession` started over another, a name in place of another
and a sign-out SHALL tell nothing. Nor SHALL an answer with status 3xx, with
`X-Templstack-Redirect` or with a page refresh (`cx.RefreshPage`), a document
load or a document's form post. Every kind of runtime request tells it, whether
its function or its middleware changed the session; no shared cache keeps such
an answer. An answer a guard gave after the chain renewed the session
tells it, but not a redirect or a 5xx; a name such a chain gave tells nothing.
The name a chain of a riding resource gives is not the answer's visitor.

#### Scenario: What an answer tells
- **WHEN** calls and forms of pages of each kind sign in, renew, start another session, sign out, redirect, refresh, fail or name a visitor
- **THEN** only a sign-in from a page of no one and a declared renewal of the page's session tell a tag (`ui` `TestVisitorTold`)

#### Scenario: Every kind of request
- **WHEN** a call, a stream, a form, an upload hook, a shard, a resource, the live connection or a names update renews or signs in, in its function or its middleware
- **THEN** its answer tells the new session's tag (`ui` `TestVisitorToldByEveryKind`)

#### Scenario: Never another person's
- **WHEN** A's page, or a page of no one, asks with B's session and the request renews it, or a middleware or `ui.StartSession` puts another person in place of A
- **THEN** no answer tells a tag (`ui` `TestVisitorNeverAdoptsAnother`, `TestVisitorJoinSwapInAFunction`)

#### Scenario: A guard answers
- **WHEN** a guard answers after the chain renewed the session
- **THEN** a 401 tells the tag; a 303, a 500, another started session and a name tell nothing (`ui` `TestVisitorToldByAGuard`)

#### Scenario: No part of a page on screen
- **WHEN** a document's form post or a document load changes the session
- **THEN** no tag is told (`ui` `TestVisitorToldToNoOther`)

#### Scenario: Beside a riding resource
- **WHEN** a mutation's answer carries a resource whose middleware names the visitor as the request arrived
- **THEN** that name is not the tag told (`ui` `TestVisitorToldBesideARide`)

### Requirement: A page fetch tells a renewal with the session it renewed
When a page fetch of the runtime, a request with `X-Templstack-Navigate: 1` or
`X-Templstack-Prefetch: 1`, arrived with a session and its answer, of a status
below 500, leaves one renewed from it (`ui.RenewSession`), the answer SHALL
carry `X-Templstack-Visitor` with the new session's tag,
`X-Templstack-Visitor-From` with the carried one's, and `Cache-Control:
no-store` with no CDN cache field. That holds whatever the answer is: a page, a
redirect, a refusal or a declined prefetch. Any other page fetch, and a document
load, SHALL tell nothing. Names are not told on a page fetch.

#### Scenario: A renewal on each fetch
- **WHEN** a navigation, a prefetch, a check or a view navigation is answered with a page, a 204, a 404, a redirect or a guard's 401 after a renewal
- **THEN** both headers are there and no cache may keep the answer (`ui` `TestVisitorRenewedByAPageFetch`)

#### Scenario: Anything else
- **WHEN** a page fetch signs in, signs out, starts another session, answers 500 or changes a name, or a document load or the browser's own prefetch renews
- **THEN** neither header is there (`ui` `TestVisitorNotRenewedByAPageFetch`)

#### Scenario: A page fetched ahead and never shown
- **WHEN** a prefetch renews the session and is answered a redirect or a 404
- **THEN** the page it was asked from can act on with the tag told, and a 500 tells and sets nothing (`ui` `TestVisitorJoinRenewalWithoutAPage`, `TestVisitorJoinRenewalOnAPrefetch`; `browser/e2e/visitor` `TestVisitorRenewedByAPrefetch`)

### Requirement: What the visitor check does not guarantee
The check SHALL NOT be relied on as authorization, and the framework does not
guarantee it where the request cannot say or be told whose page it is:

- a form the browser posts itself, an endpoint, a plain handler and a request
  of the application's own script send no tag and are not checked;
- the clients of `ui/uitest` send no tag on their requests for a page's parts;
- a page of no visitor, or of a shared cache (`?`), is compared with nothing and
  acts for whoever is signed in;
- an application with a session cookie of its own that never calls
  `ui.SnapshotVisitor` has no tag, and nothing is checked;
- an item whose chain gives no name is not checked against a name's tag;
- a page fetch tells no name, so a name that changes at a renewal is not told;
- a renewal on an HTTP redirect the browser follows by itself, as to the other
  form of a page's address or by a handler outside the tree, is not read by the
  page, whose next act is refused;
- an application that calls `ui.RenewSession` for a different person hands that
  person the old page;
- a guard that says the session is gone but hands a read on leaves the read
  without `changed`, and a renewal of the first visitor's answered after it
  leaves the page acting for them;
- with `ui.SnapshotVisitor` names, a function that signs in another person in
  place and returns their content in its own answer shows it before any marked
  read, and a late renewal leaves it so: such a function has to end with
  `cx.Redirect` or `cx.RefreshPage`.

#### Scenario: A document's form post
- **WHEN** a form is posted as a document with a session cookie
- **THEN** it is served as without the check (`ui` `TestVisitorDocumentPost`)
