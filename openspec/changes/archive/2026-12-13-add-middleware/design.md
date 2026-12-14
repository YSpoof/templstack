# Design

## Context

The generated `Handler()` (`internal/routes/emit.go`) registers each page as
`gen.Route(page, errorPages)` and each endpoint as a plain handler, put behind
`gen.RouteProtect` when it answers an unsafe method. In front of the mux it
redirects unclean paths, hands `/_templstack/` to `gen.Assets()`, and sends a
path that names no page to `gen.RouteNotFound`, which picks error pages by
the path's segments. Procedures and shards are not part of the tree:
`ui.NewProcN` and `ui.NewShardN` fill program-wide tables by name from
package initialization, and `ui.Assets()` serves them under
`/_templstack/call/` and `/_templstack/shard/`, wherever it is mounted. The
route generator reads Go syntax only, without types. The browser sends calls
with `redirect: "error"` and fetches pages with `redirect: "manual"`.

`add-redirects` (being built) adds the 204 answer with
`X-Templstack-Redirect` for procedure calls, shard requests and page fetches,
and one destination rule. This change uses both and builds after it.

Status: approved. The project owner approved the recommended answer to each
question below, which are decided; the specs are written on them.

## Goals / Non-Goals

**Goals:** one place per directory that covers every way into it (page,
error page, endpoint, unknown path, procedure, shard); standard Go
middleware; values passed to everything below; refusals that the browser
follows; fail closed where the framework cannot tell.

**Non-Goals:** sessions, sign-in, roles; middleware per page or per
procedure; guarding the browser files; an error hook (see decision 11).

## Decisions

### 1. Directive and form

`//templstack:middleware` above `func Name(next http.Handler) http.Handler`
in any file of a directory's package; no arguments; exported below the root,
as the root package calls it. Checked from syntax like the other
directives (`net/http` imported under its name, one parameter, one result, no
type parameters). One per directory.

Why the standard shape: it composes with every Go middleware library, can
wrap the response writer, set headers and time the request, and passes
values the standard way. Alternative, a guard `func(r *http.Request)
(*http.Request, error)` or one that returns a component: rejected; a second
way to refuse and to pass values, and no logging or headers around the
request.

Why one per directory: same rule as layouts and error pages; no hidden order
between files. Two are composed in Go: `return session(requireAdmin(next))`.
Question 1, decided.

### 2. Order and reach

The chain of a directory is the middleware of the root down to it, outer
first. It covers:

- pages and their error pages (one request, one chain);
- endpoints, inside their cross-origin protection: `RouteProtect(Behind(m,
  h))`, so a forged cross-site request never reaches the application's code;
- a path that names no page: the chain of the deepest directory, not a group,
  whose URL starts the path (the error-page rule), so `/admin/nope` asks for
  sign-in instead of telling a 404 apart from a page (question 4, decided);
- procedures and shards created by code of the directory's package
  (decision 4).

Not covered: the clean-path redirect (structure only), the browser files,
`OPTIONS *`, and the mux's own 405 on a page URL. Path parameters are
converted inside the chain, so middleware runs before a 404 for a value that
does not parse, and sees `r.PathValue` as raw text. `//templstack:page root`
and `bare` leave layouts out, never middleware.

Groups: a group's middleware covers its pages, endpoints, procedures and
shards. An unknown path never selects a group's own level (the error-page
rule), so it gets the parent's chain.

### 3. Generated code

