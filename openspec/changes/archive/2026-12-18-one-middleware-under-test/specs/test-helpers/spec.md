## MODIFIED Requirements

### Requirement: A client past the guards
`c.PastGuards(stand)` SHALL return a copy of `c` whose requests run behind
`stand`, a `func(http.Handler) http.Handler` the test writes, wherever they
would run behind a directory's middleware chain (a page, a navigation, a page
data request, a resource, a procedure, a stream, a form, a shard, a direct
upload's hook, and a route's chain), instead of that chain. The stand-in SHALL
be constructed for the request and SHALL count as the chain having run: a page
past the guards places the shards and reads the resources of its directory,
and the placement check SHALL see the real chain. What a declaration behind no
middleware serves SHALL run as before. The origin and token checks, the
decoding and bounds of arguments, the rule of reads that write and the
request's shape SHALL stay real, and a request refused by the origin check
SHALL never reach the stand-in. The stand-in SHALL travel in the request's
context under a key internal to the module, so no header, cookie, query or
body of a request from the network SHALL turn it on. The copy SHALL share the
cookies of `c`; `c`, and a client `With` or `From` makes of `c` before or
after, SHALL stay behind the real chains, while a client `With` or `From` makes
of the copy SHALL be past the guards too. A nil `stand` SHALL fail the test,
naming `uitest.PastGuards`. A path that names no page SHALL be answered past
the guards as it is without them, the guard's own answer aside: with the 404
error page of the deepest directory the path is under, or the plain 404 where
the tree has none. A stand-in that answers with `ui.ErrorPage` SHALL be
answered as `routing` says.
The stand-in MAY be one middleware under test, run alone on a routed request
of the kind the test sends: `ui.IsDataRequest` and `ui.IsViewNavigation` SHALL
tell that kind inside it, `ui.AnswerWithPage`, `ui.ErrorPage`, `ui.SetCookie`
and `ui.OncePerRequest` SHALL work in it, what it hands on SHALL carry the
context it set, and its cookie SHALL be in the answer. A client none of whose
requests ran behind a directory's middleware chain, though one was answered
with a success, SHALL fail the test at its end, naming `uitest.PastGuards`,
that the stand-in never ran, and that request: a path outside the directory
whose middleware the stand-in stands for, or a tree without middleware, runs
no chain. A client whose requests were all refused before any chain, or one
request of which ran behind a chain, SHALL NOT fail; each `PastGuards` call
SHALL be checked alone, the `With` copies of its client with it.

