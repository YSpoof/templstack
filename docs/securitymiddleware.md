# Security: middleware, route trees and listeners

For an application author: what a directory's middleware covers and where it
fails closed, what each route tree's handler serves, and what stays your job.
The rest of the security page is `docs/security.md`.

## Middleware

`//templstack:middleware` (`docs/middleware.md`) covers, for its directory and
those below: pages with their layouts and error pages, endpoints (inside their
cross-origin protection), paths that name no page (as the error page picks
them), and procedures, streams, shards, resources and forms created by code
of the directory's package or of any package below it [`ui/middleware.go`, `ui/behind.go`]. A package without a chain of
its own is behind the chain of the nearest registered package above it by
import path, decided at run time: one the generator did not see (its only file
is for another system or behind a build tag, its directory is one the walk
skips, a nested module) is behind its directory's guard all the same
[`ui/middlewareunseen_test.go`]; the generator copies none of its markup into
the code of a page outside the guard.

Only that nearest chain runs: the chains of two route trees are never joined. A
tree can stand inside another's directory where the outer tree's walk does not
go (`admin/_tool`, a nested module). Once a directory of the inner tree has
middleware, the procedures, streams, shards, resources, forms and code modules
of the packages at or below it run the inner tree's chain and never `admin`'s.
Those of an inner package without one take `admin`'s, and only in a program that
holds the outer tree's handler too, which registers it. The inner tree's pages
and endpoints never run `admin`'s [`ui/middleware.go`: `chainFor`]. Your job:
repeat the guard at the root of the inner tree, with a marked function that
calls `admin`'s (`docs/middleware.md`).
The generator is stricter, but only about what it copies: it counts the
middleware of every route tree rooted at or above a package's directory within
its module, so a block or a view that one of them does not guard never holds the
markup of the package's components; it stays on the server, also while one of
those trees does not generate. That keeps markup out of public code and guards
no request [`internal/templgen/guards.go`, `internal/templgen/toolguard_test.go`].

In a route tree, a `middleware` or `attach` mark in a Go file the generating
build leaves out (a build tag, another system or architecture, cgo off) or in a
symbolic link is an error of generation, wherever it stands in the file, and so
is a `server` mark above its package clause, unless a file of the directory that
is read has one there too: the build that compiles the file would serve the
directory unguarded, or its pages' code to everyone. A middleware is accepted
only when a file of the same directory that the generator reads marks a function
of the same name with the same words (`guard_prod.go`, `guard_dev.go`); an
attach mark never is
[`internal/templgen/excludedguard_test.go`]. Your job: what each function
of the pair does. One that only calls `next` is accepted, and guards nothing in
the builds that compile it.

These misspellings of the mark are errors of generation, in such a file too:
`//templstack: middleware`, and, with at most one word after it, the mark with
white space after the slashes or before the colon, or in a block comment
[`internal/routes/middleware_test.go`: `TestMiddlewareMarkWithSpace`].
Any other (no colon, as `//templstack middleware`; another letter case, as
`// Templstack:middleware`; `// templstack:middleware` with more words after it)
is a comment: the directory is served unguarded, and nothing says so. Your job:
check that the guard is there (`docs/middleware.md`, "Is the guard there?"). The
middleware sees a path only in its canonical spelling: any other is redirected before the first middleware (`docs/routing.md`,
Requests). It does not cover that redirect, the browser files, `OPTIONS *`, or the mux's 405 on a page URL. Where the framework cannot
tell, it fails closed:

- the chain runs inside the call, shard and resource endpoints, and per name of
  a live connection and of each update of its names; in a program with
  route trees a second mount of `ui.Assets()` serves no name at all
  (`TestEntriesOutsideHandler`);
- a procedure or shard whose creating code belongs to packages of two
  different chains panics at start-up, and is refused (500) if the panic was
  recovered;
- a shard declared with `ui.Refreshes` renders for the request as
  middleware prepared it before the function ran, a resource for the
  cookies sent: a procedure or form that signs in, signs out or changes a
  role declares neither; it uses `cx.RefreshPage()` or a redirect;
- a shard declared with `ui.Refreshes` renders inside a call's or a form's
  answer only when the shard's middleware ran for that request, as for a
  page that places it; otherwise the browser asks for it with its own
  request, behind its middleware; a declared resource's sets run behind
  its own middleware against its endpoint's request (`docs/singleflight.md`).
  Arguments and signals are the visitor's: decide by the visitor, not the path;
- a page places a guarded shard only when the shard's middleware ran for its
  request; otherwise the render fails (500, logged);
- a redirect of the middleware to a runtime fetch passes the destination rule
  of redirects, or is a 500, logged;
- a middleware that hands on a request whose context does not derive from the
  one it got gives the request 500 (a page, an endpoint, a call or a shard
  request), logged; one that hands it on twice (a retry) runs the page,
  endpoint or procedure once, and the second hand-on answers 500, logged.

Attribution trusts the function names the runtime reports. The handler of
every tree panics at start when `ui`'s or the root package's functions do not
carry their import paths, as in a build that rewrites names; a rewrite of some
packages below the root only is not detected, so do not obfuscate names
[`ui/attribution_test.go`, `TestAttributionProvenForEveryTree`].

Procedures and shards belong where they are created: create them at package
level in the guarded package, or attach the package that creates them
(`//templstack:attach`). One declared in a package no tree attaches, or created
outside package initialization, belongs to no tree and no tree's handler
serves it (next section).

