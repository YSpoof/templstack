## ADDED Requirements

### Requirement: Following a redirect
`c.Follow(a)` SHALL send the one request a browser, or the runtime, sends next
for the redirecting answer `a`, with the client's `Header` and cookies, those
`a` set included, and return its answer, which may redirect again: a chain is
followed one call a hop, and there SHALL be no limit of hops. A document
redirect, a 301, 302 or 303 with `Location`, and a 307 or 308 of a request
that was a `GET`, SHALL be loaded as a document with `GET`, as `Get` sends it.
The runtime's redirect answer, a 204 whose destination `Answer.Redirect`
reads (from `Navigate`, `Submit` with `InPlace`, `Call`, `ViewNavigate` and
the like), SHALL be a navigation in place to that destination, as `Navigate`
sends it. A `Location` SHALL be resolved against the URL of the request that
was answered, as a browser does; its fragment SHALL be dropped and the path
and query sent as written, an escaped slash and a `&` of the query as they
are. A destination of the same origin written absolutely, a default port
included, is its path and query. `c.FollowFrom(from, a)` SHALL send the
runtime's redirect as `NavigateFrom(from, ...)` sends it, with the head digest
of the page `from` on screen; `Follow` names no page, so it SHALL send none.
`Follow` and `FollowFrom` SHALL fail the test, naming the helper and the
reason, before any request is sent, for a nil answer, an answer that is no
redirect (a status outside 3xx and a 204 without a destination), a 3xx a
browser does not follow (not 301, 302, 303, 307 or 308), a 3xx without
`Location`, a 307 or 308 of a request that was not a `GET` (the browser repeats
it with its body, which the client does not keep: it is sent with `Do`), an
address of another origin (another host, port or scheme, or an address that is
not an `http` or `https` one), an in-place destination the runtime refuses
(not a path that starts with one `/`, and not an absolute URL), and an address
that does not parse. `FollowFrom` SHALL fail the test also for a nil `from`
and for a document redirect, which loads a new document and leaves no page on
screen.

#### Scenario: A chain of document redirects
- **WHEN** `/one` answers 301 to `/two`, `/two` answers 302 to `/echo`, and a test calls `Follow` on the answer of `Get("/one")` and then on its answer
- **THEN** each call sends the request `Get` sends for that address and the last answer is the page of `/echo`, so `Follow` called twice walks the chain (`ui/uitest` `TestFollowDocument`)

#### Scenario: A 307 and a 308 of a GET
- **WHEN** a `GET` is answered 307 to `/echo?a=1` and another 308 to `/echo?a=2`
- **THEN** `Follow` sends a `GET` of each address (`TestFollowDocument`)

#### Scenario: A guard in a document and in place
- **WHEN** a client that is not signed in follows the answer of `Get("/members")`, and the answer of `Navigate("/members")`
- **THEN** each lands on the sign-in page with status 200 (`TestFollowGuard`)

#### Scenario: A form's success redirect
- **WHEN** a document submission answers 303 and a submission `InPlace` answers 204, both to `/welcome` with a flash cookie, and `Follow` is called on each
- **THEN** the hop carries the flash cookie the answer set, the page shows `Saved`, and the request is the one `Get("/welcome")` sends for the first and `Navigate("/welcome")` for the second (`TestFollowSubmission`, `TestSignUpLands`)

#### Scenario: A procedure's redirect
- **WHEN** `Follow` is called on the answer of a call that redirects to `/`
- **THEN** it sends the request `Navigate("/")` sends, and the answer is the page without a redirect (`TestFollowProcedure`)

#### Scenario: The cookies of the redirecting answer
- **WHEN** an answer of 303, and one of 204 with a destination, each set a cookie and are followed
- **THEN** the request of each hop carries that cookie (`TestFollowSendsTheCookiesOfTheRedirect`)

