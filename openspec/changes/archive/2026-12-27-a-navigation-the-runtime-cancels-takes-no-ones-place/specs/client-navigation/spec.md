## ADDED Requirements

### Requirement: A navigation the runtime cancels takes no one's place
Under the Navigation API, a navigation the runtime itself cancels, because the
visitor refused a leave guard's question or because it starts its own in its
place, SHALL NOT count as a newer navigation. When the browser aborted a
navigation under way for one so cancelled at a refused question, the runtime
SHALL load the page the address shows if the address had already moved to a page
that is not on screen, as after Stop, and SHALL load nothing if the address had
not moved. A link that ends later, also at a layout's guard, is in "A navigation
that ends during a pending back or forward".

The navigation the runtime starts in place of the browser's own SHALL count, as
SHALL every navigation that neither a listener of the page nor the runtime
cancelled, one left to the browser included.

Limit: a `navigate` listener of the page that cancels after the runtime's
listener ran leaves the page and the address and ends the pending mark, though
the leave guard has asked. Such a late cancel still counts, so a navigation
under way that the browser aborted for it is not loaded: after a back or
forward, the address and the page differ until the next navigation or a reload.

#### Scenario: A link refused during a pending back
- **WHEN** a back the browser did not let be cancelled waits for its page, a leave guard is true, and the visitor follows a link and refuses, with and without precommit handlers
- **THEN** the guard asked once, the entries and the current one are as the back left them, and the page the address shows is loaded (`browser/test/stoppedEventsMore.test.mjs`: `api: a pending back that a link the leave guard refused aborted loads the page the address shows`, and `api: without precommit: ...`)

#### Scenario: A replacing link refused during a pending back
- **WHEN** the same back is pending and the visitor refuses at a link with `data-templstack-replace` whose click the document stops, so the runtime cancels the browser's navigation and starts its own, with and without precommit handlers
- **THEN** the guard asked once, the history is unchanged and the page the address shows is loaded (`stoppedEventsMore.test.mjs`: `api: a pending back that a replacing link whose click was stopped the leave guard refused aborted loads the page the address shows`, and `api: without precommit: ...`)

#### Scenario: A forward refused during a pending back
- **WHEN** the same back is pending and the visitor refuses a forward to an entry that loads as a document, with and without precommit handlers
- **THEN** the guard asked once, the history is unchanged and the page the address shows is loaded (`stoppedEventsMore.test.mjs`: `api: a pending back that a forward that loads a document the leave guard refused aborted loads the page the address shows`, and `api: without precommit: ...`)

#### Scenario: A link refused during a redirect whose address has not moved
- **WHEN** with precommit handlers a redirect's navigation to another page waits for its page, a leave guard is true, and the visitor follows a link and refuses
- **THEN** the page and the address stay, nothing is loaded and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a pending redirect that a link the leave guard refused aborted leaves the page and its address`)

#### Scenario: A link refused during a redirect whose address has moved
- **WHEN** without precommit handlers a redirect's navigation has moved the address and waits for its page, a leave guard is true, and the visitor follows a link and refuses
- **THEN** the redirect's destination, which the address shows, is loaded and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: without precommit: a pending redirect that a link the leave guard refused aborted loads the page the address shows`)

#### Scenario: The runtime's own navigation takes the place
- **WHEN** a back is pending without precommit handlers, a link to the address of the entry it reached, its click stopped on the document, is started again by the runtime, and the visitor then stops that navigation
- **THEN** nothing is loaded when it takes the back's place, one entry is added, and after the stop the page the address shows is loaded (`stoppedEventsMore.test.mjs`: `api: a link started again during a pending back takes its place; stopped, the page the address shows loads`)

#### Scenario: A navigation left to the browser takes the place
- **WHEN** a back is pending and the visitor follows a link that loads as a document
- **THEN** the runtime loads nothing itself (`browser/test/navigate.api.test.mjs`: `a back or forward a newer navigation supersedes while its page is fetched loads nothing`, the `documentLink` case)

### Requirement: A navigation that ends during a pending back or forward
Under the Navigation API with precommit handlers, when a navigation in place
ends before it commits, because the visitor stopped it, its redirect's
destination was refused or the visitor refused a layout's leave guard, and no
newer navigation took its place, the runtime SHALL load the page the address
shows if the current entry is one a back or forward reached whose page is not on
screen, and SHALL otherwise load nothing and keep the page and its address.

