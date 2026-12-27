## ADDED Requirements

### Requirement: A navigation the page cancelled is left alone
Under the Navigation API, a navigation that a `navigate` listener of the page,
added before the runtime's, cancelled SHALL be left alone on every path: the
runtime SHALL NOT intercept it or start one of its own in its place, SHALL begin
nothing for it (no pending mark, request, question, change of URL state or
document load), a back or forward included, and SHALL NOT count it as a newer
navigation. A navigation under way that the browser aborted for it SHALL be
treated as one the visitor stopped.

#### Scenario: A cancelled link
- **WHEN** the page's `navigate` listener cancels the navigation of a link, plain or with `data-templstack-replace`, whose click the document also stops
- **THEN** it is not intercepted, no pending mark is set, nothing is requested and the history is unchanged (`browser/test/stoppedEventsMore.test.mjs`: `api: a link whose navigation the page's own navigate listener cancelled is not followed`, and `api: a replacing link ...`)

#### Scenario: A cancelled back
- **WHEN** the page's `navigate` listener cancels a back to an entry of the page on screen whose URL state differs, or to an entry that would load as a document
- **THEN** it is not intercepted, and the history, the page, its URL state, the requests and the loads are unchanged (`stoppedEventsMore.test.mjs`: `api: a back to an entry of the page on screen the page's own navigate listener cancelled is left alone`, and `api: a back to an entry that loads as a document ...`)

#### Scenario: A cancelled navigation after a pending back
- **WHEN** a back is pending and the page's `navigate` listener cancels the navigation of a link clicked meanwhile
- **THEN** the page the address shows is loaded, as after Stop (`stoppedEventsMore.test.mjs`: `api: a pending back that a navigation the page cancelled aborted loads the page the address shows, as after Stop`)

## MODIFIED Requirements

### Requirement: Same behavior with and without the Navigation API
Every requirement of this capability SHALL hold in the same way whether the
browser offers navigation interception through the Navigation API or only
the History API. The runtime SHALL use the Navigation API where the browser
offers interception and the History API otherwise. The exception is a click
whose propagation a listener of the page stops: what follows it differs, as
"Who cancels a GET form or a replacing link" says.

#### Scenario: Browser with the Navigation API
- **WHEN** a browser that offers navigation interception follows a link to a listed page to `/about`, then goes back, then follows a fragment link and goes back again
- **THEN** each step shows the same pages, addresses and scroll positions as in a browser without the Navigation API, and no new document is loaded

#### Scenario: Browser without the Navigation API
- **WHEN** a browser without `window.navigation` follows the same steps
- **THEN** each step shows the same pages, addresses and scroll positions, and no new document is loaded

#### Scenario: Failure under either API
- **WHEN** a link to a listed page points to a response that is not HTML, in a browser with and in one without the Navigation API
- **THEN** both browsers load the destination as a normal document

### Requirement: Who cancels a GET form or a replacing link
A GET form submission or a click on a link with `data-templstack-replace`
SHALL be taken in place only after the handlers of the element, its
ancestors and the document have run, and SHALL be left alone when one of
them cancelled it. A cancel by a window-level listener registered after the
runtime SHALL NOT be required to be seen.

A listener that stops a click from propagating cancels nothing, and under both
drivers it keeps the click from the runtime's window listener. Under the
Navigation API the runtime SHALL still follow in place a link with
`data-templstack-replace`, or a link to the address of the entry a back or
forward reached while another entry's page is still shown, with the history
behaviour the link calls for: it SHALL cancel the browser's navigation from its
`navigate` event and start its own, a replace or a push, whose own `navigate`
event asks the leave guard. That holds where a listener of the document stops
the click, and also where one of the link itself does when the event has
`sourceElement`. Without `sourceElement` (Chrome before 135) a click stopped on
the link itself leaves the navigation to the browser as it makes it. Without the
Navigation API a stopped click is left to the browser, which loads the document.

