# Design

## Decisions for the user

Decided:

- **A. Isolation is the default of every tree.** The generated `Handler()`
  serves only its own tree; there is no second handler. Breaking for
  programs whose declarations live outside their tree; they attach those
  packages (`proposal.md`, Migration).
- **B. `exprs.js` and `pages.js` are per tree.** The build value and the
  stale check stay program-wide (decision 8).

Awaiting confirmation (specs and tasks are written on the recommendation):

1. **Template files of packages in no tree (shared component packages).**
   Recommended (c): a tree's `exprs.js` holds its own tables plus those of
   packages of no tree that its root package imports, in any module
   (decision 7). A
   library used only by the desktop tree never reaches the phone listener; a
   library used by both serves both. Refused: (a) every tree serves every
   no-tree table (a library of one tree reaches the other listener); (b) no
   tree serves them (a library used by two trees cannot work, since
   attachments are exclusive). Affects "Expression code of a tree" in
   `tree-isolation`.
2. **`ui.Hosts`: optional or required?** Recommended: optional, required by
   the documentation on a plain HTTP listener, plus a warning once when a
   plain HTTP request from a non-loopback address reaches a generated
   handler that `ui.Hosts` does not wrap (decision 11). Refused: refusing
   such requests, since a handler behind a proxy that ends TLS sees no TLS
   either and cannot tell a LAN client from the proxy without trusting
   headers a client can forge. Affects "Without an allowlist" and "Plain
   HTTP without an allowlist is reported" in `allowed-hosts`.

## Context

See `proposal.md` for the motivation. Current state:

- Generated `Handler()` (`internal/routes/emit.go:123-149`, golden
  `internal/routes/testdata/golden/realui/routes_templstack.go:25-81`):
  `RefuseDevHost`, `Install`, `OPTIONS *`, clean-path redirect,
  `/_templstack/` to `ui.Assets()`, not-found check, mux. Page lists come
  from an `init` that calls `gen.RegisterPages`; no tree identity exists.
- `ui.Assets()` (`ui/assets.go:128`) answers calls, streams and shard
  requests from program-wide tables; forms are looked up in `checkForm`
  (`ui/formserve.go:75`), reached from a generated page's `POST` and from
  `ui.Page` (`ui/render.go:50-56` to `ui/formserve.go:105-121`).
- Expression tables: each generated template file's `init` calls
  `templstackui.RegisterScript(key, source)` and `ref.RegisterCaptures(key,
  types)` (`internal/templgen/rewrite.go:157-161`); `registerScript`
  (`ui/assets.go:49`) joins every table into one `exprs.js`; `rx/ref` checks
  a marker's captures against its key (`rx/ref/captures.go`).
- Attribution (`ui/middleware.go`): `attribute` records the packages of the
  creating stack (`callerPackages`, `:280`, which also reads `P.init` and
  `P.init.N` frames); `chainFor` picks the nearest registered package;
  `chain == nil` is public.
- BUILD (`ui/build.go:34-43`, `:124`) hashes the runtime modules,
  `exprs.js`, `pages.js` and the program digest, which it leaves out when the
  executable cannot be read.
- `ui.ServiceWorker` answers its two files before `next`
  (`ui/serviceworker.go:93-102`); the built-in worker serves `runtimeFiles`,
  `exprs.js` included, from its cache to pages of its build, which
  `browser/serviceworkerE2e.js` tests.
- Host checks: `refuseDevHost` (`ui/dev.go:48`) only in development mode;
  without `Sec-Fetch-Site`, `Origin` must equal `Host`
  (`ui/endpoint.go:98`).
- Cookies: `Path=/`, no `Domain`, `__Host-` and `Secure` outside development
  mode (`ui/cookie.go:25-29`); browsers ignore the port for cookies.
- Discovery reads only the Go files the generating build includes
  (`internal/templgen/routes.go:407`, `routeFiles`).
- `internal/routes/handlertest` serves only names declared inside its golden
  trees (`realui.probe`, `realguard.rename`), each through its own tree's
  handler; nothing there depends on names outside a tree.

