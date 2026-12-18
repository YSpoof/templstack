# universal-rule Specification

## Purpose

Every page of a route tree renders alike on the server and in the browser, or
says it does not: `templstack generate` fails for a page that stops or is
written in Go and carries no `//templstack:server`. The rule is enforced when
the repository's switch is on (`universalRule` in `cmd/templstack`); this
specification describes the enforced behaviour.

## ADDED Requirements

### Requirement: What a violation is
With the universal rule on, a page of a route tree SHALL be a violation when
its mode is the default one (no `ssr=false`, no `csr=false`), it carries no
`//templstack:server` on itself or above its package clause, and either its
view stops (it holds a construct the browser cannot render, or calls a
component that does, or one marked `//templstack:server`, or has a block that
stops) or it is a page function written in Go. A page marked
`//templstack:server`, a page with `ssr=false` or `csr=false`, and a page
whose view builds SHALL NOT be a violation, and neither SHALL a layout, an
error page, a shard component or a component that no page renders in the
browser: a component is judged through the pages that call it. A page whose
only stops are defects of the view builder SHALL NOT be a violation: with the
rule on it SHALL warn at the page with the defect's text followed by `; the
page stays on the server until it is fixed`.
Violations SHALL be listed in the order of the tree's pages; a violation's
stops SHALL be the page's own stops in source order, a call of a component that
stops among them as a `callee` stop, defects left out; a page written in Go has
none.

#### Scenario: Pages that break the rule and pages that do not
- **WHEN** a tree holds pages that stop, a page written in Go without a mark, a Go page and a template page marked, a package mark, a `csr=false` page, an `ssr=false` page and a page that builds
- **THEN** only the page with one stop, the page with seven stops (among them a call of a component that stops and one of a component marked `//templstack:server`) and the unmarked Go page are violations (`internal/templgen` `TestViolations`)

#### Scenario: A defect of the view builder
- **WHEN** the view builder fails on a page that builds otherwise
- **THEN** the page is no violation and its place carries the defect's warning, and a page that stops stays a violation (`internal/templgen` `TestDefectIsNoViolation`)

#### Scenario: A stop only in a layout or an error page
- **WHEN** a block that stops stands in a layout or an error page
- **THEN** the warning of the block is as it was without the rule (`internal/templgen` `TestStaleMarks`)

### Requirement: A violation is an error
`templstack generate` with the rule on SHALL report each violation as an error:
one at the page's declaration, `page NAME is not universal: N constructs keep
the browser from rendering it as the server does (listed below); rewrite them,
or keep the page on the server with //templstack:server and the reason after
it`, the words in parentheses being `the first 3 below; templstack generate
-explain=all lists every one` when the page has more than three stops; then one
per stop, at most three, in source order, at the stop's own place: `in page
NAME: TEXT [CLASS]`, TEXT as `-explain=all` writes it. A page written in Go
SHALL be one error at the name of its function: `page NAME is written in Go: the
generator cannot check that the browser renders it as the server does; write it
as a templ page, or keep it on the server with //templstack:server and the
reason after it`. NAME is the last element of the package's import path and the
function's name. The tree of a violation SHALL NOT be written, and the exit
status of the command SHALL be 1. Once the run is over, after every other
problem, it SHALL print three lines: `templstack: N pages are not universal;
pages per class: CLASS N, ...` (by count, then name; a page counts once for
each of its classes, a Go page as `goPage`); `templstack: components that keep
the most pages on the server: PKG.NAME (N), ...` (at most five, from the
`callee` stops, omitted when there are none); and `templstack: nothing was
written for their route trees; templstack generate -explain=all lists every
construct; templstack generate -mark writes //templstack:server todo: above each
such page, so that the application builds and runs as before`. With the rule
off, `templstack generate` SHALL generate the same tree without these errors.

#### Scenario: A tree with violations
- **WHEN** `templstack generate` runs over a tree with three violating pages, one of them in Go and one with seven stops
- **THEN** the exit status is 1, stderr equals `testdata/universal_errors.golden` (the stale-mark warnings, the errors of the pages and the three lines last), and no file of the tree is written (`cmd/templstack` `TestUniversalRuleErrors`)

#### Scenario: Many pages
- **WHEN** 58 of 59 pages violate, 29 with three stops and 29 with one
- **THEN** each page takes at most four lines and the summary lines come last (`cmd/templstack` `TestUniversalRuleReadable`)

#### Scenario: The switch is off
- **WHEN** the same tree is generated with the rule off
- **THEN** the exit status is 0 and stderr holds no violation and no stale-mark warning (`cmd/templstack` `TestUniversalRuleOff`)

#### Scenario: Every page of the repository
- **WHEN** the repository's route trees and the fixtures of its tests are generated
- **THEN** the pages that break the rule are logged with the rule off, and each is an error with it on (`cmd/templstack` `TestRepositoryUniversal`)

#### Scenario: No fixture stays out
- **WHEN** every committed directory with generated code (each holds the forms file) is looked up in the repository's roots, `examples`, `internal/integration`, the generator's `testdata` and the command's list of fixture roots
- **THEN** each lies under a root, or the test fails naming the directory (`cmd/templstack` `TestFixtureRootsComplete`)

#### Scenario: The explanation beside the violations
- **WHEN** `templstack generate -explain` runs over a tree whose only problems are violations
- **THEN** the explanation is printed and the exit status is 1 (`cmd/templstack` `TestUniversalRuleExplains`)

#### Scenario: The development loop
- **WHEN** a page of a tree that `templstack dev` runs becomes a violation
- **THEN** the loop prints the error and the summary that names `-mark`, then `templstack dev: keeping the running application`, which keeps answering (`cmd/templstack` `TestDevUniversalRule`)

### Requirement: Marks and their reasons
A page SHALL stay on the server, and be no violation, when `//templstack:server`
stands in its doc comment (a template's: the comment lines directly above
`templ NAME(`; a Go function's: above `func NAME(`) or above the package
clause of its package. The words after the mark on the same line SHALL be its
reason, allowed and not required; the generator SHALL tell only whether the
reason starts with `todo:`. A page's mark SHALL record its reason and the place
of the page's declaration (the line of `templ NAME(`, the name of a function
written in Go), in the route tree's page and in the page's verdict.

