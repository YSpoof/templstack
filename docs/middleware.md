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
"Guards belong in middleware") and may tell an open page that its session is
gone (`ui.SessionGone`, `docs/ownsessions.md`).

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
the middleware set, and a failure `no-store`.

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
`admin`'s, `administrators` beside `admin` is not. The generator counts it so
too: a block or a view outside `admin`'s guard that renders a component of
`admin/_kit` stops, as for any guarded package (`docs/structurebodies.md`), and
its markup never reaches the public code.

A route tree inside another's directory, which can stand only where the outer
tree's walk does not go (`admin/_tool`, with an `app.templ` of its own), must
repeat the guard. At run time only the nearest registered chain runs, and a
tree's chains start at its own root: once a directory of the inner tree has
middleware, what the packages at or below it create and their code modules never
run `admin`'s, and the inner tree's pages and endpoints never do, with middleware
of their own or without. So mark a function at the inner root that calls the
outer guard:

```go
package tool // admin/_tool

//templstack:middleware
func Guard(next http.Handler) http.Handler { return admin.RequireAdmin(next) }
```

The generator, which decides only what a block or a view may copy, counts more:
the middleware of every route tree rooted at or above a component's directory,
within the module, not only the nearest tree's. A block or a view that one of
them does not guard stays on the server when it calls the component, and so does
any that calls it while one of those trees does not generate. That guards the
markup, not a request.

The generated code, for `golden/middleware`:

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
directives; and a mark with white space after its colon
(`//templstack: middleware`), or, with at most one word after it, with white
space after the slashes or before the colon (`// templstack:middleware`) or in a
block comment (`docs/reference.md`, "Directives").

A mark in a Go file that the generator does not read is an error too: a file
its build leaves out (`//go:build production`, a system or an architecture in
the name as in `guard_plan9.go`, `import "C"` with cgo off) or a symbolic link,
also where no mark is read, as above a method or with a blank line below it.
A build that compiles the file would serve the directory without the guard,
since the handler was written without it: `middleware Guard is in
guard_prod.go, which the generator does not read (//go:build production): ...`.
The one exception is a pair: when a file of the same directory that the
generator reads marks a function of the same name with the same words, as
`guard_dev.go` beside `guard_prod.go`, the handler calls whichever the build
compiles:

```go
// guard_prod.go
//go:build production

package admin

//templstack:middleware
func Guard(next http.Handler) http.Handler { return requireAdmin(next) }

// guard_dev.go
//go:build !production

package admin

//templstack:middleware
func Guard(next http.Handler) http.Handler { return next }
```

The same words: `publiccode` in both or in neither, as one handler serves every
build. The generator does not judge what the function does: a development guard
that lets everyone through is accepted, so check which file your production
build compiles. A `//templstack:attach` has no such pair: put it in a file every
build includes (`docs/trees.md`). A `//templstack:server` above the package
clause of a file that is not read is an error too, unless a file of the
directory that is read has one there. Tests (`_test.go`) and files whose name
starts with `_` or `.` may hold any mark.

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

### Is the guard there?

A misspelt mark that is no error of generation (above) is a comment, and the
directory is served without the middleware, with no error, no warning and no
line in `-explain`: `//templstack middleware` (no colon),
`// Templstack:middleware` (another letter case), `// templstack:middleware` with
two words or more after it. Look in the generated `routes_templstack.go`: the
`templstackui.Chain(...)` (`PublicCodeChain` for `publiccode`) with the directory's
import path names the function, as `templstackr_admin.RequireAdmin` above; a directory
without one of its own has a `Chain` that names none, or no `Chain` at all when
no directory above it has one either. A test that asks for a page of the
directory as an anonymous visitor keeps it so (`docs/testingguards.md`); of a
pair of guards the handler names only the function, so run that test with the
build tags of the binary you deploy (`go test -tags production`).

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
undoes that, but for `Cache-Control`, which is `no-store` on both. A 404 the
guard writes itself (`http.NotFound`) is the application's own: a root
middleware that upgrades `Cache-Control` to `private, no-store` for a signed-in
visitor upgrades it there too, while an unknown name, which no chain serves,
keeps `no-store`: that visitor tells the two apart. Leave a plain 404's headers
as they were written: check the status in the wrapper before changing a header,
or set such headers only on answers the application itself produces.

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
(`@ui.Fail`, `docs/serveranswers.md`, Failing with a status): the error page of that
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
A request that reads no page gets the plain status, as `http.Error` writes it:
a page data request without navigation, a form submission, and every request of
a procedure, resource, shard or stream's chain. Every failure answer the
framework writes (a status from 400 to 599: a plain status, the error page,
`ui.NotFound`'s page, a refused body or destination, a 405, a 422, a file's 412
or 416) is
`Cache-Control: no-store`, whatever a middleware set, and carries no CDN cache
field (`CDN-Cache-Control`, `Surrogate-Control`, `Edge-Control` and the like);
to cache a not-found page, answer it from an endpoint of your own or from a
middleware that never calls the next handler. A success, a redirect and a
middleware's own refusal keep what was set; a failure a middleware writes in
place of the framework's is `no-store` too, a 200 is not. A wrapper outside
`Handler()` that replaces a failure with an answer of its own, as a not-found
page with 200, gets the header the framework already changed (`no-store`, the
CDN fields removed): it sets its cache headers when it writes. A 404 there is what a name
nothing declares gets, `http.NotFound`'s `404 page not found`, so a refused procedure, resource,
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

The code a page runs in the browser is served through the chain of its
directory's middleware too: how it is grouped, what a middleware sees for a
code request, and `publiccode`: `docs/middlewarecode.md`.

### Route trees and isolation

A tree's `Handler()` serves only the procedures, streams, shards, resources and forms
that the code of its own packages created, and a directory may attach a package
outside the tree with `//templstack:attach`, so that the directory's
middleware guards it. What a handler serves, the attach directive, the move
from programs that served every name, and two trees on two listeners are in
`docs/trees.md`.

### How often a middleware runs

The runs of a root middleware per kind of request, `ui.OncePerRequest`, and
`ui.IsNavigation`, `ui.IsDataRequest`, `ui.IsViewNavigation` and
`ui.IsPrefetch`: `docs/middlewareruns.md`. Which requests reach a root
middleware: `docs/securityanswers.md`, What stays yours.
