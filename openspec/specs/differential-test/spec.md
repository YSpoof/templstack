# differential-test Specification

## Purpose

TBD - created by archiving change the-differential-test. Update Purpose after archive.

## Requirements

### Requirement: Every page that navigates is navigated twice
For each page of an example tree's list (`differ.Tree.Pages`, the pages
`templstack generate -explain` calls `SSR+CSR`), the test SHALL navigate to it in
headless Chrome in two runs, each from a fresh server process of the tree: one
with `ui.ServerNavigation(true)` (the server renders) and one with
`ui.ServerNavigation(false)` (the browser renders the page's view). The server
process of a run SHALL live at most 3 minutes. A run SHALL wait at most one
minute for the runtime of its start page to be ready, and one whose runtime is
not ready by then SHALL fail with `the runtime was not ready on START after
1m0s`. Each run
SHALL load a start page as a document, navigate in place to the page, go back
to the start page and navigate to the page again, in both modes alike (the first
navigation to a route only loads its view module), and measure the last
navigation. The start page SHALL be a page of the page's frame digest that links
to it, else one of the same frame to which the driver adds a link, else the page
itself with a query no view reads. A page for which no start page exists SHALL fail the test unless its entry in the list gives a `Skip` (see `A page that cannot be compared fails unless its entry says why`). The page's address SHALL be the page's `URL` when it
has one, else its pattern when it has no parameters, else the first page of the
scout's crawl (the pages the tree's links and redirects lead to, at most 80)
that pattern decides; a page with none SHALL fail as a page that cannot be compared, asking for a `URL`.
The server run's navigation SHALL be rendered by `server` and the browser run's
by `browser`, with the same swap; a browser run rendered by the server, or one
the development check reports as different, SHALL be a difference.
The browser run of a page that has a view in `pages.js` SHALL wait, after the
warm-up navigation, for the module of that view (its name in `views`), at once
when it was fetched already (a link of the start page to the route loads it
when the view navigation is made), at most 5 seconds for it to be fetched and
5 more for it and its code module to load; a browser run whose view
module does not load SHALL fail, naming the module and the page. A run SHALL
count as settled only when no fetch is in flight and for 250 ms neither the
document has changed nor a fetch has ended (the page reads and shows an answer
after its fetch resolved), after 6 seconds at the latest; after the
interaction it SHALL also wait out the delay with which the runtime writes the
URL state the interaction changed (`queryWriteDelay` of `urlState.js`) and 200
ms more, so that the address is read after the write.
After the first view navigation to each route of a document, one that
`templstack:navigate` reports as rendered by `browser` in either run, the
runtime's development check requests the address shown from the server again.
After such a navigation (the warm-up, the way back or the measured one) a run
SHALL wait until the requests the server saw in that step hold the `GET` of
the address shown, 5 seconds at most, and then settle again, before the next
navigation or the interaction, so that what the server was asked to render does
not depend on the load of the machine. A check that makes no request in those 5
seconds SHALL NOT fail the run. After any other navigation a run SHALL NOT wait
for such a request. The region of the measured navigation SHALL be recorded
before this wait. The requests of a step, the check's among them, are reported
with a difference and SHALL NOT be compared between the runs.

#### Scenario: A tree whose pages are equal
- **WHEN** `TEMPLSTACK_DIFF=1` and the test of the tree `slash` runs, its list holding `/posts`, `/posts/{id}` and `/{$}`
- **THEN** each page is navigated in both runs, and no difference is reported (`examples/slash` `TestDifferSlash`)

#### Scenario: The trees that always run
- **WHEN** `TEMPLSTACK_DIFF` is not `1`
- **THEN** the trees `rules`, `prefetch` and `shared_funcs` run (`examples/rules`, `examples/prefetch`, `examples/shared_funcs` `TestDiffer*`), every other tree skips with `runs with TEMPLSTACK_DIFF=1`

#### Scenario: The request of the development check
- **WHEN** a step's requests are read with no check to wait for, and then with the check of `/a` to wait for, whose `GET` reaches the server 100 ms after the request for `/b`
- **THEN** the first are those the server has seen at once, and the second are `GET /b, GET /a` (`internal/differ/checkwait_test.go` `TestDifferRequestsAwaitTheCheck`)