#### Scenario: The address of the hop
- **WHEN** `/dir/sub/page?page=1` answers 303 to `../x`, `other`, `?page=2`, `#top`, `/landing#top`, `https://localhost/echo?x=1&y=%26#f`, `https://localhost`, `https://localhost:443/echo`, `//localhost/echo/a`, `/echo/a b` and `/echo/a%2Fb?x=1&y=2`, and, as a 204, to `/echo/a%2Fb?x=1&y=2` and `https://localhost/echo?x=1&y=2`, and a client of `NewPlain` for `lan.example` follows a 303 to `http://lan.example/echo?x=1`
- **THEN** the request targets are `/dir/x`, `/dir/sub/other`, `/dir/sub/page?page=2`, `/dir/sub/page?page=1`, `/landing`, `/echo?x=1&y=%26`, `/`, `/echo`, `/echo/a`, `/echo/a%20b`, `/echo/a%2Fb?x=1&y=2`, then for the 204s `/echo/a%2Fb?x=1&y=2` and `/echo?x=1&y=2` with `X-Templstack-Navigate: 1`, and `/echo?x=1` for the plain client (`TestFollowAddress`)

#### Scenario: From the page on screen
- **WHEN** a test follows with `FollowFrom` the answer of `Navigate("/members")` and the answer of a `ViewNavigate` that redirects to `/signin`, from the page `/signin` got with `Get`, and follows the first with `Follow` too
- **THEN** each `FollowFrom` request is the one `NavigateFrom(from, "/signin")` sends, with the one `X-Templstack-Head` of that page, and the request of `Follow` carries none (`TestFollowFrom`)

#### Scenario: What is no redirect
- **WHEN** `Follow` is called with nil, with a 200, with a 204 without a destination, with a 304 and a 300 that have `Location`, and with a 301 without `Location`
- **THEN** the test fails naming `uitest.Follow` and, in turn, `nil`, `no redirect` and the status, `no redirect a browser follows`, and `no Location` (`TestFollowRefusals`)

#### Scenario: A 307 or 308 of a POST
- **WHEN** `Follow` is called on a 307 and on a 308 of a `POST`
- **THEN** the test fails naming `uitest.Follow`, the status, `POST` and `Do`, and no request is sent (`TestFollowRefusals`)

#### Scenario: Another origin and an address no browser sends
- **WHEN** `Follow` is called on a 303 to `https://evil.example/x`, to `https://localhost:8443/x`, to `http://localhost/x`, to `mailto:a@b.example`, on a 204 to `https://evil.example/x`, on a 204 to `../x` and to `//localhost/x`, and on a 303 to `/echo/%zz`
- **THEN** the test fails for each naming `uitest.Follow` and the address, with `another origin` for the first five, `runtime refuses` for the next two and `no address` for the last, and no request to a destination is sent (`TestFollowRefusals`)

#### Scenario: FollowFrom refuses
- **WHEN** `FollowFrom` is called with a nil answer, with a nil `from`, with a 303 answer of `Get`, and with a 204 to another host
- **THEN** the test fails naming `uitest.FollowFrom` and, in turn, `answer is nil`, `page on screen is nil`, `new document` with `Follow`, and `another origin` (`TestFollowRefusals`)

#### Scenario: The exported names
- **WHEN** the exported names of package `uitest` are listed
- **THEN** they hold `Client.Follow func(a *Answer) *Answer` and `Client.FollowFrom func(from, a *Answer) *Answer` (`TestExportedNames`)

## MODIFIED Requirements