Risks: a middleware that decides by the path sees `/_templstack/call/NAME`,
`/_templstack/shard/NAME`, `/_templstack/resource/NAME` (each read of a page's
data request too) or `/_templstack/runtime-HASH/code-ID.js` for a call, shard,
resource request or section's code, and `/_templstack/shard/NAME` or
`/_templstack/event/NAME`, empty body, per name a live connection (`live`) or
an update of its names (`live/names`) checks, `r.PathValue` empty: decide by the
visitor's identity, and check access to a resource in the procedure from its
arguments. A middleware that reads the body consumes the call's arguments.

Code that runs in the browser (event handlers, reactive expressions, the
package functions they call, of any package, with every constant they read,
unexported functions and those of third packages included: `docs/functions.md`,
"Package functions" and "Functions of other packages") is served per
middleware: the code of packages with no middleware above them is in
`exprs.js`, public; the code of the packages behind a directory's middleware,
unless the middleware is marked `publiccode` (below), is one module served
behind that middleware's whole chain, so a visitor it refuses
never receives it (`docs/middlewarecode.md`, Code behind middleware). A page may
use a guarded package's interactive components only behind that package's
middleware; elsewhere the render fails (500, logged); its static components
render anywhere. Every visitor the middleware admits receives the code: nothing
secret belongs in template code. Still public, or outside the chain: `pages.js`,
the URL patterns of every page, guarded ones included; a module's name, a hash
of a package path that a request can confirm a guess of; the program's
stylesheet, built from the whole tree, guarded packages included; a guarded
package's function that a public handler calls, whose body is copied into
`exprs.js` (code follows the file that uses it); and the modules an
application's own service worker stores when it caches `/_templstack/`. A gate
that lets `/_templstack/` through by path serves the root's module to every
anonymous visitor: decide by the visitor. `//templstack:middleware publiccode`
marks a middleware that guards no code (a logger, one that resolves the
visitor): the code below it stays in `exprs.js`, public; the generator refuses
the word below a middleware that guards code. `ui.CodeRequest` tells a code
request by method and path alone, for skipping side effects, never for access.
The browser's HTTP cache keeps a
module (`private, no-cache`), so a later visitor of the same browser profile
can read it; a middleware that sets `Cache-Control: no-store` closes that, at
the cost of sending the module on every document load. Rate limits, loggers
and cookie-setting middleware run on code fetches too. A middleware that panics runs outside the page's recovery: `net/http`
aborts the connection, as for a wrapper around `Handler()`. Middleware compare
as functions when two chains are matched: the generated handler passes the
declared functions of the directive.

A refused name and an unknown name answer alike, and so do a guarded page and
a path that names no page, malformed requests included: `docs/securityanswers.md`,
Refused names, unknown names and pages. A directory's middleware sees every
method and both slash forms of its pages' addresses, with the page's pattern
and path values and a body bounded at 1 MiB, an endpoint's body unbounded
(`docs/middleware.md`); a guard needs no match on the path.

A procedure's call policy (`ui.Drop`, `ui.Latest`, `ui.Queue`) is applied by
the runtime in one page; the server serves every call it receives. Another
tab, a reload or a script calls as often as it likes, and a call the browser
replaced may still run on the server. A procedure whose effect must not
happen twice, such as a payment, enforces that itself: an idempotency key
sent as an argument, a database constraint, a check of the current state
[`ui/policy.go`, `ui/policy_test.go`: `TestPolicyNotEnforcedByTheServer`].

## Route trees and listeners

A program may serve several route trees, each `Handler()` on its own listener
(`examples/listeners`). Each handler serves only its own tree [`ui/tree.go`,
`ui/treeserve.go`]: another tree's name answers, byte for byte, as a name that
does not exist; a page that places another tree's shard, form or component
fails to render; a declaration outside every tree is served by no handler,
with a warning at the first request. What a handler serves, and each mistake
with its test: `docs/trees.md`. Plain HTTP and host names: `docs/listeners.md`.

Your job:

- Wrap every handler served over plain HTTP with `ui.Hosts(h, "host:port")`
  or `ui.PlainHTTP` [`ui/hosts.go`], a loopback listener too: a page of
  another site under a name that resolves to the listener's address (DNS
  rebinding) is same-origin to that name, so the cross-origin protection lets
  it call. Without the wrapper the framework only warns, once.
  `ui.HostsFunc` and `ui.PlainHTTPFunc` take a rule instead of a list: one
  that lets any host through gives up this protection. A session does not
  protect what is served before one exists: a rebinding page reads and calls
  every public page, procedure and form, the sign-in and a first-run setup
  included, from inside the network, and a sign-in it makes with a guessed or
  default password gives it a session under its own name; a rule by the
  client's address does not stop it.
- `ui.PlainHTTP` drops `Secure` and `__Host-` over plain HTTP: the session's
  token, every cookie and every page travel in clear, and anyone on the path
  can read or replace them. Without `__Host-`, another port of the same host
  name, and a sibling host name of the same domain, can also plant these
  cookies. Use it only on a network you trust (a LAN, a VPN). Behind a proxy
  that ends TLS use `ui.Hosts`: `r.TLS` is nil there, so `ui.PlainHTTP` would
  drop `Secure`.
- Give each listener its own host name: cookies ignore the port, so every
  listener of one host name receives and may overwrite the others' cookies,
  sessions and flash.
- Run where the executable can be read: the build value is one for every
  handler, and without the executable's digest a visitor of one tree could
  confirm a guess of another tree's page list or expressions.
