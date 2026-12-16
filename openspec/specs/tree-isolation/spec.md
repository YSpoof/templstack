# tree-isolation Specification

## Purpose

Makes each route tree's handler serve only that tree: its pages, its page
list, its expression code and the procedures, streams, shards and forms that
belong to it, so a program can serve several trees on several listeners.

## Requirements

### Requirement: A handler serves its own tree
The generated `Handler()` SHALL serve only the procedures, streams, shards and
forms that belong to its tree. Every other name SHALL get the answer of a
name that does not exist.

#### Scenario: Procedure of the tree
- **WHEN** `web/admin/procs.go` declares procedure `admin.ban` and a call reaches `web.Handler()` behind the middleware of `admin`
- **THEN** `ban` runs

#### Scenario: Procedure of no tree
- **WHEN** package `features/misc`, in no tree and attached by none, declares procedure `misc.ping` and a call reaches `web.Handler()`
- **THEN** the response is 404 and the function does not run

### Requirement: What belongs to a tree
A declaration created during package initialization SHALL belong to the tree
whose root package, or one of whose attached packages, is the nearest above a
package of its creating code, by import path segments; a root package `main`
SHALL count as `main` and as its import path. A declaration created by code
of no tree's packages SHALL belong to no tree.

#### Scenario: Declared below the root
- **WHEN** `web/lan/procs.go`, below the root `web`, declares procedure `lan.open` at package level
- **THEN** it belongs to the tree of `web`

#### Scenario: Declared in an attached package
- **WHEN** the tree of `web` attaches `features/share`, and `features/share/procs.go` declares procedure `share.open` at package level
- **THEN** it belongs to the tree of `web`

#### Scenario: Nested roots
- **WHEN** `web/_kiosk`, a directory the walk of `web` ignores, is the root of another tree, and `web/_kiosk/a` declares a shard at package level
- **THEN** the shard belongs to the tree of `web/_kiosk`

#### Scenario: Attach directive removed
- **WHEN** the file holding `//templstack:attach example.com/app/features/share` is deleted, the tree generated again, and a call of `share.open` reaches `web.Handler()`
- **THEN** the response is 404

### Requirement: Declarations created outside package initialization
A procedure, stream, shard, form or expression table whose creating stack
holds no package initializer (`P.init`, `P.init.N`) SHALL belong to no tree,
whatever else its stack holds, the same on every run.

#### Scenario: Procedure created inside a request
- **WHEN** a page function of `web` creates procedure `late.ping` while rendering, and a call of `late.ping` reaches `web.Handler()`
- **THEN** the response is 404

#### Scenario: Fixture created in a test body
- **WHEN** a test function of package `web` creates procedure `fixture.echo` and calls it through `web.Handler()`, alone or after other tests made requests
- **THEN** the response is 404 both times

#### Scenario: Declared in main
- **WHEN** `main.main` of a program whose root package is `main` creates a shard before serving
- **THEN** it belongs to no tree, and a page placing it fails with the message of "Placement of another tree's declarations"

### Requirement: External test packages
A declaration created by code of an external test package (`package web_test`)
SHALL belong to no tree, since its import path is not below the root. One
created at package level in a test file of the package itself (`package web`)
SHALL belong to the package's tree.

#### Scenario: Fixture in an external test package
- **WHEN** `web/handler_test.go` with `package web_test` declares procedure `fixture.echo` at package level and calls it through `web.Handler()`
- **THEN** the response is 404

#### Scenario: Fixture in the package's own test file
- **WHEN** `web/fixture_test.go` with `package web` declares procedure `fixture.echo` at package level and calls it through `web.Handler()`
- **THEN** the procedure runs

### Requirement: Declarations of no tree are reported
At the first request that reaches a generated handler, a program SHALL log
once, at warning level, `ui: these procedures, streams, shards and forms
belong to no route tree, so no route handler serves them: NAMES; attach their
packages with //templstack:attach`, with the names sorted, when there are
any. Expression tables SHALL NOT be listed.

