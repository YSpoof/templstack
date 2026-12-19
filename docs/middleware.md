# Middleware

What runs before everything a directory serves, what it covers and in what
order, with the route tree `golden/middleware` of
`internal/routes/testdata/golden`; routing in general is in `docs/routing.md`.

A function marked `//templstack:middleware` is the middleware
of its directory: it runs before everything served for that directory and the
directories below it. Its form is the standard one, so any Go middleware fits:

```go
// admin/auth.go
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Admin") == "" {
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

That tree decides by a header any visitor can send, to stay small: it shows
the order, not a guard. A real one reads the session (`docs/sessions.md`,
"Guards belong in middleware").

A middleware that redirects writes a plain `http.Redirect(w, r, url,
http.StatusSeeOther)`, as above, also for a navigation in place, a
procedure call, a shard or resource request or a form submission of the runtime: the
framework turns the 3xx into the answer the runtime follows (a destination
that is neither a local path nor an origin `ui.AllowRedirect` admitted is
refused with a 500, logged), so nothing is written by hand.

The directive takes no word, or the word `publiccode` for a middleware that
guards no browser code (Code behind middleware), and sits directly above the
function. A
directory holds at most one, exported below the root; compose two in Go,
`return session(requireAdmin(next))`. The middleware of a request is that of
the root down to the directory that serves it, outermost first: with
`logRequests` at the root, `GET /admin/users` runs `logRequests`, then
`RequireAdmin`, then the page. `admin/users`, without its own, has the chain of
`admin`.

It covers, for its directory and those below:

- pages, with their layouts and their error page, in one request: a page that
  fails renders its error page behind the same middleware, once. A page marked
  `root` or `bare` leaves out layouts, never middleware (`admin/print.go`).
  Path parameters are converted inside the chain, so the middleware runs
  before a 404 for a value that does not parse.
- endpoints. The cross-origin protection runs before the middleware: a
  forged cross-site `POST /admin/export` gets 403 and the middleware does not
  run. Only an endpoint marked `open` takes another site's request to its
  chain.
- a path that names no page, as the error page picks it: the directory,
  not a group, whose URL starts the path, a literal segment winning over a
  parameter beside it, then the deeper one (The error page, in Routing; the
  middleware and the error page of a path are always one directory's).
  `/admin/nothing` runs
  `RequireAdmin`, so it asks for sign-in instead of telling which pages exist.
- a group's pages and endpoints: `staff`, a group with `StaffOnly`, guards
  `/dashboard`. An unknown path never selects a group's own level.

Not covered: the redirect to the canonical path, the browser files under
`/_templstack/` other than a directory's code module (Code behind middleware),
`OPTIONS *`, the checks of a form submission, upload hook or page data
request that need no application code (400, 403, 404, 412, 415 for a body
neither URL-encoded nor multipart), and the cross-origin 403 of a request
with an unsafe method from another site, at every address but an `open`
endpoint (`TestCrossSiteReachesNoChain`): they run before it, alike at a
page's address, at an endpoint's and at a path that names no page, so they
tell none from another. Behind the page's own chain, as a path that names no page
gets its 404: the 308 of a page's other form, the 405 for a method a page's
address does not take, a `POST` without `_form` included; behind an
endpoint's, its 405 (`TestGuardedPageAnswersAsNoPage`).

What a directory's middleware sees (`TestGuardedPageForAVisitor`,
`handlertest` `TestMiddlewareHandler`):

| Request | `r.Method` | `r.Pattern`, path values | Body | Answer after the chain |
| --- | --- | --- | --- | --- |
| `GET`, `HEAD` of a page | as sent | the page's (`GET /posts/{id}`, `id`) | at most 1 MiB | the page |
| `POST` with `_form`, page data request | `POST` | the page's `POST` pattern | the form's limit, else `FormBodyBytes`; 1 MiB | the form, the data |
| any other method at a page (`PUT`, `DELETE`, `PATCH`, `OPTIONS`, `TRACE`, one of its own), `POST` without `_form` | as sent | the page's `GET` pattern (`POST` for a `POST`) and its values | at most 1 MiB | 405 with `Allow` |
| the other slash form of a page | as sent | the page's pattern, its values | at most 1 MiB, or as above | 308 |
| an endpoint | as sent | the endpoint's | its own, unbounded | the endpoint, or 405 |
| a path that names no page | as sent | none (`""`) | at most 1 MiB | 404 |
| any address, a `POST` with `_form` or `_upload`, or `X-Templstack-Data` | `POST` | the address's | as a form post's, a data request's | refused before the chain as one is, else as above |

A route tree reserves `_form`, `_upload` and `X-Templstack-Data` on all its
addresses, endpoints with or without middleware and `open` ones included: a
request that carries one is checked as a form post, upload hook or page data
request before any chain. For a wrong method the middleware sees the method
as sent and the `r.Pattern` of the route the address names (method `GET`
with pattern `POST /admin/export`): never infer the method from the pattern.
The cross-origin check runs before the chain, on the request as it arrived:
a middleware never sees an unsafe request of another site, but at an `open`
endpoint, or a protected one for an origin `ui.TrustOrigin` names.

`r.URL.Path` is the address as sent, with or without the final slash. A
guard is directory middleware: it runs for every address of its directory and
needs no match on the path; one that matches `r.URL.Path` by prefix anyway
must match the directory with and without its final slash. A directory's
middleware runs before the form's own checks, so
it may see a body the form will refuse; it is bounded at `FormBodyBytes`; a
middleware that parses the body handles its error as for any request. A form
submission's function runs behind the page's chain. For logging,
compression or headers of the whole site, wrap the handler instead:
`Handler: logging(Handler())` in the `http.Server` (`docs/deploying.md`).

A value the middleware puts in the request's context with
`context.WithValue` reaches the page, its layouts, its error page and every
component, through `ctx` and `ui.Request(ctx)`.

The framework answers `Cache-Control: private, no-store` by itself only when
the request read the session (`ui.Session`, `ui.StartSession`,
`ui.EndSession`, a flash). A middleware that decides by its own cookie or
header sets the header itself before it calls `next`:
`w.Header().Set("Cache-Control", "private, no-store")`. The framework keeps
it.
A page whose request read the session is answered `private, no-store` whatever
the middleware set.

A middleware of a directory with a path parameter (`shares/{token}`) also
guards the procedures, shards, streams, resources and forms its package
declares. A form posts to the page's URL and has the path value; a procedure
call, a shard rendered again, a stream and a resource request, each read of
a page data request included, are requests to `/_templstack/...`, where
`r.PathValue("token")` is empty, so a middleware that checks it refuses every
one. Declare those in a package whose middleware does not read the path value,
or pass the token as an argument and check it in the function.

A page's middleware also runs for its page data request (`docs/pageviews.md`),
off by default (`ui.ServerNavigation(false)` turns it on): a `POST` to the
page's URL with `X-Templstack-Data: 1` and `Content-Type: application/json`
(`r.Method == http.MethodPost && r.Header.Get("X-Templstack-Data") == "1"`).
It is read-only by contract: it
runs only resources, which may not write (`docs/resources.md`), never a form
or the page. An application's own CSRF-token or method filter keyed on `POST`
refuses it unless it lets this form through, which is safe: before any
middleware it passed the checks of a resource request (`checkPost`: 403
without `X-Templstack-Request: 1`, which a cross-site form cannot send, for
`Sec-Fetch-Site` of another site, or an `Origin` that `http.CrossOriginProtection`
refuses; 412 another build; 415 not JSON). Each resource then runs behind
its own middleware against the request its endpoint would get, built from
the request as it arrived: nothing a page's middleware put in the context or
the header reaches it. Middleware wrapped around `Handler()` instead sees it
once, at the page's URL: one that decides by path must apply to it the rule
it applies to `/_templstack/resource/` (`docs/pageviews.md`).

A resource's middleware may refuse or redirect before calling `next`: that
answer is the whole request's, at the endpoint, in a page data request and in
a view navigation. Once the read behind it answered, what it writes to the
status or the body after `next` returned is dropped and logged once (`WARN`
"the middleware of DIR wrote after the resource NAME had answered: dropped"),
on every path, a read that rides in a mutation's answer included. Header lines
it adds, before or after `next`, go out with the answer (after `next` only in a
batch: the endpoint sent its header with the items). A cookie added inside a
wrapper's `WriteHeader` or `Write` hook is sent at the endpoint, which writes
the items through that wrapper, and not in a batch, which writes them after
every chain returned: set cookies from the page's middleware or a procedure,
never from a read's chain.

The handler registers a chain for every directory with Go files at or below
one with middleware, with its package's import path (`main` for a root
package `main`), and imports each such package, blank when it holds no marked
function (`admin/jobs`). The procedures, streams, shards, resources and forms
created by that package's code are served behind its chain (`docs/server.md`,
`docs/shards.md`, `docs/resources.md`, `docs/forms.md`). A
package with a marked function may not import the root package, like any
route package. The handler
imports only packages the root can import: a package `main`, one below an
`internal` directory, one whose every file has a build constraint, and one
with no marked function that imports the root (directly or through others)
are registered by their import path alone, and their code is behind the
chain once whatever imports them runs it. The generator sees only the files
the generating machine's build includes and the directories its walk enters,
so a package whose only file is for another system or behind a build tag
(`//go:build enterprise`), one in `testdata`, `vendor`, `node_modules` or a
directory whose name starts with `_` or `.`, and one of a nested module get no
chain of their own. At run time, such a package takes the chain of the nearest
registered package above it by path segments: `admin/audit` is behind
`admin`'s, `administrators` beside `admin` is not. The generated code, for
`golden/middleware`:

