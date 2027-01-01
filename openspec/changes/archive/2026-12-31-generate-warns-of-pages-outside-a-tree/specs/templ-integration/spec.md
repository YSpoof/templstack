## ADDED Requirements

### Requirement: A page in no route tree is warned of
`templstack generate` SHALL warn of a `//templstack:page` template in a
directory that has no `app.templ` in it or above it within its module, since
no generated `Handler` serves it. The exit status SHALL NOT change for it.

One warning SHALL be given for each topmost directory with such a page among
those the run walks, none for the directories below it in its module, and
sibling directories one each, in the order of their paths, before the problems
of generating the packages. A module SHALL be told by itself: an `app.templ`
above its `go.mod` does not count, and its directories are not covered by a
warning of the module around it.

The warning SHALL be at the name of the first page of the directory's
templates, by file name and then by place in the file, and SHALL need no
package that compiles. The message SHALL be `warning: page PAGE is in no route
tree: no app.templ in DIRECTORY or above it in its module, so no generated
Handler serves it; in the directory whose URL is /, add app.templ with the
root layout (//templstack:layout), or rename the template of the page of / to
app.templ; a page the program mounts itself with ui.Page needs no
//templstack:page: remove the mark`.

There SHALL be no warning for a directory without templates or without a
marked template, a mention of the mark in prose or in a string not counting,
nor for a marked method, which is no page. A page marked only in a `.go` file
SHALL NOT be checked. A template that does not parse SHALL be left to its
package's error.

An `app.templ` that is a symbolic link, also to a target that does not exist,
SHALL count as `app.templ` here: its directory gets the error of "A linked
app.templ is an error", not this warning.

#### Scenario: A tree without app.templ
- **WHEN** `index.templ` and `posts/index.templ` hold pages, `main.go` calls `Handler()` and no `app.templ` exists, and `generate`, `generate ./...`, `generate -explain` or `generate -mark` runs
- **THEN** one warning at `index.templ:4:7` names `Home` and the directory `.`, then the compile error `undefined: Handler` follows, and the exit status is 1 (`cmd/templstack` `TestPagesWithoutRootFile`)

#### Scenario: What the warning says to do
- **WHEN** that tree gets `app.templ` with the root layout, and then `index.templ` is renamed to `app.templ`
- **THEN** each generation succeeds without output and the route handler holds the pages of `/` and `posts` (`cmd/templstack` `TestPagesWithoutRootFile`)

#### Scenario: A run that succeeds
- **WHEN** `web/about`, `web/posts` and `web/posts/old` hold pages, no `app.templ` exists, and `generate`, `generate web`, `generate web/about` or `generate web/posts/old` runs
- **THEN** the exit status is 0 and the files are written; the first two warn once of `web/about` and once of `web/posts`, in this order, and the others once of the directory given (`cmd/templstack` `TestPagesWithoutRootFileElsewhere`)

#### Scenario: An inner module
- **WHEN** a directory with a `go.mod` lies below a directory with a page or below one with `app.templ`, and both are given to the run
- **THEN** its pages get a warning of their own, once for its topmost directory with a page (`cmd/templstack` `TestOrphansOfAnInnerModule`)

#### Scenario: A page mounted with ui.Page
- **WHEN** `main.go` serves `Home` with `ui.Page` and no `app.templ` exists
- **THEN** with the mark `generate` warns and exits 0, and without it `generate` prints nothing (`cmd/templstack` `TestMountedPageNeedsNoMark`)

#### Scenario: Nothing to warn of
- **WHEN** `generate` runs on a package of components that names the mark in comments and in a string, on a directory without templates, or on a tree with `app.templ`, also a subdirectory of it given alone
- **THEN** it prints nothing and exits 0 (`cmd/templstack` `TestNoWarningOfRootFile`)

#### Scenario: A marked method
- **WHEN** a method component carries `//templstack:page`, and then a marked function follows it
- **THEN** the first run prints nothing and the second warns at the function (`cmd/templstack` `TestMarkedMethodIsNoPage`)

#### Scenario: A template that does not parse
- **WHEN** a marked template does not parse and no `app.templ` exists
- **THEN** `generate` prints its error alone and exits 1 (`cmd/templstack` `TestOrphanThatDoesNotParse`)

#### Scenario: A link to nothing named app.templ
- **WHEN** `app.templ` links to a target that does not exist, `posts/index.templ` holds a page, and `generate` or `generate posts` runs
- **THEN** the error of the linked `app.templ` is the only line and the exit status is 1 (`cmd/templstack` `TestDanglingRootFileRefusedAlone`)

### Requirement: A linked app.templ is refused before anything is written

A directory whose `app.templ` is a symbolic link, to a file or to nothing,
SHALL count as the root of a route tree for every part of the generator, and
`templstack generate` SHALL refuse it before generation: the package of that
directory, and a route tree around it, SHALL NOT be written, and the link's
error SHALL be the only one printed for them, with exit status 1.
`templstack daisyui` SHALL refuse a root whose `app.templ` is a symbolic link
with that error, before any download.

#### Scenario: A linked root inside a tree
- **WHEN** a regular `app.templ` is the root and `admin/app.templ` is a symbolic link, live or dangling, beside `admin/index.templ`, with a template only below it, with a Go file, or with nothing else, in a fresh clone or one that holds generated files, also when `generate . admin` names the directory twice
- **THEN** `generate` prints the link's error as its only line, exits 1 and writes no file (`cmd/templstack` `TestLinkedRootFileInsideATree`)

#### Scenario: One test of a root
- **WHEN** a directory's `app.templ` is a symbolic link
- **THEN** every part of the generator takes the directory for a root (`internal/templgen` `TestLinkedRootFileIsARoot`)

#### Scenario: The daisyUI command
- **WHEN** `templstack daisyui` is given a root whose `app.templ` is a symbolic link, live or dangling
- **THEN** it prints the link's error and writes nothing (`cmd/templstack` `TestDaisyuiLinkedRootFile`)