## Goals / Non-Goals

**Goals:**

- A tree's handler serves nothing of another tree: no name, no page pattern,
  no expression code.
- Feature packages outside the tree get a directory's middleware, and every
  mistake in attaching them fails closed and, where it is silent today,
  leaves a sign.
- Membership is decided the same way on every run.

**Non-Goals:**

- A per-tree build value or stylesheet; one declaration in two trees;
  cookies or sessions on plain HTTP; host checks without an allowlist.

## Decisions

### 1. The tree is set by the generated handler

Every root package's generated file holds, after its chains:

```go
var templstackTree = templstackui.Tree(templstackui.TreeSpec{
	Name: "main", Path: "example.com/app/web",
	Pages:   []string{"/", "/p/{}"},
	Imports: []string{"example.com/app/components", "example.com/app/web/admin", ...},
})

func ServiceWorker(next http.Handler, w templstackui.Worker) http.Handler {
	return templstackui.TreeWorker(templstackTree, next, w)
}
```

`gen.Tree` replaces both the `init` that called `gen.RegisterPages` and
`gen.RootPackage`: it runs the attribution proof from the root package (now
for every tree), registers the tree, its page list and imports, aliases a
chain of `main` to the path, and re-resolves every item. `Handler()` calls
`r = templstackui.InTree(r, templstackTree)` right after `Install`, which
puts the tree under `treeKey{}` in the context before the browser files, the
mux, middleware and renders. `gen.RegisterPages` and `gen.RootPackage` stay
for files generated before.

Alternative refused: a second function (`TreeHandler()`), the first plan.
User decision A.

### 2. What belongs to a tree: package initialization only

`ui/tree.go` keeps the trees and the attachments by package in a registry
value (a struct with methods; the program uses one instance); `origin`
gains `tree`. An item belongs to a tree only when its creating stack holds a
package initializer frame (`P.init` or `P.init.N`, read by
`callerPackages`); then, for each package on the stack, the nearest
registered root or attachment above it by path segments gives the tree
(`main` matches a root registered as `main`). Two trees are a conflict: the
sentinel `conflicted`, served by no handler, then a panic naming the item
and both trees. Items are resolved when created and again on every tree or
attachment registration, so `init` order does not matter.

The rule reads only the item's own stack: no process-wide flag, so a test
creating a fixture in its body gets 404 alone and after other tests alike,
and a goroutine started at start-up gets no tree whatever the timing.
Refused: a "serving started" flag (the previous plan), whose outcome
depended on which request ran first.

External test packages run as `example.com/app/web_test`, not below the
root, so their items are in no tree. Refused: reading a `_test` suffix as
the package, which would let a real directory `web_test` beside `web` join
the tree. Fixtures go at package level in a test file of the package itself.

The author's view of an item created in `main.main` or later: the start
warning (decision 3) lists it only when it exists at the first request; it
gets 404 when called, and a page placing it fails with the message of
decision 4. The fix: declare it at package level.

### 3. Warnings for what is silent

- At the first request through a generated handler, one warning lists the
  procedures, streams, shards and forms of no tree, sorted, with the hint to
  attach their packages. Expression tables are never listed, so shared
  component packages do not warn on every start.
- The first answer of an entry without a tree in a tree program (decision 6)
  warns once, naming the path.
- With two or more trees and no program digest (decision 8), one warning.
- An unwrapped plain HTTP handler (decision 11), one warning.

The texts are in the specs. Each warning is once per process, behind a
`sync.Once`; it decides nothing.

### 4. One check, right after each lookup

`servedHere(ctx, kind, name)` is true when the context's tree is the item's.
Without a tree in the context it is true only in a program that registered
no tree. It runs right after the name lookup in `serveCall`, the stream
endpoint, `serveShard` and `checkForm`, with the answer of an unknown name at
that step, so another tree's upload form gets 404, not the 415 of a content
type check that follows (`add-file-uploads`). In `checkPlacement` and
`formPlaced` it runs before the `need == nil` return, with the message
`ui: shard "NAME" is not served by this route tree; attach its package with
//templstack:attach`. `writeRefresh` drops the names it refuses.