A refusal at a leave guard refuses only the navigation it was asked for. A back
or forward that was not asked, because the browser did not let it be cancelled
or no guard was true yet, goes on: the runtime SHALL NOT ask again for the load
of its page, and the input the guard protects is lost.

Limit: under the Navigation API without precommit handlers, when a link that
replaces the entry aborted a pending back or forward and is then refused, by a
layout's leave guard or because its redirect's destination is refused, the
runtime SHALL restore the entry's address and SHALL NOT load its page: the
address and the page on screen differ until the next navigation or a reload.

Limit: under the History driver, a link that the page's own leave guard refuses
while a back or forward is pending SHALL NOT abort it, and the page of the entry
reached SHALL be shown. When a layout's leave guard refuses the link, or its
redirect's destination is refused, after the link aborted the pending back or
forward, the runtime SHALL load nothing: the address and the page on screen
differ until the next navigation or a reload.

#### Scenario: A link stopped during a pending back
- **WHEN** with precommit handlers a back the browser did not let be cancelled waits for its page, a link is followed and the visitor stops it before it commits
- **THEN** the page the address shows is loaded once, the history is as before the link and no pending mark is left (`browser/test/stoppedEventsMore.test.mjs`: `api: a pending back aborted by a link that the visitor stops before it commits loads the page the address shows`)

#### Scenario: A link redirected to a refused destination during a pending back
- **WHEN** with precommit handlers a back the browser did not let be cancelled waits for its page, a link is followed and it is redirected to a refused destination
- **THEN** the page the address shows is loaded once, the history is as before the link and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a pending back aborted by a link that is redirected to a refused destination before it commits loads the page the address shows`)

#### Scenario: A link a layout's guard refuses during a pending back
- **WHEN** with precommit handlers a back the browser did not let be cancelled waits for its page, a link is followed and the visitor refuses the question of a layout's guard
- **THEN** the guard asked once and the page the address shows is loaded once, the history is as before the link and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a pending back aborted by a link that a layout's guard refuses before it commits loads the page the address shows`)

#### Scenario: A link stopped with nothing pending
- **WHEN** with precommit handlers and no back or forward pending, a link is followed and the visitor stops it before it commits
- **THEN** nothing is loaded, the page and its address stay and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a link alone that the visitor stops before it commits loads nothing`)

#### Scenario: A link redirected to a refused destination with nothing pending
- **WHEN** with precommit handlers and no back or forward pending, a link is followed and it is redirected to a refused destination
- **THEN** nothing is loaded, the page and its address stay and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a link alone that is redirected to a refused destination before it commits loads nothing`)

#### Scenario: A link a layout's guard refuses with nothing pending
- **WHEN** with precommit handlers and no back or forward pending, a link is followed and the visitor refuses the question of a layout's guard
- **THEN** the guard asked once, nothing is loaded, the page and its address stay and no pending mark is left (`stoppedEventsMore.test.mjs`: `api: a link alone that a layout's guard refuses before it commits loads nothing`)

#### Scenario: Limit, a replacing link redirected to a refused destination without precommit handlers
- **WHEN** without precommit handlers a back waits for its page, a replacing link is followed and is redirected to a refused destination
- **THEN** the entry has its address again, nothing is loaded or requested anew and the page left stays on screen (`stoppedEventsMore.test.mjs`: `api: without precommit: limit: a pending back aborted by a replacing link that is redirected to a refused destination is not loaded: the address is its, the page the one left`)

#### Scenario: Limit, a replacing link a layout's guard refuses without precommit handlers
- **WHEN** without precommit handlers a back waits for its page, a replacing link is followed and the visitor refuses the question of a layout's guard
- **THEN** the guard asked once, the entry has its address again, nothing is loaded or requested anew and the page left stays on screen (`stoppedEventsMore.test.mjs`: `api: without precommit: limit: a pending back aborted by a replacing link that a layout's guard refuses is not loaded: the address is its, the page the one left`)

#### Scenario: The page's guard refuses a link under the History driver
- **WHEN** under the History driver a back is pending and the visitor refuses the question of the page's own guard at a link
- **THEN** the back's request is not aborted, its page is shown at its address and nothing is loaded as a document (`browser/test/navigate.regionBounds.test.mjs`: `history: a link followed during a pending back that the page's guard refuses lets the back show its page`)

#### Scenario: Limit, a layout's guard refuses a link under the History driver
- **WHEN** under the History driver a back is pending and the visitor refuses the question of a layout's guard, asked once a link's answer is there
- **THEN** the back's request was aborted, the address is the back's, the page left stays on screen and nothing is loaded (`navigate.regionBounds.test.mjs`: `history: a link followed during a pending back that a layout's guard refuses, limit: leaves the back's address over the page left`)

#### Scenario: Limit, a refused redirect of a link under the History driver
- **WHEN** under the History driver a back is pending and a link is redirected to a refused destination
- **THEN** the back's request was aborted, the address is the back's, the page left stays on screen and nothing is loaded (`navigate.regionBounds.test.mjs`: `history: a link followed during a pending back that is redirected to a refused destination, limit: leaves the back's address over the page left`)

