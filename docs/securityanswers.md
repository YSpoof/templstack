# Security: answers, addresses and events

For an application author: what a redirect, a failure, a path rule, an error
report, a refused or unknown name, a guarded page, the address of the page, an
emitted event, a server event, a message,
a storage event, a response taken for a page and the development mode's
event stream can and cannot do. The rest of the security page is
`docs/security.md`.

## Events a procedure emits

`cx.Emit` makes the browser dispatch an event on the window. What an answer
can do with that is narrow [`ui/emit.go`, `browser/appEvents.js`]:

- The name holds `-`, `:` or `.`, which no event of a browser specification
  does, and does not start with `templstack:`, the prefix of the framework's
  own events: an answer cannot forge a `click`, a `submit`, a
  `DOMContentLoaded` or the runtime's `templstack:navigate`, in any case.
  Events of other libraries are not covered: a name such as `sl-change` is
  allowed. The browser checks the rule again, from the shared table
  `browser/testdata/procedures.json`.
- The event is a `CustomEvent` that does not bubble, dispatched on the
  window, with `isTrusted` false. It reaches the handlers bound to that name
  with `on.Window(on.Event(...))` and the page's own scripts.
- The detail is one text of at most 256 bytes; at most 8 events per answer,
  4096 bytes of header. A detail that is not a text, which only a script of
  the page or a handler's `Dispatch` can send, reads as the empty string with
  `e.Detail()`; `DetailOf` reads it from its JSON text, strictly against a Go
  type, or gives its fallback (`docs/handlers.md`, "Details that are not
  texts"), so no getter, prototype or unknown field reaches a handler. Shown
  through a binding, the text is escaped like any text; no form of the
  framework inserts it as markup.
- A header the browser refuses dispatches nothing and is reported once in
  the console; the call's result is still delivered.

The detail goes to every listener of the name on the page: put nothing in it
that the visitor may not see, as for any result.

## Server events and attached streams

`docs/serverevents.md`, "Who hears"; attached streams: `docs/security.md`, "Streams". A page hears a server event only when
its live connection kept the name: the event's route tree serves the
handler, the chain of the package that declared it hands on a request for
`/_templstack/event/NAME`, and, with `ui.Audience`, the page's audience is
the one `ui.EmitFor` names, read by `fn` on the server, never sent by the
browser. No endpoint takes an event from a page: a page cannot make the
server tell another page anything. Unlike a refresh frame, a detail is
content: keep it to what every listener of its audience may see. A sign-in
or sign-out ends at once the other connections of this process that carried
the old session; on other replicas, and for a change of role in the
application's store, the connection's maximum age bounds it, 11 minutes.
Details are text of at most 256 bytes, dispatched as a `CustomEvent`'s
detail, never put in markup; 64 events wait per connection at most.

A page changes its connection's names in place (`POST
/_templstack/live/names`, `docs/liveshards.md`): the update passes the
request checks of the connection, and each name of the new set passes its
tree check and its chain again, those kept before too, so an update grants
nothing a new connection would not. The update must carry the session the
connection's request carried, as an attach must. A connection without a
session is bound to nothing but its id, 16 random bytes the page keeps in
memory and sends only to its own origin: the id is the secret, as for an
attach and a detach. Whoever holds it can at most make the page connect
again: each update carries a random token that its `names` frame repeats,
and the page makes its connection anew, with its own names, on a `names`
frame without the token of its own update. An application that
authenticates without the framework's sessions (`docs/sessions.md`) has no
session bound to its connections, so the connection's id is the only secret
for an attach, a detach and an update: whoever holds it could add the names
their own requests are admitted to, and the page would receive those
events. Keep the id out of logs: the `X-Templstack-Attach` request header
carries it.

### A session ended from another request

A back-channel logout of an identity provider, an administrator who removes a
member and a job that expires sessions end a session without a request of its
visitor. The live connections it opened would stay until their maximum age,
11 minutes. `ui.EndSessions` ends them at once:

```go
store.Delete(ids...)   // first the application's own rows
ui.EndSessions(ids...) // then the connections
```

- An id is what `ui.StartSession` and `ui.Session` return, as stored with the
  row; not the cookie's token.
- Each page gets `["reconnect"]` and connects again, and its guards run again.
  In the other order they may still find the row, and the new connection stays.
- A guard that calls `ui.SessionGone` passes `false` for a session the
  application ended itself (`docs/ownsessions.md`, When to pass refresh).
- It deletes no cookie and no row: what refuses the visitor is the guard, which
  no longer finds the session.
- It reaches this process only. With several replicas, send the ids over the
  application's bus and call it in each, as for `ui.InvalidateFor`
  (`docs/liveshards.md`, Audiences).
- It ends the streams attached to those connections with them, no other. A
  stream read in its own answer (one without `ui.Restart`, or a restarting one
  whose connection could not open or refused it: `docs/streams.md`) goes on
  sending to the ended session for its `Duration`, 5 minutes by default,
  without end under `ui.NoLimit`. Where that matters, its function takes
  `ui.Session(cx)` at the start, looks that id up in the store between values,
  and returns when the session is gone.

It cannot reach a page signed in with a cookie of the application's own
(`docs/ownsessions.md`): the framework knows no session of its connection, and
no call from another request ends it. There, delete the row and call
`ui.InvalidateFor` for a live shard with `ui.Audience` that the page shows, with
the account as the audience: each open page of the account asks for the shard
again, and the guard refuses the ended session and can call `ui.SessionGone`.
A page without a live shard of that audience hears nothing.
The connection itself, with the names it kept, stays until it is made again, at
its maximum age at the latest: until then it still gets the server events of its
audience, so send nothing in a detail that the ended session must not see.

## Pages of this application

The runtime follows a link in place only when the fetched response carries
`X-Templstack-Page` with the build named on its own script element
(`data-templstack-build`). Why: a same-origin HTML response from another handler,
such as an uploaded file that copies a page's head, must never be bound as a
page of the application. Your job: never set `X-Templstack-Page` on a response of
your own. [`ui/build.go`, `ui/render.go`, `browser/navigatePage.js`,
`browser/ownScript.js`] A page keeps its layouts across a navigation without
comparing what their live shards and live state show only when it names
its visitor (the framework's session or `ui.SnapshotVisitor`), so another
visitor's page replaces the body: a page that names none compares every
byte (`docs/layouts.md`, The rule). [`ui/snapshot.go` `namesVisitor`,
`browser/region.js` `refreshKept`]

## Page data requests

A `POST` to a page's URL with `X-Templstack-Data: 1` (`docs/pageviews.md`)
is off by default: until `ui.ServerNavigation(false)` the header is ignored
and the `POST` is answered as without it, but for an `ssr=false` page,
whose data request is always served. Middleware wrapped around
`Handler()` sees it at the page's URL, never in the endpoint's form: one that
decides by path must treat it as `/_templstack/resource/` before turning it
on (`docs/pageviews.md`). The runtime sends it to render a navigation, and
at the first load of an `ssr=false` page. It is a batch of
resource endpoint calls, `[[NAME, ARGS],...]` (1 to 32), answered only by a
route tree's page with a view (404 `no-store` otherwise; the page function
never runs). Before the page's middleware it passes the checks of a
resource request (403 without `X-Templstack-Request: 1`, cross-site or
cross-origin; 412 another build; 415 not JSON) and its body is bounded at
1 MiB; behind it, 413 for a longer body,
400 for an empty body, a read twice, bad arguments or a resource the page
may not read (unknown, of another tree, behind middleware the page's chain
does not start with: one answer for all three). Then each resource named
passes its own middleware once, run against the request its endpoint would
get (`POST /_templstack/resource/NAME`: no path values, no query, the
visitor's cookies and headers as they arrived, the context without what the
page's middleware stored), and runs with that request: a middleware that
decides by a path value, exempts the page's path or passes on a mark of its
run for the page gives the data request nothing it refuses the endpoint, a
value an admin section's middleware stores reaches no resource, and a
refusal answers the whole
request. Your job: the arguments are the visitor's, as at the endpoint;
authorise them in the resource. A flash waiting in its cookie is answered
204. There is no rate limit of its own, and a request naming N resources
runs their middleware N times: a limiter there should count it as N calls.
[`ui/pagedata.go`,
`ui/uitest/pagedata_test.go` `TestPageDataNeverMoreThanTheEndpoint`,
`ui/pagedata_test.go` `TestPageDataNeverThePageChainsState`]

## Messages and storage events

`on.Window(on.Message(h))` runs for every `postMessage` sent to the window, from
any origin, including another site that embeds your page or opened it. The
runtime does not check the sender, and the `Event` a handler receives has no
way to: it gives `Value()`, `Checked()`, `Key()`, `Detail()` and `PreventDefault()`, and
for a handler on the window the first two are empty and false. The handler cannot read the
origin, the source or the data of the message. The same holds for
`on.Window(on.Storage(h))`: it cannot tell what changed or who changed it.
Your job: such a handler must never grant anything or trust the message. Use
it only as a signal to do something harmless, such as setting a signal to
refresh a shard, and have the server decide what is allowed.
[`rx/event.go`, `browser/handlers.js`: `eventView`, `docs/handlers.md`]

## URL state

A value of `Query` (`docs/urlstate.md`) is visitor input reflected from the
address: anyone can craft a link that sets it. The rules of any signal apply
where it is shown (text is escaped, attributes and URLs are checked as for
every binding); the server reads at most 1024 bytes and only the type's text
form, anything else gives the initial value. Never use it for authorization:
check on the server whatever a procedure or a shard does with it.

A link in user content on the page (`?id=other`) moves the address to another
URL state without a fetch, while what the server rendered for the first value
stays on screen beside the new value. Render what depends on URL state through
shards (which take the signal and check access on the server for each value)
or bindings, never as structure the server rendered once.

## Path parameters

Path parameters of type `string` and `[]string` never hold `/`, `\` or NUL, nor
equal `.` or `..`, so a value cannot be used as a path, and are always valid
UTF-8 (`/docs/%FF` names no page: 404). Typed parameters get
the decoded value as it is (`.` and `..` excepted): their `UnmarshalText` must
refuse what it cannot take. A literal path has one spelling: the handler
redirects escapes of unreserved characters and lower-case escapes first. A
value may arrive with a reserved character raw or escaped (`a$b`, `a%24b`),
which RFC 3986 tells apart, decoded the same; an encoded slash never splits a
segment (`docs/routing.md`, Requests).
[`internal/routes/emit.go`]

A typed link panics on a value its page refuses, so a stored path value a user
chose (a slug `docs`, `_templstack`, `..`) would make every page that links to
it fail: check such values with the link's `OK` companion when they are stored
(`docs/typedlinks.md`). [`internal/routes/emit_links.go`]

## Redirect destinations

A redirect (`ui.Redirect`, `ui.Moved`, `cx.Redirect`, `docs/serveranswers.md`) goes
only to a destination of one rule, the same on the server and in the browser
and pinned by `browser/testdata/redirects.json`
[`internal/render/redirect.go`, `ui/redirect.go`, `browser/navigateRules.js`]:

- a path that starts with exactly one `/`, query and fragment kept as written;
- an absolute URL, `https://` or `http://` in lower case, a host and an
  optional port up to 65535, of an origin the program admitted with
  `ui.AllowRedirect("https://pay.example")` (`http://localhost:3000` for
  development). An origin compares as written, without regard to case:
  `https://pay.example` does not admit `https://pay.example:443`.
  `ui.TrustOrigin` admits no destination.

`ui.AllowRedirect(origin string) error` returns an error for anything that is
not such an origin and then admits nothing, so every redirect there would
answer 500: check it where the program starts.

```go
if err := ui.AllowRedirect("https://pay.example"); err != nil {
	log.Fatal(err)
}
```

Refused: the empty text, more than 4096 bytes as written (a longer `Location`
is a header browsers or proxies may refuse, which a guard that adds the request
URI as `?next=` reaches with a long request), a `//` start (another host), a
backslash, a space, a control character or any character outside printable
ASCII (percent-encode it), user information, a relative form (`login`, `?q`),
another scheme (`javascript:`). A refused destination answers 500 and the log names it, with
no `Location`: a silent fallback would hide the bug and send a visitor where
they did not expect. One refused for its length alone answers 414, not logged
and not reported: the framework cannot tell a destination the application wrote
from one it built from the request, and only the latter, as long as the
visitor made it, reaches the limit in practice; any visitor could otherwise
fill the log and fire the error hook at will. A destination built from the
request is checked with `ui.LocalPath` first, and what does not fit is left
out: `signInLink` in `examples/sessions/procs.go` drops `next` (`docs/sessions.md`). Why: a redirect to a value from the visitor (`?next=`) is
the classic open redirect. Your job: test such a value with
`ui.LocalPath(next)` before you redirect to it, and fall back to a path of your
own (`examples/sessions/procs.go`). An endpoint that redirects with
`http.Redirect` applies the same test itself.

In the browser the runtime checks the form again before it navigates, so a
forged header cannot send the page elsewhere; it never sees the admitted
origins and trusts an absolute URL in a header only because the server checked
it. A page fetch's redirect counts only with the page's own
`X-Templstack-Page`; the answers of the call and shard endpoints, reached with
`X-Templstack-Request`, need no build header. `ui.Go` and `ui.Replace` take an
absolute URL only as a constant of the source, which the generator checks; a
value computed in the browser must be a path.

A guard in a layout (`examples/statuses/staff/layout.templ`) runs when the
layout renders, after the page function of a Go page ran: do the check in the
page function too, or keep its work lazy.

## Refused names, unknown names and pages

A refused name and an unknown name answer alike. A guard that answers
`ui.ErrorPage(w, r, http.StatusNotFound)` (or `http.NotFound`) for a
procedure, resource, shard, stream, form or upload hook of its directory, a
procedure, shard, stream or form that fails with `cx.Fail(404)` or
`@ui.Fail(404)` at its endpoint (not a resource, whose request answers 200
with `[404]` for that set, which only a visitor its guard let through sees),
and a page data request or form post refused on a path that names no page,
get the status, body (`404 page not found`) and headers (`Content-Type`,
`X-Content-Type-Options`, `Cache-Control: no-store`) of a name nothing
declares: every plain 404 is `http.NotFound`'s [`ui/fail.go`,
`ui/notfoundalike_test.go`: `TestRefusedNameAnswersAsUnknown`]. So does a
submission or an upload hook of a form declared with `ui.Action` at a path
other than its action's, before any middleware and the form's function
[`ui/formaction_test.go`: `TestActionOneAddress`, `TestActionUploadHooks`],
so it reaches its function at one address alone. So do a code
module (`runtime-HASH/code-ID.js`) and a page's view module (`view-X.js`)
whose guard answers `ui.ErrorPage(w, r, 404)`, and a name no module has, for
every method: a `GET` or `HEAD`, also with `If-None-Match` or
`Accept-Encoding: gzip` (the refusal has no `ETag`, `Vary` or
`Content-Encoding`), in production and in development mode; any other
method gets that 404 before the lookup and the chain, also for a module the
guard would let through: a code module's ID is the start of the SHA-256 of its
directory's import path, which anyone who guesses the path computes, so the
name is no secret and its 404 must tell nothing. What the guard answers
itself there, a bare `http.NotFound` or a redirect to its sign-in page, gets
`Cache-Control: no-store` too unless the chain set a `Cache-Control`: the
address ends in `.js`, which a shared cache may keep by its name alone, and
it would answer the visitors the guard lets through with another's refusal
[`ui/modulerefusalcache_test.go`: `TestModuleRefusalOfTheChainIsNeverStored`,
`ui/notfoundcode_test.go`: `TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown`].
The one name whose 404 differs is the
runtime's build probe, `code-000000000000000000000000.js`, which no module
has: to every method it adds the server's build in `X-Templstack-Page`, which every page
already carries (`data-templstack-build`), so it tells nothing of the tree [`ui/notfoundbuild_test.go`:
`TestAlikePairsCarryTheBuildHeaderAlike`, `TestOnlyTheBuildProbeNamesTheBuild`,
`TestBuildProbeAnswersEveryMethodAlike`;
`ui/notfoundcode_test.go`]. That covers
the framework's bytes only. What the application adds is its own: the time its
chain takes, and any header a middleware before the guard sets (a session's
`Set-Cookie`, a `Vary`), which an unknown name, served by no chain, never gets;
a guard that must hide a name answers before such middleware or keeps it
quiet. `Cache-Control` tells nothing: it is `no-store` on every 404 the
framework writes, whatever a middleware set. On a guard's own `http.NotFound`
it does: a root middleware that upgrades it to `private, no-store` for a
signed-in visitor on every answer upgrades that 404 too, while an unknown name
keeps `no-store`; leave a plain 404's headers as they were written (check the
status in the wrapper, or set such headers only on the application's own
answers; `docs/middleware.md`). A guard's own `http.NotFound` on a page's `GET` lacks the
`Cache-Control` of the framework's 404: answer
`ui.ErrorPage`.