#### Scenario: Feature package not attached
- **WHEN** `features/misc` declares `misc.ping`, no tree attaches it, and the first request reaches `web.Handler()`
- **THEN** one warning names `misc.ping` and `//templstack:attach`, and a second request logs none

#### Scenario: Shared components only
- **WHEN** the only declarations of no tree are the expression tables of `components`
- **THEN** no warning is logged

### Requirement: Other trees' names answer as unknown names
A call, stream, shard request or form submission that names a declaration not
served by the handler SHALL get the status of a name that does not exist, at
the same step, checked right after the name is looked up and before any later
check, and its function SHALL NOT run.

#### Scenario: Procedure of another tree
- **WHEN** procedure `admin.ban` belongs to the tree of `web` and `POST /_templstack/call/admin.ban` reaches `lan.Handler()`
- **THEN** the response is 404 and `ban` does not run

#### Scenario: Shard of another tree
- **WHEN** a shard request for `admin.stats` reaches `lan.Handler()`
- **THEN** the response is 404

#### Scenario: Stream of another tree
- **WHEN** a stream request for `admin.feed` reaches `lan.Handler()`
- **THEN** the response is 404

#### Scenario: Form of another tree
- **WHEN** `POST /p/abc?_form=admin.purge` reaches `lan.Handler()` from the same origin
- **THEN** the response is 404 and the form's function does not run

#### Scenario: Form of another tree with a multipart body
- **WHEN** `POST /p/abc?_form=admin.upload` reaches `lan.Handler()` from the same origin with a `multipart/form-data` body
- **THEN** the response is 404, not 415

### Requirement: Placement of another tree's declarations
A render of a request served by a tree's handler SHALL fail as a failing
component does when it places a shard or renders a form not served by that
handler, with or without middleware, logging advice that fits: attach a
declaration of no tree, move one of another tree. A captured procedure or
stream SHALL NOT fail the render.

#### Scenario: Shard of no tree on a page
- **WHEN** a page of `web` places shard `misc.stats`, of no tree and without middleware
- **THEN** the page answers 500 and the log holds `ui: shard "misc.stats" is not served by this route tree; attach its package with //templstack:attach` (`form` for a form)

#### Scenario: Shard of another tree on a page
- **WHEN** a page of `lan` places shard `admin.stats` of `web`, or shard `ban.list` of `features/ban`, which `web` attaches
- **THEN** the page answers 500 and the log holds `ui: shard "admin.stats" is not served by this route tree: it belongs to route tree PATH, and a declaration is served by one tree only; move it to a package of this tree, or to a package this tree attaches`, PATH the root of `web`

#### Scenario: Captured procedure of another tree
- **WHEN** a page of `lan` captures procedure `admin.ban`
- **THEN** the page renders, and the call of `admin.ban` answers 404

### Requirement: Expression tables not served at render
A render of a request served by a tree's handler SHALL fail as a failing
component does, logging `ui: the expressions of KEY are not served by this
route tree`, when it writes a marker of an expression table that the
handler's `exprs.js` does not hold.

#### Scenario: Component of another tree
- **WHEN** a page of `lan` renders a component of `web/admin/panel.templ` that holds a reactive expression
- **THEN** the page answers 500 and the log names the table's key

#### Scenario: Component library the tree does not import
- **WHEN** `lan.Handler()` renders, through code that reached it without an import, a component of `desktopkit`, a package of no tree that only `web` imports
- **THEN** the render fails with the same message

### Requirement: Renders without a request
A render without a request (`ui.NewContext`) SHALL skip every tree check:
nothing is served through it, and a call, shard request or form submission
its output causes reaches a handler, which checks the name. The middleware
check of a placed shard or form SHALL still apply.

#### Scenario: Static output of a tree's component
- **WHEN** a program renders, with `ui.NewContext`, a component of `web/admin` that places a shard of `web/admin` without middleware
- **THEN** the render succeeds as it did before this change

### Requirement: Refresh names of other trees are dropped
A call or form answer SHALL name in its refresh header only shards served by
the handler that answers it.