```go
templstackPage(templstackMux, "GET /admin", templstackui.Behind(templstackM_admin, templstackui.Route(...)))
templstackMux.Handle("POST /admin/export", templstackui.Behind(templstackM_admin, templstackui.RouteProtect(http.HandlerFunc(...))))
...
var templstackM = templstackui.Chain(nil, ".../golden/middleware", logRequests)
var templstackM_admin = templstackui.Chain(templstackM, ".../golden/middleware/admin", templstackr_admin.RequireAdmin)
var templstackM_admin__users = templstackui.Chain(templstackM_admin, ".../golden/middleware/admin/users")
...

// templstackMissing serves a path that names no page, behind the middleware
// of the deepest directory, not a group, whose URL starts the path.
func templstackMissing(templstackR *http.Request) http.Handler {
	templstackH := templstackui.RouteNotFound(templstackNotFound)
	templstackS := templstackSegments(templstackR)
	switch {
	...
	case len(templstackS) >= 1 && templstackS[0] == "admin":
		return templstackui.Behind(templstackM_admin, templstackH)
	...
	}
	return templstackui.Behind(templstackM, templstackH)
}
```

A tree without the directive generates the same file as before. Errors
(`testdata/errors/middleware`): `middleware Endpoint must be func(next
http.Handler) http.Handler`; `//templstack:middleware takes no word or the
word publiccode: ...` for any other word; `a second middleware in this
directory, which already has middleware RequireAdmin at admin/a.go:6: a
directory holds at most one middleware; compose two in Go, as return
First(Second(next))`; `middleware Unguard is marked publiccode below
middleware logRequests at app.go:8, which guards the code of every package
below it: ...` (`testdata/errors/publiccode` too); a method, type parameters,
an unexported name below the root and a detached directive as for the other
directives.

