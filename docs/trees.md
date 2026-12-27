# Route trees

A route tree is the directory that holds `app.templ` and everything below it
(`docs/routing.md`). This page covers what a tree's handler serves, how a
package outside the tree is attached to it, and the move to isolated trees.
Examples are the route trees of `internal/routes/testdata/golden` (`golden/NAME`
below) and `examples/listeners`. Two trees on two listeners, `ui.Hosts` and the
host names are in `docs/listeners.md`.

## Attaching packages outside the tree

Feature code often lives outside the route tree, in `features/ban`. Its
procedures, streams, shards, resources and forms belong to no tree, so no tree's handler
serves them, until a directory attaches the package:

```go
//templstack:attach example.com/app/features/ban

package admin
```

The directive goes above the package clause of any file of the directory whose
middleware should guard the package, the root for none, and names one or more
import paths. The attached package, and every package below it, then belongs
to the tree and is served behind that directory's middleware
(`golden/attach`; `TestAttachedPackages` in `ui/internal/treetest`). The
generated handler imports it, so its declarations exist before the first
request, and calls `gen.Attach` from `init`.

Errors at generation, at the directive (`testdata/errors/attach`): no path; a
near spelling (`// templstack:attach`: `docs/reference.md`, "Directives"); not
above the package clause; in a file with a build constraint, or whose name has
a system or architecture (`attach_linux.go`), since the attachment would
depend on where generation ran, or in any other Go file the generator does not
read (`import "C"` with cgo off, a symbolic link): no file beside it makes up
for it, unlike a middleware's (`docs/middleware.md`); a path that is no package of the module
(`no package of the module M has this import path`), a package `main`, one
below an `internal` directory that does not hold the root, one that imports
the root (naming the import chain); one at or above the root (`the attachment
would cover the tree itself`) or inside the tree (`the package is already in
the tree`); one given twice, or below or above another the tree attaches. At
start-up, two trees that attach one package, or packages one below the other,
or a package inside or above another tree's root, panic, naming the packages
and both trees, whichever registers first (`TestTreeExclusiveAttachments`). A
package attached to one tree cannot serve another: split it.

## What a handler serves

A tree's `Handler()` serves its pages, the runtime's files, its own page list
(`pages.js`) and expression code (`exprs.js`), and only the procedures,
streams, shards, resources and forms that belong to its tree; a live
connection, at its start (`/_templstack/live`) and at each update of its names
(`/_templstack/live/names`), keeps only the live shards and server events of
its tree, each past its own chain. A declaration belongs to a
tree when it is created during package initialization by code of the root
package, of a package below it, or of an attached package, the nearest root or
attachment above deciding; one created in `main.main`, in a request or in a
test body, or by an external test package (`package web_test`), belongs to no
tree on every run. Code of two trees on one creating stack panics at start-up.
Every other name answers as a name that does not exist (404), and a page that
places another tree's shard or form, or a component whose expressions its
handler does not serve, fails with 500 ("How a mistake fails", below).

A tree's `Serves(r)` tells an application with a router of its own whether
`Handler()` has something of its own for r's path (`docs/routing.md`), for that
tree only.

`exprs.js` holds the expression tables of the tree's own template files and of
those of no tree whose package its root imports, directly or through other
packages, in any module (`TreeSpec.Imports`, which `templstack generate`
computes from the type checker's import graph of the root with its generated
file: the packages outside the tree that register tables); never one of a
package the root does not import, a third-party library or another module of
the workspace included, and never one of another tree
(`TestTablePackagesAcrossModules`, `TestExpressionCodeOfATree`). The tables of
a package at or below a directory with middleware are not in it, unless the
middleware is marked `publiccode`: each such directory's code is a module of the tree, `code-ID.js` in the runtime
directory, served only behind that directory's middleware
(`docs/middlewarecode.md`, Code behind middleware); another tree's handler answers
its name as an unknown file (`TestCodeModuleOfATree`).

## How a mistake fails

A tree's `Handler()` serves only its own tree [`ui/tree.go`,
`ui/treeserve.go`]. How each mistake fails closed, with the test that shows it
(`ui/internal/treetest` unless named otherwise):

- Declaration outside the tree, its attach directive forgotten or removed: 404
  on every tree's handler, a failed render where it is placed, and a warning
  at the first request (`TestOtherTreesNamesAnswerAsUnknown`,
  `TestPlacementOfOtherTreesDeclarations`, `TestDeclarationsOfNoTreeReported`,
  `internal/routes/handlertest`: `TestTreesOnTwoServers`).