#### Scenario: Handler cancels the search
- **WHEN** a document-level submit handler the page registered after the runtime calls `preventDefault()` on the search form's submission
- **THEN** nothing is requested and the address stays

#### Scenario: A replacing link whose click the document stops
- **WHEN** under the Navigation API a listener of the document stops the propagation of the click of a link with `data-templstack-replace`, with and without precommit handlers
- **THEN** the destination is shown in place, it replaces the current entry and no document is loaded (`browser/test/stoppedEventsMore.test.mjs`: `api: a replacing link whose click a listener of the document stops replaces the entry, in place`, and `api: without precommit: ...`; `internal/browsercases` `TestReplacingLinkStoppedOnTheDocument`: `replacing`)

#### Scenario: A replacing link whose click the link itself stops
- **WHEN** a listener of the link itself stops it and the `navigate` event has `sourceElement`, with and without precommit handlers
- **THEN** the destination is shown in place and replaces the current entry (`stoppedEventsMore.test.mjs`: `api: a replacing link whose click a listener of the element stops replaces the entry, in place`, and `api: without precommit: ...`)

#### Scenario: A plain link whose click the document stops
- **WHEN** under the Navigation API a listener of the document stops the click of a plain link to a listed page
- **THEN** the destination is shown in place (`stoppedEventsMore.test.mjs`: `api: a link whose click a document listener stops is followed in place`)

#### Scenario: A stopped click and a leave guard
- **WHEN** a guard is true, the click of a replacing link is stopped on the document, the visitor refuses, then clicks again and accepts
- **THEN** each click asks once; after the refusal nothing is requested and the address stays, after the acceptance the destination replaces the entry (`stoppedEventsMore.test.mjs`: `api: a replacing link whose stopped click a leave guard refuses asks once and stays`)

#### Scenario: No sourceElement, stopped on the document
- **WHEN** the `navigate` event has no `sourceElement` and a listener of the document stops the click of a replacing link
- **THEN** the destination is shown in place and replaces the entry (`stoppedEventsMore.test.mjs`: `api: without sourceElement a replacing link whose click a document listener stops replaces the entry`)

#### Scenario: No sourceElement, stopped on the link
- **WHEN** the `navigate` event has no `sourceElement` and a listener of the link itself stops the click of a link, plain or replacing
- **THEN** the navigation is left to the browser and nothing is requested in place (`stoppedEventsMore.test.mjs`: `api: without sourceElement a link whose click a listener of its own stops is left to the browser`, and the same with `a replacing link`)

#### Scenario: A stopped click without the Navigation API
- **WHEN** without the Navigation API a listener of the document stops the click of a link, plain or with `data-templstack-replace`
- **THEN** the runtime does not follow it and the browser loads the document, adding an entry, also for the replacing link (`stoppedEventsMore.test.mjs`: `history: a link whose click a document listener stops is left to the browser`; `TestReplacingLinkStoppedOnTheDocument`: `replacing`, on the History driver)