#### Scenario: Procedure refreshing another tree's shard
- **WHEN** a procedure of `lan` calls `cx.Refresh` with `lan.list` and `admin.stats`, and its call reaches `lan.Handler()`
- **THEN** the refresh header names `lan.list` only

### Requirement: Entries outside a route tree's handler
In a program with a route tree, a framework entry used without a tree's
handler around it (`ui.Page`, `ui.Assets()` mounted by hand) SHALL serve no
procedure, stream, shard or form, SHALL fail a render that places a shard,
renders a form or writes a reactive marker, and SHALL serve `pages.js` as
`null` and `exprs.js` as an empty table. A program without route trees SHALL
be served as before.

#### Scenario: Page mounted beside the handler
- **WHEN** a program of tree `web` mounts `ui.Page(about)` on its own mux and `POST /about?_form=misc.contact` arrives, `misc.contact` of no tree
- **THEN** the response is 404 and the form's function does not run

#### Scenario: Reactive page mounted beside the handler
- **WHEN** that `ui.Page` renders a reactive expression
- **THEN** the page answers 500 instead of shipping expressions the browser cannot run

#### Scenario: Browser files mounted by hand
- **WHEN** a program of tree `web` mounts `ui.Assets()` at `/_templstack/` on another listener and a call of `admin.ban` arrives there
- **THEN** the response is 404, and `pages.js` there exports `null`

#### Scenario: Program without route trees
- **WHEN** a program without generated routes serves `ui.Page` and `ui.Assets()` and a call of a procedure it declares arrives
- **THEN** the procedure runs

### Requirement: Entries outside a handler are reported
The first time an entry without a tree's handler answers in a program with a
route tree, the program SHALL log once, at warning level, `ui: PATH was
served without a route tree's Handler(): in a program with route trees it
serves no procedure, stream, shard or form and no expressions; serve the
tree's Handler() instead`.

#### Scenario: First answer of a hand-mounted page
- **WHEN** a hand-mounted `ui.Page` answers twice in a program of tree `web`
- **THEN** one warning naming its path is logged

### Requirement: Expression code of a tree
A tree's handler SHALL serve as `/_templstack/exprs.js` the tables of the
template files whose package belongs to the tree and is behind no
middleware, and those of packages of no tree that the root package imports,
directly or through other packages, in any module. A table of a package that
the root does not import, and one of another tree's package, SHALL never be
served.

#### Scenario: Two trees
- **WHEN** `web/admin/panel.templ` and `lan/page.templ` both hold reactive expressions, and `GET /_templstack/exprs.js` reaches `lan.Handler()`
- **THEN** it holds the table of `lan/page.templ` and not that of `web/admin/panel.templ`

#### Scenario: Library of one tree
- **WHEN** `desktopkit`, in no tree, holds reactive expressions and only the packages of `web` import it
- **THEN** the `exprs.js` of `web` holds its table and that of `lan` does not

#### Scenario: Library of another module imported by one tree
- **WHEN** `example.org/kit/desktopkit`, a package of another module with reactive expressions, is imported only by packages of `web`
- **THEN** the `exprs.js` of `web` holds its table and that of `lan` does not, and a page of `lan` rendering its components fails

#### Scenario: Library of both trees
- **WHEN** `components`, in no tree, is imported by both trees
- **THEN** the `exprs.js` of each holds its table

#### Scenario: Library attached to another tree
- **WHEN** `lan` imports `features/share`, which `web` attaches
- **THEN** the `exprs.js` of `lan` does not hold its tables, and a page of `lan` rendering its components fails

#### Scenario: Package behind middleware
- **WHEN** `web/admin` has middleware and `web/admin/panel.templ` holds reactive expressions
- **THEN** the `exprs.js` of `web` does not hold its table, and the code module of `web/admin` does

### Requirement: Page list of a tree's handler
A tree's handler SHALL serve as `/_templstack/pages.js` the patterns of its
tree only. A link to a page of another tree SHALL load as a document and get
that handler's 404.

#### Scenario: Two trees
- **WHEN** tree `web` has `/admin` and tree `lan` has `/p/{token}`, and `GET /_templstack/pages.js` reaches `lan.Handler()`
- **THEN** it exports `["/p/{}"]`