At start-up, `gen.Chain` panics when one program registers a package twice with
other middleware: `ui: package P is registered twice with other middleware: two
route trees cannot share a package`. The chain of a package decides which
middleware guards the procedures and shards its code creates, so a package has
one. It takes two chains for one import path in one program: two generated
handlers that both list the package (a generated file left stale after a
directory below it became the root of another tree), or a hand-written
`gen.Chain` call. Generate every tree again, keep each package in one tree, and
leave `gen.Chain` to the generated handler. The same package registered again
with the same middleware is the same chain, not an error. Every package below a
middleware that the generator sees is registered, also one the handler does not
import (a package `main`, one below an `internal` directory, one whose files
all have a build constraint the generating machine satisfies, one that imports
the root); every other package below it takes the chain of the nearest
registered package above it at run time.

Attribution reads the package of each function on the creating stack by the
name the runtime reports, so the handler of every tree, with middleware or
without, proves it works at start: registering its tree (`gen.Tree`) panics
with `ui: the route handler of P runs as package "X": this build rewrites
function names (an obfuscator?)` unless `ui`'s own functions and the root
package's carry their import paths (the root's: `main` for a package `main`).
Such a build would otherwise serve every guarded procedure, shard and form
without its middleware, or in no tree, silently
(`TestAttributionProvenForEveryTree`). The proof covers `ui` and the root
package; an obfuscator told to rewrite only some packages below the root is not
detected: do not rewrite names. A test binary names a root package `main` by
its import path; the chain registered as `main` covers it there too, so a test
of the root package exercises its guards.

### What a guard answers a navigation in place

A page's chain runs for a document load (`GET`), for a navigation in place
(`GET` with `X-Templstack-Navigate: 1`) and, with `ui.ServerNavigation(false)`,
for a view navigation (a `POST` to the page's URL, `ui.IsViewNavigation(r)`,
`docs/pageviews.md`). The runtime shows an answer in place only when it is a
page of its build: `X-Templstack-Page`, which only the framework's render and
its redirect answer carry. What the visitor gets for what a guard writes:

| The guard writes | Document load | Navigation in place | View navigation |
| --- | --- | --- | --- |
| `ui.ErrorPage(w, r, http.StatusNotFound)` (where no page is read: the answer of a name nothing declares, byte for byte and header for header) | the error page, 404 | the error page in place, 404 | the error page in place, 404, no read run |
| `http.NotFound`, `http.Error(w, …, 401/403/404)` | the plain text | not a page: the runtime loads the document, one more request, and shows the plain text | refused: the runtime turns that page's view off for this document, sends the `GET` navigation, then loads the document: two more requests |
| `http.Redirect` | the browser follows it | the redirect answer (204, `X-Templstack-Redirect`, `X-Templstack-Page`), followed in place, at a page and at a path that names no page alike | the same |
| a value in the context that a layout answers with `@ui.Fail(404)` | the error page, 404 | the error page in place, 404 | the page's answer: the error page in place, 404 |

The framework writes a refused name's 404 as an unknown name's, byte for
byte; a header the application's own middleware changes on every answer
undoes that. A root middleware that upgrades `Cache-Control` to
`private, no-store` for a signed-in visitor also upgrades it on the 404 an
inner guard answers for a name or page it refuses that visitor, while an
unknown name, which no chain serves, keeps the framework's `no-store`: that
visitor tells the two apart. Leave a plain 404's headers as the framework
wrote them: check the status in the wrapper before changing a header, or set
such headers only on answers the application itself produces.