An application's own not-found written outside the tree (an outer middleware
or handler wrapped around `Handler()`) can never equal a refusal written
inside it: the root middleware's cookie writes, the development-mode host
refusal, the canonical-spelling redirects and the 405 answers all happen
inside and differ. Hide a name inside the tree: a guard that answers
`ui.ErrorPage`.

A guarded page answers as a path that names no page: under a directory whose
guard answers `ui.ErrorPage(w, r, 404)`, a page's address and one that names
no page get the same status, body and headers for every kind of request, well
formed or not [`ui/uitest/pagesalike_test.go`: `TestGuardedPageAnswersAsNoPage`].
A document load's error answer follows `Accept`: the error page for one that
names HTML, the plain answer for any other and for none, both `no-store` with
`Vary: Accept`; a request shaped as a view navigation gets the page too, and
every other request (a `POST` not so shaped, any other method) the plain
answer whatever its `Accept` names (`docs/errorpage.md`)
[`ui/erroraccept_test.go`: `TestOtherMethodsGetThePlainAnswer`]. One function decides it for a guarded
page, a guarded handler, a page that fails with 404 and a path that names no
page, so they stay alike under every `Accept`, as a refused code module and
an unknown name do [`ui/erroraccept_test.go`: `TestErrorAnswerFollowsAccept`,
`TestCodeModuleAnswersAlikeUnderAccept`].
A guard that refuses otherwise, with a redirect to its sign-in page or a 401,
answers both alike too: what it writes before `next` does not depend on
whether the address names a page, a view navigation's redirect answer
included, which carries `X-Templstack-Page` (an answer of this build, not
"a page exists") at both so the runtime follows it in place. A group's page
beside paths no guard covers answers as them only under a guard that answers
404.
The checks of a `POST` that read no application code run before any
middleware at both, the 307 to another spelling before it for every path; the
308 to a page's other form and the 405 of a method the address does not take
come behind the chain, as a path's 404. `pages.js` still lists every page.
Those answers come behind the page's own chain, a group's or a parameter
directory's too, with the page's pattern and path values; an endpoint's 405
behind the endpoint's; a path that names no page answers
as a guard's `ui.ErrorPage(w, r, 404)` does, also beside a group's page. A
handler's path value that does not decode (an `int` that does not parse; a
`string`, `*string` or `[]string` segment that is empty, `.`, `..`, malformed,
holds `/`, `\` or NUL, or is not valid UTF-8; for a typed parameter only `.`, `..`
and what its `UnmarshalText` refuses, which sees every other value) answers
exactly as a path that names nothing under the same directory, written behind
the chain that already ran, for every method and `Accept`; so does a segment
exactly `%2F` under a catch-all, which names nothing
[`internal/routes/handlertest/badvalue_test.go`:
`TestBadHandlerValueAnswersAsUnknown`, `TestEscapedSlashSegmentNamesNothing`].
A handler that lists its methods answers another method with 405, `Allow`
and `no-store` whatever the path value, a bad one included, where a path
that names nothing answers 404, so its pattern is visible; a catch-all
handler without a method list takes every method and hides it
[`TestMethodNotAllowedIsNotStored`]. A cross-site request with an unsafe
method is refused with 403 at a path that names nothing, while a handler
marked open, or a protected one for an origin `ui.TrustOrigin` admits,
is reached (`TestTrustedOriginReachesOnlyEndpoints`, below). A
middleware so sees every method and both slash forms of a page's address,
with a body bounded at 1 MiB (`docs/middleware.md`, what a directory's
middleware sees).

A cross-site request with an unsafe method reaches no application code. A
`POST`, `PUT`, `DELETE`, `PATCH` or other method but `GET`, `HEAD` and
`OPTIONS` that `http.CrossOriginProtection` refuses (`Sec-Fetch-Site` of
another site, or an `Origin` other than the `Host` without it, unless
`ui.TrustOrigin` admitted that origin, as behind a proxy that rewrites
`Host`; an empty `Sec-Fetch-Site`, which no browser sends, counts as none,
as the library takes it, at every address) gets its
403 before any middleware, at every address of a route tree: a page, a path
that names no page, an endpoint, the other slash form of each, another
spelling of a path (instead of its 307, also the one of `ui.Rules`); one
writer,
the same answer
[`ui/uitest/crosssite_test.go`: `TestCrossSiteReachesNoChain`]. That answer
is one at every address, a form post, an upload hook, a page data request,
the framework's own endpoints (procedure, resource, shard, stream, live
connection, live names, detach) and the files it serves (the runtime's
modules, a page's view and code modules, `pages.js`, `exprs.js`, the
service worker and its build module, a `ui.Files` set's files, a name of
none) included, with the runtime's header or without, for every unsafe
method: the refusal comes before the method's check and the name's, so a
cross-site `PUT` to a `POST`-only endpoint or to a module gets it, not the
405 (a code or view module's 404) a same-origin `PUT` gets: `403`,
`403 forbidden: cross-site request`, `Content-Type: text/plain;
charset=utf-8`, `X-Content-Type-Options: nosniff`, `Cache-Control:
no-store`, nothing else [`ui/uitest/crosssitealike_test.go`:
`TestCrossSiteRefusalIsOneAnswer`]. A same-origin request keeps its own
answer there, each error never stored: an endpoint's 405 with `Allow:
POST`, a file's 405 with `Allow: GET, HEAD`, a name of no file 404, and a
code or view module the unknown name's 404 (no `Allow`), all with
`Cache-Control: no-store` [`ui/uitest/crosssiteaddresses_test.go`:
`TestSameOriginKeepsItsAnswer`]. A redirect rule of `ui.Rules` is the
application's own and answers every request, a cross-site one included;
its destination runs its own check, so a moved open endpoint keeps taking
another site's post [`ui/uitest/crosssiteaddresses_test.go`:
`TestRulesRedirectAnswersEveryRequest`]. So a root
middleware that refreshes a session token, rotates a session or writes an
audit line never runs for a forged request, and no answer tells a page from
an endpoint from nothing. The exception is an endpoint marked `open`
(`//templstack:handler POST open`): another site's request for a method it
lists reaches its chain and its function, as before, at the address's own
spelling (another spelling is refused before the route is known). The price: a cross-site
unsafe request tells an open endpoint (its guard's answer, say 404) from
every other address under that directory (403). An endpoint opened to other
sites is known to them by its nature; keep its address out of what a guard
must hide. Likewise a protected endpoint admits an origin `ui.TrustOrigin`
names, so that origin tells it from nothing; at every other address the
trusted origin's cross-site request gets the same 403, before any
middleware, as a form post's and a procedure call's [`TestTrustedOriginReachesOnlyEndpoints`]. A handler generated before this rule keeps the same protection
without generating again: `Behind` reads the `RouteProtect` wrapper that
every generation put on exactly the endpoints not marked open, so an open
endpoint of old generated code is not broken.

A malformed request tells no name either. Every endpoint that addresses a
declaration by name (procedure, resource, shard, stream, form post, upload
hook) checks in four steps: (1) what reads no declaration, for any name,
known or not: the site and the origin (the one 403, for any unsafe method,
before the method is read), the method (405), then
`X-Templstack-Request` (403), the build (412), the body's type (415: JSON, or for a form
URL-encoded or multipart), a form's `_key` and an upload hook's `_upload`
(400); (2) the name: the one plain 404 for a name nothing declares, or one
this handler does not serve, or a form or upload hook posted at a page whose
chain does not include the chain of the form's directory, answered before any
middleware of that page runs [`ui/formplace_test.go`:
`TestFormNameBehindAnotherPage`]; (3) the declaration's chain, where a guard
refuses (`ui.ErrorPage(w, r, 404)`, a 401, a redirect), for a form the page's
chain, which includes it; then an act of another visitor's page is refused (412,
`docs/visitorcheck.md`); (4) what depends on
the declaration: a form's own body type (415: multipart for a form with a
file field, URL-encoded for another), the body's size and arguments (413,
400), an upload hook's tokens (400), the function. The body is bounded before
step 3 (1 MiB; a form's limit for a body of its own type), so a middleware that
reads it reads no more [`ui/endpointbound_test.go`]. A refused visitor never
reaches step 4, so a name
whose guard answers 404 answers every request, well formed or not, as a name
nothing declares, and a guard that answers 401 answers 401 there; only a
visitor the guard lets through learns what the declaration accepts
[`ui/namesalike_test.go`: `TestDeclaredNameAnswersBadRequestsAsUnknown`]. A
name's existence is no secret by itself; what it lets a visitor do is.

## What stays yours

The framework decides which requests reach your middleware; what it does
with them is yours. Every same-origin request, any method, at every address
of the tree (a page, an endpoint, a path that names no page), and every
`GET`, `HEAD` or `OPTIONS` from anywhere reach every root middleware; a
cross-site request with another method reaches none, but at an endpoint that
admits it: an `open` one, or a protected one for an origin `ui.TrustOrigin`
names [`ui/uitest/crosssite_test.go`]. So a root middleware with a side
effect (refreshing tokens, rotating a session, writing an audit line) must
itself be safe for any request that reaches it, and one that adds a header
to some requests must decide by what the request is, not by what it is not:
`docs/middlewareruns.md`.

## Failing with a status

`ui.Fail(status)` and `cx.Fail(status)` (`docs/serveranswers.md`) send the status
and nothing the application wrote: a page gets its error page, which renders
only from the status and the request, or the plain status text (`Forbidden`);
a procedure call and a shard request get the plain answer of the status: its
text alone (`Forbidden`, or the number, for a status Go has no text for), and
for a 404 `404 page not found`, the answer of a name nothing declares, with
`Cache-Control: no-store`. There is no message argument on purpose: text next
to a failure is where server details leak (a database error, why a check
refused, who else is on a list), and every caller of a procedure reads it. A
message meant for the visitor is a result: return it, and decide what it says
as for any result. A chosen status is not logged. [`ui/fail.go`, `ui/cx.go`, `ui/call.go`;
`ui/fail_test.go`: `TestFailPlainAnswer`, `TestFailNotLogged`;
`ui/failcall_test.go`: `TestProcedureFail`, `TestShardFail`]

A guard that fails in a layout sends nothing of the page: the render stops,
and the error page renders with the status, falling back up the tree. When the
guarded layout is around the nearest error page too, that error page fails
the same way and the next one up renders, outside the guard
(`examples/statuses/staff/layout.templ`;
`internal/routes/handlertest/statuses_test.go`: `TestChosenStatuses`). As with
any guard in a layout, it does not cover the procedures and shards of the
page: check the visitor in them too. That example decides by `?as=`, a value
the visitor writes: it demonstrates `ui.Fail` and the error pages, not access
control. For access control use middleware, as `examples/middleware` does.

## Path rules

`ui.Rules` (`docs/rules.md`) builds redirects from path wildcards. A
hand-written wrapper is the easy open redirect: `r.PathValue` is decoded, so
`"/" + rest` for `GET /old/%2Fevil.example` is `//evil.example`, another host,
and `"/new/" + rest` turns `%3F` into a query. The rules escape each segment of
a wildcard's value, apply no redirect rule to a path that holds `%2F`, `%5C`,
`%00` or a `.` or `..` segment, check every destination with sample values when `ui.Rules` is
called and again on every answer (a refusal is a 500, logged; an address the
visitor made longer than 4096 bytes is a 414, not logged), and keep the
framework's paths and its redirect to the canonical spelling first
[`ui/rules.go`]. After that redirect a literal path has one spelling; a check of the
application's own that runs before the tree (an allowlist by
`r.URL.EscapedPath()`, a method rule for `/login`) must compare the canonical
spelling or ask the tree's `Serves`, or `/%6Cogin` passes it. Header rules
apply to those paths too, matched on segments, so `/docs/a%2Fb` (one segment
`a/b` below `/docs/`) gets the headers of `/docs/`.

