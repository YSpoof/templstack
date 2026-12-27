## ADDED Requirements

### Requirement: What a page announces is read from the runtime's script elements
`NavigateFrom`, `FollowFrom`, `ViewNavigate` and `PrefetchView` SHALL read
what the page on screen announces to the runtime only from the runtime's
script elements of the document, never from such a tag shown as text, in a
comment or in a template's content.

A page whose runtime script elements announce different tokens, or of which
one announces none or an empty one, SHALL have no token, as the runtime then
binds nothing: `Shard` SHALL find no placement on it.

#### Scenario: A sample of the runtime's tag
- **WHEN** a page on screen holds a copy of its script tag with another head digest inside `<xmp>`, `<textarea>`, `<noscript>`, a comment or a `<template>`, and a test navigates from it
- **THEN** the request carries the head digest of the page's own element (`ui/uitest` `TestShownOfSkipsWhatABrowserReadsAsText`; `internal/render` `TestRuntimeScripts`)

#### Scenario: Script elements that disagree
- **WHEN** a page holds a second script element of the runtime with another token or none
- **THEN** `Shard` fails with `the answer holds 0` (`ui/uitest` `TestConflictingTokensBindNothing`; `internal/render` `TestPageTokenOfDisagreeingScripts`)

## MODIFIED Requirements

### Requirement: Subtests
`c.With(t)` SHALL return a client equal to `c` in everything but `t`, to which
it reports: it shares the handler and the cookie jar, keeps the origin, the
page of `From` and the stand-in of `PastGuards`, and has its own copies of
`Header` and of the lists of `Showing` and `ShowingResources`. An answer SHALL
report to the `t` of the client that made it, so a subtest or a parallel test
never fails its parent from its own goroutine.

#### Scenario: Parallel subtest
- **WHEN** a subtest calls `t.Parallel()` and fails through `c.With(t).Call(...)`
- **THEN** the subtest fails and the parent test only reports the subtest's failure

#### Scenario: Shared visitor
- **WHEN** a parent signs in through `c` and a subtest gets a guarded page through `c.With(t)`
- **THEN** the subtest sees the session

#### Scenario: The placements go with it
- **WHEN** a client of `Showing` and one of `ShowingResources` are given a subtest with `With` and call a procedure
- **THEN** each call carries the placement or the set, and the lists are the new client's own (`ui/uitest` `TestWithKeepsShowing`)

### Requirement: Following a redirect
`c.Follow(a)` SHALL send the one request a browser, or the runtime, sends next
for the redirecting answer `a`, with the client's `Header` and cookies, those
`a` set included, and return its answer, which may redirect again: a chain is
followed one call a hop, and there SHALL be no limit of hops. A document
redirect, a 301, 302 or 303 with `Location`, and a 307 or 308 of a request
that was a `GET`, SHALL be loaded as a document with `GET`, as `Get` sends it.
The runtime's redirect answer, a 204 whose destination `Answer.Redirect` reads
(from `Navigate`, `Submit` with `InPlace`, `Call`, `ViewNavigate` and the
like), SHALL be a navigation in place to that destination, as `Navigate` sends
it. A `Location` SHALL be read as a browser's URL parser reads a reference
against the request's `http` or `https` URL: the white space and control
characters around it and the tabs and line breaks inside it dropped, a
backslash before the query a slash, a run of slashes where the host starts
two, and the client's own scheme without `//` after it a relative reference.
It SHALL be resolved against the URL of the request that was answered; its
fragment SHALL be dropped and the path sent as written, an escaped slash as it
is. In the query of the hop a space, a control character, the quotes, `<`, `>`
and every byte outside ASCII SHALL be percent-encoded, a `%` and a `&` kept as
written. A destination of the same origin written absolutely, a default port
included, is its path and query. `c.FollowFrom(from, a)` SHALL send the
runtime's redirect as `NavigateFrom(from, ...)` sends it, with the head digest
of the page `from` on screen; `Follow` names no page, so it SHALL send none.
`Follow` and `FollowFrom` SHALL fail the test, naming the helper and the
reason, before any request is sent, for a nil answer, an answer that is no
redirect (a status outside 3xx and a 204 without a destination), a 3xx a
browser does not follow (not 301, 302, 303, 307 or 308), a 3xx without
`Location`, a 307 or 308 of a request that was not a `GET` (the browser
repeats it with its body, which the client does not keep: it is sent with
`Do`), an address of another origin (another host, port or scheme, or an
address that is not an `http` or `https` one), a `Location` that names an
empty host, which a browser does not load, an in-place destination the runtime
refuses (not a path that starts with one `/` or an absolute URL, in printable
ASCII without a backslash), and an address that does not parse. `FollowFrom`
SHALL fail the test also for a nil `from` and for a document redirect, which
loads a new document and leaves no page on screen. An item of a page data
answer is the answer of no request of its own, so a 307 or 308 it holds SHALL
fail `Follow` as one of a request that was not a `GET` does, the message
naming no method, and nothing SHALL be sent.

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