- Shard or form of another tree (by its root or by attachment) placed on a
  page: the render fails, logging `ui: shard "NAME" is not served by this
  route tree: it belongs to route tree PATH, and a declaration is served by
  one tree only; move it to a package of this tree, or to a package this tree
  attaches` (`TestPlacementOfOtherTreesDeclarations`).
- Declaration created outside package initialization (in `main.main`, a
  request, a test body, a goroutine started by `init`): no tree, 404, the same
  on every run (`TestDeclaredOutsideInitialization`, `ui/tree_test.go`:
  `TestTreeMembership`).
- Typo in an attach path, attach at or above the root, inside the tree,
  nested, duplicate, `main`, not importable, in a constrained file: errors at
  generation (`internal/routes/testdata/errors/attach`); a package removed
  later fails to compile at the generated import.
- Attachments overlapping another tree, either order: panic at start-up
  (`TestTreeExclusiveAttachments`).
- Code of two trees on one creating stack: panic; if recovered, served by no
  handler (`TestTreeTwoTrees`).
- Build that rewrites function names: every tree panics at start
  (`TestAttributionProvenForEveryTree`).
- Entry used without a tree's handler in a tree program (`ui.Page`, a
  hand-mounted `ui.Assets()`): serves no name, `pages.js` as `null`, an empty
  `exprs.js`, fails reactive renders, warns once (`TestEntriesOutsideHandler`).
- A component of another tree, or of a library the tree does not import: the
  render fails, naming the table's key (`TestExpressionTablesNotServedAtRender`).
- `ui.ServiceWorker` in a tree program: panics, naming the trees' wrappers
  (`TestTreeServiceWorker`).
- A wrapper around the handler (`http.StripPrefix`, `http.TimeoutHandler`, an
  outer mux) or a forged tree: the tree is set inside the generated handler,
  and a tree the program did not register serves nothing
  (`TestWrappedHandlers`, `TestForgedTree`, `TestTreeServed`).
- Probing names: another tree's name gets, byte for byte, the status, body and
  headers of an unknown name at the same step, after the checks that read no
  declaration and before any that does (`TestOtherTreesNamesAnswerAsUnknown`).
- A refresh header names only shards the answering handler serves
  (`TestRefreshNamesOfOtherTreesDropped`).

Entry points in a program with a route tree, and what each serves:

| Entry | Serves |
| --- | --- |
| the tree's `Handler()` (`gen.Route`, `gen.RouteNotFound`, `gen.FormPost`, its `gen.Assets()`) | its tree only (`TestOtherTreesNamesAnswerAsUnknown`) |
| `ui.Page` beside the handler | its page; no name, no reactive marker (500), warns once (`TestEntriesOutsideHandler`) |
| `ui.Assets()` mounted by hand | the runtime files; no name, `pages.js` `null`, empty `exprs.js` (`TestEntriesOutsideHandler`) |
| the tree's `ServiceWorker` | its two files, listing the tree's own `exprs.js` and `pages.js` under their content names, never a code module; no name (`TestTreeServiceWorker`, `TestWorkerListsNoModule`) |
| `ui.ServiceWorker` | panics (`TestTreeServiceWorker`) |
| `ui.NewContext` renders | HTML only; no tree check, the middleware check of a placed shard applies; what its output calls reaches a handler that checks the name (`TestRendersWithoutARequest`) |

A program without route trees serves every name as before (the tests of
package `ui`).

## Migrating to isolated trees

Generate every tree again: `ServiceWorker` is now a name the root package may
not declare. What changes:

- A procedure, stream, shard, resource or form declared outside its tree, or created
  outside package initialization, answers 404 on every tree's handler; a page
  that places its shard or renders its form answers 500, logging `ui: shard
  "NAME" is not served by this route tree; attach its package with
  //templstack:attach`. The first request logs every such name once: `ui: these
  procedures, streams, resources, shards and forms belong to no route tree, so
  no route handler serves them: NAMES; attach their packages with
  //templstack:attach`.
  The fix is one line, `//templstack:attach example.com/app/features/x` above
  the package clause of the directory whose middleware should guard it (the
  root for none), then generate again; move declarations made in `main.main`
  or later to package level.
- In a program with a route tree, a hand-mounted `ui.Page` or `ui.Assets()`
  serves no procedure, stream, shard, resource or form, `pages.js` as `null` and
  `exprs.js` as an empty table, and fails a page that writes a reactive
  marker; the first answer logs a warning. Serve the tree's `Handler()`.
- `ui.ServiceWorker` panics in a program with a route tree: wrap with the
  tree's generated `ServiceWorker(Handler(), ui.Worker{...})`.
- Every tree proves at start that function names are kept: an obfuscated build
  of a tree without middleware, which worked before, panics.