### 5. Markers of tables a handler does not serve

A component whose table belongs to one tree, rendered by another tree's
handler, would render on the server and be dead in the browser, since that
handler's `exprs.js` lacks the key. `internal/render` gains a hook
`ScriptServed(ctx, key) error`, set by `ui`, which `rx/ref` calls where it
writes a marker (beside `checkCaptures`, which already reads the key): a key
whose table that handler does not serve fails the render, logged, as a
shard placement does. In a tree program without a tree in the context, no
table is served, so a reactive page of `ui.Page` fails instead of going dead.

### 6. Entries without a tree serve nothing in a tree program

`ui.Page` mounted beside the handler and `ui.Assets()` mounted by hand carry
no tree. In a program with a route tree they serve no name, fail renders that
place a shard, render a form or write a marker, and serve `pages.js` as
`null` and `exprs.js` as an empty table; the runtime files still load; the
first answer warns. A program without route trees is served as today. A
program that only links a route package is a tree program: listed as
breaking.

Refused: serving the declarations of no tree there. A removed attach
directive turns a guarded feature package into one of no tree, which such an
entry would then serve without middleware.

Renders without a request (`ui.NewContext`) skip every tree check, with one
rule: nothing is served through them. Their output is HTML; a call, shard
request or form submission it causes reaches a handler, which checks the
name (decision 4). The middleware checks of placement keep their current
behavior.

Entry points, in the checklist of task 4.3: `ui.Page`, `ui.Assets()`,
`gen.Route`, `gen.RouteNotFound`, `gen.FormPost` (generated code only),
`ui.ServiceWorker` and the tree's `ServiceWorker` (serve no name),
`ui.NewContext` renders.

### 7. Expression tables per tree

`registerScript` calls `attribute("script", key)`, so a table gets its tree
by decision 2: the generated file's `init` is on its stack. A tree's
`exprs.js` holds the tables of its own packages and of packages of no tree
that the root imports.

"Imports" is computed by the generator from the type checker it already
runs on the root package with its generated files (`internal/gosrc`): the
import closure of the root, transitively and across module boundaries
(the root imports every route package and every attached package), reduced
to the packages that register expression tables (they import `ui/gen`) and
are outside the tree and its attachments; `routes.Output.WithImports` writes
it into `TreeSpec.Imports`. Membership is exact: a table of no tree is served
only by a tree whose root imports its package, whatever its module; a
package the root does not import is served by no tree, a third-party
library too. A package that belongs to another tree, attached or below its
root, is never included, even when imported: its components fail the render
check of decision 5. A stale generated file (a new import since the last
generation) leaves a table out, and the render check says so: generate
again. (Review finding: the earlier rule counted every package outside the
module as imported, which served a library of one tree, or a tree of
another module of the workspace, to every listener.)

### 8. Build value, stale check, page lists

BUILD stays one value per program: a hash over the runtime modules, the
program-wide `exprs.js` and merged page list, every tree's `exprs.js` and
`pages.js` (by root path, sorted), and the program digest. Every handler
announces and checks it, so `refuseStale` never loops between trees.
`pages.js` answers the tree's own list; the runtime needs no change: links
outside the list load as documents, so prefetch and in-place navigation stay
in the tree.

The value is opaque only with the digest. Without it (`ui/build.go:40`),
every input but the other trees' files is public to a visitor of one tree, so
the value can confirm a guess of another tree's page list, and of its
expression code where that is guessable. The program then warns once when
it has two or more trees.

### 9. Per-tree service worker

Each root package's `ServiceWorker(next, w)` calls
`ui.TreeWorker(tree, next, w)`: the wrapper answers its two files before
`next`, as today, so a sign-in middleware in `next` changes nothing, and its
build module lists that tree's `exprs.js` and `pages.js` with their
integrity. The guarantee stays: a page of build V gets V's `exprs.js` from
the cache after the server moved on, and a custom worker (`Worker.Source`)
still sees both files in `runtimeFiles`. A listener is its own origin, so
one worker serves one tree. In a program with a route tree,
`ui.ServiceWorker` panics when called, naming the tree's wrapper; programs
without trees use it as today.

