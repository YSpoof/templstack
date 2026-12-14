# Spec Delta

## ADDED Requirements

### Requirement: Attach directive
`//templstack:attach` with one or more import paths, in a comment above the
package clause of a route package, SHALL attach each named package, and every
package below it, to that directory: what their code creates SHALL be served
behind the directory's middleware, if any, and belong to its tree. The
generated handler SHALL import each attached package, so its declarations
exist before the first request.

#### Scenario: Feature package behind admin
- **WHEN** `web/admin/attach.go` holds `//templstack:attach example.com/app/features/ban` above `package admin`, `admin` has middleware `RequireAdmin`, and `features/ban` declares procedure `ban.user`
- **THEN** a signed-out call of `ban.user` gets the answer of `RequireAdmin`, and `ban.user` belongs to the tree of `web`

#### Scenario: Package below an attached one
- **WHEN** `features/ban/audit`, below the attached `features/ban`, declares a shard
- **THEN** the shard is served behind the middleware of `admin`

#### Scenario: Directory without middleware
- **WHEN** the root of `lan`, which has no middleware, attaches `features/share`
- **THEN** the declarations of `features/share` are served without middleware by `lan.Handler()`

### Requirement: Attach directive errors
An attach directive SHALL be an error at generation, at the directive, naming
the path, when it has no path, is not above the package clause, stands in a
file with a build constraint, or names a path that is no package of the
module, a package `main`, one the root package cannot import, one at or above
the root or inside the tree, one given twice in the tree, or one below
another the tree attaches.

#### Scenario: Typo in a path
- **WHEN** a directory holds `//templstack:attach example.com/app/featres/ban` and no such package exists
- **THEN** generation fails at the directive, naming `example.com/app/featres/ban`

#### Scenario: Package inside the tree
- **WHEN** the root `web` attaches `example.com/app/web/admin`
- **THEN** generation fails at the directive: the package is already in the tree

#### Scenario: Package above the root
- **WHEN** `web/admin` attaches `example.com/app`, a package above the root `example.com/app/web`
- **THEN** generation fails at the directive: the attachment would cover the tree itself

#### Scenario: Package the root cannot import
- **WHEN** an attached package imports the root package
- **THEN** generation fails at the directive, naming the import chain

#### Scenario: Nested attachments in one tree
- **WHEN** `admin` attaches `features` and `staff` attaches `features/rota`
- **THEN** generation fails at the second directive, naming the first

#### Scenario: Directive above a declaration
- **WHEN** `//templstack:attach example.com/app/features/ban` stands above a function
- **THEN** generation fails at the directive: it must be above the package clause

#### Scenario: Directive in a constrained file
- **WHEN** `admin/attach_linux.go`, or a file starting with `//go:build enterprise` that the generating build includes, holds an attach directive
- **THEN** generation fails at the directive: attachments may not depend on the build

## MODIFIED Requirements

### Requirement: Reserved names in the root package
The root package SHALL NOT declare at package level the names `Handler`,
`ServiceWorker`, `http`, `strconv`, `strings`, `path`, `url`, or a name
starting with `templstack`, since the generated handler file declares or
imports them. Such a declaration SHALL be an error at its name.

#### Scenario: Own helper named like generated code
- **WHEN** the root package declares `func templstackHelper()`
- **THEN** generation fails with an error at `templstackHelper`

#### Scenario: Own Handler
- **WHEN** the root package declares `var Handler http.Handler`
- **THEN** generation fails with an error at `Handler`

#### Scenario: Own ServiceWorker
- **WHEN** the root package declares `func ServiceWorker()`
- **THEN** generation fails with an error at `ServiceWorker`

#### Scenario: Own url
- **WHEN** the root package declares `const url = "/home"`
- **THEN** generation fails with an error at `url`

### Requirement: Generated handler
The generator SHALL write a function `Handler() http.Handler` into the root
package. It SHALL serve every page for `GET` and `HEAD`, and for `POST` when
the query's `_form` names a form of the tree, behind the cross-origin
protection of protected endpoints. It SHALL answer other methods on a page's
URL, and `POST` without `_form`, with 405, serve the framework's browser
files, and answer any other path with 404. Two pages with the same URL SHALL
be an error at generation.

#### Scenario: Whole application
- **WHEN** a program serves `Handler()`
- **THEN** every page of the tree and the browser runtime are reachable without further setup

#### Scenario: Wrong method
- **WHEN** `POST /about` is requested without `_form` and `/about` is a page
- **THEN** the response is 405

#### Scenario: Wrong method and wrong value type
- **WHEN** `POST /posts/abc` is requested without `_form` and `/posts/{id}` is a page with an `int` parameter
- **THEN** the response is 405

#### Scenario: Form submission on a page URL
- **WHEN** `POST /about?_form=signup` is requested, `/about` is a page and `signup` a form of the tree
- **THEN** the form's submission is served

#### Scenario: Wrong method on no page
- **WHEN** `POST /nothing-here` is requested and no page has that URL
- **THEN** the response is 404

#### Scenario: Endpoint meeting a page's POST
- **WHEN** a page `/users/{name}` and an endpoint `//templstack:handler POST` at `/{section}/admin` are in one tree
- **THEN** generation fails, naming both, as http.ServeMux could not tell which serves `POST /users/admin`

#### Scenario: Conflict
- **WHEN** `posts.templ` in the root and `posts/index.templ` both hold a page
- **THEN** generation fails and names both files

### Requirement: Page list for client navigation
The generated route handler SHALL register the tree's page patterns at
program start, once however often `Handler()` is called: literal segments,
`{}` for a parameter segment, `/` for the root, never the not-found page. It
SHALL serve as `/_templstack/pages.js` its own tree's patterns only. A
program without route trees SHALL serve the patterns of its
`ui.RegisterPages` calls, or `null` without any. What the browser does with
it: `client-navigation`.

#### Scenario: Patterns of a tree
- **WHEN** a tree has the pages `/`, `/about` and `/posts/{id}` and a not-found page
- **THEN** `/_templstack/pages.js` exports `/`, `/about` and `/posts/{}`, and nothing for the not-found page

#### Scenario: Handler called twice
- **WHEN** a program calls `Handler()` twice
- **THEN** each pattern is in the list once

#### Scenario: Handler never called
- **WHEN** a program links a route package but never calls `Handler()`
- **THEN** the tree's patterns are still registered at program start, and its build value counts them

#### Scenario: Two trees
- **WHEN** a program serves the handlers of two route trees
- **THEN** each handler's list holds the patterns of its own tree only

### Requirement: Attribution is proven at start
The generated handler of every tree SHALL call, at start, from its root
package, a check that panics unless the framework's own functions and the
root package's carry their import paths (the root's `main` for a package
`main`). A chain registered as `main` SHALL also be the chain of the root's
import path.

#### Scenario: Build that rewrites function names
- **WHEN** a build rewrites the function names of the framework or of the root package, whether or not the tree has middleware
- **THEN** the program panics at start with a message saying function names are rewritten

#### Scenario: Root package main in a test binary
- **WHEN** a test of a root package `main` with middleware calls a procedure of that package or of a package below it
- **THEN** the root's middleware runs, though the test binary names the package by its import path

### Requirement: Middleware does not change trees without it
The generated handler of a tree in which no function is marked
`//templstack:middleware` and no directory attaches a package SHALL register
no chain and SHALL put no page or endpoint behind one.

#### Scenario: Golden tree without middleware
- **WHEN** an existing golden tree without middleware is generated again
- **THEN** its output calls no `Chain` and no `Behind`