### Requirement: What is compared
After each run's navigation has settled, and again after one interaction, the
test SHALL compare the two runs' page regions: the markup the development check
compares (`block.js` markup of the region with the page comments, with the
shards' comments as both renders write them and without any shard's body); then,
when that is equal, the region's structure: every framework comment with its
kind and reference (block ids), every marker attribute with its reference, kind and target, with the render's tokens replaced where tokens sit (see `What differs by design is set aside`); then the state identities the
blocks' end comments list; then the elements with `data-templstack-keep` that
stayed the same node across the measured navigation, by key; then the title and
the path (with its query) shown. An element's attributes SHALL be compared in the
order of their names, in the markup and in the structure: both runs are read
from the live DOM after the runtime ran, where an attribute a binding removed
and set again comes last, so the order is no fact of rendering; another value, a
missing attribute and an extra one still differ. The interaction SHALL be a click on the first
element of the region with a click handler, else a value typed into the first
bound input (a click for a checkbox or a radio), the same in both runs; a page
whose region has neither SHALL have none, and runs that differ in what the
interaction did SHALL be a difference.

#### Scenario: What differs is found
- **WHEN** two regions differ by a changed text, a shifted block reference, a changed marker kind, shifted state identities, another element kept as the same node, or another title
- **THEN** the comparison names the first of these it finds: `markup`, `ids structure`, `ids state identities`, `ids kept nodes`, `title` (`internal/differ` `TestDifferCompare`)

#### Scenario: The order of attributes
- **WHEN** two runs hold the same element with the same attributes in another order, and others with another value, a missing attribute and an extra one
- **THEN** the first are equal and the others differ; the attributes of every start tag are sorted by name, comments and the text of `script` and `style` elements left as they are (`internal/differ` `TestDifferAttributeOrder`)

#### Scenario: Each difference of two snapshots
- **WHEN** two snapshots differ by one text node, one attribute, the order of two state identities with the markup equal, the title, the path, a kept element that is another node, a region on one side only, or a markup that is unavailable
- **THEN** each is found under its field (`markup`, `ids`, `title`), and equal snapshots, and two runs without a region, differ in nothing (`internal/differ` `TestDifferSnapshotDifferences`)

#### Scenario: A difference after the interaction
- **WHEN** two runs are equal before the interaction and differ after it, differ in what the interaction did, or the browser run was rendered by the server
- **THEN** each is a defect of its own: `after interaction: at byte N`, `after interaction: the interaction differs: server "click button", browser ""`, `render: the browser run was rendered by server`; equal runs have none (`internal/differ` `TestDifferAfterInteraction`)

### Requirement: What differs by design is set aside
The comparison SHALL NOT count as a difference what the two renders write
differently by design: the payloads of markers (JSON on the server, a reference
`@N` in the browser), a block's start payload and its end comment's identities,
a list's start comment; a render's token, which an island's content loaded by a shard answer and an element kept across a navigation carry from the render they came with, and which is replaced by `T` only where tokens sit (`tokenSlots`): a word of 26 characters of `A-Z` and `2-7` in a marker comment or its end (`ts$`, `ts!`, `ts#`, `ts%`, `ts%r`, `ts&`, `ts=`), at the start of the value of a `data-ts-*`, `data-templstack-keep` or `data-templstack-token` attribute, or as the mark of a code module's preload link; the start comment of a shard (island), as both renders write it; and a field marker's capture, a reference to the page's table on the server and written inline in the browser, whose field path and id still count. The bodies of the islands SHALL NOT be set aside: both runs load them before the regions are compared, and they are compared as any other markup, a word shaped like a token in a text node, in an island's body or in another attribute included.

#### Scenario: Payloads only
- **WHEN** the browser's region holds the server's markers with `@0` and `@1` where the server writes payloads
- **THEN** the regions are equal

#### Scenario: A field marker's capture
- **WHEN** the server's field marker holds a reference to the table and the browser's the capture inline, with the same path
- **THEN** the regions are equal, and another path is a difference

#### Scenario: A kept element's token
- **WHEN** an element kept across the navigation holds the token of the render it came with, another on each side
- **THEN** the comparison does not tell the tokens apart (`internal/differ` `TestDifferKeptToken`)

