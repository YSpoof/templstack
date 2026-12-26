## MODIFIED Requirements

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
