## MODIFIED Requirements

### Requirement: Leave handlers hold the swap
Unless the page left opted in to leave work first, the destination's fetch
SHALL start at once, in parallel with the page's leave handlers. The swap
SHALL wait until every leave handler has finished, or until 2 seconds have
passed since the leave began, and SHALL then go on whatever their outcome. A
navigation that is stopped or replaced SHALL stop waiting at once. The
pending marks SHALL cover the wait. Without a leave handler nothing waits.

#### Scenario: Fast handler
- **WHEN** a page's leave handler calls a procedure that answers after 300 ms and the destination answers after 50 ms
- **THEN** the destination is shown once the call has answered, not before

#### Scenario: Slow handler
- **WHEN** a page's leave handler calls a procedure that answers after 10 seconds
- **THEN** the destination is shown about 2 seconds after the click, and the call still reaches the server

#### Scenario: Stop during the wait
- **WHEN** the visitor stops a navigation whose destination has been fetched while a leave handler still runs
- **THEN** the navigation ends at once, not when the handler finishes or the limit passes

#### Scenario: Pending mark
- **WHEN** the wait lasts one second
- **THEN** the `html` element carries `data-templstack-pending` from 200 ms until the destination is shown

## ADDED Requirements

### Requirement: Leave event before the fetch
For a navigation in place, `templstack:leave` SHALL fire before the
destination's fetch is requested. A page that does not opt in to leave work
first SHALL have its destination requested, or its copy fetched ahead
taken, in the same task as without any leave handler, and its leave
handlers SHALL start a microtask after the navigation started, once the
code that navigated has returned.

#### Scenario: No opt-in
- **WHEN** a page with a leave handler without `on.BeforeFetch` and no held event is left by a link
- **THEN** the event fires and the destination's fetch is requested in the click's task, and the handler starts after both

#### Scenario: Prefetched copy without opt-in
- **WHEN** a link fetched ahead is clicked on a page whose leave handler without `on.BeforeFetch` calls a procedure
- **THEN** the click shows the copy fetched ahead, and the page is not requested again

#### Scenario: Navigating handler
- **WHEN** a click handler runs `ui.Go("/x")` then `n.Set(9)` on a page whose leave handler without `on.BeforeFetch` saves `n`
- **THEN** the leave handler saves 9

### Requirement: Leave work before the fetch
When the page left in place has a bound `on.Leave` handler with
`on.BeforeFetch`, or a listener held `templstack:leave`, the runtime SHALL
fetch the destination only after those handlers and every held promise have
settled, fulfilled or rejected, or 2 seconds have passed since the leave
began. Leave handlers without the option SHALL still start with the event,
and the swap SHALL still wait for them.

#### Scenario: Draft saved before the destination renders
- **WHEN** a page whose `on.Leave` handler with `on.BeforeFetch` saves a draft through a procedure is left by a link to a page that renders the draft
- **THEN** the destination is requested after the procedure call answered, and shows the draft

#### Scenario: Failing save
- **WHEN** the call of an `on.BeforeFetch` leave handler fails
- **THEN** the destination is fetched once the call failed

#### Scenario: Slow save
- **WHEN** the call of an `on.BeforeFetch` leave handler answers after 10 seconds
- **THEN** the destination is requested 2 seconds after the leave began

#### Scenario: Back and forward
- **WHEN** a visitor goes back or forward in place from a page with an `on.BeforeFetch` leave handler
- **THEN** the entry's page is requested after the handler's call answered

### Requirement: Holding the leave event
The detail of `templstack:leave` SHALL carry `hold(promise)`, callable by any
listener during the dispatch, any number of times. A value that is not
thenable SHALL be ignored. A call after the dispatch SHALL do nothing and
SHALL be reported once per document in development mode.

#### Scenario: Script saves before the fetch
- **WHEN** a listener of `templstack:leave` calls `event.detail.hold(fetch("/draft", { method: "POST", keepalive: true }))`
- **THEN** the destination is requested after that request answered

#### Scenario: Late hold
- **WHEN** a listener keeps the detail and calls `hold` after the dispatch
- **THEN** nothing waits, and development mode reports it once

### Requirement: No earlier copy after leave work first
A navigation that waited for leave work first SHALL forget every page
fetched ahead before the wait ended, the destination's and any other, so
that neither it, its redirect destinations, nor a later navigation shows a
copy that may predate the save: each is requested again.

#### Scenario: Hovered link
- **WHEN** the visitor rests the pointer on a link long enough for a prefetch, then clicks it on a page with an `on.BeforeFetch` leave handler
- **THEN** the destination is requested again after the handler's call answered, and the prefetched copy is not shown

#### Scenario: Another link fetched ahead
- **WHEN** links to B and C were fetched ahead on A, the visitor leaves A for B with leave work first, then follows C from B within 30 seconds
- **THEN** C is requested again

### Requirement: Leave work first when the navigation does not go
The leave guard SHALL be asked before any leave work: a visitor who stays
causes no leave event, no leave handler and no fetch. A navigation stopped or
replaced while it waits for leave work first SHALL fetch nothing for itself;
the leave work already started SHALL NOT be undone, and a replacing
navigation SHALL wait for the same leave work without starting it again.

#### Scenario: Navigation from the leave
- **WHEN** a `templstack:leave` listener or a leave handler on a page without `on.BeforeFetch` starts a navigation
- **THEN** that navigation waits for the leave handlers to start and requests its destination afresh

#### Scenario: Visitor stays
- **WHEN** a leave guard asks and the visitor stays on a page with an `on.BeforeFetch` leave handler
- **THEN** the handler does not run and nothing is fetched

#### Scenario: Second click during the wait
- **WHEN** the visitor clicks a second link while an `on.BeforeFetch` handler's call is under way
- **THEN** the first destination is never requested, and the second is requested once the call answered

#### Scenario: Pending mark during the wait
- **WHEN** a link is clicked on a page whose `on.BeforeFetch` handler's call takes one second
- **THEN** the link carries `data-templstack-pending` from the click, and the `html` element from 200 ms

### Requirement: Leave work first is for navigations in place
Leave work first SHALL apply to navigations in place only: links, GET forms,
`ui.Go`, `ui.Replace`, redirects followed in place, and back and forward
shown in place. A document load (a link outside the page list, a reload,
closing the window) SHALL keep the browser's `pagehide` and wait for
nothing, and `ui.RefreshPage()` SHALL run no leave work.

#### Scenario: Reload
- **WHEN** the visitor reloads a page with an `on.BeforeFetch` leave handler
- **THEN** the handler does not run and the browser loads the page at once

#### Scenario: Refresh of the page
- **WHEN** `ui.RefreshPage()` runs on a page with an `on.BeforeFetch` leave handler
- **THEN** the handler does not run and the page is fetched at once