The rules run before the request record and before every directory's
middleware: a redirect rule answers a guarded path without the guard running,
so never point a rule at a path whose answer should depend on the visitor; a
header rule's header lands on the guard's own answer too, and on a failure's; and a rule's answer
never carries a session's cookies.

A header rule may not set `Cache-Control`: pages carry `private, no-cache`
unless one is set before them, and a rule's `public` would let a shared cache
give one render, with its marker token, to every visitor (The marker token). For
the same reason it may not set the cache fields a CDN obeys in place of
`Cache-Control`: `CDN-Cache-Control` and every other name ending in
`-Cache-Control` (RFC 9213's targeted fields, such as
`Cloudflare-CDN-Cache-Control`), `Surrogate-Control` and `Edge-Control`. It
may not set what describes one answer (`Content-Type`, `Content-Length`,
`Content-Encoding`, `Content-Range`, `Content-Location`, `Location`, `Vary`,
`ETag`, `Last-Modified`, `Accept-Ranges`, `Allow`), `Set-Cookie`, the
framework's `X-Templstack-` headers or hop-by-hop headers, nor a value with CR,
LF or NUL.

## Error reports

The error hook (`ui.OnError`, `docs/serveranswers.md`) receives what the log has:
the error and the panic value as written, a refused redirect destination
(which may hold a visitor's `?next=` text), and a stack of functions and
file:line without argument values. The same rule holds as for the log: keep
secrets out of panic messages and errors. Nothing of it reaches the browser,
and a refused request (any visitor can send one) is never reported.
[`ui/failure.go`; `ui/failureendpoint_test.go`: `TestProcedureFailuresTold`]

## Development mode

`templstack dev` starts the application with `TEMPLSTACK_DEV=1`. Then the
application serves an event stream, `/_templstack/dev/events`, that names the
running build, and the script element carries `data-templstack-dev`. The stream
answers 403 to a request the browser marks cross-site and to one whose `Origin`
names another host and port than `Host`, and, without `TEMPLSTACK_DEV`, 404. In
development mode, the generated route handler answers 403 for every path
(endpoints and the browser files included), and so do `ui.Assets()` and
`ui.Page` mounted on their own, for a `Host` (port ignored) that is not an IP
address, `localhost`, a name ending in `.localhost` or a name in
`TEMPLSTACK_DEV_HOSTS`: a page of another site under a rebound name reads
neither an endpoint's answer nor `exprs.js`. The service worker file and its
build id (`serviceWorker.js`, `serviceWorkerBuild.js`) are refused the same way
(`ui/serviceworker.go`). A handler mounted beside the
generated one is the application's to check. Never set
`TEMPLSTACK_DEV` in production: it opens the stream. [`ui/dev.go`,
`docs/dev.md`]