### Requirement: One build value for every handler
Every handler of the program SHALL announce and check the same build value,
whichever tree's expression tables and page list it serves. A page served by
one tree's handler SHALL never be refused as stale by that handler's
endpoints.

#### Scenario: Call from a page of a second tree
- **WHEN** a page rendered by `lan.Handler()` calls a procedure of `lan`
- **THEN** the build header it sends matches, and the call is not answered 412

### Requirement: Build value without the program digest
When the executable cannot be hashed and the program has two or more route
trees, or a tree serves a code module (guarded-code), the program SHALL log
once, at warning level, that the build value then covers only files and can
confirm a guess of another tree's page list or expressions, or of a guarded
section's code.

#### Scenario: Digest unavailable
- **WHEN** a program of trees `web` and `lan` cannot read its executable and computes its build value
- **THEN** one warning says so; with one tree, only the existing warning is logged

#### Scenario: Digest unavailable with guarded code
- **WHEN** a program of one tree whose `admin` directory has middleware and holds reactive expressions cannot read its executable
- **THEN** the same warning is logged once

### Requirement: Declarations of two trees
When the code that created a procedure, stream, shard, form or expression
table belongs to two trees, the program SHALL panic when the second tree or
attachment is registered or the declaration is created, naming it and both
trees. When the panic is recovered, no tree's handler SHALL serve it.

#### Scenario: Helper of one tree creating for another
- **WHEN** a function of `lan` creates procedure `admin.purge` from the package initialization of `web/admin`
- **THEN** the program panics at start-up, naming `admin.purge` and both trees

#### Scenario: Panic recovered
- **WHEN** the panic was recovered and a call of `admin.purge` reaches either tree's handler
- **THEN** the response is 404

### Requirement: Exclusive attachments
An attached package SHALL NOT be inside or above the root of another tree,
and the attachments of two trees SHALL NOT be the same package or one below
the other. Either SHALL panic at start-up, naming the package and both
trees, whichever is registered first.

#### Scenario: Two trees attach one package
- **WHEN** the trees of `web` and `lan` both attach `features/share`
- **THEN** the program panics at start-up, naming `features/share`, `web` and `lan`

#### Scenario: Attachment below another's attachment
- **WHEN** `web` attaches `features` and `lan` attaches `features/share`
- **THEN** the program panics at start-up, naming both packages

### Requirement: Two handlers on two listeners
One program SHALL serve the handlers of two trees on two listeners at once.
Each SHALL answer by its own pages, names, page list and expression tables,
with no registration conflict.

#### Scenario: Public site and LAN listener
- **WHEN** a program serves `web.Handler()` on one listener and `lan.Handler()` on another
- **THEN** `/admin` renders on the first and answers 404 on the second, `/p/abc` answers 404 on the first and renders on the second, and a call of `admin.ban` reaches `ban` only through the first

### Requirement: Plain HTTP listener
A tree's handler on plain HTTP SHALL accept calls, shard requests and form
submissions whose `Origin` matches `Host`, without `Sec-Fetch-Site`, once
the host passed the allowlist (`allowed-hosts`). Outside development mode the
cookies it sets SHALL keep `Secure` and `__Host-`, which a browser stores
only from a secure origin, unless the handler is wrapped in `ui.PlainHTTP`:
then they SHALL have neither (`sessions`, "Cookie flags").

#### Scenario: Call from the LAN page
- **WHEN** a call reaches `ui.Hosts(lan.Handler(), "192.168.1.5:8081")` with `Host` `192.168.1.5:8081`, `Origin: http://192.168.1.5:8081` and no `Sec-Fetch-Site`
- **THEN** the call runs

#### Scenario: Cookie set on plain HTTP
- **WHEN** a procedure served there calls `ui.SetCookie(cx, "theme", "dark", 0)` outside development mode
- **THEN** the `Set-Cookie` header is `__Host-theme=...; Path=/; HttpOnly; Secure; SameSite=Lax`

