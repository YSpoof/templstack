## MODIFIED Requirements

### Requirement: A value kept for one HTTP request
`ui.OncePerRequest[T](ctx, key, fn)` SHALL return the value kept under `key` for
the HTTP request `ctx` belongs to, calling `fn` and keeping its result on the
first call for `key` in that request: every later call, in any run of any
chain of the request, SHALL return it without calling `fn`. Another key SHALL
keep its own value, another HTTP request SHALL never share one, and a nil of an
interface type SHALL be kept too. Calls for one key SHALL wait for each
other, so `fn` runs once. `fn` SHALL be free to call `ui.SetCookie`, whose cookies
go out once with the request's answer, and SHALL stay with the kept value: a
run that fails after `fn` returned, whose own cookies are dropped (a live
connection's check that panics, whose audience fails or whose chain answers
500 or above), SHALL still send them, since every later call returns the
value without setting them again. A page render that fails SHALL answer 500
with no cookie of the middleware's, kept or not, but a deletion of the
session's. When `fn` panics
nothing SHALL be kept, and a later call SHALL call `fn` again. A resource's
function MAY call it: it keeps a value and writes nothing to the answer. A
context of no request the framework serves SHALL panic with `ui.OncePerRequest:
the context belongs to no request the framework serves`, a nil or not comparable
key with `ui.OncePerRequest: the key T is nil or not comparable`, and a call for
a key already kept with another type with `ui.OncePerRequest: the key K keeps a
value of type A in this request, not B`.

#### Scenario: Kept per request
- **WHEN** two requests each call `OncePerRequest` twice for one key, once with a context derived from the first, and once for another key
- **THEN** `fn` runs once per key and request, and every call for a key returns the first call's result, a nil error included (`ui` `TestOncePerRequestKeeps`)

#### Scenario: Many goroutines
- **WHEN** 16 goroutines call it for one key
- **THEN** `fn` runs once and all get its result (`ui` `TestOncePerRequestConcurrent`)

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
- **WHEN** a root middleware keeps a token refresh with `OncePerRequest` and a later run of a live connect fails, its audience function panicking or its chain panicking
- **THEN** the cookies the refresh set still go out once with the connection's answer and the provider was asked once (`ui` `TestLiveConnectFailedRunKeepsTheRefresh`)

#### Scenario: Another key inside fn
- **WHEN** `fn` calls `OncePerRequest` for another key
- **THEN** it works, and each key keeps its own value (`ui` `TestOncePerRequestOtherKeyInsideFn`)

#### Scenario: A page render that fails
- **WHEN** a middleware sets a cookie inside `OncePerRequest` and another straight, and the page's render panics, and for the same page that renders
- **THEN** the failed render answers 500 with neither cookie, and `fn` ran once; the page that renders answers 200 with both cookies, the kept one once (`ui` `TestMiddlewareRunsFailedRenderCookies`)