New code goes to `internal/routes/emit_middleware.go`; `emit.go` (540 lines)
gets hooks only. A tree without the directive emits nothing new: the file is
byte-identical. `ui/gen` gets two functions and the chain type, fixed
while building group 2 (the generated code depends on these signatures; the
type's fields are what `ui` reads):

```go
// package link (ui/internal/link)
type Middleware struct {
	Parent  *Middleware // the chain of the directory above; nil at the top
	Package string      // import path of the directory's package; "main" for a root package main
	Own     []func(http.Handler) http.Handler // the directory's own, outermost first
}

// package gen (ui/gen)
type Middleware = link.Middleware
// Chain returns the middleware of a directory: parent's, then its own,
// outermost first. Procedures and shards created by code of package pkg are
// served behind it.
func Chain(parent *Middleware, pkg string, middleware ...func(http.Handler) http.Handler) *Middleware
// Behind returns h behind m, the outermost middleware first; nil m returns h.
func Behind(m *Middleware, h http.Handler) http.Handler
```

Group 2 ships `Chain` as a plain constructor and `Behind` as the plain
composition, so the generated code compiles and runs; group 1 keeps both
signatures and adds the registration of the package (and its duplicate
panic) to `Chain`, and the recorded chain and the redirect translation to
`Behind`, through `link`. The support contract of `internal/routes`
(`Config.SupportPath`) gains the two functions with a chain type of the
support package's own; `testdata/support` composes like `gen`.

For this tree (root package `app`, module `example.com/app`):

```
app.templ            layout, error page        signin.templ   page /signin
admin/auth.go        //templstack:middleware RequireAdmin
admin/index.templ    page /admin               admin/export.go //templstack:handler POST
admin/procs.go       var Ban = ui.NewProc1("admin.ban", ...)
admin/stats.templ    var stats = ui.NewShard0("admin.stats", Stats)
admin/users/index.templ  page /admin/users
```

the generated file changes in these places only:

```go
	templstackMux.Handle("GET /admin", templstackui.Behind(templstackM1, templstackui.Route(func(templstackR *http.Request) templstackc.Component {
		return templstackui.Wrap(Layout(), templstackr1.Index())
	}, func(templstackR *http.Request, templstackStatus int) []func() templstackc.Component {
		return templstackErrors(templstackSegments(templstackR), templstackStatus, templstackE1)
	})))
	templstackMux.Handle("POST /admin/export", templstackui.RouteProtect(templstackui.Behind(templstackM1, http.HandlerFunc(func(templstackW http.ResponseWriter, templstackR *http.Request) {
		templstackr1.Export(templstackW, templstackR)
	}))))
	templstackMux.Handle("GET /admin/users", templstackui.Behind(templstackM2, templstackui.Route(...)))
	templstackMux.Handle("GET /signin", templstackui.Route(...)) // unchanged
	...
		if !templstackFound(templstackMux, r) {
			templstackMissing(r).ServeHTTP(w, r)
			return
		}
	...

// The middleware of each directory at or below one that declares some,
// outermost first. Procedures and shards created by code of the directory's
// package are served behind it too.
var (
	templstackM1 = templstackui.Chain(nil, "example.com/app/admin", templstackr1.RequireAdmin)
	templstackM2 = templstackui.Chain(templstackM1, "example.com/app/admin/users")
)

// templstackMissing serves a path that names no page, behind the middleware
// of the deepest directory, not a group, whose URL starts the path.
func templstackMissing(templstackR *http.Request) http.Handler {
	templstackH := templstackui.RouteNotFound(templstackNotFound)
	templstackS := templstackSegments(templstackR)
	switch {
	case len(templstackS) >= 1 && templstackS[0] == "admin":
		return templstackui.Behind(templstackM1, templstackH)
	}
	return templstackH
}
```

A case is left out when its chain equals its fallback's, as for error pages,
by the same rule and in the same order (`pathCases`, shared with
`templstackNotFound`): a directory whose paths a case tested earlier could
take keeps its own case, so a parameter directory with middleware beside
literal ones gives the literal ones cases of their own (`golden/middleware`:
`about`). A directory without middleware above it may have such a case; it
returns the handler bare. The root's chain, when it has one, is the last
return. When neither the root nor any case needs a chain (middleware in
groups only), `templstackMissing` is not written and the not-found line
stays as before. `templstackSegments` is written by the middleware code when
the tree has no error page. A root package named `main` registers as
`"main"`, the name its functions carry at run time. Every package with Go files at
or below a middleware is registered by its import path, a string, so
`Chain` needs no import. The handler also imports it, so its procedures
exist before the first request: by its alias when the handler calls into
it, else as a blank import (`_ ".../admin/jobs"`), but only when the root
can import it (`importable`): not a package `main`, not below an
`internal` directory of the tree (Go refuses the import from the root), not
one whose every file has a build constraint (it may not exist in the build
that imports the root), and not one that imports the root, directly or
through other packages (`importChain`), which would be a cycle. Such a
package is still behind its chain when whatever imports it runs its code;
it is no error. A package the handler calls into that imports the root
stays the error of any route package. Chains are
compared by their middleware, so equal chains of two directories are one.

### 4. Procedures and shards: by the package that created them

Evaluated:

- (a) static: the route generator finds `ui.NewProcN("name", ...)` in the
  tree's files and emits a table by name. It reads syntax only, so it misses
  a name that is not a literal, a wrapper (`register(name, c)`, already used
  in the shard tests), and a creation in a package it does not import. Each
  miss is an unguarded procedure.
- (b) explicit: `ui.NewProc1(name, fn, auth)`. Clear, but it is a second
  place to forget, which is the audit's finding.
- (c) both.

Chosen: (a) done at run time. The generator proves what it can (directory →
chain, directory → package) and registers it with `gen.Chain`. `ui` records,
when a procedure or shard is created, the packages of the calling frames
(`runtime.Callers` and `runtime.CallersFrames`, so inlined frames count; the
package is the function name up to the first dot after the last slash, with
`%2e` unescaped). A procedure is behind the chain of those packages, whatever
its name and however it was created. A package without a chain of its own
takes that of the nearest registered package above it by path segments,
decided at run time: the generator sees only the files the generating
machine's build includes and the directories its walk enters, so a package
whose only file is for another system or behind a build tag, one in a
skipped directory and one of a nested module would otherwise be served
without the guard of the directory they sit in. Resolution runs when a chain is
registered (procedures created before, in imported packages' init) and when
a procedure is created (after). The function names must carry import paths for this
to work: the generated handler's `init` calls `gen.RootPackage(name, path)`,
which panics when `ui`'s own functions or the root's (named `name`, `main`
for a package `main`, or `path`) carry other names, as in a build that
rewrites them; it also registers the chain of `main` under `path`, since a
test binary names a package `main` by its import path. A rewrite limited to
packages below the root is not detected. (b) is left out for procedures
declared outside a tree (question 2, decided).

Fail closed means: when the framework cannot serve a procedure or shard
behind the middleware it belongs to, it does not serve it unguarded.

- The chain is applied inside the call and shard endpoints of `ui`, so a
  second mount of `ui.Assets()` cannot skip it.
- Code of two packages with different chains on the creating stack (a helper
  in `public/` creating a procedure for `admin/`) panics at start-up, naming
  the procedure and both directories, as a duplicate name does. Equal chains
  (a directory below `admin/` without its own middleware) are one chain.
- A page that places a guarded shard renders only when the shard's chain is
  a prefix of the chain its request ran behind; otherwise the render fails
  (500, logged): "shard admin.stats is behind the middleware of admin, which
  did not run for this request" (question 3, decided). Procedures need no such
  check: a captured procedure is called through its own chain.
- A procedure or shard created outside every tree package is public, as
  today. That is a documented rule, not a failure.

Order in the endpoints: name lookup (404), method, content type, cross-origin
and `X-Templstack-Request` checks, then the chain, then the body (size, decode)
and the function. Middleware never sees a forged request, and a refusal costs
no decoding. The 404 for an unknown name stays before the chain; names are
already in the HTML of pages that use them.

Built (`ui/middleware.go`): `gen.Chain` calls `link.Chain`, which `ui`
sets: it builds the chain, registers it by package (the same package with
the same middleware returns the first chain; with other middleware it
panics) and resolves every procedure and shard created before by code of
that package. `registerProc` and `registerShard` call `attribute`, which
reads the stack with `runtime.Callers` (grown until the whole stack fits)
and `runtime.CallersFrames`, keeps each frame's package
(`funcPackage`: type arguments cut, up to the first dot after the last
slash, `%XX` escapes undone), and resolves. Chains compare by their
flattened middleware, function by function through `reflect`'s code
pointer: the generated handler passes declared functions, never closures
(two closures of one factory would compare equal). A procedure or shard of
two chains gets the chain `conflicted`, which answers 500, before the
panic, so a recovered panic (a creation while serving a request) does not
leave it public; a registration that meets such an item resolves every
other item of its package before it panics, so none keeps a nil chain. `serveCall` and `serveShard` run the checks, then
`serveBehind`: the chain's middleware is composed once per chain around a
handler that serves the target the request's context holds, so a
middleware is constructed once and not per request; a middleware that hands
on a context not derived from its own loses the target and the request gets
500, logged; the target is marked used on its first run, so a middleware
that hands the request on twice runs it once (a second run would read an
empty body) and the second hand-on gets 500, logged. `gen.Behind` (`link.Behind`) serves through the same
composition, the page's or endpoint's handler as the target, so every
route, unknown path, procedure and shard behind a chain shares one
construction of its middleware: `templstackMissing` calls `Behind` per
request, which composes nothing; state a middleware builds when
constructed (a rate limiter) is per chain. The alternative, building the
unknown-path handlers once in `Handler()`, changes the generated code and
still composes once per route. The composition is built on the chain's
first request, outside the lock of the registry (a `sync.OnceValue` per
chain), so a constructor may create a procedure; one that panics panics
again for every request behind its chain and leaves nothing locked. The
registry is a `sync.RWMutex`; placement checks and endpoint lookups read
it. The
innermost handler of a composition, inside every middleware, records the
chain in the request's context, which `placeShard` reads
(`checkPlacement`): a middleware that refuses by rendering a page of its
own has not handed the request on, so a guarded shard placed in that page
fails to render.

### 5. Refusals in the browser

Middleware refuses as it would anywhere: `http.Redirect(w, r, "/signin",
303)` or an error status. `Behind` passes a document load's answer through.
For the three fetches of the runtime it turns a 3xx with `Location` that the
chain wrote into the `add-redirects` answer: 204, `X-Templstack-Redirect`,
`Cache-Control: no-store`, and for a page fetch `X-Templstack-Page` and `Vary:
X-Templstack-Navigate`. The destination rule applies; a refused destination is
a 500, logged, as in `add-redirects`. The inner handlers never write a 3xx to
those fetches, so only middleware answers are translated.

So a signed-out click on an admin button follows `cx.Redirect`'s path: the
call rejects with `redirected`, `Pending()` stays until the sign-in page
shows. A shard request redirect replaces the entry. A 401 or 403 is a failed
call or shard request, as today.

Alternative: a helper `ui.Deny(w, r, to)` that middleware must call.
Rejected: third-party middleware calls `http.Redirect`, and a call answered
with a plain 3xx fails with a network error (`redirect: "error"`). Open
question 5.

Built: the writer around the chain (`redirectWriter`) is used for calls,
shard requests and page fetches with `X-Templstack-Navigate: 1` (GET or
HEAD) only, a document load gets the middleware's writer untouched. An
informational status (1xx but 101, as 103 Early Hints) passes through and
decides nothing. On the first other `WriteHeader`, with a 3xx and a
`Location`, it drops `Location`,
`Content-Type` and `Content-Length`, sets `Cache-Control: no-store`, checks
the destination (`redirectAllowed`; refused: `refuseRedirect`, 500 logged)
and writes `writeRedirectAnswer`, with `Vary: X-Templstack-Navigate` and the
build for a page fetch; later body writes (the small HTML of
`http.Redirect`) are dropped. `Unwrap` returns the writer underneath.

### 6. Request values

Plain `context.WithValue` on the request middleware hands to `next`, read
through an application helper (`auth.User(ctx)`). No `ui.Local`/`ui.SetLocal`:
the standard way already reaches everything, checked in the code:

- pages, layouts, error pages, components: `renderPage` derives the render
  context from `r.Context()`; `ctx` in templ and `ui.Request(ctx)` carry it;
- procedures: `Cx` is built from the request the chain hands on
  (`cx.Context()`, `cx.Request()`), once `serveCall` runs the chain before
  building it;
- shards rendered again: `sh.render` derives from the shard request, so
  `ui.Request(ctx)` is the shard request, carrying the values of the shard's
  chain; a shard placed in a page sees the page's.

A shard's function takes no context; it reads values in its component's
render, through `ctx`.

### 7. Error hook: not in this change

One function told of every failed render, procedure and shard (request,
error, status) is observability, independent of middleware, and touches
`render.go`, `call.go` and `shardserve.go` beside `add-redirects`. Middleware
wrapping the writer already sees the status; only the error value is
missing. Proposed as its own change, `add-error-hook`:
`ui.OnError(func(r *http.Request, err error, status int))`.

### 8. Site-wide concerns stay around `Handler()`

`mux.Handle("/", logging(gzip(app.Handler())))` already covers everything:
pages, endpoints, browser files, procedures, shards and the clean-path
redirect. It stays the way for logging, compression, security headers,
request IDs and recovery, and for authentication of a whole site (the
browser files must then pass for the sign-in page). Directory middleware is
for parts of a tree. `docs/server.md` says so.

## Risks / Trade-offs

- [Procedure outside the tree] A procedure in a shared package used only by
  admin pages is public. → Documented; declare it in the directory, or a later change (question
  2, decided).
- [Middleware that relies on the path] `r.URL.Path` is `/_templstack/call/X` for
  a call and `r.PathValue` is empty. → Documented: decide by the request's
  identity, keep the sign-in page outside the guarded directory (a group
  helps), check resources in the procedure from its arguments.
- [Middleware that reads the body] Consumes the call's arguments. → Documented.
- [Public lists] `pages.js` lists the patterns of guarded pages and `exprs.js`
  holds the JavaScript of their expressions. → Code and patterns, not data;
  documented in `docs/security.md` (question 6, decided).
- [Created during a request] A procedure or shard created while a request is
  served is attributed by that request's stack, so its chain depends on the
  handler that ran first. → Documented: create them at package level; the
  two-chains panic says so. Attributing also by the package of the function
  value (`runtime.FuncForPC`) was weighed and left out: it would close
  `var Ban = ui.NewProc1("admin.ban", admin.Ban)` in a shared package, but a
  function literal, an adapter (`wrap(admin.Ban)`) or a method value of a
  type declared elsewhere still names the shared package, so the gap stays
  open where it is least visible; a public procedure that reuses a guarded
  package's function would turn guarded, or panic as two chains, at start-up;
  and it needs the function at `registerProc` and `registerShard`, outside
  `ui/middleware.go`.
- [Stack inspection] Attribution depends on function names in frames. → Done
  once per creation at start-up; covered by tests for a wrapper, a closure, a
  generic instance, a root package named `main` and a dotted package path.
- [Panicking middleware] It runs outside the page's recovery; `net/http`
  aborts the connection, as for a wrapper around `Handler()`. → Documented.
- [Test binaries] A test of one tree package does not link the root, so its
  procedures are unguarded there. → The root's `handlertest` covers guards.
- [Concurrent edits] `add-redirects` changes `call.go` and `shardserve.go`;
  `add-typed-links` is expected near `internal/routes/emit.go` and `ui`. →
  Build after `add-redirects`; keep the emitter's changes in a new file with
  three hooks.

## Migration Plan

Additive. Add the directive, generate again. Rollback: remove the directive
and generate; the file returns to its previous bytes.

## Decided Questions

The project owner approved the recommended answer to each question.

1. **Middleware per directory: one, or several?** Options: one (compose in
   Go); several, ordered by file name and position; several with an order
   word. Decided (recommended, approved): one. Affects "Middleware directive" in `routing`.
2. **An option for procedures and shards outside a tree?** Options: none;
   `ui.NewProc1(name, fn, mw...)` variadic middleware (no new name, inner to
   the directory's chain; templgen's shard detection must read the component
   at argument 2, not the last); a `ui.Use(mw...)` option type. Decided (recommended, approved):
   none now; add the variadic form later if asked. Affects nothing yet.
3. **A page placing a shard whose middleware did not run: fail, or log?**
   Options: render fails (500); render with a logged warning; no check.
   Decided (recommended, approved): fail; the first render would show what the shard's request
   refuses. Affects "Placing a guarded shard" in `shards`.
4. **A path below a guarded directory that names no page: behind its
   middleware?** Options: yes; no (plain error page). Decided (recommended, approved): yes; the
   error page renders inside the directory's layouts, which may read the
   signed-in user, and a 404 tells which pages exist. Affects "What
   middleware covers" in `routing`.
5. **A redirect from middleware to a runtime fetch: translate, or a
   helper?** Options: translate any 3xx with `Location`; a helper `ui.Deny`;
   nothing (the call fails). Decided (recommended, approved): translate. Affects "Redirects from
   middleware" in `routing`, `procedures`, `shards`.
6. **Patterns and expression code of guarded directories in `pages.js` and
   `exprs.js`: accept, or split by chain?** Options: accept and document;
   serve per chain behind middleware (large). Decided (recommended, approved): accept. Affects no
   requirement.
7. **Two chains on the stack that created a procedure: panic, or the
   innermost package wins?** Options: panic; innermost; outermost.
   Decided (recommended, approved): panic; innermost can drop a guard silently. Affects
   "Procedures behind middleware" in `procedures` and its shard twin.
8. **Error hook here or apart?** Options: this change; `add-error-hook`.
   Decided (recommended, approved): apart (decision 7). Affects no requirement here.