### Requirement: A link during a pending back or forward adds its entry
Under the Navigation API driver the browser makes the entry of a back or
forward current when it commits the traversal, before the page of that entry is
shown in place, so for a while the address is the entry's and the page on
screen is another entry's. The driver SHALL keep the key of the entry whose
page is on screen, and the key of the entry the last back or forward shown in
place reached, until another entry is current. While the current entry is the
one a back or forward reached and its page is not on screen yet, a link, or a
GET form, followed in place to that entry's address SHALL add an entry after it,
as the History driver does (capability `url-state`, requirement "Query pairs are
compared by key"): the driver starts the navigation itself as a push, and the
browser's own, which would replace the entry reached, is cancelled. The leave
guard SHALL be asked once, by the back or forward, not again by that link. It
SHALL be so too where a listener of the page stops the propagation of that
link's click, as far as "Who cancels a GET form or a replacing link" says. A
navigation the application asked to replace (`ui.Replace`, a link with
`data-templstack-replace`) SHALL still replace. A push still loading whose entry
the browser already committed (no precommit handlers) is not an entry a back
or forward reached: the same link followed again, or a GET form to its address,
is the same entry, and one entry is added. Once the page of the entry the
traversal reached is on screen, or the entry is one a URL-state-only change
made (its entry is the one on screen at once), a link to its address SHALL
replace the entry, as before. A page that failed to bind is on screen all the
same, and a push stopped before it committed leaves the page on screen the
current entry's.

#### Scenario: The traversal is pending
- **WHEN** the page on `/a?q=1` follows a link to `/b?q=1`, goes back, and the page of `/a?q=1` is still being fetched, with and without precommit handlers
- **THEN** the entries are `/a?q=1`, `/b?q=1` with the first current, the body is still `/b`'s and the request of the traversal is not aborted (`browser/test/navigate.apiPendingTraversal.test.mjs`: `the traversal is pending: the entry it reached is current, the page left is on screen`, and `without precommit: ...`)

#### Scenario: A link to the address of the entry reached
- **WHEN** a back (or a forward) reached the entry at `/a?q=1` (or `/b?q=1`) and a link to that address is followed while its page is pending, with and without precommit handlers
- **THEN** the traversal's request is aborted, one entry is added after the entry reached (`/a?q=1`, `/a?q=1` for the back, `/a?q=1`, `/b?q=1`, `/b?q=1` for the forward) and is current, the body shows that page and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to the address of the entry a pending back reached adds an entry after it`, `forward: a link to the address of the entry a pending forward reached adds an entry after it`, and `without precommit: ...`)

#### Scenario: A link to the entry reached, its click stopped
- **WHEN** a back reached an entry, its page is pending, and a listener of the document or of the link itself stops the click of a link to that address, with and without precommit handlers
- **THEN** one entry is added after the entry reached, it is current, the body shows that page and no document is loaded (`browser/test/stoppedEventsMore.test.mjs`: `api: a link to the entry a pending back reached, its click stopped on the document, adds an entry after it`, `... stopped on the element ...`, and `api: without precommit: ...`; `internal/browsercases` `TestReplacingLinkStoppedOnTheDocument`: `reached`, on the document)

#### Scenario: A GET form to the address of the entry reached
- **WHEN** a GET form whose action and field make the address of the entry a pending back or forward reached is submitted, with and without precommit handlers
- **THEN** one entry is added after the entry reached, it is current, the body shows that page and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a GET form to the address of the entry a pending back reached adds an entry after it`, `forward: ...`, and `without precommit: ...`)

#### Scenario: A link to another page
- **WHEN** a link to `/c` is followed while a back to `/a?q=1` is pending, with and without precommit handlers
- **THEN** the entries are `/a?q=1`, `/c` with the last current and `/c` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to another page during a pending back adds its entry after the entry reached`, and `without precommit: ...`)

#### Scenario: A link to the address on screen
- **WHEN** a link to the address of the page still on screen, `/b?q=1`, is followed while a back to `/a?q=1` is pending, with and without precommit handlers
- **THEN** the entries are `/a?q=1`, `/b?q=1` with the last current, `/b` is shown and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: a link to the address on screen during a pending back adds its entry after the entry reached`, and `without precommit: ...`)

#### Scenario: The guard is asked once
- **WHEN** a page with a leave guard is left by a back, and, while that back is pending, a link to the address of the entry it reached is taken over, with and without precommit handlers
- **THEN** the guard was asked once, by the back, and the entries are `/a?q=1`, `/a?q=1` (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: the guard is asked once, by the back, when the link to the entry reached is taken over`, and `without precommit: ...`)