#### Scenario: Cookie set on plain HTTP declared
- **WHEN** the same procedure is served through `ui.PlainHTTP(lan.Handler(), "192.168.1.5:8081")`
- **THEN** the `Set-Cookie` header is `theme=...; Path=/; HttpOnly; SameSite=Lax`

#### Scenario: In a browser
- **WHEN** headless Chrome opens a plain HTTP page under a host name other than localhost that sets a cookie, starts a session and sets a flash before a redirect
- **THEN** the destination reads all three through `ui.PlainHTTP`, and none through `ui.Hosts`

### Requirement: Live connections list only the tree's shards
A live connection SHALL keep only names of live shards that the handler
serving it serves; a name of another tree, of no tree in a program with
trees, or of a shard that is not live SHALL be left out of the open frame as
an unknown name is, with the same answer.

#### Scenario: Name of another tree
- **WHEN** a page of the LAN tree's handler connects listing `desk.photos`, a live shard of the desktop tree
- **THEN** the open frame leaves it out, the connection never receives a frame of it, and the answer equals that of a connection that listed an unknown name in its place

#### Scenario: Shard that is not live
- **WHEN** a connection lists `hello.results`, a shard of the tree registered without `ui.Live`
- **THEN** the name is dropped

### Requirement: Invalidation reaches every tree
`ui.Invalidate` SHALL write to the connections of every handler that kept
the name, whatever handler served the request that called it, since the
call is the server's own.

#### Scenario: Upload on the phone listener
- **WHEN** a procedure served by the LAN tree's handler stores a photo and calls `ui.Invalidate(photos)`, a live shard of the desktop tree
- **THEN** the visible desktop page's connection receives a frame for `desk.photos` and the page shows the photo

### Requirement: Tree files in the runtime directory
`/_templstack/runtime-HASH/exprs.js` and `/_templstack/runtime-HASH/pages.js`
SHALL be answered exactly as `/_templstack/exprs.js` and
`/_templstack/pages.js` are through the same handler: a tree's handler
serves its own tree's files, a hand-mounted `ui.Assets()` in a program with
route trees serves an empty table and `null`, and `ui.Hosts` refuses a
request for them as for any other path.

#### Scenario: Two trees
- **WHEN** `GET /_templstack/runtime-HASH/exprs.js` reaches `lan.Handler()`
- **THEN** it holds the table of `lan/page.templ` and not that of `web/admin/panel.templ`

#### Scenario: Browser files mounted by hand
- **WHEN** a program of tree `web` mounts `ui.Assets()` at `/_templstack/` on another listener and `GET /_templstack/runtime-HASH/pages.js` arrives there
- **THEN** it exports `null`

#### Scenario: Host not listed
- **WHEN** `ui.Hosts(lan.Handler(), "192.168.1.5:8081")` gets `GET /_templstack/runtime-HASH/runtime.js` with `Host: evil.example:8081`
- **THEN** the response is 403

#### Scenario: Same directory for every tree
- **WHEN** `web.Handler()` and `lan.Handler()` render pages
- **THEN** both script elements name the same runtime directory, and the build value is the same

### Requirement: Content names per tree
A tree's handler SHALL answer `runtime-HASH/exprs-X.js` and
`runtime-HASH/pages-X.js` only for the content of its own tree's files, and
its pages SHALL name those; a hand-mounted `ui.Assets()` in a program with
route trees only for the empty table and `null`.

#### Scenario: Two trees
- **WHEN** `web` and `lan` each serve `exprs.js` and `pages.js`
- **THEN** each handler answers its own content names with the immutable cache header and the other tree's with 404 and `no-store`

#### Scenario: Pages of two trees
- **WHEN** the same document is rendered by a page of `web` and a page of `lan`
- **THEN** each names its tree's files, and their head digests differ, so neither is shown in place of the other

#### Scenario: Browser files mounted by hand
- **WHEN** a hand-mounted `ui.Assets()` in a program of trees gets the content names of the empty table and of `web`'s `exprs.js`
- **THEN** it answers the first and 404 for the second