#### Scenario: A derived answer
- **WHEN** the item of a page data answer, its status set to 307, is followed, without a `Location` and with `Location: /echo`
- **THEN** the test fails with `uitest.Follow: the 307 answer has no Location`, and with `uitest.Follow: the 307 answer is of no request of its own (an item, a render): follow the answer it comes from`, and no request is sent (`ui/uitest` `TestFollowDerivedAnswer`)

#### Scenario: A Location another host to a browser
- **WHEN** `Follow` is called on a 303 to `/\evil.example/x`, `\\evil.example/x`, `\/evil.example/x`, `///evil.example/x`, `/<tab>/evil.example/x`, `" //evil.example/x"` or `https:\\evil.example/x`, and on one to `/echo\a`
- **THEN** the first seven fail with `another origin` and send no hop, and the last goes to `/echo/a` (`ui/uitest` `TestFollowReadsLocationAsABrowser`)

#### Scenario: A Location without a host
- **WHEN** `Follow` is called on a 303 to `///`, `/\`, `//?x=1` or `//@/x`
- **THEN** the test fails saying it names no host, and no hop is sent (`ui/uitest` `TestFollowReadsLocationAsABrowser`)

#### Scenario: The query of the hop
- **WHEN** `Follow` is called on a 303 to `/echo?q=a b`, `/echo?q=a%20b` or `/echo?q="é"<'>&r`
- **THEN** the hops go to `/echo?q=a%20b`, `/echo?q=a%20b` and `/echo?q=%22%C3%A9%22%3C%27%3E&r` (`ui/uitest` `TestFollowEncodesTheQueryAsABrowser`)

#### Scenario: The client's own scheme without slashes
- **WHEN** a client of `https` follows a 303 of `/dir/go` to `https:/echo/x`, `https:echo/x`, `HTTPS:/echo/x?a=1`, `https:\echo\x` or `http:/echo/x`
- **THEN** the hops go to `/echo/x`, `/dir/echo/x`, `/echo/x?a=1` and `/echo/x`, and the last fails with `another origin` (`ui/uitest` `TestFollowOwnSchemeWithoutSlashesIsRelative`)

#### Scenario: A destination the runtime refuses
- **WHEN** `Follow` is called on a 204 whose destination is `/\evil.example/x`, `/echo/a b` or `/echo/é`
- **THEN** the test fails with `runtime refuses` and no hop is sent (`ui/uitest` `TestFollowRefusesWhatTheRuntimeRefuses`)

