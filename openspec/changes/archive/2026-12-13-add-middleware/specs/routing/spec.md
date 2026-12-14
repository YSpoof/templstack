## ADDED Requirements

### Requirement: Middleware directive
A function marked `//templstack:middleware` with the form
`func Name(next http.Handler) http.Handler`, in a package of the route tree,
SHALL be the middleware of that directory. A directory SHALL hold at most
one; a second SHALL be an error at generation that names the first.

#### Scenario: Middleware of a directory
- **WHEN** `admin/auth.go` holds `//templstack:middleware` above `func RequireAdmin(next http.Handler) http.Handler`
- **THEN** generation succeeds and `RequireAdmin` is the middleware of `admin`

#### Scenario: Second middleware in a directory
- **WHEN** `admin/a.go` and `admin/b.go` each hold a function marked `//templstack:middleware`
- **THEN** generation fails at the second, naming the first

### Requirement: Middleware of the wrong form
The middleware directive SHALL take no arguments. A function of another
form, a method, a function with type parameters, and an unexported function
below the root SHALL be errors at generation, at the function, saying the
expected form.

#### Scenario: Wrong form
- **WHEN** `//templstack:middleware` marks `func RequireAdmin(w http.ResponseWriter, r *http.Request)`
- **THEN** generation fails at the function, saying it must be `func(next http.Handler) http.Handler`

#### Scenario: Directive with arguments
- **WHEN** a function has `//templstack:middleware admin` above it
- **THEN** generation fails at the directive

### Requirement: Order of middleware
The middleware of a request SHALL be that of the root down to the directory
that serves it, the outermost directory's first, each calling the next. A
directory without its own SHALL use the chain of the directory above it.

#### Scenario: Nested directories
- **WHEN** the root has middleware `Log`, `admin` has `RequireAdmin`, and `GET /admin/users` is requested
- **THEN** `Log` runs, then `RequireAdmin`, then the page renders

#### Scenario: Refused before the page
- **WHEN** `RequireAdmin` answers 303 to `/signin` without calling `next`
- **THEN** the page function, its layouts and its components do not run

### Requirement: What middleware covers
A directory's chain SHALL cover the directory and every directory below it:
the pages with their layouts and error pages, the endpoints, and a path that
names no page whose deepest matching directory, not a group, is one of them.
A path parameter SHALL be converted after the chain, so the chain runs before
a 404 for a value that does not parse.

#### Scenario: Unknown path below a guarded directory
- **WHEN** `admin` has middleware and `GET /admin/nothing` names no page
- **THEN** the middleware of `admin` runs before the error page renders

#### Scenario: Page that fails
- **WHEN** a page below `admin` panics after the middleware passed
- **THEN** the error page renders inside the same request, behind the same middleware, once

#### Scenario: Value that does not parse
- **WHEN** `admin/posts/{id}` takes an `int` and `GET /admin/posts/x` is requested by a signed-out visitor
- **THEN** the middleware answers, and the 404 is not reached

### Requirement: What middleware does not cover
The clean-path redirect, the browser files under `/_templstack/` and the 405
that the mux answers for another method on a page URL SHALL NOT be behind
middleware. `//templstack:page root` and `bare`, and the same words on a
layout, SHALL leave layouts out, never middleware.

#### Scenario: Browser files
- **WHEN** `GET /_templstack/runtime.js` is requested and the root has middleware
- **THEN** the file is served without running it

#### Scenario: Bare page
- **WHEN** a page below `admin` is marked `//templstack:page bare`
- **THEN** it renders without layouts and behind the middleware of `admin`

### Requirement: Middleware of endpoints
An endpoint below a directory with middleware SHALL be served behind it. For
an endpoint with cross-origin protection, the protection SHALL run first, so a
refused cross-site request never reaches the middleware.

#### Scenario: Endpoint behind middleware
- **WHEN** `admin/export.go` holds `//templstack:handler POST` and a signed-out visitor posts to `/admin/export`
- **THEN** the middleware of `admin` answers and `Export` is not called

#### Scenario: Cross-site request
- **WHEN** a browser posts to `/admin/export` from another site
- **THEN** the response is 403 and the middleware does not run

### Requirement: Middleware of groups
The middleware of a group SHALL cover the pages, endpoints, procedures and
shards of the group and the directories below it. A path that names no page
SHALL never select a group's own level, so it SHALL get the chain of the
directory above the group.

#### Scenario: Group guarding pages without a segment
- **WHEN** group `staff` has middleware and holds `dashboard.templ` with a page
- **THEN** `GET /dashboard` runs the middleware of `staff`

#### Scenario: Unknown path beside a group
- **WHEN** `GET /nothing` names no page and the root has no middleware
- **THEN** no middleware of `staff` runs

### Requirement: Packages below middleware are part of the handler
The generated handler SHALL register a chain, by its import path, for every
package of the tree with Go files at or below a directory with middleware,
also one that holds no marked function. It SHALL import each such package
that the root package can import, so the procedures and shards its code
creates exist before the first request. A package the root cannot import
(scenarios below) is registered without an import.

#### Scenario: Package without a marked function
- **WHEN** `admin/jobs/jobs.go` declares procedures and no marked function, and `admin` has middleware
- **THEN** the generated handler imports `admin/jobs` and registers its chain, which is that of `admin`