#### Scenario: A replace the application asked for
- **WHEN** `ui.Replace` to the address of the entry a pending back reached, or a link with `data-templstack-replace` to it, is followed, with and without precommit handlers
- **THEN** the entry is replaced: entries `/a?q=1`, `/b?q=1` with the first current, and `/a` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: ui.Replace to the entry reached during a pending back replaces it`, `back: a link with data-templstack-replace to the entry reached during a pending back replaces it`, and `without precommit: ...`)

#### Scenario: Once the page of the entry reached is shown
- **WHEN** after a link to `/c` during a pending back, the back to `/a?q=1` is done and its page shown, and a link to `/a?q=1` is followed, with and without precommit handlers
- **THEN** the entry of `/a?q=1` is replaced: entries `/a?q=1`, `/c` with the first current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `back: once the page of the entry reached is shown, a link to its address replaces it`, and `without precommit: ...`)

#### Scenario: Both drivers side by side
- **WHEN** a page on `/a?q=1` follows links to `/b?q=1` and `/c?q=1`, goes back twice with the page of `/a` pending, and a link or GET form to `/a?q=1` is followed, under the History driver, the Navigation API driver and the same without precommit handlers
- **THEN** the entries are `/a?q=1`, `/a?q=1` with the last current under all three, and `/a` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a second back pending: a link or form to A's address gives [["/a?q=1","/a?q=1"],1]`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: The back done
- **WHEN** a page on `/a?q=1` follows a link to `/b?q=1`, goes back, the page of `/a` is shown, and a link to `/a?q=1` is followed, under the three columns
- **THEN** the entry is replaced: entries `/a?q=1`, `/b?q=1` with the first current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: the back done: a link or form to A's address gives [["/a?q=1","/b?q=1"],0]`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: A push still loading, then a link to the entry reached
- **WHEN** a page on `/a?q=1` follows a link to `/b?q=1`, goes back to `/a?q=1` with its page pending, follows a link to `/c?q=1` whose page is still loading, and a link, or a GET form, to `/a?q=1` is followed
- **THEN** with the History driver and with the Navigation API driver with precommit handlers the entries are `/a?q=1`, `/a?q=1` with the last current; without precommit handlers the push to `/c?q=1` has committed and the entries are `/a?q=1`, `/c?q=1`, `/a?q=1` with the last current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: back to A, then a link to C still loading: a link or form to A's address gives [["/a?q=1","/a?q=1"],1]`, `api: ...` the same, `apiNoPrecommit: ...` with `["/a?q=1","/c?q=1","/a?q=1"]` and 2, and the same rows with `(GET form)`)

#### Scenario: A push still loading
- **WHEN** a link to `/c?q=1` is followed and its page is still loading, and the same link, or a GET form to `/c?q=1`, is followed again, under the History driver, the Navigation API driver and the same without precommit handlers
- **THEN** the entries are `/a?q=1`, `/c?q=1` with the last current, one entry for the link followed twice, and `/c` is shown (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a link to C still loading, then the same link again: [A, C]`, `...then a GET form to its address...`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: A change of URL state alone
- **WHEN** a link changes URL state alone and the same link is followed again, or a back goes to an entry made by URL state alone and a link to its address is followed, under all three columns
- **THEN** the entry is replaced: entries `/a?j=2`, `/a?j=1`, with the last current after the repeated link and the first after the back, and no document is loaded (`browser/test/navigate.apiPendingTraversal.test.mjs`: `history: a link that changes URL state alone, then the same link: ...`, `history: a back to an entry of URL state alone, then a link to its address: ...`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: A push stopped before it committed
- **WHEN** a link to `/c?q=1` is followed under the Navigation API driver with precommit handlers, stopped while its page loads, and a link to `/a?q=1`, the address on screen, is followed
- **THEN** the entry is replaced: one entry `/a?q=1` (`browser/test/navigate.apiPendingTraversal.test.mjs`: `api: a push stopped in its precommit handler, then a link to the address on screen: [A]`)

#### Scenario: A page that failed to bind
- **WHEN** the page of `/a?q=1` failed to bind once its body went in, after a back to it, and a link to `/a?q=1` is followed, under the Navigation API driver
- **THEN** the entry is replaced: entries `/a?q=1`, `/b?q=1` with the first current (`browser/test/navigate.apiPendingTraversal.test.mjs`: `api: after a back whose page failed to bind, a link to its address replaces the entry`)