### Requirement: A client that forges a request from another origin
`c.From(origin)` SHALL return a client that shares everything with `c`, the
cookie jar included, whose helpers send their requests as a page of `origin`
would in a browser: `Origin: origin` where a browser sends `Origin` (a `POST`,
a fetch of a page from another origin; not a document load) and the
`Sec-Fetch-Site` a browser computes: `same-origin` for the client's own
origin, `same-site` for its host on another port, `cross-site` for any other
host or scheme and for `null`. A client of `NewPlain` on a host outside the
local machine SHALL send no `Sec-Fetch-Site`, so `Origin` alone tells; a
loopback address is `same-site` for another port of the host and `cross-site`
for `localhost`. `Do` SHALL NOT change. An origin a browser never sends
(empty, no scheme, a path, a query, another scheme than http or https,
credentials, upper case, the default port written, `nul`) SHALL fail the test
before any request, and so SHALL, for the client's scheme, another host that
shares its last two labels with the client's host under `.localhost` (a
subdomain, the reverse, or a sibling under one name), since whether it is the
same site depends on the browser's list of public suffixes. A host of another
scheme SHALL be `cross-site`, whatever its labels. `Live` SHALL name the
status of a refused connection.

#### Scenario: Another site or an opaque origin
- **WHEN** a client `From("https://evil.example")`, `From("null")` or `From("https://localhost:8443")` calls a procedure, a stream, `Submit` (also in place), `Refresh`, `Resource`, `PageData`, `ViewNavigate`, a `Showing` call and a `ShowingResources` call
- **THEN** every answer is `403`, the function did not run (no event emitted, no note recorded), `Live` fails the test with `status 403`, a page from there still answers `200`, and the client it was made of, with its cookies, is not refused (`ui/uitest` `TestFromRefused`)

#### Scenario: Its own origin
- **WHEN** a client `From` its own origin calls a procedure
- **THEN** the call passes (`TestFromOwnOrigin`)

#### Scenario: The headers
- **WHEN** clients `From` `https://evil.example`, `http://localhost`, `https://app.localhost`, `https://localhost:8443`, `null` and their own origin, and plain clients `From` `http://evil.example`, `null`, `http://127.0.0.1:3000` and `http://localhost:47600`, call `Get`, `Navigate`, a procedure and `Do`
- **THEN** `Sec-Fetch-Site` is `cross-site`, `cross-site`, `cross-site`, `same-site`, `cross-site` and `same-origin` for the first six, none, none, `same-site` and `cross-site` for the plain ones; `Get` sends no `Origin`, `Navigate` sends it except from the client's own origin, the call sends it, and `Do` sends neither (`TestFromHeaders`)

#### Scenario: An origin that fails
- **WHEN** `From` gets `""`, `evil.example`, `https://evil.example/`, `https://evil.example/x`, `https://evil.example?q`, `ftp://evil.example`, `https://user@evil.example`, `https://Evil.example`, `https://localhost:443`, `https://` or `nul`, a plain client on `app.localhost:3000` gets `http://x.app.localhost:3000`, or one on `a.app.localhost:3000` gets `http://b.app.localhost:3000` or `http://x.y.app.localhost:3000`
- **THEN** each fails the test (`uitest.From` and the origin, or `public suffixes`) and no request reaches the handler (`TestFromRefusesOrigins`)

#### Scenario: A sibling of another scheme
- **WHEN** a plain client on `a.app.localhost:3000` gets `From("https://b.app.localhost")`
- **THEN** its `Sec-Fetch-Site` is `cross-site` (`ui/uitest` `TestFromRefusesOrigins`)

### Requirement: Submitting a form
`Submit(page, form, values, options...)` SHALL post `values` to the URL the
form declared as `form` posts to from `page`, as a browser without JavaScript
does, and with `InPlace()` as the runtime does on a page where the
application's code renders no form. `InPlaceValues(passwords...)` SHALL submit
in place as the runtime does on a page that renders forms or their values in
the browser: it also sends `X-Templstack-Values`, `1` followed by the field
paths of `passwords`, the password inputs the server does not know; a path
that is empty or holds white space SHALL fail the test before any request. For
a form declared with `ui.Action` that URL is its action, whatever `page` is,
with `_form` and `_key` appended as the browser writes them. Field names are
those of the form, rows included (`Items.0.Description`).

