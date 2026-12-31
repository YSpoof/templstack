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
request). The deletion of the session's cookie by `ui.EndSession` SHALL be sent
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
through, it SHALL have neither.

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
with `__Host-` or `__Secure-` in any case, the reserved names `session` and
`flash`, or a name (its prefix included) and encoded value over 4000 bytes together SHALL panic with a message that names the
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
cookie of the other.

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
