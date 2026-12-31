# guarded-code Specification

## Purpose

Decides which translated code (event handlers, reactive expressions, the
package functions they call and the constants they read) a visitor receives:
the code of a section behind middleware reaches only the visitors that
middleware admits, and the browser loads it before it binds.

## Requirements

### Requirement: Code split by middleware group
A tree's tables SHALL be grouped by the innermost directory at or above the
table's package whose middleware guards code (its group): every middleware
but one marked `publiccode`. A package below it without middleware of its
own is in that group. Tables of no group SHALL be in `exprs.js`. The tables
of each group SHALL be one code module, served at
`/_templstack/runtime-HASH/code-ID.js`, ID the first 24 hexadecimal digits of
the SHA-256 of the group's package path.

#### Scenario: One guarded section
- **WHEN** `admin` has middleware, and the root and `admin` hold reactive expressions
- **THEN** `exprs.js` holds the root's table, and the module of `admin` holds the table of `admin` and not the root's

#### Scenario: Nested groups
- **WHEN** the root has middleware, `account` has middleware and `account/admin` has middleware
- **THEN** the root's, `account`'s and `account/admin`'s tables are in three modules, and `exprs.js` holds none of them

#### Scenario: Package below a group
- **WHEN** `admin` has middleware and `admin/users` has none of its own
- **THEN** the tables of both are in the module of `admin`

#### Scenario: Chain registered after the table
- **WHEN** a table registered before its package's chain, and `exprs.js` was served meanwhile
- **THEN** the next `exprs.js` no longer holds it, and its module does

#### Scenario: Tree without middleware
- **WHEN** no directory of a tree has middleware
- **THEN** `exprs.js` holds every table it held before, byte for byte, and no code module exists

#### Scenario: Public-code root
- **WHEN** the root's middleware is marked `publiccode` and `kit` below it has none of its own
- **THEN** `exprs.js` holds the root's and `kit`'s tables, byte for byte as without the root's middleware, and no module of the root exists

#### Scenario: Guard below a public-code root
- **WHEN** the root's middleware is marked `publiccode` and `members` has middleware
- **THEN** the module of `members` holds its table and is served through the root's middleware and that of `members`

#### Scenario: Page of a public-code root
- **WHEN** a page of a `publiccode` root that uses only the root's tables loads as a document
- **THEN** its table names no module and its head preloads none

### Requirement: Code module served behind its middleware
A request for a code module SHALL be answered only through the whole chain of
its group, from the root's middleware to the group's own. What the chain
answers without handing the request on SHALL be sent as written, a redirect
not translated, but with `Cache-Control: no-store` unless the chain set a
`Cache-Control`, also when the chain writes nothing or only flushes: the
address ends in `.js`, which a shared cache may keep by its name alone, and
would answer the visitors the chain admits with one visitor's refusal. An
answer the chain makes with `ui.ErrorPage` is the framework's failure,
`no-store` whatever the chain set ("Every failure answer is no-store" of `routing`). The
same SHALL hold for a guarded view module. The writer the chain is given SHALL
still be an `http.Flusher` and an `http.Hijacker`, as the one underneath. A
name of no module of the handler's tree, or another tree's module, SHALL get
the plain 404 with `Cache-Control: no-store` and without the server's build,
which is the answer of a guard's `ui.ErrorPage(w, r, 404)` for an existing
module: a module's name is a hash of its directory's import path, which anyone
can compute, so an unknown name and a refused one must answer alike. A method
other than GET and HEAD SHALL get that same 404, before the name is looked up
and before any middleware runs, with no 405 and no `Allow`, so the method
tells nothing. That 404 carries no `ETag`, `Vary` or `Content-Encoding`, which
the module's own answer sets. A guard's bare `http.NotFound` SHALL answer as
the unknown name too.

#### Scenario: Refused visitor
- **WHEN** a visitor the middleware of `admin` refuses with 303 to `/signin` requests the module of `admin`
- **THEN** the answer is that 303 with its `Location`, and holds none of the module