#### Scenario: Success without JavaScript
- **WHEN** a test submits valid values to the sign-up form
- **THEN** the answer is 303 and `Redirect()` returns the destination

#### Scenario: Failure without JavaScript
- **WHEN** a test submits an age of `12`
- **THEN** the answer is 422 and `Clean()` shows the page with the error next to the field

#### Scenario: Rows
- **WHEN** a test submits `Items.0.Description=Pump` and `Items.1.Description=Hose`
- **THEN** the form's function receives two rows

#### Scenario: A form with an action
- **WHEN** the target of the form declared with `ui.Action("/?save")` is asked for from `/other?x=1` and from `/missing`, for its instance `k 1`, and of the form declared with `ui.Action("/")` from `/a`
- **THEN** the targets are `/?save&_form=uiAction.save`, `/?save&_form=uiAction.save&_key=k+1` and `/?_form=uiAction.direct`, the URLs `Submit` posts to (`ui` `TestActionFormTarget`)

#### Scenario: From a page that renders forms
- **WHEN** a test submits with `InPlaceValues("Raw")` and a file, then with `InPlaceValues()`
- **THEN** the request carries `X-Templstack-Request: 1` and `X-Templstack-Values`, `1 Raw` then `1` (`ui/uitest` `TestInPlaceValuesSendsNoSecretBack`)

#### Scenario: No field path
- **WHEN** `InPlaceValues` is given `""`, `"Raw Secret"` or a name ending in a line break
- **THEN** the test fails naming `uitest.InPlaceValues` (`ui/uitest` `TestSentBackNeedsTheValues`)

### Requirement: Answers to a submission
`FormErrors()` SHALL return the field errors of a 422 answer to a submission
in place, keyed by field path, "" for the form's own error, an empty map when
there are none, and nil for any other answer. It SHALL read a 422 with or
without member `o`, what was sent, and SHALL fail the test for a malformed
one, as the runtime refuses it. `SentBack()` SHALL return the texts that
member gives back, by field path, and SHALL fail the test for an answer that
gives none: one to `InPlace()` alone, one without JavaScript or a success.
`Stayed()` SHALL report whether the answer is a success that stays on the
page, and whether it keeps the values.

#### Scenario: Name taken
- **WHEN** the form answers in place that the name is taken
- **THEN** the answer is 422 and `FormErrors()` returns `{"": "This name is taken: try another."}`

#### Scenario: Row error
- **WHEN** the second row's description is missing
- **THEN** `FormErrors()` holds the key `Items.1.Description`

#### Scenario: Stay and keep the values
- **WHEN** a form's function calls `cx.Stay(ui.KeepValues)` for a submission in place
- **THEN** the answer is 204 and `Stayed()` returns true and true

#### Scenario: The values sent back
- **WHEN** a refused submission with `InPlaceValues` holds a sensitive field, password inputs in rows, one in raw HTML and a file, the raw one named and not, and the function answers `ui.Invalid` or `ui.Again`
- **THEN** `SentBack()` holds the other fields' texts (after `Again`, those of the input the function gave), the raw input's only when it was not named, and the body holds no secret (`ui/uitest` `TestInPlaceValuesSendsNoSecretBack`)

#### Scenario: No values to read
- **WHEN** `SentBack` is called on the answer of `InPlace()`, of a document submission and of a success
- **THEN** the test fails naming `uitest.SentBack` and `InPlaceValues` (`ui/uitest` `TestSentBackNeedsTheValues`)

#### Scenario: Errors beside the values
- **WHEN** the client sets `X-Templstack-Values: 1` itself and submits in place, and members `o` well formed and malformed are read
- **THEN** `FormErrors()` reads the errors beside a well-formed `o` and fails for a malformed one (`ui/uitest` `TestFormErrorsReadsAnAnswerWithValues`; `ui` `TestReadFormErrors`)
