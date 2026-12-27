## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Code module served behind its middleware
A request for a code module SHALL be answered only through the whole chain of
its group, from the root's middleware to the group's own. What the chain
answers without handing the request on SHALL be sent as written, a redirect
not translated, but with `Cache-Control: no-store` unless the chain set a
`Cache-Control`, also when the chain writes nothing or only flushes: the
address ends in `.js`, which a shared cache may keep by its name alone, and
would answer the visitors the chain admits with one visitor's refusal. The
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
