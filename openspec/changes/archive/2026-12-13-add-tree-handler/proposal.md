# Proposal

## Why

An application wants a second listener on the LAN, plain HTTP and without
cookies, that serves one page (`/p/{token}`), its endpoints and the runtime
files, and answers 404 for everything else of the program. Today the
generated `Handler()` serves only its own tree's pages, but everything under
`/_templstack/` is program-wide: the call, stream and shard endpoints, form
submissions, `pages.js` and `exprs.js` answer for every tree. The same
application keeps feature code in packages outside the route tree, so its
procedures, shards, streams and forms get no middleware: attribution reads
the creating stack, and a feature package is in no tree.

## What Changes

- The generated `Handler()` serves only its own tree: its pages, its page
  list, its expression code, and the procedures, streams, shards and forms
  that belong to it. Every other name gets the answer of an unknown name; a
  page that places another tree's shard or form, or writes a marker of an
  expression table the handler does not serve, fails (500, logged).
- A declaration created during package initialization belongs to the tree
  whose root package, or attached package, is the nearest above a package of
  its creating code; one created outside package initialization, or by an
  external test package, belongs to no tree. Code of two trees on one stack
  panics at start-up. At the first request, the declarations of no tree are
  logged once as a warning.
- New directive `//templstack:attach IMPORTPATH...` above the package clause
  of a route package: the named packages and those below them are served
  behind that directory's middleware and belong to its tree, with errors at
  generation and panics at start-up for every misuse.
- A tree's `exprs.js` holds its own tables and those of packages of no tree
  that it imports; its `pages.js` its own patterns. The build value and the
  stale check stay program-wide; a warning tells when the program digest is
  missing in a program of several trees.
- Each root package gains a generated `ServiceWorker(next, ui.Worker)`,
  whose build module lists that tree's `exprs.js` and `pages.js`, so a page
  of an older build keeps its own expression code from the cache.
- A refresh header names only shards the answering handler serves.
- New `ui.Hosts(next, hosts...)`: 403 for any `Host` not listed, against DNS
  rebinding; documented as required on plain HTTP listeners, with a warning
  once when a non-loopback plain HTTP request reaches an unwrapped handler.
- Documented and tested: two trees' handlers on two listeners; cookies are
  shared by every listener of one host name (one host name per listener); a
  plain HTTP listener stores no cookie and registers no service worker.
- **BREAKING**:
  - Declarations in packages outside their tree, or created outside package
    initialization (in `main.main`, in a request, in a test body), are
    served by no generated handler: 404, or a failed render.
  - In a program with a route tree, which includes a program that only links
    a route package, `ui.Page` and a hand-mounted `ui.Assets()` serve no
    procedure, stream, shard or form, `pages.js` as `null` and `exprs.js` as
    an empty table, and a reactive page rendered there answers 500; a warning
    is logged once.
  - `ui.ServiceWorker` panics in a program with a route tree: use the tree's
    generated `ServiceWorker`.
  - Every tree now proves at start that the build keeps function names: an
    obfuscated build of a tree without middleware, which works today, panics.
  - `ServiceWorker` becomes a reserved name in the root package; every tree
    must be generated again.

Migration: a declaration outside its tree now answers 404, and a page placing
its shard or form answers 500 with `ui: shard "NAME" is not served by this
route tree; attach its package with //templstack:attach`; the start warning
lists them all. Fix: one line, `//templstack:attach example.com/app/features/x`
above the package clause of the directory whose middleware should guard it
(the root for none), then generate again.

Not in this change: one declaration served by two trees, attaching a single
declaration, a per-tree stylesheet (a program has one).

## Capabilities

### New Capabilities

- `tree-isolation`: what a tree's handler serves, what belongs to a tree,
  unknown-name answers, placement and expression checks at render, refresh
  names, entries without a tree, per-tree `exprs.js` and `pages.js`, one
  build value, exclusive attachments, two listeners, plain HTTP listeners.
- `allowed-hosts`: the host allowlist wrapper and its warning.

### Modified Capabilities

- `routing`: the attach directive and its errors; the reserved name
  `ServiceWorker`; the generated handler's forms; the page list per tree;
  the attribution proof for every tree; what a tree without middleware
  generates.
- `procedures`, `shards`, `forms`: attached packages are behind the
  directory's middleware; declarations outside every tree are not served by
  a tree's handler.
- `client-navigation`: the page list of the serving handler; BUILD covers
  every tree's files.
- `service-worker`: the generated per-tree wrapper and its build module; no
  worker where the browser offers none.
- `sessions`: cookies follow the host name, not the listener.

## Impact

- Code: `ui` (new `tree.go`, `hosts.go`; `middleware.go`, `assets.go`,
  `pages.go`, `build.go`, `serviceworker.go`, `call.go`, `streamserve.go`,
  `shardserve.go`, `shardrefresh.go`, `formserve.go`, `form.go`), new test
  binary `ui/internal/treetest`, `ui/gen`, `ui/internal/link`, `rx/ref` and
  `internal/render` (marker check), `internal/routes` (new `emit_tree.go`;
  `routes.go`, `emit.go`, `emit_middleware.go`, `discover.go`, goldens and
  error cases), `internal/routes/handlertest`, `internal/templgen/routes.go`,
  the examples and `internal/integration` (attach directives, the tree's
  `ServiceWorker`).
- Docs: `docs/server.md`, `docs/routing.md`, `docs/security.md`,
  `docs/navigation.md`, `docs/reference.md`.
- No new dependency. Every tree must be generated again.