#### Scenario: Unknown name
- **WHEN** `code-` and 24 hexadecimal digits that name no module of the tree are requested, and a guard refuses an existing module with `ui.ErrorPage(w, r, 404)`, for `GET` and `HEAD`, also with `If-None-Match` or `Accept-Encoding: gzip`
- **THEN** both answers are 404 with the same body and the same headers (`Cache-Control: no-store`, no `X-Templstack-Page`, no `ETag`, `Vary` or `Content-Encoding`) (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`)

#### Scenario: Another method
- **WHEN** a code module's address, an unknown name's, one its guard refuses and one its guard hands on, is requested with `POST`, `PUT`, `DELETE`, `OPTIONS` or `PATCH`
- **THEN** every answer is that 404, with no `Allow`, the one its guard hands on included (`ui` `TestAlikePairsCarryTheBuildHeaderAlike`; `ui/internal/codetest` `TestModuleAnswer`)

#### Scenario: A guard's bare 404
- **WHEN** a guard refuses a code module with `http.NotFound`
- **THEN** its answer is the unknown name's, status, body and headers, `Cache-Control: no-store` included (`ui` `TestModuleRefusedWithHTTPNotFoundAnswersAsUnknown`)

#### Scenario: Unknown name through a handler
- **WHEN** a code name no module has, or a module's name outside the runtime directory, is requested
- **THEN** the answer is 404 with `Cache-Control: no-store` (`ui/internal/codetest` `TestUnknownModule`)

#### Scenario: The chain's own answer is never stored
- **WHEN** a view's guard redirects to a sign-in page, answers 403, writes nothing or only flushes, for `GET` and `HEAD`
- **THEN** each answer carries `Cache-Control: no-store` alone (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)

#### Scenario: A Cache-Control of the chain stays
- **WHEN** the guard answers 401 with `Cache-Control: private, max-age=5`, and another request it hands on
- **THEN** the first keeps that header alone and the module is `private, no-cache` (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)

#### Scenario: The writer a chain sees
- **WHEN** a middleware of a module's chain asserts `http.Flusher` and `http.Hijacker` on its writer
- **THEN** both assertions hold (`ui` `TestModuleRefusalOfTheChainIsNeverStored`)

### Requirement: Caching of a code module
A code module SHALL be sent as `text/javascript` with `Cache-Control:
private, no-cache`, or with the `Cache-Control` the chain set when it holds
`no-store`, gzip-compressed when accepted, with its ETag. A 304 SHALL be
answered only after the chain handed the request on.

#### Scenario: Admitted visitor
- **WHEN** a visitor the middleware admits requests the module
- **THEN** it is sent with `Cache-Control: private, no-cache` and an ETag, after the chain ran once

#### Scenario: Revalidation of a signed-out visitor
- **WHEN** a signed-out visitor sends `If-None-Match` with the module's ETag
- **THEN** the chain's refusal is the answer, not 304

### Requirement: Code a refused visitor receives
No answer that a visitor can get without passing a group's chain (a public
page, `exprs.js`, `pages.js`, the runtime's files, the service worker and its
build module, the stylesheet, an error page) SHALL hold any of that group's
code.

#### Scenario: Constant of a guarded handler
- **WHEN** a handler of `admin` holds a string constant no other code holds, and a visitor refused by the middleware of `admin` fetches every one of those answers and the module's address
- **THEN** none of them holds the constant, and with the middleware's approval the module does

### Requirement: Service worker and code modules
The service worker's build module SHALL list no code module among its files
or integrity values, so a code module is never precached nor served from the
worker's cache.

#### Scenario: Worker of a tree with a guarded section
- **WHEN** a tree with a code module serves its worker build module
- **THEN** it names `exprs.js` and `pages.js` and no `code-` file

### Requirement: Guarded code needs its middleware
A render for a request SHALL fail as a failing component does, logging
`ui: the expressions of FILE are behind the middleware of PACKAGE, which did
not run for this request: move the component to a package outside that
middleware, or render it only behind it`, when it writes a marker of a table
whose group's chain the request has not passed. A render without a request
SHALL skip this check.

#### Scenario: Guarded component on a public page
- **WHEN** a public page renders a component of `admin` that holds a reactive expression
- **THEN** the page answers 500 and the log holds the message naming the component's file and `admin`

#### Scenario: Deeper page of the same group
- **WHEN** a page of `admin/users` renders a component of `admin`
- **THEN** the page renders

#### Scenario: Another section
- **WHEN** a page of `staff`, behind other middleware, renders a component of `admin`
- **THEN** the page answers 500

### Requirement: Middleware passed so far
A request SHALL count as having passed each middleware that handed it on, in
order from the root, also when a later middleware renders a page to refuse
it.

#### Scenario: Refusal page of a middleware
- **WHEN** the middleware of `admin`, below a root with middleware, renders a refusal page whose layout uses the root's handlers
- **THEN** the page renders; were it to use a component of `admin`, it would fail

### Requirement: Answers name the code they use
A page or shard answer SHALL name in its signal table, as member `m`, the
code modules whose tables its markers use, sorted, each once; the table SHALL
be written when only `m` is not empty. An answer that uses no module SHALL be
the same as before this change.

#### Scenario: Page of a guarded section
- **WHEN** a page of `admin`, below a root with middleware, uses tables of both
- **THEN** its table names the two modules

#### Scenario: Shard of a guarded section
- **WHEN** a shard of `admin` renders again
- **THEN** its answer's table names the module of `admin`

### Requirement: Preload of a page's code
A page answer outside a navigation in place SHALL carry in its head, after
the runtime's preload links, a `<link rel="modulepreload">` with the
render's nonce per code module its table names. These links SHALL NOT count
in the head digest.

#### Scenario: Document answer
- **WHEN** a page of `admin` is requested as a document
- **THEN** its head preloads the module of `admin`

#### Scenario: Navigation answer
- **WHEN** the same page is fetched for a navigation in place
- **THEN** its table names the module and its head has no preload link

#### Scenario: Head digest across sections
- **WHEN** a page of `admin` and a public page have the same head markup
- **THEN** their head digests are equal

### Requirement: The browser loads a section's code before it binds
The runtime SHALL load every code module an answer's table names, once per
document, before it binds any marker of that answer: at start-up beside
`exprs.js`; before the swap of a navigation in place, a prefetched page, a
traversal or a refresh of the page; before a shard answer (request, deferred
or lazy load, poll, live update, refresh) replaces content. A name other than
`code-`, 24 lowercase hexadecimal digits and `.js` SHALL make the table
malformed.

#### Scenario: First load of a guarded page
- **WHEN** a page of `admin` loads as a document
- **THEN** the module is requested once, the bindings start after it loaded

#### Scenario: Navigation into a section
- **WHEN** a visitor on a public page follows a link to a page of `admin`
- **THEN** the module is requested once before the new body is shown, and the page binds

#### Scenario: Shard answer that uses a new module
- **WHEN** a shard answer names a module the page has not loaded
- **THEN** it is loaded before the content is replaced

### Requirement: A section's code that fails to load
A code module that fails to load SHALL be remembered as failed for the
document. At start-up the page SHALL reload as for a failed `exprs.js`, unless
the server of the page's build is shown to have refused the module at its
address (a 4xx or a redirect: capability `browser-runtime`, requirement "A
start-up module that fails to load reloads once"), when the page SHALL stay
unbound without a reload; a navigation SHALL load the destination as a
document and send no probe; a shard answer SHALL fail with the text `update failed`, its content unchanged. A shard answer
superseded while its modules load SHALL change nothing.

#### Scenario: Module refused during a navigation
- **WHEN** the module's request is refused while a navigation into `admin` is under way
- **THEN** the destination loads as a document

#### Scenario: Module refused for a shard answer
- **WHEN** the module a shard answer names fails to load
- **THEN** the shard's failed text is `update failed` and its content stays

#### Scenario: Module refused at start-up
- **WHEN** the module a page names fails to import at start-up, `exprs.js` loaded, the server answers the build probe with the page's build and the module's own address with 403
- **THEN** the page does not reload and stays unbound (`browser/test/runtime.gone.test.mjs`: `a code module that fails at start-up: the module answers 403`)

#### Scenario: Module failing after start-up
- **WHEN** a code module fails to load after start-up, through `loadCode`, as for a navigation or a shard
- **THEN** no probe is sent and the page does not reload (`browser/test/runtime.gone.test.mjs`: `a code module that fails after start-up, for a navigation or a shard, sends no probe`)

### Requirement: Code request recognition
`ui.CodeRequest(r)` SHALL be true exactly for a GET or HEAD whose path is a
code module's or a page view's address as the handler serves it, a name of
no module included, by the test the handler routes with.

#### Scenario: Module address
- **WHEN** a GET or HEAD of `/_templstack/runtime-HASH/code-ID.js` is asked about
- **THEN** it is true

#### Scenario: View module address
- **WHEN** a GET or HEAD of `/_templstack/runtime-HASH/view-X.js` is asked about
- **THEN** it is true; a POST or an escaped spelling is false

#### Scenario: Other framework paths
- **WHEN** a runtime file, `exprs.js`, `pages.js`, a call, a shard, a stream, the live path, the worker, the stylesheet, a form post, or another method on a module address is asked about
- **THEN** it is false

### Requirement: What a middleware sees of a code request
A middleware SHALL see a code request with the module's path, no path
value, and the pattern the request arrived with, never a page's.

#### Scenario: Handler as the server's handler
- **WHEN** a module of `members` is requested from `Handler()` directly
- **THEN** the root's middleware sees `r.Pattern` empty, the module's path and `ui.CodeRequest` true

#### Scenario: Handler below an outer mux
- **WHEN** an outer mux routes `/` to `Handler()`
- **THEN** the middleware sees `r.Pattern` `/`

### Requirement: Blocks and views of other packages' components behind middleware
A block that renders a component of another package whose code is behind
middleware that guards code, when the block's package is not under that
middleware for every page, SHALL stay rendered once on the server, with a
warning that names the middleware (`calls kit.Counter, whose expressions are
behind the middleware of P, which does not run for every page of this
package`, and for a component that refers to no table, `calls kit.Plain of the
package K, whose code is behind the middleware of P, which does not run for every
page of this package: its markup would be public`) and the place of the call;
the file of such a block SHALL have no `RegisterUses` for the guarded package. A page's view that calls such a component SHALL stop, with `which is
not the code group of the page's view` (a component with tables) or the
`guardedCode` stop (a component without), unless the page is in the guard's code
group. A block that renders a component of another package SHALL check, where it
opens, that the request may load each of the tables of that package it uses, and
fail as a guarded shard does when it may not, wherever its branches stand.

#### Scenario: A block behind the guard
- **WHEN** `admin/page`'s block renders `admin/kit.Counter` and `admin` is behind middleware that guards code
- **THEN** the block builds and `RegisterUses` registers `kit`'s table

#### Scenario: A public block that calls a guarded component
- **WHEN** a public package's block calls `kit.Counter` of `admin`, and another block of it calls `kit.Plain`, which refers to no table
- **THEN** both stay on the server, each with its warning, the file has no block and no `RegisterUses`, and no public page fails (`internal/templgen` `TestForeignGuarded`)

#### Scenario: A view of a public page
- **WHEN** a public page's view calls `kit.Counter` of `admin`
- **THEN** the page has no view and its verdict says the middleware is not the code group of the page's view, while `admin/page.Board` has a view

#### Scenario: A block opens behind a middleware the request did not pass
- **WHEN** a block renders a component whose table is behind middleware that refused the request
- **THEN** the block fails with `rx: block ... renders components of another package: behind the middleware of ...`

### Requirement: A guarded package's component is copied into no view or block its middleware does not guard
The markup of a component is code of its package, with markers or without. A
page's view or a block that calls a component of another package whose code
middleware guards SHALL stop unless that middleware runs for every request that
loads it: a view served through a group at or below the guard, a block of a
package served at or below it. The stop SHALL have its own class, `guardedCode`,
and read `calls kit.Plain of the package P/admin/kit, whose code is behind the
middleware of P/admin, which does not guard the view of this page: its markup
would be public; mark the page //templstack:server REASON to render it on the
server only, move the component to a package outside that middleware, or put
this package behind it`; for a block the warning says `which does not run for
every page of this package: its markup would be public`. A page behind the same
middleware, and one behind a guard nested below it, SHALL keep its view; a page
whose view is not served through the component's guard (one below it) SHALL
stop. The server SHALL render the component anywhere, as before. A block of a
component marked `//templstack:server` SHALL stay a block, its markup in the
file's table, and no registration SHALL hold the component's own static markup.

#### Scenario: A public page and a static guarded component
- **WHEN** `public.Static` calls `kit.Plain` of `admin/kit`, which has no marker, `admin/page.Same` and `admin/inner.Nested` call it, and `admin/page.Below` calls `ikit.Inner` of `admin/inner/ikit`
- **THEN** `public.Static` has no view and its stop, class `guardedCode`, is the text above; `admin/page.Same` and `admin/inner.Nested` have views that hold the component's markup; `admin/page.Below` stops by the middleware of `admin/inner` (`internal/templgen` `TestOpenGuardedStaticComponentInPublicView`)

#### Scenario: A marked component's block
- **WHEN** a component of `admin/kit` is marked `//templstack:server` and has an `if` whose header reads state
- **THEN** the file's table holds the block's script, and no registration holds the component's static markup (`internal/templgen` `TestOpenMarkedComponentBlockInTable`)

### Requirement: A guarded component's handle read without a marker is refused outside the guard
A component of a package behind middleware that guards code, which reads a
handle of its package where a variable is declared (a resource read, with no
marker and so no entry in its file's table), SHALL be refused where the guard
does not run, as one whose read is a marker is: a page outside the guard SHALL
have no view, directly (`kit.Profile`) and through a component that renders it
(`kit.Card`), with `calls kit.Profile, whose expressions are behind the
middleware of P/admin, which is not the code group of the page's view`, and a
block there SHALL stay on the server with the warning of "Blocks and views of
other packages' components behind middleware".

#### Scenario: A resource read in a guarded component
- **WHEN** `public.Reads` calls `kit.Profile`, `public.Through` calls `kit.Card`, which renders it, `public.Static` calls `kit.Plain`, and a block of `teaser.templ` calls `kit.Profile`
- **THEN** the three pages have no view, with the stop above for the first two and, for `Static`, a stop that starts `calls kit.Plain of the package P/admin/kit, whose code is behind the middleware of P/admin`, and the generator prints one warning, `teaser.templ:12:5: reads state but is rendered once on the server; the browser cannot render it again because its body calls kit.Profile, whose expressions are behind the middleware of P/admin, which does not run for every page of this package` (`internal/templgen` `TestGuardedHandleWithoutMarker`)

### Requirement: The chain of a root named main guards its import path
The chain a route tree whose root package is named `main` registers under the
key `main` SHALL also guard the root's import path, whichever of the chain and
the tree registers first (Go's package-level initialisation order decides, and
depends on file names). In either order a procedure, form, resource, shard,
stream, server event or expression table SHALL be behind the root's chain when
it is created by the root's own code named by its import path (a test binary
names a root package `main` so), by code of a package below the root that has no
chain of its own (a package the generator did not see), or by frames that name
both `main` and the import path. The root's own expression tables SHALL be in
the code module of `main`, not in `exprs.js`. An item created before the second
of the two registers SHALL be resolved again when it does.

#### Scenario: The chain registers first
- **WHEN** the chain registered as `main` registers, then the root's import path `example.com/mainroot` is recorded, and the root's code creates a procedure, a form, a resource and an expression table named by that path
- **THEN** each is behind the chain of `main`, and the table is in the code module of `main` and not in `exprs.js` (`ui` `TestMainRootChainEitherOrder`, the case `chainFirst`, the rows `procedure`, `form`, `resource` and `table`)

#### Scenario: The tree registers first
- **WHEN** the root's import path is recorded, then the chain registers, and a procedure of the root was created before the root's import path was recorded
- **THEN** each of the same items, the one created first included, is behind the chain of `main`, and the table is in the code module of `main` and not in `exprs.js` (`ui` `TestMainRootChainEitherOrder`, the case `treeFirst`)

#### Scenario: A package below the root with no chain of its own
- **WHEN** a procedure is created by code of `example.com/mainroot/x`, a package below the root that the generator did not see, in either order
- **THEN** it is behind the chain of `main` (`ui` `TestMainRootChainEitherOrder`, the row `x.below`, both cases)

#### Scenario: Frames naming both main and the import path
- **WHEN** a procedure is created by frames that name the root both as `main` and by its import path, in either order
- **THEN** it is behind the chain of `main` (`ui` `TestMainRootChainEitherOrder`, the row `both`, both cases)

#### Scenario: A root named main in an example
- **WHEN** an anonymous visitor calls each resource and the procedure of `examples/gate`, a root named `main` whose `store.go` sorts after `routes_templstack.go`, and requests the code module its public page names
- **THEN** each resource and the procedure answer 401, and the module answers 401 with no body (`examples/gate` `TestResourcesRefuseAnonymous`, `TestPublicPageModes`)

### Requirement: A package the tree was not given is behind the guard above it
A package below a directory of a route tree that the tree was not given (a
directory its walk skips, such as `_kit` or `testdata`, files the generating
build leaves out, a nested module) SHALL be taken by the generator, in its
rules for blocks and views that render components of other packages, as served
and guarded by the nearest directory of the tree above it by whole path
segments, as `ui` finds its chain at run time. Its markup SHALL NOT be copied
into a view or a block that this middleware does not guard.

#### Scenario: A public block that calls a skipped package
- **WHEN** `admin` is behind middleware that guards code and a block of `public` renders a component of `admin/_kit`
- **THEN** the block stays on the server with one warning that names `admin`'s middleware, and no block is generated (`internal/routes` `TestSkippedDirectoryBelowGuard`)

#### Scenario: The guard of packages the tree was not given
- **WHEN** the guard is asked of `admin/_parts`, `admin/users/testdata/kit`, `administrator/_parts` and `_parts`, `admin` alone being guarded
- **THEN** the first two are guarded by `admin`'s, the last two by none (`internal/routes` `TestCodeGuardBySegments`)

### Requirement: A guard in a file the generating build leaves out is an error
Generation SHALL fail when a Go file of a route tree's directory that the
generator does not read, but some build may compile (a build constraint, a
system or architecture in its name, cgo off, a symbolic link; not a `_test.go`
file or one whose name starts with `_` or `.`), marks a function
`//templstack:middleware` in its doc comment, unless a file of the same
directory that the generator reads marks a function of the same name. The two
marks SHALL be the same, `publiccode` in both or in neither, else generation
SHALL fail naming both files.

Generation SHALL fail for every `//templstack:middleware` of such a file that
is not in the doc comment of a function (below a blank line, above a variable,
above a method) and every `//templstack:attach` below its package clause, with
the error the route tree gives the mark in a file it reads, and the file and
why it is not read. It SHALL fail for every `//templstack:attach` above the
package clause, for a `//templstack:server` above it unless a file of the
directory that is read has one there too, and for a middleware or attach mark,
or a server mark above the package clause, misspelled in the file (routing, "A
mark that would mark nothing is an error"). Such a file that does not parse
and holds one of the three marks SHALL fail generation too.

#### Scenario: Left out by a constraint or the name
- **WHEN** the only `//templstack:middleware` of `admin` is in a file behind `//go:build production` or a `+build` line, or named `guard_plan9.go`
- **THEN** generation fails at the mark, naming the function, the file and why it is not read (`internal/templgen` `TestMiddlewareInAFileTheGeneratingBuildLeavesOut`; `internal/routes` `TestMiddlewareInExcludedFile`)

#### Scenario: A pair of guards
- **WHEN** `guard_prod.go` and `guard_dev.go` each mark `Guard`, one of them read, or a `.templ` file marks it
- **THEN** the handler calls `Guard`; with `publiccode` in one mark alone generation fails naming both files, and a second function of another name or without the mark does not count (`internal/templgen` `TestMiddlewareInAFileTheGeneratingBuildLeavesOut`)

#### Scenario: Without cgo
- **WHEN** the guard is in a file that imports `"C"` and cgo is off
- **THEN** generation fails saying so (`internal/templgen` `TestMiddlewareInACgoFileWithoutCgo`)

#### Scenario: A symbolic link
- **WHEN** the guard is in a `.go` file that is a symbolic link
- **THEN** generation fails, and a linked file without a mark is no error (`internal/templgen` `TestMiddlewareInALinkedFile`)

#### Scenario: No mark lost
- **WHEN** the mark is in a test file or in `_guard.go`, or a left-out file holds it in a string alone or does not parse without it
- **THEN** generation succeeds (`internal/templgen` `TestLeftOutFilesWithoutLostMiddleware`)

#### Scenario: An attachment
- **WHEN** a left-out file of `admin` attaches a package, also beside a read file that attaches it
- **THEN** generation fails at the directive (`internal/templgen` `TestAttachInAFileTheGeneratingBuildLeavesOut`)

#### Scenario: A misspelled mark in a left-out file
- **WHEN** it reads `//templstack: middleware` or `// templstack:middleware`, also in a file that does not parse
- **THEN** generation fails at it (`internal/templgen` `TestMisspelledMiddlewareInALeftOutFile`)

#### Scenario: A mark that is no doc comment of a function
- **WHEN** the middleware mark of a left-out file stands a blank line above its function, above a variable or above a method, also beside a read file of a pair
- **THEN** generation fails at the mark, saying what a file that is read is told and why this one is not read (`internal/templgen` `TestMiddlewareInAFileTheGeneratingBuildLeavesOut`)

#### Scenario: An attachment below the package clause
- **WHEN** a left-out file holds `//templstack:attach` below its package clause
- **THEN** generation fails saying it must be above the clause (`internal/templgen` `TestAttachInAFileTheGeneratingBuildLeavesOut`)

#### Scenario: A server mark of a package
- **WHEN** a left-out file holds `//templstack:server` above its package clause, alone, beside a read file or template that has one there, beside a component that is marked, misspelled, or above a function
- **THEN** generation fails for the first, the marked component and the misspelled one, and succeeds beside a mark above a package clause that is read and for the function (`internal/templgen` `TestServerMarkInAFileTheGeneratingBuildLeavesOut`)

### Requirement: Every route tree above a package guards its components
In the generator's rules for blocks and views that render components of other
packages, a component's code SHALL count as guarded by the middleware of every
route tree rooted at or above its directory within the module, not of the
nearest root alone, and of every tree that attaches it. A block or view that
calls it SHALL stay on the server while such a tree cannot be read.

#### Scenario: The trees of a package
- **WHEN** a module has a tree at its root and one at `admin/_tool`, and a module of its own below that
- **THEN** a package below `admin/_tool` is asked of both, and one of the nested module of its own root alone (`internal/templgen` `TestTreesOfEveryRootAbove`)

#### Scenario: A tree inside a skipped directory
- **WHEN** `admin` is behind middleware and `admin/_kit` is the root of a tree without any, whose component a public block calls
- **THEN** the block stays on the server with one warning that names `admin`'s middleware (`internal/templgen` `TestTreeInSkippedDirectoryBelowGuard`)

#### Scenario: A tree above that does not generate
- **WHEN** the nearest root of the component generates and a root above it does not
- **THEN** the block stays on the server, the warning naming the tree (`internal/templgen` `TestUnreadableTreeAboveNearestRoot`)

### Requirement: The generator finds every attachment the route tree finds
The generator SHALL find every `//templstack:attach` directive the route tree
finds, also after a block comment holding a line that starts `package `, and
in a file that does not parse, and SHALL ask the tree that guards the attached
package. A tree refused for a misspelled attach directive SHALL still count as
a tree that attaches the package it names.

#### Scenario: After a block comment
- **WHEN** a file or template holds a block comment with a line that starts `package `, then the directive, with or without a clause that parses after it
- **THEN** its paths are found, and none from inside a comment, a string or below the package clause (`internal/templgen` `TestAttachPaths`)

#### Scenario: A misspelled attach
- **WHEN** the root of a tree holds `//templstack: attach PATH` or `// templstack:attach PATH`
- **THEN** the tree counts as one that attaches `PATH` (`internal/templgen` `TestMisspelledAttachStillAsked`)
