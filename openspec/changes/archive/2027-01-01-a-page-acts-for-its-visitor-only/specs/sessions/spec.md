## ADDED Requirements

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

## MODIFIED Requirements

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