#### Scenario: Reasons and places
- **WHEN** a tree holds pages marked with a reason, with `todo: goPage`, with none, by a package mark, and unmarked, in Go and in templates
- **THEN** each page carries its reason, `server` and its declaration's place (`internal/routes` `TestPagesServerMarks`; `internal/templgen` `TestVerdictPlacesAndReasons`)

### Requirement: A stale mark warns
With the rule on, a page whose mark is the only reason it is kept on the server
(the browser renders it as the server does) SHALL warn at the mark: with the
reason `todo:` `//templstack:server todo: on page NAME is stale: the browser
renders the page as the server does; remove the mark`; with no reason
`//templstack:server on page NAME keeps on the server a page the browser
renders as the server does: remove the mark, or write the reason after it`. A
mark with another reason SHALL NOT warn: it is a deliberate choice. A mark
above a package clause SHALL warn once, at the mark, when every page it covers
is such a page, with the same two messages naming the package (`above package
NAME`). It SHALL NOT warn while its package holds a page written in Go, in a
file of its own, that has no mark of its own and no mode: the package mark keeps
that page on the server, and the generator cannot check it. A Go page's own mark
SHALL NOT make the package mark needed. A marked page that still has a stop of
its own SHALL NOT warn, and a mark on a component SHALL NOT be checked.

#### Scenario: Each kind of stale mark
- **WHEN** a tree holds a page marked `todo:` whose view builds, one marked with no reason, one marked with another reason, a package mark `todo:` over pages that build, and a marked page that still stops
- **THEN** warnings come for the first, the second and the package mark only (`internal/templgen` `TestStaleMarks`; `cmd/templstack` `TestUniversalRuleErrors`)

#### Scenario: A package mark that keeps a page written in Go
- **WHEN** a package marked `//templstack:server todo: goPage` holds a template page that builds and a Go page with no mark of its own, and the tree is generated, and then the package mark is removed
- **THEN** the first generation exits 0 with no stale warning, and the second fails with `GoPage is written in Go` (`cmd/templstack` `TestPackageMarkKeepsGoPage`)

#### Scenario: A package mark over a Go page with its own mark
- **WHEN** the same package holds a Go page that carries `//templstack:server todo: goPage` itself
- **THEN** the only output is the stale warning of the package mark, `doc.go:3:1: warning: //templstack:server todo: above package kept is stale: the browser renders its pages as the server does; remove the mark`, and the exit status is 0 (`cmd/templstack` `TestPackageMarkOverMarkedGoPage`)