#### Scenario: The function's own check answers
- **WHEN** a resource, a procedure, a form, a shard, a page data read, a page and a navigation, each behind a guard that answers 401 without a visitor, are reached anonymously, as a visitor the guard refuses, past the guards as a viewer who is not the owner, and past the guards as the owner
- **THEN** the first two answer 401 and the third 404 from the function's own check; the owner's answers 200 (a form's stay 204), with the owner's note, call result, page data value and shard markup (`ui/uitest` `TestPastGuards`)

#### Scenario: A page past the guards places its shard
- **WHEN** the page `/` of the directory is got past the guards as the owner
- **THEN** it answers 200 with the owner's card, and the card's shard is found on it and refreshed past the guards (`ui/uitest` `TestPastGuards`)

#### Scenario: The origin check stays
- **WHEN** a copy that counts how often the stand-in is built is made `From` another site and calls a procedure, reads a resource and submits a form
- **THEN** each answers 403 and the stand-in was never built (`ui/uitest` `TestPastGuardsKeepsTheOriginCheck`)

#### Scenario: A copy changes nothing else
- **WHEN** the original, its `With` and its `From` read the guarded resource, and so do the copy, its `With` and its `From`
- **THEN** the first three answer 401 from the guard and the other three 200 (`ui/uitest` `TestPastGuardsIsACopy`)

#### Scenario: A nil stand-in
- **WHEN** a test passes `nil` to `PastGuards`
- **THEN** the test fails, naming `uitest.PastGuards` and `nil` (`ui/uitest` `TestPastGuardsIsACopy`)

#### Scenario: Nothing from the network turns it on
- **WHEN** a plain client sends, with every request, headers named like a stand-in or a viewer, an `Authorization` header, cookies `viewer` and `stand-in`, and a query naming the owner
- **THEN** a resource, a call and a page answer 401 from the guard (`ui/uitest` `TestPastGuardsNotFromTheNetwork`)

#### Scenario: A view navigation
- **WHEN** a view navigation of a guarded page is sent from the page on screen to the page of a note, anonymously, past the guards as a viewer who is not the owner, and past the guards as the owner
- **THEN** the first is 401 from the guard, not viewed; the second 404 from the function's own check, not viewed, with the body of the page's navigation; the owner's 200, viewed, with the read's result as its first item (`ui/uitest` `TestPastGuardsViewNavigation`)

#### Scenario: A path that names no page
- **WHEN** a document load and a navigation in place ask for `/nothing` and `/admin/nothing` of a tree with error pages, by a plain client and by one past the guards, and a guarded tree without error pages is asked for `/nothing` by each
- **THEN** both clients get 404 with the error page of the deepest directory the path is under inside its layouts (`<root>root oops 404</root>`, `<root><admin>admin oops 404</admin></root>`); in the guarded tree the plain client gets 401 from the guard, and the client past the guards 404 `Not Found` (`ui/uitest` `TestPastGuardsUnknownPath`)

#### Scenario: The hooks of a direct upload
- **WHEN** the begin, sign and complete hooks of a guarded direct upload form are sent anonymously, by a visitor the guard refuses, past the guards as a viewer who is not the owner, and the hooks, then abort, past the guards as the owner
- **THEN** the first two get 401 from the guard and the third 404 from the hook's own check, and no hook but the owner's begin ran; as the owner begin, sign (one URL for each of two parts) and complete (the stored file) answer 200; abort answers 401 anonymously and 204 as the owner, and its `Abort` ran (`ui/uitest` `TestDirectHooksPastGuards`)

#### Scenario: Abort past the guards as another viewer
- **WHEN** the abort hook is sent with an owner's begun token, anonymously and past the guards as another viewer
- **THEN** the first is 401 and `Abort` did not run; the second is 204 and `Abort` ran seeing a viewer who is not the owner (`ui/uitest` `TestDirectAbortPastGuardsAsAnotherViewer`)

#### Scenario: A whole direct upload
- **WHEN** `Submit` with `Direct` sends a file of ten bytes past the guards as the owner, as another viewer and by the plain client
- **THEN** as the owner the answer is 204, the function got the file and the store holds its ten bytes, with one sign and one complete; as another viewer the test fails naming `uitest.Direct` and `begin: status 404`, and for the plain client `begin: status 401` (`ui/uitest` `TestDirectSubmitPastGuards`)

#### Scenario: A stream
- **WHEN** a guarded stream is read anonymously, by a visitor the guard refuses, past the guards as a viewer who is not the owner and as the owner, the owner's also with `StreamFirst(2, ...)`
- **THEN** the first two are 401, the third 404, and the owner gets the frames `one two three` (`one two` for `StreamFirst`) with no failure frame (`ui/uitest` `TestPastGuardsStream`)

#### Scenario: A read that writes is still refused
- **WHEN** a resource whose function sets a cookie is read anonymously, and past the guards as the owner, as another viewer and as the owner by name
- **THEN** the first is 401, and each of the others is a 500 whose body does not hold what the function wrote and which carries no `Set-Cookie` (`ui/uitest` `TestPastGuardsReadsDoNotWrite`)

#### Scenario: The placement check sees the real chain
- **WHEN** a page data request and a view navigation of `/`, `/pub/` and `/items/7/`, none of them in the members' guarded package, read a resource of that package beside a public one, by a plain client and by a client past the guards
- **THEN** both answer 400 with the same body, which holds no secret; a read of resources outside every guard answers 200; the members' own page reads the secret with 403 for the plain client and 200 past the guards (`ui/uitest` `TestPastGuardsPlacementKeepsTheRealChain`)

#### Scenario: A stand-in that answers with the error page
- **WHEN** the stand-in answers every request with `ui.ErrorPage(w, r, 404)`
- **THEN** the answers are those of the scenarios of `ui.ErrorPage` in `routing` (`ui/uitest` `TestPastGuardsStandInErrorPage`, `TestPastGuardsStandInErrorPageOfItsDirectory`, `TestPastGuardsSkipsTheGuardsErrorPage`)

#### Scenario: One middleware, every kind of request
- **WHEN** a middleware that tells `ui.IsDataRequest` and `ui.IsViewNavigation`, runs `ui.OncePerRequest`, refuses a visitor without the cookie `user` with `ui.ErrorPage`, and for a member sets the cookie `seen` and hands on with the viewer in the context, is the stand-in of a client with that cookie, and the client sends a document load, a navigation, a view navigation, a page data request, a form, a resource and a call
- **THEN** each answers as the function does for the owner (200, a form's 204), `IsDataRequest` is true for the view navigation and the page data request alone and `IsViewNavigation` for the view navigation alone, the function sees the viewer handed on, and the cookie `seen` is in each answer (`ui/uitest` `TestOneMiddlewareEveryKind`)

#### Scenario: A view navigation answered with the whole page, and once per request
- **WHEN** the middleware calls `ui.AnswerWithPage` for a view navigation, and a page data request runs it for the page and again for its read behind the resource's chain
- **THEN** the view navigation's answer is the whole page, not a frame document; the stand-in is built twice for the page data request and the function of `OncePerRequest` runs once (`ui/uitest` `TestOneMiddlewareViewNavigationAndOnce`)

#### Scenario: A visitor the middleware refuses with the error page
- **WHEN** the middleware calls `ui.ErrorPage(w, r, 404)` for an anonymous visitor in a tree whose root and `admin` directories have error pages
- **THEN** a document load and a navigation of `/` answer 404 with `root error 404`, of `/admin/` with `admin error 404`; a resource answers the plain 404 without markup; and nothing is handed on (`ui/uitest` `TestOneMiddlewareErrorPage`)

#### Scenario: A stand-in that never ran
- **WHEN** a client past the guards sends a document load, a navigation, a page data request, or a resource read of a path whose directory has no middleware, and it is answered 200
- **THEN** the test fails at its end with a message holding `the stand-in never ran`, and for the first three ` /data was answered` (`ui/uitest` `TestPastGuardsBehindNoChain`)

#### Scenario: A stand-in that ran, or could not
- **WHEN** a client past the guards sends a request refused by the origin check alone, or a request to a path with no chain and another to a guarded path
- **THEN** the test does not fail for it (`TestPastGuardsBehindNoChain`)

#### Scenario: Two calls checked alone
- **WHEN** one client makes two clients past the guards, the first sends a request to a guarded path and the second to a path with no chain
- **THEN** one failure is reported, for the second (`TestPastGuardsBehindNoChain`)


### Requirement: One hook request of a direct upload
`Client.DirectHook(page, form, hook, body) *Answer` SHALL send one request of
a direct upload (`ui.Direct`, as `Direct` runs it) to the form's URL from
`page`, as the runtime does, and return its answer whatever the status:
`hook` is `begin`, `sign`, `complete` or `abort`, `body` the JSON the runtime
sends for it. It SHALL be answered by the guard's chain for the plain client
and by the hook for a client past the guards, so that a test asserts what a
hook answers for a viewer it refuses, which `Direct` does not (it fails the
test on a refusal). Any other hook, a page the client cannot reach and a form
that is none SHALL fail the test, naming `uitest.DirectHook`.
The body SHALL be a map, a struct or a pointer to a struct, sent as JSON with
`Content-Type: application/json`, the same text for the same fields; a body
that cannot be encoded SHALL fail the test, naming `uitest.DirectHook: the
body:`, before any request is sent. Where the answer is what a refusal is, it
SHALL NOT fail the test: a page that does not exist is the tree's own 404 and
a form that is no direct upload is the form's own 404. A client `With` or
`From` makes SHALL send its own headers and the cookies of the shared jar, and
the hook of a request from another origin SHALL be refused with 403.

#### Scenario: Each hook, for each viewer
- **WHEN** `begin`, `sign`, `complete` and `abort` are sent to the owned upload of the `ownedup` fixture by the plain client, by a client past the guards as another viewer, and as the owner
- **THEN** begin is 401 for the plain client and 404 for the other viewer; as the owner begin is 200 with a token and 3 parts, sign is 200 with the two part URLs of the store, complete is 200 with `stored`, and abort is 204 with an empty body; sign and complete are 404 for the other viewer (`ui/uitest` `TestDirectHook`)

#### Scenario: A hook, a page or a form that is none
- **WHEN** the hook is `put`, the page is another site's address, or the form is no form of the page
- **THEN** the test fails, naming `uitest.DirectHook`, and for the hook `"put"` (`ui/uitest` `TestDirectHookMisuse`)

#### Scenario: A map, a struct and a pointer
- **WHEN** one hook is sent three times with the same fields as a map, a struct and a pointer to it
- **THEN** each answers 200 and the three bodies hold the same JSON, with `Content-Type: application/json` (`ui/uitest` `TestDirectHookBodyEncoding`)

#### Scenario: A body that cannot be encoded
- **WHEN** the body is a channel
- **THEN** the test fails, naming `uitest.DirectHook: the body:` and `chan`, and no request was sent (`ui/uitest` `TestDirectHookBodyUnencodable`)

#### Scenario: A page that is none and a form that is no upload
- **WHEN** a hook is sent to a page that does not exist, or to a form of a page that is not a direct upload
- **THEN** the answers are the page's own 404 `Not Found` and the form's own 404 `404 page not found`, and the test does not fail (`ui/uitest` `TestDirectHookOtherTargets`)

#### Scenario: Copies
- **WHEN** a hook is sent by the client before it holds the cookie, by a `With` copy with the header `X-Probe`, by the original, by a `From` copy of another origin, and after a cookie is set through a copy
- **THEN** the first is 401; the `With` copy's request carries `X-Probe` and the member's cookie `__Host-user`, and the original's does not carry the header; the `From` copy's is 403 with its `Origin` and the cookie; the original sends the cookie set through the copy (`ui/uitest` `TestDirectHookCopies`)