Refused: dropping the two files from the module (the second plan: a page
could run a newer build's expressions until its first request answered
412); learning the tree from requests that passed through (the module could
be fetched before any page of a new process); listing every tree's hash
(it would confirm a guess of another tree's files).

The wrapper cannot see the tree of `next` before a request reaches it, and
`next` may be wrapped in middleware (`requireLogin`), so it is checked at run
time (review finding): the wrapper puts its tree in the request's context,
and `InTree` of another tree panics with a value the wrapper recovers; the
wrapper answers 500, logs once, and answers 500 to every later request, its
build module included. Chosen over a panic alone, which net/http recovers per
request, so later requests, and the build module, would still be served. A
build module fetched before the first request that reaches the handler is
still answered: a page announcing the worker is rendered by that handler, so
a browser registers nothing before the mistake is caught.

### 10. Attachments: a directive in the tree

```go
//templstack:attach example.com/app/features/share
package admin
```

Discovery reads it like `//templstack:group` (`packageDirective`). The
generator checks each path with a new `Config.Package` hook (filled in
`internal/templgen/routes.go` by scanning the module as `moduleImports`
does) and with `importChain`, and refuses a path at or above the root
(`chainFor` would put the directory's middleware on the tree's unguarded
directories and the module's other packages) and a directive in a file with
a build constraint (a file excluded on the generating machine is never read,
so the attachment would depend on where generation ran). The emitter (new
`internal/routes/emit_tree.go`) writes a blank import of each attached
package and, in `init`, `templstackui.Attach(templstackTree, templstackM2,
"example.com/app/features/share")`, with `nil` for a directory without a
chain. `Attach` and `Tree` check exclusivity against everything registered
before them, so the order of two trees' `init` does not matter; `Attach`
registers the chain through `registerChain(chain, pkg)` without own
middleware, and re-resolves.

Refused: `ui.Under("…/web/admin")` at the declaration (a string checked at
run time only; feature code naming route directories; a second place to
forget, refused in `add-middleware`, question 2); `ui.Under(admin.Chain)`
(import cycle); a directive in the feature package (the tree's generator
never reads it).

### 11. Host allowlist

`ui.Hosts(next, hosts...)` (new `ui/hosts.go`) compares the `Host` header with
the entries, ignoring ASCII case, the port included as sent (a browser sends
none for the scheme's default port, so such an entry has none), and answers
403 before `next` for any other, an empty `Host` included. Entries are ASCII
names (punycode, which browsers send), IPv4 addresses or bracketed IPv6
addresses in canonical form, with an optional port; no zone (browsers send
none), no trailing dot (`lan.example.` does not match `lan.example`, a
documented rule), checked when wrapping. `X-Forwarded-Host` is never read:
behind a proxy that rewrites `Host`, the check belongs on the proxy.
`Origin` needs no check of its own: with a listed `Host`, the cross-origin
protection already requires `Origin` to equal it (`ui/endpoint.go:98`).

`ui.Hosts` puts a marker in the request's context; the generated handler
warns once (outside development mode) when a request without TLS arrives
without the marker from an address that is not loopback, or from a loopback
address for a `Host` that is a name other than `localhost` (review finding: a
server on `127.0.0.1` reached by the visitor's own browser, as a desktop
application's, is the classic DNS rebinding target). An entry with the
scheme's default port is accepted and documented: `ui.Hosts` does not know the
listener's scheme, and HTTPS on port 80 is sent with the port. A proxy on the
same machine that rewrites `Host` to `localhost` triggers nothing; one that
passes the public name on, and a proxy on another machine, trigger the
warning once, silenced by wrapping the handler with `ui.Hosts` and the names
the proxy forwards.

### 12. Cookies, plain HTTP and two listeners

Cookies ignore the port, and `__Host-` binds none, so two listeners of one
host name share and can overwrite each other's cookies and sessions, also two
`localhost` ports in development mode. `docs/security.md` requires one host
name per listener; an end-to-end test on two `localhost` ports shows the
sharing. On plain HTTP outside `localhost`, the framework's `Secure` cookies
are not stored and `navigator.serviceWorker` is absent, which
`browser/workerRegister.js` already handles.

### 13. Tests of a process-wide registry

The registry is process-wide and cannot be reset: once a tree registers, a
`ui` test serving names declared in package `ui` would get 404. So:

- `ui` unit tests of `tree.go` use their own registry value, never the
  program's, and register no tree;
- behavior with real trees lives in a separate test binary,
  `ui/internal/treetest`, whose packages `web`, `lan` and `features` call
  `gen.Tree` and `gen.Attach` as generated code does;
- the existing `ui` and `rx/ref` tests stay a program without trees, and
  `internal/routes/handlertest` keeps working (Context).

Refused: a reset reached through `ui/internal/link` for tests only. It would
put code into the production registry that only tests may call.

## How each mistake fails closed

- **Declaration outside the tree, attach forgotten or removed:** 404 on every
  tree's handler, render failure where placed, a warning at the first
  request.
- **Declaration created outside package initialization:** no tree, 404, the
  same on every run.
- **Typo in an attach path:** error at generation; a package removed later
  fails to compile at the blank import.
- **Attach at or above the root, inside the tree, nested, duplicate, `main`,
  not importable, in a constrained file:** errors at generation.
- **Attachments overlapping another tree:** panic at start-up, either order.
- **Attached package with other middleware:** the existing panic of
  `registerChain`.
- **Two trees on one stack:** panic; recovered, `conflicted`, never served.
- **Build that rewrites function names:** every tree panics at start.
- **Entry used without a tree in a tree program:** serves no name, fails
  reactive renders, warns once.
- **Component of another tree, or of a library the tree does not import:**
  the render fails, naming the key.
- **`ui.ServiceWorker` in a tree program:** panics, naming the tree's
  wrapper.
- **Middleware that drops the context:** lookups run before middleware;
  pages behind a chain already get 500 from `serveTarget`; the tree is set
  inside the generated handler, so an outer wrapper cannot drop it.
- **Probing names:** another tree's name gets an unknown name's status at the
  same step.
- **Rebound host name:** 403 under `ui.Hosts`; without it a warning on the
  first non-loopback plain HTTP request.
- **Stale generated file:** registers no tree (its items are in no tree:
  404), or lacks a new import (its tables fail the render check).

## Risks / Trade-offs

- [Breaking for feature packages] Calls answer 404 until attached. → The
  start warning names them; migration in `docs/routing.md`.
- [Lazy declarations] An item created in `main.main` or later is in no tree
  and served by no generated handler. → Closed; the 404 or the render's
  message tells, and the documentation says to declare at package level.
- [Package used by two trees] It can be attached to one only. → Documented:
  split it.
- [Build value without the digest] It can confirm a guess of another tree's
  files. → Warning at start; deploy where the executable can be read.
- [Concurrent changes] `add-file-uploads`, `add-form-stay-flash-reset` (its
  stay refresh must filter names too), `add-form-rows` edit `ui/form.go` and
  `ui/formserve.go`; `add-expression-functions` edits `ui/assets.go` and the
  tables; `add-test-helpers` serves handlers in tests and should use the
  tree's handler. → Build after them, or rebase.

## Migration Plan

Generate every tree again. For each name in the start warning, add
`//templstack:attach PATH` above the package clause of the guarding directory
and generate again; move declarations made in `main.main` or later to package
level. Replace hand-mounted `ui.Page` or `ui.Assets()` in tree programs with
the tree's handler, and `ui.ServiceWorker` with the tree's `ServiceWorker`.
Wrap every plain HTTP listener in `ui.Hosts`. Rollback: revert and generate
again.