#### Scenario: Only what is set aside, and where
- **WHEN** two regions differ only by a render token of a reactive text, a shard token, a block's end token, a keep token, or a field marker's capture
- **THEN** they are equal; and they differ for a marker reference, a shard name, an island's fallback, a marker kind, the names a keep attribute lists, and for a token-shaped word in a text node, in an island's body, in the markup or in another attribute (`internal/differ` `TestDifferSetAside`)

### Requirement: An ssr=false page renders its view in both runs
A navigation in place to an `ssr=false` page is rendered by its view in the
browser, with server navigations on too: the test SHALL expect `browser` as the
rendering of its navigation in both runs, and compare the regions as for any
page. The server still renders such a page whole where its view does not render
it (a view navigation that falls back, a prefetch, a form shown again), so a
page of this mode is not left out of what generation checks.

#### Scenario: The tool page of page_modes
- **WHEN** the test of `page_modes` navigates to `/tool`, marked `//templstack:page ssr=false`
- **THEN** both runs are rendered by the browser, and their regions are compared (`examples/page_modes` `TestDifferPageModes`)

### Requirement: A page whose document load answers 404 is compared
A page whose document load answers 404 (`ui.NotFound`) SHALL be compared as any
other: both runs navigate to it alike and the status SHALL NOT be compared. A page whose document load answers any other status than 200 and 404, or that has no frame digest, cannot be compared and SHALL fail the test unless its entry gives a `Skip`. A target whose document load redirects within the site SHALL be compared where it lands, from another page of that page's frame, never from the target or its destination.

#### Scenario: A redirect within the site
- **WHEN** the landing tree's `/moved` redirects to the static home page and `/gone` redirects to `/stamp`, which differs between any two renders, and the test runs with `TEMPLSTACK_DIFF=1`
- **THEN** `/moved` passes, `/gone` fails with ` -> /gone differs:` and the home page passes; the scout starts `/moved` from another page of the home page's frame that links to it, not from `/moved` or `/` (`internal/differ` `TestDifferLanding`, `TestDifferScoutFollowsRedirect`)

#### Scenario: A page that is not found
- **WHEN** the test of `statuses` navigates to `/notfound`, which calls `ui.NotFound`
- **THEN** it is navigated in both runs and compared (`examples/statuses` `TestDifferStatuses`)

### Requirement: A page pages.js names that the list lacks fails
The test SHALL read `pages.js` of the tree and fail for each view it names whose
pattern the tree's list (`differ_e2e_test.go`) lacks, a route `/files` beside
`/files/{...}` counted as listed: `pages.js names the view of PATTERN, which the
tree's list in differ_e2e_test.go lacks: add it`.

#### Scenario: A list that names every page
- **WHEN** a tree's list holds every pattern whose view `pages.js` names
- **THEN** the check passes and the tree's pages are run (every `TestDiffer*`)