### Requirement: Marking the violations
`templstack generate -mark [directory...]` SHALL generate in memory with the
rule off, write nothing while any error other than a violation stands (it SHALL
print the errors, `templstack: nothing marked` and exit 1), and otherwise insert
one line, `//templstack:server todo: CLASSES`, at column 0 immediately above the
declaration line of each violating page, below the doc comment and the other
directives, with the line ending of the file (a file with CRLF line endings
receives CRLF). CLASSES SHALL be the page's distinct stop classes in source
order, comma-separated, `goPage` for a page written in Go. A file SHALL be
written through a temporary file and a rename. `-mark` SHALL NOT mark a
component, a package, a block, or a page with `ssr=false` or `csr=false`. It
SHALL print `marked PATH:LINE NAME: todo: CLASSES` for each mark, then
`templstack: marked N pages; generating again`, and then generate as
`templstack generate` does (the rule on), the exit status being that
generation's. A second run SHALL mark no page. `-mark` with `-explain` SHALL be
a usage error (exit status 2, the usage line `usage: templstack generate
[-explain | -explain=all [-json] | -mark] [directory...]`). A marked page SHALL
generate what the stopped page generated, except the comment line the
generated Go of a template copies and the template lines below it, which are
one further down in the errors of a render.

#### Scenario: A tree is marked
- **WHEN** `templstack generate -mark` runs over a tree with a page of one stop, one in Go and one of seven stops
- **THEN** the three pages are marked (`todo: packageVar`, `todo: goPage`, `todo: stmt, ctxRead, packageVar, classItem, fail, callee, serverComponent`), each report names file, line and page, the second generation passes with the rule on, and the edited files equal `testdata/mark_edits.golden` (`cmd/templstack` `TestMark`)

#### Scenario: A second run
- **WHEN** `templstack generate -mark` runs again over the marked tree
- **THEN** it prints `templstack: marked 0 pages; generating again`, marks nothing and leaves the files as they were (`cmd/templstack` `TestMark`)

#### Scenario: CRLF files
- **WHEN** a template with CRLF line endings and a doc comment is marked
- **THEN** the mark is inserted under the doc comment with a CRLF ending (`cmd/templstack` `TestMarkCRLF`)

#### Scenario: Another error stands
- **WHEN** the tree holds a syntax error beside the violations
- **THEN** the error is printed with `templstack: nothing marked`, the exit status is 1 and no page is marked (`cmd/templstack` `TestMarkRefusesOnErrors`)

#### Scenario: With -explain
- **WHEN** `-mark` is given with `-explain` or `-explain=all`
- **THEN** the usage line is printed and the exit status is 2 (`cmd/templstack` `TestMarkUsage`)

#### Scenario: A mark changes nothing
- **WHEN** the generated files of the tree before and after `-mark` are compared, the inserted comment lines removed and the line numbers of render errors below them moved up
- **THEN** every file is equal, and the same directories are written (`cmd/templstack` `TestMarkChangesNothing`)

### Requirement: The explanation counts the marked pages
`templstack generate -explain` SHALL end each tree's counts with `; marked
//templstack:server: N (todo: K); not universal: M`, N counting the pages that
carry the mark, K those whose reason starts with `todo:` and M the violations,
and print after the trees `universal rule: U of P pages universal; N marked
//templstack:server (K todo); M not universal; components marked
//templstack:server: C`, U counting the pages whose view navigates in the
browser and C the components, not pages, marked `//templstack:server`.
`-explain=all` SHALL end a tree with `pages with a view: V of P; marked: N
(todo: K)`, and with `-json` carry `reason` in each page's object. The
verdict of a marked page SHALL be `SSR: //templstack:server` followed by its
reason as written.

#### Scenario: A tree with every case
- **WHEN** `-explain`, `-explain=all` and `-explain=all -json` run over a tree with marked, stale, reasoned, Go, `csr=false`, `ssr=false` and violating pages
- **THEN** the output equals `testdata/explain_universal.golden` (`cmd/templstack` `TestExplainUniversal`)

### Requirement: Collecting stops changes nothing generated
The generator SHALL collect the stops of a stopped page and of a marked page
(its mark and what its body holds) whether or not `-explain=all` asked for
them, and collecting every stop of every template SHALL change no generated
byte: each tree and fixture SHALL generate the same files, or fail the same
way, with and without it.

#### Scenario: Stops of stopped and marked pages
- **WHEN** a tree is generated without collecting
- **THEN** a stopped page lists its own stops, a marked page its mark and what it holds, and a universal page none (`internal/templgen` `TestStopsOfStoppedPages`)

#### Scenario: Collecting is free
- **WHEN** the examples, the integration trees and the fixtures are generated with and without `CollectStops`
- **THEN** the files are equal (`cmd/templstack` `TestCollectingChangesNothing`)