## MODIFIED Requirements

### Requirement: A redirect answer is never dropped
Before the navigation module is installed, and for good when it fails to
load, `go` SHALL load every destination as a document, with the same
destination check, the leave guard's question for `ui.Go` and none for a
redirect. A redirect answer of a form, a procedure or a shard SHALL end on its
destination, in place or as a document; under the Navigation API with
precommit handlers one aborted before its address was committed, for a
navigation the visitor then refused at a leave guard, is not made again ("A
navigation the runtime cancels takes no one's place"). An aborted navigation the runtime
started SHALL leave no promise unhandled. `data-templstack="ready"` SHALL be
set only after the module was installed or failed.

#### Scenario: Form submitted before the page is ready
- **WHEN** a form whose function redirects to `/done` is submitted in place while the navigation module is still loading
- **THEN** `/done` loads as a document, the function ran once, and nothing is reported in the console

#### Scenario: Navigation module fails to load
- **WHEN** the navigation module fails to load and a procedure answers with a redirect to `/account`
- **THEN** `/account` loads as a document

#### Scenario: Destination without the runtime
- **WHEN** a form's redirect in place goes to a listed page that has no `@ui.Scripts()`
- **THEN** the page loads as a document and no unhandled rejection reaches the console

### Requirement: Leave guard on navigations in place
While at least one leave guard is true, a navigation that would show another
page in place, started by a link, a GET form, `ui.Go` or `ui.Replace`, SHALL
first ask with `window.confirm` and the message of the first true guard in
document order, before anything is fetched or the address changes. When the
visitor refuses, the page, the address and the history SHALL stay as they
were, except that the page the address shows SHALL be loaded where the browser
aborted a navigation under way for the refused one and the address had already
moved to a page that is not on screen ("A navigation the runtime cancels takes
no one's place"). Under the History driver the refusal aborts nothing, and a
back or forward still pending shows its page. The condition SHALL be read when the navigation starts, so a handler
that clears it before `ui.Go` is not asked.

#### Scenario: Refused
- **WHEN** a guard with the message `Discard your changes?` is true and the visitor clicks a link to a listed page and refuses
- **THEN** nothing is requested, the address and the history are unchanged, and the page keeps its input

#### Scenario: Accepted
- **WHEN** the visitor accepts instead
- **THEN** the destination is shown in place and no second confirmation appears

#### Scenario: Cleared before going
- **WHEN** a handler runs `dirty.Set(false)` and then `ui.Go("/posts")` while the guard reads `dirty`
- **THEN** no confirmation appears

#### Scenario: Two guards
- **WHEN** two guards are true with the messages `A` and `B`, `A` first in the document
- **THEN** one confirmation with `A` appears

### Requirement: Leave guards of the layouts
While a page region is on screen, an in-place navigation SHALL first ask
the guards inside the region. A layout's guard SHALL be asked once the
answer shows a body swap or the navigation falls back to a document load,
not for a redirect; a back or forward SHALL ask every guard up front. A
visitor who refuses SHALL keep the page, except as "A navigation the runtime
cancels takes no one's place" and "A navigation that ends during a pending back
or forward" say of a navigation under way that was aborted for the refused one.

#### Scenario: Layout guard on a page swap
- **WHEN** a guard of a layout is true and the visitor follows a link to a page of the same frame
- **THEN** no confirmation appears and the layout stays

#### Scenario: Layout guard on a body swap
- **WHEN** a guard of a layout is true and the destination has another frame
- **THEN** the confirmation appears once the answer arrived, and a refusal keeps the page

#### Scenario: Layout guard before a document load
- **WHEN** a guard of a layout is true and the destination answers with an HTTP redirect, another head, another build or a network failure
- **THEN** the confirmation appears; accepted, the layout's leave work runs before the document loads

#### Scenario: Back or forward with a layout guard
- **WHEN** a guard of a layout is true and the visitor goes back under the Navigation API
- **THEN** the confirmation appears before anything is fetched