### Requirement: The known differences
The test SHALL hold a list of pages that differ today, by `TREE PATTERN`, each
with its reading of the cause (`known.go`). An entry SHALL give `why` and excuse
what it names and nothing else: either `reads`, what changes from one render to the
next for the entry's reason (the time, the count of renders, the count used as a
key), each a pattern replaced in the regions' markup before the two runs are
compared again and which must then be equal, or `render`, that the browser run was
rendered by the server, which excuses no markup. A page of the list SHALL pass
while it differs in what its entry reads alone, and the difference SHALL be
logged with its reason; a page of the list that is equal SHALL fail the test, with
`is equal now: remove its entry`, unless its entry is time-driven (below); a page of the list that differs in anything else
(a difference beside what the entry reads, a render the entry does not excuse), or
whose run failed, SHALL fail with the difference. An entry MAY say its difference
is driven by time (`sometimes`: a clock, a ticker, the second a render falls
in), so that how long each run took decides it and the two runs may coincide:
a page of such an entry that is equal SHALL pass, the report SHALL list its row
as `equal (time-driven known entry)` and keep the entry's reason, and the test
SHALL log that the page was equal in this run; a page of it that differs SHALL
be excused by what the entry reads and fail beyond it as for any entry. An
entry without `sometimes` is strict, for its difference is by design, the same
in every run, and its equal page fails. `streams /{$}`, `runtime_events /{$}`,
`shard_options /{$}` and `triggers /{$}` SHALL be time-driven, and no other entry. A page that differs and is not on
the list SHALL fail with the difference, the requests of both runs and the errors
each reported. The list SHALL hold pages whose output changes from one render to
the next, which two runs cannot make equal: `streams /{$}` (the time of its
render), `refs /{$}` (a count of renders its loader shard writes, which the browser
run's development check raises by one), `runtime_events /{$}`, `keep /{$}` and
`shard_options /{$}` (an island that counts its server renders: the browser-rendered
navigation loads the island with one more request, by design; `shard_options` also
has a time-driven island), `live_layout /plain` and `live_layout /plain/more` (the
layout's frame digest changes with every render, so the server answers the view
navigation with the full page, and only the render is excused), `triggers /{$}` (the seconds its interval
trigger counts: the entry reads the count in its `ticks` span and nothing else,
so one run that settles after the first second and one before it are equal).
All eight pages SHALL be equal beyond their entries.
The count of `refs /{$}` is one higher in the browser run because of the
development check's request, which the run waits for (see `Every page that
navigates is navigated twice`): its strict entry therefore holds whatever the
load of the machine, the request reaching the server within that wait.

#### Scenario: A listed page that differs
- **WHEN** `streams /{$}` is navigated in both runs and the regions differ in the time
- **THEN** the test passes and logs the difference with its reason

#### Scenario: A difference only in the count
- **WHEN** the runs of a page whose entry reads `Rendered N times.` differ in the count alone, then in the count and in another text, then with the browser run failed, then with the browser run rendered by the server
- **THEN** the first is equal as the entry reads it, the second fails with a `markup: ` difference, the third with `browser run failed`, and the fourth with `render: ` (`internal/differ` `TestKnownExcusesOnlyWhatItReads`)

#### Scenario: An entry of the render
- **WHEN** the entry says only that the server answers the full page, and the runs are rendered by the server and differ in the markup
- **THEN** the render is excused and the markup is not (`internal/differ` `TestKnownExcusesOnlyWhatItReads`)

#### Scenario: A time-driven entry
- **WHEN** a page whose entry is marked `sometimes` is equal, differs in what the entry reads, and differs beyond it; and a page of a strict entry is equal; and the report rows of an equal time-driven entry and of an equal strict entry are written
- **THEN** the first two pass, the third fails with `differs beyond its entry "tree /b" of knownDifferences (a cause)`, the strict one fails with `remove its entry "tree /b" from knownDifferences`, and the rows end in `equal (time-driven known entry)` and `EQUAL: remove its known entry` (`internal/differ` `TestDifferTimeDrivenEntry`)

#### Scenario: Which entries are time-driven
- **WHEN** the entries of the list are read
- **THEN** exactly `streams /{$}`, `runtime_events /{$}`, `shard_options /{$}` and `triggers /{$}` are marked `sometimes` (`internal/differ` `TestKnownTimeDrivenEntries`)

#### Scenario: The triggers entry reads the seconds alone
- **WHEN** two runs of `triggers /{$}` differ in the count of its `ticks` span alone, of one digit and of two, and then in that count and in the count of its `seen` span
- **THEN** the first two are equal as the entry reads them and the third fails with a `markup: ` difference (`internal/differ` `TestKnownTriggersReadsTheTicks`)

#### Scenario: Every entry is narrow
- **WHEN** the entries of the list are read
- **THEN** each gives `why`, and either what it reads or `render`, not both and not neither (`internal/differ` `TestKnownEntriesAreNarrow`)

### Requirement: A page that cannot be compared fails unless its entry says why
A page the scout cannot compare (no start page, no address for its pattern, a
document load that answers neither 200 nor 404, no frame digest, a landing it
cannot reach) SHALL fail its subtest with `PATTERN cannot be compared: WHY; make
it comparable, or give its entry in the tree's list Skip: "why"`. A page whose
entry in the tree's list (`differ.Page`) carries `Skip` SHALL be skipped with
`Skip "REASON": WHY`, and its row in the report SHALL read `skipped (REASON):
WHY`; a row that cannot be compared and has no `Skip` SHALL read `NOT COMPARED,
no Skip in the list: WHY`. A page with a `Skip` that can be compared SHALL fail
with `PATTERN can be compared now: remove its Skip "REASON" from the tree's
list`, and its row SHALL read `COMPARED: remove its Skip`.

#### Scenario: An unlisted page that cannot be compared
- **WHEN** a page has no start page and its entry has no `Skip`
- **THEN** its subtest fails with `/b cannot be compared: no start page: ...` (`internal/differ` `TestDifferSkipIsListed`)

#### Scenario: A listed skip
- **WHEN** the same page's entry says `Skip: "a cause"`
- **THEN** the subtest is skipped with `Skip "a cause": no start page` and its report row says `skipped (a cause): no start page`, where without a `Skip` it reads `NOT COMPARED, no Skip in the list: no start page` (`internal/differ` `TestDifferSkipIsListed`)

#### Scenario: A stale skip
- **WHEN** a page with a `Skip` is compared and equal
- **THEN** its subtest fails with `/b can be compared now: remove its Skip "a cause"` (`internal/differ` `TestDifferSkipIsListed`)

### Requirement: A tree gives its start address and its visitor
A tree's list (`differ.Tree`) MAY give `Start`, the address the scout begins
at (`/` when empty), which SHALL answer 200 to the tree's visitor; the scout
SHALL read `pages.js` from the page at `Start` and visit it with the pages
without parameters. It MAY give `Visitor`, a function of the tree's handler,
fresh in each server (the scout's and both runs'), that returns the `Cookie`
header added to every request of the tree after the browser's own cookies: a
fixed cookie, or a session the function signs in through the tree's own
procedure; an error of it SHALL fail the run with `the tree's visitor:`.
`examples/sessions` (signed in, and anonymous from `/signin`),
`examples/middleware` (`user=ada`) and `examples/listeners/lan` (`/p/demo`)
SHALL give them.

#### Scenario: The visitor's cookie
- **WHEN** a request carries no cookie of its own, or `theme=dark`
- **THEN** the tree's handler sees `session=s`, or `theme=dark; session=s` (`internal/differ` `TestDifferStart`)

#### Scenario: Trees that give one
- **WHEN** the tests of `sessions` (signed in and anonymous), `middleware` and `listeners/lan` run with `TEMPLSTACK_DIFF=1`
- **THEN** each tree's pages are compared (`examples/sessions` `TestDifferSessions`, `TestDifferSessionsAnonymous`; `examples/middleware` `TestDifferMiddleware`; `examples/listeners/lan` `TestDifferListenersLan`)

### Requirement: A start that does not answer 200 fails
The scout SHALL fail the run when its start does not answer 200 (a redirect, a
404), naming the start, the status and the redirect's place: `the scout's start /
answers 303 /signin: give the tree's list a Start that answers 200, or a Visitor
it answers 200 to (differ.Tree)`. When the child server cannot start, the failure
SHALL carry the child's output.

#### Scenario: A redirecting or missing start
- **WHEN** a tree's `/` redirects to `/signin`, and another start is `/missing`
- **THEN** the scout fails each with `give the tree's list a Start` (`internal/differ` `TestDifferStart`)

### Requirement: A tree's list and its pages
A tree's list SHALL name its pages as `differ.Page` values: `Pattern`, `URL`
and `Skip`. `differ.Patterns(PATTERN...)` SHALL return the pages of the
patterns given, each with no `URL` and no `Skip`, for a tree whose pages need
neither an address nor a skip; a tree that needs one gives its `Page` values.

#### Scenario: Patterns
- **WHEN** the trees `rules` and `keep` list `differ.Patterns("/posts/{id}", "/{$}")` and `differ.Patterns("/{$}")`
- **THEN** their pages are those patterns, compared as any other (`examples/rules` `TestDifferRules`, `examples/keep` `TestDifferKeep`)

### Requirement: The report names a file for each page, in a directory for each tree
The test SHALL write the table of every tree to `.templstack/differ/TREE.txt` at
the module's root and every tree's file, in name order, to
`.templstack/differ-report.txt`, and the regions of each page's two runs, raw
and in the check's markup, to `.templstack/differ/regions/TREE/PAGE.MODE.txt`, `MODE`
being `server` or `browser`. TREE and PAGE SHALL be written as one name per
tree and per page: its slashes become underscores, an underscore and a percent
sign are escaped as in a URL (`%5F`, `%25`), and every other character, braces
and dots included, is kept. Each tree SHALL have a directory of its own, so that
two trees never share a file, and two pages differ in their file names whenever
their patterns differ. Several
packages of one run MAY write the report at once: once their writes are done
`.templstack/differ-report.txt` SHALL hold every tree's table whole, and a
reader of it SHALL never see a part of a report. A writer SHALL wait for
another at most 10 seconds and then write all the same: the lock
`.templstack/differ-report.lock` that a killed run left SHALL delay the next
writer and fail no test, and SHALL be gone once that writer is done.

#### Scenario: Names of pages
- **WHEN** the regions of the pages `/{$}`, `/posts/{id}`, `/posts/id`, `/files/{path...}`, `/a.b`, `/a_b`, `/a/b` and `/` of the tree `shop/admin` are written
- **THEN** the directory `shop_admin` holds a `server` and a `browser` file for each, named `_{$}`, `_posts_{id}`, `_posts_id`, `_files_{path...}`, `_a.b`, `_a%5Fb`, `_a_b` and `_`, no two alike (`internal/differ` `TestDifferRegionFileNames`)

#### Scenario: Names of trees
- **WHEN** the tree `a/b` with the page `/c`, the tree `a` with the page `/b/c` and the tree `a_b` with the page `/c` are written
- **THEN** the files are `a/_b_c.*`, `a%5Fb/_c.*` and `a_b/_c.*`, three directories that share nothing (`internal/differ` `TestDifferRegionFilesPerTree`)

#### Scenario: Trees written at once
- **WHEN** the reports of eight trees are written at once, in each of ten rounds, while a reader reads the combined report over and over
- **THEN** the combined report holds every tree's table after each round, and every read of it holds whole tables alone (`internal/differ/reportwrite_test.go` `TestDifferReportsWrittenAtOnce`)

#### Scenario: A lock a killed run left
- **WHEN** the lock file is there and no run holds it
- **THEN** a writer goes on once its wait is over, and the lock file is gone when it is done (`internal/differ/reportwrite_test.go` `TestDifferReportStaleLock`)

### Requirement: A drifting page fails the test naming the page
A page that differs between two renders and is not in the known differences
SHALL fail its subtest, naming the page and the difference, and a page of the
same tree that does not differ SHALL pass. A page the known differences list
that is equal now SHALL fail with `PATTERN is equal now: remove its entry "TREE
PATTERN" from knownDifferences (internal/differ/known.go)`. The fixture
`internal/differ/testdata/drift`, a tree with a page that shows the time of its
render, SHALL be what `templstack generate` writes for it.

#### Scenario: The run over a drifting tree
- **WHEN** the differential test runs with `TEMPLSTACK_DIFF=1` over the drift tree, whose `/stamp` shows the time of its render and is not in the known differences
- **THEN** the subtest of `/stamp` fails with `/stamp differs:` and the subtest of the static home page passes (`internal/differ` `TestDifferFailsOnADriftingPage`, an e2e test)

#### Scenario: The branches
- **WHEN** a page differs and is not listed, or is listed and equal
- **THEN** the first fails with `/a -> /b differs:` and the difference, the second with `is equal now: remove its entry "tree /b" from knownDifferences` (`internal/differ` `TestDifferCheckRowFails`)

#### Scenario: The fixture is current
- **WHEN** `templstack generate` is run for `internal/differ/testdata/drift`
- **THEN** it writes the files that are there (`internal/differ` `TestDriftTreeIsCurrent`)

#### Scenario: A page the list lacks
- **WHEN** the drift tree's list leaves out `/stamp`, whose view `pages.js` names
- **THEN** the scout fails with `pages.js names the view of /stamp, which the tree's list in differ_e2e_test.go lacks: add it` (`internal/differ` `TestDifferScoutUnlisted`)

### Requirement: The end-to-end script runs the differential test's own tests
`scripts/e2e.sh` SHALL build and run the tests tagged `e2e` of `internal/differ`
and of `internal/browsercases` beside those of the examples, `browser` and
`internal/integration`.

#### Scenario: The script
- **WHEN** `scripts/e2e.sh` runs
- **THEN** its two `go test` commands name `./internal/browsercases/...` and `./internal/differ/...` (`scripts/e2e.sh`)