For "not found for this visitor", or any refusal the site's error page should
show, answer with `ui.ErrorPage(w, r, status)` instead of calling `next`: the
site's error page, in place on every kind of navigation.

```go
//templstack:middleware
func RequireMember(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ui.Session(r.Context()) == "" {
			ui.ErrorPage(w, r, http.StatusNotFound)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

It answers as a page of the guard's directory that fails with the status
(`@ui.Fail`, `docs/server.md`, Failing with a status): the error page of that
directory, or of the nearest directory above it that has one, inside the
layouts above it. A directory below the guard's is never shown, neither its
error page nor its layout, as its middleware has not run: a root guard that
refuses `/admin/users` shows the root's error page in the root's layout, not
the admin layout (`TestErrorPageOfTheGuard`, `golden/realerrorpage`, with a
group and a directory without middleware). The status is from 400 to 599 (any
other panics); it is the guard's choice, not logged and not told to the error
hook, a 5xx neither; cookies the guard set before the call go out with it. A
view navigation gets the page, as its `GET` navigation would, without running
its reads, and the runtime shows it in place and keeps the route's view: only
an answer that is no page turns the view off (`navigate.viewErrorPage.test.mjs`).
A request that reads no page gets the plain status, as `http.Error` writes it,
with `Cache-Control: no-store` unless a middleware set one: a page data request
without navigation, a form submission, and every request of a procedure,
resource, shard or stream's chain. A 404 there is what a name nothing declares
gets, `http.NotFound`'s `404 page not found`, so a refused procedure, resource,
shard, stream, form or upload hook answers as an unknown one
(`docs/securityanswers.md`, Refused names, unknown names and pages;
`TestRefusedNameAnswersAsUnknown`). Called by a handler behind
no chain inside the tree's `Handler()`, it renders the root's error page; with
a request the framework does not serve (a middleware wrapped around
`Handler()`, a request a unit test builds with `httptest.NewRequest`), it
answers the plain status, so a guard needs no other branch for such a test;
the first such call of the process logs at WARN that the request is not
served by a route tree's Handler, the mistake of a middleware wrapped outside
it. A handler generated before `ui.ErrorPage` existed gives its chains no
error pages: the answer is the plain status and the first call logs, at WARN,
that the tree is to be generated again (`templstack generate`).

The indirect form still works: hand a value on in the context and let a layout
of the guarded directory read it and render `@ui.Fail(http.StatusNotFound)`:
the nearest error page that renders answers, the one of a directory above that
layout when the layout also wraps its own directory's error page, as on every
path, and the runtime shows it in place. Call `ui.AnswerWithPage(r.Context())`
too, so that a view navigation renders that page at once instead of first
running its reads (`TestErrorPageIndirectForm`). A plain `http.NotFound` is
correct too, but costs a request or two and a page's view.

### Code behind middleware

The code a page runs in the browser (event handlers, reactive expressions and
attributes, effects, derived values, the package functions they call and every
constant they read) is served by middleware too. The code of the packages at or
below a directory with middleware is not in the public `exprs.js`, unless
that middleware is marked `publiccode` (below): the
innermost such directory above a package (`admin` for `admin/users`) groups it,
and each group's code is one module,
`/_templstack/runtime-HASH/code-ID.js`, ID the first 24 hexadecimal digits of
the SHA-256 of the directory's import path (`main` for a root package `main`).
A program without route trees has no modules: all its code is in `exprs.js`,
public, whatever chains it builds by hand. The handler serves a module only
through the directory's whole chain, from the
root's middleware to its own: a visitor the middleware refuses gets its answer
(a redirect, a 403, a page), as written, never the code. `exprs.js` keeps the
code of the packages with no middleware above them, those outside the tree
included. The module is sent with `Cache-Control: private, no-cache` and an
ETag, never listed by the framework's service worker, and the build value
covers it. `private` keeps it out of shared caches and `no-cache` makes each
document load revalidate it through the chain, but the browser's HTTP cache
still stores the body: a page of the same origin can read it back without a
request (`fetch(url, {cache: "force-cache"})`), also after its visitor signed
out, so a later visitor of the same browser profile can read the code. A
middleware that needs this closed sets `Cache-Control: no-store` on the answer
before it calls `next` (`w.Header().Set("Cache-Control", "private,
no-store")`): the framework keeps it, sends no ETag and answers every request
with the whole module, at the cost of sending it on every document load. Any
`Cache-Control` the chain set that holds `no-store`, in any letter case, has
this effect, also one meant for documents: an application that wraps its
writer to force `no-store` for signed-in visitors loses the 304 of their code
unless the wrapper skips code requests (`ui.CodeRequest`, below). The
conditional request happens once per document load and module, never on a
navigation in place to a page whose modules the document has loaded.

#### Code requests in a middleware

What a middleware sees for a code request (`TestCodeRequestSeenByMiddleware`
in `ui/internal/codetest` pins it):

- `r.Method` `GET` (`HEAD` too); `r.URL.Path`
  `/_templstack/runtime-HASH/code-ID.js`.
- `r.Pattern`: the framework's files are served before the tree's mux, so it
  is the pattern the request arrived with: `""` when `Handler()` is the
  server's handler, the outer mux's pattern when one routes to it (`"/"` for
  `mux.Handle("/", Handler())`); never a page's pattern, which a page request
  has (`"GET /admin"`). `r.PathValue` is `""` for every name.
- Headers: sent by the browser's module loader (the `modulepreload` link, the
  runtime's `import()`), not by the runtime's `fetch`: none of the runtime's
  headers (`X-Templstack-Request`, `X-Templstack-Navigate`), and
  `Sec-Fetch-Dest: script` where a page load has `document`.

`ui.CodeRequest(r)` reports whether r is a code request: true for `GET` and
`HEAD` of a module's address, the router's own test (also a name no module
has, which is answered 404 without running middleware), and of a page's view
(`runtime-HASH/view-X.js`, a guarded one served through the same chain,
`docs/pageviews.md`); false for every other
request, the framework's other files, calls, shards, streams and form posts
included. It reads the method and the path alone, which anyone can send:
use it to leave out side effects, never to decide access. It is true only
for an address in the current runtime directory
(`/_templstack/runtime-HASH/code-ID.js` with this program's HASH), written
without percent-escapes: the same name in another `runtime-HASH/`, or spelled
with an escape, is false. `ui.Assets()` alone answers both 404. A tree's
`Handler()` first sends any other spelling a 307 to the canonical one, query
kept, before any middleware (`docs/routing.md`, Requests): an escaped
unreserved character (`code%2DID.js`, `%2d` alike) to the plain name, whose
request is then a code request; a lower-case escape of another character
(`%2f`) to its upper-case form, which answers 404; the other HASH answers
404 there too. A test takes the
directory from what `ui.Scripts()` wrote (the `src` of its script element),
never a HASH written by hand. A middleware decides who passes as for any
other request:

```go
//templstack:middleware
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := visitor(r) // the same decision for every request
		if !ok {
			if !ui.CodeRequest(r) {
				w.Header().Set("Clear-Site-Data", `"cookies"`)
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if !ui.CodeRequest(r) {
			refreshSession(w, r, user) // not for a script fetch
			w.Header().Set("Cache-Control", "private, no-store")
		}
		next.ServeHTTP(w, r.WithContext(withUser(r.Context(), user)))
	})
}
```

A refusing guard answers a code request with anything but a success: every
other answer fails the import, so a 401 or 404 without a body is enough. A
page that cannot load a module it names reloads its document once (at
start-up; a navigation in place loads its destination as a document), which
sends the visitor through the page's own flow: the middleware's redirect to
sign-in, its refusal page. A redirect is not translated, as it is for a
call: the browser follows it for the module, and the page at its end fails
as a module. A gate that lets the framework's requests through
by `strings.HasPrefix(r.URL.Path, "/_templstack/")` passes code requests too,
so the pages it lets through (a sign-in or first-run page) bind; but it also
serves the root group's module to every anonymous visitor. Its name is no
secret: the sign-in page's own table names it, and it is one constant for every
program whose root package is `main` (the hash of `main`). With middleware at
the root that module holds all the tree's code that no deeper middleware
guards. A gate that refuses framework paths refuses the code, by design, and
the pages it lets through show but do not bind, as their procedure calls
already fail. The remedies, when the root's code must stay closed: decide by
the visitor in the middleware for the code path too (a gate that passes
framework paths by path passes the code); keep what must stay private under a
deeper directory with its own guard; and put the sign-in page's interactive
parts in a package outside the guarded tree (attached, or of no tree), so the
page needs none of the root's code. The middleware runs for every fetch and
revalidation of a module: a logger logs it, a rate limit counts it, and a
middleware that sets a cookie sets it on the code answer too.

Using guarded code means writing a marker of one of those entries in a render:
a component with an event handler, a reactive text or attribute, an effect, a
derived value. A static component of a guarded package (an icon, markup without
any of these) and a Go helper function are not: a page anywhere renders them,
and they load nothing. A render for a request that did not pass the whole chain
of the entry's directory fails, as a guarded shard or form does: 500, logged as
`ui: the expressions of P/admin/badge.templ are behind the middleware of P/admin,
which did not run for this request: move the component to a package outside that
middleware, or render it only behind it`. A page that a middleware renders to
refuse has passed the middleware before it, so it may use the code of those
directories, not of its own. When an interactive component of a guarded package
is needed elsewhere, there are two ways out: move it to a package outside the
guarded directory (its code is then that package's, public or behind its own
middleware), or put the page behind the guard's middleware. A block that
renders a component of another package checks, where it opens, that the
request may load each of that package's tables it uses, and records their
code modules in the page's signal table (member `m`), also when the server
shows no branch with the component.

The page names the modules its render used in its signal table, and its head
preloads them beside the runtime's modules (a `modulepreload` link does not
count in the head digest, so pages of different sections still swap in place);
the runtime loads them before it binds anything: at start-up together with
`exprs.js`, before the swap of a navigation in place, before a shard's new
content replaces the old. What it costs, per module a page uses: on a document
load one request in parallel with `exprs.js`, a 200 the first time and a
conditional request answered 304 afterwards, unless a middleware set
`no-store` (then a full 200 on every document load); on a navigation in place, nothing
for a module this document loaded already, else one request before the swap.
With middleware at the root (a gate), every package is behind it: `exprs.js`
holds none of the tree's code, and every document load of every page costs one
conditional request more, for the root's module, which runs the root's
middleware again. A module that fails
to load (refused, network) reloads the page at start-up, loads the destination
as a document in a navigation, and fails a shard's update (`Failed()` says
`update failed`).