### Requirement: What each request carries
Every request SHALL carry the client's `Header` under the helper's own
headers, and the jar's cookies. `Get` SHALL send `Sec-Fetch-Site: none` and
`Accept: text/html`, as a browser names it for a document, so that it gets the
error page of a missing page; when the test set an `Accept` in the client's
`Header`, `Get` SHALL send that one instead. Every other helper SHALL send
`Sec-Fetch-Site: same-origin`, and each POST `Origin: https://localhost`.
`Call`, `Refresh`, `Stream` and an `InPlace` submission SHALL send
`X-Templstack-Request: 1`; `Navigate` and `NavigateFrom` SHALL send
`X-Templstack-Navigate: 1` and `Accept: text/html`, as the runtime's
navigation in place does. `Follow` and `FollowFrom` SHALL send the headers of
the helper that would send the request they follow: `Get`'s for a document
redirect, `Navigate`'s for the runtime's redirect, and `NavigateFrom`'s for
`FollowFrom` (requirement "Following a redirect"). `Do` SHALL add no `Accept`, so a request of it
without one gets the plain error answer, as a program's does; every other
helper SHALL send none (`Call`, `Stream`, `Refresh`, `Submit`, and the
helpers of a page data request).

#### Scenario: Header of the client
- **WHEN** a test sets `c.Header.Set("Accept-Language", "pt-BR")` and gets a page
- **THEN** the handler receives `Accept-Language: pt-BR` (`ui/uitest` `TestRequestHeaders`)

#### Scenario: Call headers
- **WHEN** a test calls a procedure
- **THEN** the request is a POST with `Sec-Fetch-Site: same-origin`, `Origin: https://localhost` and `X-Templstack-Request: 1`

#### Scenario: Get and Navigate
- **WHEN** a test gets a page and navigates to it
- **THEN** the first request carries `Sec-Fetch-Site: none` and `Accept: text/html`, the second `X-Templstack-Navigate: 1`, `Sec-Fetch-Site: same-origin` and `Accept: text/html` (`ui/uitest` `TestRequestHeaders`, `TestHTTPSHeadersUnchanged`)

#### Scenario: Get with the test's own Accept
- **WHEN** a test sets `Accept: application/json` in the client's `Header` and gets a page
- **THEN** the request carries that one `Accept` alone (`ui/uitest` `TestRequestHeaders`)

#### Scenario: What the Accept of each helper gets
- **WHEN** `Get` asks a path that names nothing, with and without `Accept: */*` in the client's `Header`, `Navigate` and `NavigateFrom` are sent by a client whose `Header` has an `Accept`, and `PageData`, `ViewNavigate` and `PrefetchView` are sent
- **THEN** `Get` gets the error page, and the plain 404 with the test's `*/*`; `Navigate` and `NavigateFrom` send `text/html` over the client's `Accept`; the page data requests send no `Accept` (`ui/uitest` `TestHelpersAccept`)

#### Scenario: Do adds no Accept
- **WHEN** a test sends a request built with `httptest.NewRequest` and no `Accept` through `Do`
- **THEN** the handler receives no `Accept` (`ui/uitest` `TestRequestHeaders`)

#### Scenario: NavigateFrom
- **WHEN** a test gets a page and then navigates from it with `NavigateFrom`
- **THEN** `Get` carries the one `Accept: text/html`, and `NavigateFrom` `Accept: text/html`, `X-Templstack-Navigate: 1` and `Sec-Fetch-Site: same-origin` (`ui/uitest` `TestNavigateFromSendsAcceptHTML`)

#### Scenario: Each kind of request
- **WHEN** the headers of a document load, a navigation, a call, a shard, a stream and the two submissions are built
- **THEN** a document load and a navigation alone carry `Accept: text/html`, and no kind carries a header beyond those of its row (`ui` `TestRequestHeaders`)

#### Scenario: Follow sends what the helper sends
- **WHEN** a client with `Accept: text/plain` and `Accept-Language: pt-BR` in its `Header`, a plain client of `NewPlain` and a client of `From` follow a 303 of `Get` and a 204 of `Navigate`
- **THEN** the request of each hop is the one `Get("/echo")` sends for the first and `Navigate("/echo")` for the second, header for header (`ui/uitest` `TestFollowSendsWhatTheHelperSends`)
