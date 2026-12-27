# Code behind middleware

For someone who has read `docs/middleware.md`. The code a page runs in the
browser is served through the middleware of its directory: this page says what
groups it into modules, what a middleware sees for a code request, and how
`publiccode` opens a directory's code to everyone.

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
(a redirect, a 403, a page), as written, with `Cache-Control: no-store` unless
the middleware set one, never the code. `exprs.js` keeps the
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

## Code requests in a middleware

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
`docs/pageviews.md`); false for every other method there, which gets that
same 404 before any middleware, whether the name exists or not, and for every other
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
navigation in place that cannot load a module its destination names loads
the destination as a document, which sends the visitor through the page's
own flow: the middleware's redirect to sign-in, its refusal page. A page
that cannot load a module it names at start-up reloads its document once
(at most once a minute) unless the refusal is certain (the two probes,
below): then it shows without binding, and its links load documents, so the
visitor's next click goes through the gate. A redirect is not translated, as it is for a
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
page needs none of the root's code; or, for a page that is only forms, mark
it `//templstack:page csr=false` ("A page a gate lets through", below). The
middleware runs for every fetch and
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
to load loads the destination as a document in a navigation and fails a
shard's update (`Failed()` says `update failed`). At start-up, when
`exprs.js` loaded, the runtime asks two questions, each with one `HEAD`
(redirects not followed, nothing cached). Is the page's build the server's?
It asks for the code name the server reserves for this question in the
page's own runtime directory (`runtime-HASH/code-000000000000000000000000.js`),
which no module has and which the framework answers, before any middleware,
404 with its build in `X-Templstack-Page`; no answer, another build or no
build means a deploy or the network. That is the only 404 that names the
build: every other unknown name, of a code or view module included, answers
as one a guard refused with `ui.ErrorPage(w, r, 404)`
(`docs/securityanswers.md`). Only when the build is the page's: why did the
module fail? It asks for the module's own address, one more code request
through the chain (`ui.CodeRequest` is true), and decides by the status
alone. A 2xx means the failure was transient, a 5xx a
middleware that failed, no answer the network. In all those cases, and
when `exprs.js` failed too, the page reloads as before. Any other answer
(the middleware's 401, 403 or 404, a redirect) means the middleware refused
the module: no reload brings it, so the page shows without binding, with
one console error naming the module.

## A page a gate lets through

A root gate with a list of public pages (`/login`, `/setup`) admits those
pages and refuses everything else, the code requests included. A sign-in
page of forms alone still uses code: `{ f.Error("Email") }`, `f.Pending()`
and `f.Failed()` are reactive texts, and a reactive text names its package's
module as a handler does. In the default page mode such a page names the
root's module, the gate refuses it, and the page shows without binding,
with a console error naming the module: the form still posts, as plain
HTML, but the page loads a runtime that does nothing.

Mark such a page `//templstack:page csr=false` (`docs/pageviews.md`): it
loads no runtime, names no module, opens no live connection and prefetches
nothing. Its forms post as plain HTML, a failure is the page again with
status 422, a success a 303, and a flash (`ui.Flash`, `ui.Flashed`) shows
after either (`docs/forms.md`, "Without JavaScript"). The browser then asks
for the document, the stylesheet (public, outside every middleware) and what
the page's own markup links, so the gate's list names the page paths alone,
compared with `r.URL.Path` (a form posts to `/login?_form=NAME`), and any
file of the tree the public pages show (an endpoint of the tree is behind
the gate too).

Admitting a page's path admits every form its chain covers, not only the
forms the page shows: a form is submitted to any page whose request ran the
middleware of the form's package (`docs/forms.md`, "Declaring"), and with a
gate at the root that is every form of the tree no deeper middleware guards.
`POST /login?_form=account.close` reaches the function of a form of the
signed-in pages, for a visitor who never signed in. So the gate decides a
`POST` to a public path by its form as well: `ui.FormName(r)` names the form
a submission or a direct upload's hook addresses (`""` for any other
request), from the method and the query alone, without reading the body;
anything but the names that page's own forms have gets the gate's refusal:

```go
if name := ui.FormName(r); name != "" && !slices.Contains(public[r.URL.Path], name) {
	http.Error(w, "forbidden", http.StatusForbidden)
	return
}
```

A form declared with `ui.Action` is submitted at its action's path alone,
whatever page shows it: a root layout's dialog with `ui.Action("/")` posts
to `/` from `/login` too, so the gate lists its name under `/`, and its
submissions at any other path answer 404 before the gate runs.

Or keep the signed-in pages in a directory with a middleware of its own (a
`//templstack:group` directory adds no URL segment): their forms then answer
404 at a public page, before the body is read. Either way a form's function
checks what its visitor may do, as a procedure does: the framework never
checks that the page shows the form.

Give such a page a layout of its own (`//templstack:page bare csr=false`,
or a `//templstack:group` directory whose layout is marked
`//templstack:layout bare`, `docs/routing.md`): a shard of a guarded package
placed in the root layout is rendered for every page that layout wraps, the
public ones included, because the gate's chain ran for their request; only
its later requests (a render again, its live name) are refused.

`examples/gate` shows each of these rules once: its root gate admits
`/login` (`bare csr=false`) and `/welcome` (`bare`, the default mode, whose
refused module leaves it unbound), each with its own form, and refuses
everything else, code modules included.

## Middleware that guards no code: publiccode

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