#### Middleware that guards no code: publiccode

A middleware that runs for every request but refuses no one, such as a logger,
one that resolves the visitor for public pages too, or one that sets headers,
is marked `publiccode`:

```go
// log.go, at the root
//templstack:middleware publiccode
func LogRequests(next http.Handler) http.Handler { ... }
```

It runs exactly where it would without the word: before every page, endpoint,
unknown path, procedure call, shard and resource request and form of its directory and
those below, before the checks of their live names (a live connection's and
each update of its names'), and before the code modules of guarded directories below it. Only
the code changes: the packages at or below its directory, down to a deeper
directory whose middleware guards code, are grouped as if it had no
middleware. Their code is in the public `exprs.js`, they have no module, their
pages name and preload none, so a document load of such a page makes no code
request, and the render rule above does not apply to them. `examples/middleware`
marks its root logger so (`guarded_e2e_test.go` counts: the first document load
of `/` makes no module request, the first entry into `/admin` makes one).

A directory with a guard below a `publiccode` one is its own group, as before:
its module is served through the whole chain from the root, the `publiccode`
middleware included, and its render rule needs that whole chain. The word is
refused below a middleware that guards code (`middleware Unguard is marked
publiccode below middleware RequireUser at guard/guard.go:6, which guards the
code of every package below it: ...`): the guard above keeps that code, so the
word would either deceive its author or weaken the guard. `publiccode` below
`publiccode` is allowed. The generated handler registers such a directory's
chain with `gen.PublicCodeChain` instead of `gen.Chain`, same arguments; a
handler generated before the word existed calls only `gen.Chain` and serves as
it did.

Do not mark a gate (a sign-in check, a first-run redirect, a tenant check): the
code is then the gate's to keep, and a page it lets through without signing in
should use only code outside it (above, the remedies for a gate). The word
names the code, not the pages: the middleware still decides every request.

Published code stays published. A page loads `exprs.js` as `exprs-X.js`,
named by its content and cached for a year (`public, immutable`) by browsers
and shared caches; `pages-X.js`, with the tree's route patterns, the same.
Guarding a directory in a later deploy (removing `publiccode`, adding a guard
above public code) takes back no copy already cached: those files keep the
code and the patterns of the build that served them. Only the plain
`exprs.js` and `pages.js`, revalidated, drop it at the next request.

Still public, or outside the chain:

- `exprs.js`, `pages.js` (the URL patterns of every page, guarded ones
  included), the runtime, and a module's name, the hash of a package path,
  whose answer (the middleware's or a 404) can confirm a guess of that path.
- The program's stylesheet, one public file built from the sources of the
  whole tree, guarded packages included: their class names and any CSS they
  bring (`docs/styles.md`).
- A guarded package's function that a public handler calls: code follows the
  file that uses it, so its body is copied into `exprs.js`
  (`docs/functions.md`).
- An application's own service worker that caches `/_templstack/` stores the
  modules where the chain does not run; the framework's worker never lists
  them.
- Every visitor the middleware admits receives the code: nothing secret
  belongs in template code.
- A guarded package's component that a block of a package under the same
  middleware renders is copied into that package's table, which the same
  chain guards. A block of a package not under the callee's middleware does
  not render it in the browser: it stays rendered on the server, with the
  warning `calls X, whose expressions are behind the middleware of P, ...`
  (`docs/structure.md`). A static component (no markers) refers to no table:
  the server renders it anywhere, but its markup is code of its package all
  the same, so a block or a page's view whose requests the middleware does
  not guard does not copy it: the block stays on the server, the page gets
  no view (class `guardedCode`, `calls X of the package P, whose code is
  behind the middleware of M, ...: its markup would be public; mark the
  page //templstack:server REASON ...`). A view served behind a guard
  nested below M holds it.

Moving from a version that served every expression in `exprs.js`: a page that
renders an interactive component of a guarded package outside its middleware,
which worked before, now answers 500 with the message above; move the component
or the page. The middleware now runs for code requests (above): a logger
counts them, a rate limit sees them, and a gate must let them through for the
pages it admits to bind, which by path serves the root's code to anonymous
visitors (above: decide by the visitor instead). A test that
fetched `exprs.js` and looked for a guarded package's code finds it in the
module instead. A program without middleware serves what it served before.

### Route trees and isolation

A tree's `Handler()` serves only the procedures, streams, shards, resources and forms
that the code of its own packages created, and a directory may attach a package
outside the tree with `//templstack:attach`, so that the directory's
middleware guards it. What a handler serves, the attach directive, the move
from programs that served every name, and two trees on two listeners are in
`docs/trees.md`.

### How often a middleware runs

A middleware runs once each time a request passes a chain it is in, and one
HTTP request may pass several chains: its own (the page's, the endpoint's,
the procedure's), then, for a page data request, a view navigation or a
mutation whose answer carries resources, one more for each resource it
reads, behind that resource's own chain. Each read is answered as the
resource's endpoint would answer it (`docs/resources.md`): its chain runs
against the request the endpoint would get, built from the request as it
arrived, so a data path never gives a visitor more than the endpoint does. A
root middleware is in every chain, so it runs:

| Request | Runs of a root middleware |
| --- | --- |
| A page's GET or HEAD, the reads of its render included | 1 |
| A resource endpoint's request, any number of reads | 1 |
| A page data request, a view navigation | 1 for the page, + 1 per resource read |
| A procedure call whose answer carries resources | 1 for the procedure, + 1 per resource |
| A form submission in place whose answer carries resources | 1 for the page, + 1 per resource |
| A live connection | 1 per live shard, live resource and server event it lists, none of its own; an update of its names likewise |

"Per resource" counts resources, not reads or directories: two reads of one
resource are one run, two resources of one directory are two. Every run gets
the request as it arrived, its cookies (`r.Cookie`) unchanged; a resource's
run gets `POST /_templstack/resource/NAME`, the endpoint's request. The runs
of one HTTP request share its record: a cookie an earlier run set with
`ui.SetCookie` is what `ui.Cookie` reads in a later one, and a session it
started is what `ui.Session` gives. A live connection is one HTTP request
too: every check runs before its answer's header, which carries the cookies
of every run, a refusing run's included, with the `Set-Cookie` lines the
runs add to their writers, the last line of each cookie (its name, path and
domain), before the record's own, so a name set both ways ends with
`ui.SetCookie`'s value; a run that panics or answers 5xx sends none but
those of `ui.OncePerRequest`, as an endpoint's 5xx answer does; an item
listed later comes in an update of the connection's names, an HTTP request of its own whose answer carries its
runs' cookies; when they start or end a session, that answer is a 409 and
the page connects again. Nothing a run puts in the request's context reaches
another run.

Header lines a resource's run adds to its writer go out with the page's
answer (a page data request, a view navigation), each repeated line once; a
riding resource's run writes nowhere, but its `ui.SetCookie` goes out with
the mutation's answer.

So a middleware with a side effect does it once per run: a token refresh at
an identity provider, a rate counter, an audit log line. Make it idempotent
per request with `ui.OncePerRequest(ctx, key, fn)`: the first call for `key`
in the HTTP request calls `fn` and keeps its result; every later call, in
any run of any chain of that request, returns it without calling `fn`.
Without it, a refresh runs again with the same expired cookie, a provider
that revokes a used refresh token fails it, and the failed run's clearing of
the cookies goes out with the page: a navigation signs the visitor out.

```go
type identityKey struct{}

//templstack:middleware
func Identity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := ui.OncePerRequest(r.Context(), identityKey{}, func() *auth.User {
			user, fresh, err := auth.Verify(r.Context(), ui.Cookie(r.Context(), "access"), ui.Cookie(r.Context(), "refresh"))
			if err != nil { // the provider refused the refresh: signed out
				ui.SetCookie(r.Context(), "access", "", -1)
				ui.SetCookie(r.Context(), "refresh", "", -1)
				return nil
			}
			if fresh != nil { // refreshed: the new tokens go out once
				ui.SetCookie(r.Context(), "access", fresh.Access, fresh.AccessLife)
				ui.SetCookie(r.Context(), "refresh", fresh.Refresh, fresh.RefreshLife)
			}
			return user
		})
		next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), user)))
	})
}
```

The key is a value of an unexported type, as a context key is; `fn` sets
cookies with `ui.SetCookie`, which every run's answer carries, not with
header lines of one run's writer. The cookies `fn` sets belong to the kept
value: a run that fails after it (a live connection's check that panics or
answers 5xx) drops its own cookies but not those, and an answer of 500 or
above (a page render that fails, a procedure that panics) still carries
them, since no later run sets them again. A cookie set outside `fn` is
dropped from a failed answer as before. Calls for one key wait for
each other, also from goroutines of one request; a call `fn` makes for its
own key, directly or through another key's `fn`, panics instead of waiting
for itself. Keep only what every run would compute
alike from the request as it arrived, the middleware's own result: a value
a run derived from the page's URL kept this way reaches the resources, which
must answer as their endpoints do. A refresh at a live connection's checks
goes out with the connection's answer, as on every other path.

Which requests reach a root middleware at all: every same-origin request,
any method, at every address of the tree (a page, an endpoint, a path that
names no page), and every `GET`, `HEAD` or `OPTIONS` from anywhere; a
cross-site request with another method reaches none, but at an endpoint
that admits it: an `open` one, or a protected one for a trusted origin
(`docs/securityanswers.md`, What stays yours). Two rules follow:

- A middleware with a side effect (refreshing tokens, rotating a session,
  writing an audit line) must itself be safe for any request that reaches
  it. A cross-site `POST` never does, but a cross-site `GET` of any
  address and a same-origin `PUT` to a page do, so do not spend a token for
  a request you will refuse.
- A middleware that adds a header to "everything that is not X" also adds it
  where you did not think of: a `Clear-Site-Data` for "not a data request,
  not a navigation" lands on the 405 of a `PUT` to a page, which runs the
  page's chain. Decide by what the request is (`r.Method`,
  `ui.IsNavigation(r)`, `ui.IsDataRequest(r)`), never by what it is not.

A value a middleware updates for the later runs of the request (a counter,
the latest of a rotating token) is kept as a pointer to a small struct:
every run gets the same pointer and changes what it points to. The runs of
one request are sequential today, each chain after the one before; guard the
struct with a `sync.Mutex` all the same if a run may outlive its chain (a
chain behind `http.TimeoutHandler`, whose handler keeps running past its
deadline).

```go
type rateKey struct{}

type rate struct {
	mu    sync.Mutex
	reads int
}

counter := ui.OncePerRequest(r.Context(), rateKey{}, func() *rate { return &rate{} })
counter.mu.Lock()
counter.reads++
counter.mu.Unlock()
```

A middleware that changes the visitor for the rest of a page's request
(it rotates a session's tokens and hands the new viewer on in the context)
does not reach the reads of a view navigation: each runs behind its
resource's chain, with the request as it arrived. Such a middleware calls
`ui.AnswerWithPage(r.Context())` in the page's chain before `next`: the
view navigation is answered with the whole page, as its GET navigation
(`docs/pageviews.md`), whose render reads with the context the page's chain
handed on. It costs one server render instead of the data answer, and does
nothing on any other request, nor from a resource's chain, which runs after
the page's. `ui.IsDataRequest(r)` and `ui.IsViewNavigation(r)` tell those
POSTs to a page's URL from a form submission; decide by them, never by
`r.Method` alone.

`ui.IsNavigation(r)` tells the runtime's navigation in place that the server
answers with the page: the `GET` (or `HEAD`, a prefetch too) with
`X-Templstack-Navigate: 1`. It stands for a document load, so a middleware
that treats a document load in a way a page on screen must not see (it answers
`Clear-Site-Data`, which would end the page the runtime keeps) asks it to tell
the two apart. The four predicates give each of the runtime's page requests
its own answer:

| Request | `IsDataRequest` | `IsViewNavigation` | `IsNavigation` | `IsPrefetch` |
| --- | --- | --- | --- | --- |
| document load (`GET`) | false | false | false | false |
| navigation in place (`GET`, `X-Templstack-Navigate: 1`) | false | false | true | false |
| page fetched ahead (that `GET` with `X-Templstack-Prefetch: 1`) | false | false | true | true |
| browser's own prefetch of a link (`GET`, `Sec-Purpose: prefetch`) | false | false | false | true |
| page data request (`POST`, `X-Templstack-Data: 1`) | true | false | false | false |
| view navigation (that `POST` with `X-Templstack-Navigate` and `X-Templstack-Frame`) | true | true | false | false |

Every navigation in place is `ui.IsNavigation(r) || ui.IsViewNavigation(r)`.
`ui.IsPrefetch(r)` is true for a request sent ahead of a navigation: the
runtime's page fetched on hover, press or focus (its `GET` is a navigation
too), and the browser's own prefetch or prerender of a link. A view navigation
is never one. The answer to a runtime prefetch is shown as the page when the
visitor navigates, without a second request, so what a middleware skips for a
prefetch does not run at the navigation either: a `GET` that changes state is
wrong (`docs/navigation.md`); `ui.IsPrefetch` leaves out a counter or an
analytics mark that the navigation should not double (`TestIsPrefetch`).
`ui.IsNavigation` reads the method and a header alone, so it answers the same
in a page's chain and in a wrapper around `Handler()`; any client sends the
header: it tells what the runtime asks for, never who sent it, and decides no
access (`TestIsDataRequestAndViewNavigation`).

In a wrapper around a tree's `Handler()`, which does not know the route yet,
`ui.IsDataRequest(r)` depends on the process-wide navigation setting: true
for a `POST` with `X-Templstack-Data: 1` only while `ui.ServerNavigation(false)`
is set. A test binary that does not apply the application's settings sees
another answer than production: apply the same settings in the test, or have
such a wrapper compare the header itself
(`r.Method == http.MethodPost && r.Header.Get("X-Templstack-Data") == "1"`).
`ui.IsViewNavigation(r)` and `ui.ErrorPage(w, r, status)` need a request the
tree is serving: for a request built by hand outside a route tree,
`ui.IsViewNavigation` is false and `ui.ErrorPage` answers the plain status,
the same bytes as where no page is read. The error page itself is seen only
through a served request: test such middleware through the tree, with
`ui/uitest` (`docs/testingguards.md`).
