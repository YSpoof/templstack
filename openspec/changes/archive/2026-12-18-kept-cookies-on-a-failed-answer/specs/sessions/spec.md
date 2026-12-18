## MODIFIED Requirements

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