#### Scenario: Package that imports the root
- **WHEN** `admin/jobs/jobs.go` holds no marked function and imports the root package
- **THEN** the generated handler registers the chain of `admin/jobs` without importing it, and generation succeeds

#### Scenario: Packages the root cannot import
- **WHEN** `admin` has middleware and holds `admin/internal/store`, a command `admin/tool` (package `main`) and `admin/tagged`, whose only file starts with `//go:build ignore`
- **THEN** the generated handler registers a chain for each and imports none of them, and the root package builds

#### Scenario: File names that constrain the build
- **WHEN** every file of a package below middleware has a build constraint, as a `//go:build` line or a system or architecture in its name
- **THEN** the package is registered without an import when the generating machine's build includes one of its files, and its code is behind its chain once whatever imports it creates procedures and shards

### Requirement: Packages the generator does not see
At run time, a package without a chain of its own SHALL be served behind the
chain of the nearest registered package above it by import path segments, so
a package the generator did not see is behind its directory's guard.

#### Scenario: Package the generator does not see
- **WHEN** `admin` has middleware, the only file of `admin/audit` is `audit_linux.go` or carries `//go:build enterprise`, generation runs on another system or without the tag, and the production build compiles `admin/audit`, whose code creates procedure `audit.purge`
- **THEN** no chain is registered for `admin/audit`, and a call of `audit.purge` runs the middleware of `admin`, the nearest registered package above it; the same holds for a package in a directory the walk skips and for a nested module

#### Scenario: Package beside a guarded one
- **WHEN** `administrators`, beside `admin` and without a chain, creates a procedure
- **THEN** the call runs no middleware of `admin`: packages are compared by path segments, not string prefixes

### Requirement: Attribution is proven at start
The generated handler of a tree with middleware SHALL call, at start, from
its root package, a check that panics unless the framework's own functions
and the root package's carry their import paths (the root's `main` for a
package `main`). A chain registered as `main` SHALL also be the chain of the
root's import path.

#### Scenario: Build that rewrites function names
- **WHEN** a build rewrites the function names of the framework or of the root package
- **THEN** the program panics at start with a message saying function names are rewritten

#### Scenario: Root package main in a test binary
- **WHEN** a test of a root package `main` with middleware calls a procedure of that package or of a package below it
- **THEN** the root's middleware runs, though the test binary names the package by its import path

### Requirement: Middleware does not change trees without it
The generated handler of a tree in which no function is marked
`//templstack:middleware` SHALL be byte for byte what it was before
middleware existed.

#### Scenario: Golden tree without middleware
- **WHEN** an existing golden tree is generated again
- **THEN** its output is unchanged

### Requirement: Values from middleware reach the page
A value that middleware puts in the context of the request it hands on SHALL
be in the context of the page function's request, of every layout, error page
and component the page renders, and of `ui.Request(ctx)`.

#### Scenario: Signed-in user in a layout
- **WHEN** the middleware of `admin` hands on `r.WithContext(context.WithValue(r.Context(), userKey, u))` and the layout of `admin` reads `ctx.Value(userKey)`
- **THEN** the layout receives `u`

#### Scenario: Error page sees the value
- **WHEN** a page below `admin` fails and its error page reads the same key
- **THEN** the error page receives `u`

### Requirement: Redirects from middleware to a page fetched in place
A redirect (a 3xx status with `Location`) that middleware answers to a page
request carrying `X-Templstack-Navigate: 1` SHALL become the redirect answer for
navigation in place: 204 with `X-Templstack-Redirect` holding the location,
`X-Templstack-Page` and `Vary: X-Templstack-Navigate`. The destination rule SHALL
apply; a refused destination SHALL give a 500 without detail, logged. A
document load SHALL receive the middleware's answer unchanged.

#### Scenario: Link to a guarded page
- **WHEN** a signed-out visitor follows a link in place to `/admin` and the middleware answers `http.Redirect(w, r, "/signin", http.StatusSeeOther)`
- **THEN** the fetch receives 204 with `X-Templstack-Redirect: /signin` and the sign-in page is shown in place

#### Scenario: Document load
- **WHEN** a signed-out visitor loads `/admin` as a document
- **THEN** the response is the middleware's 303 to `/signin`

#### Scenario: Refused destination
- **WHEN** the middleware redirects a page fetch to `//evil.example`
- **THEN** the response is a 500 without the destination in its body and the log names it

## MODIFIED Requirements

### Requirement: Directives attach to the declaration
A `//templstack:page`, `//templstack:layout`, `//templstack:error`,
`//templstack:handler` or `//templstack:middleware` directive SHALL sit directly
above the function declaration, with no blank line between.
`//templstack:group` SHALL stand in a comment above the package clause, and
`//templstack:param` on a line of its own in a file of the directory. A
detached directive SHALL be an error at the directive.

#### Scenario: Blank line in a Go file
- **WHEN** `about.go` holds `//templstack:page`, a blank line, then `func About() templ.Component`
- **THEN** generation fails with an error at the directive

#### Scenario: Group above the package clause
- **WHEN** `marketing/a.go` holds `//templstack:group` in the comment above `package marketing`
- **THEN** `marketing` is a group

#### Scenario: Detached middleware
- **WHEN** `admin/auth.go` holds `//templstack:middleware`, a blank line, then `func RequireAdmin(next http.Handler) http.Handler`
- **THEN** generation fails with an error at the directive
