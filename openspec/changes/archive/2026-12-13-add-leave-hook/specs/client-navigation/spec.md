## ADDED Requirements

### Requirement: Leave event before a page is left in place
Before a navigation in place replaces the page, the runtime SHALL dispatch
`templstack:leave` on the document, a `CustomEvent` that does not bubble and
cannot be cancelled, with `detail.url` the destination's URL. It SHALL fire
after the leave guards let the navigation go and before the swap, once per
leave, for links, GET forms, `ui.Go`, `ui.Replace`, redirects of procedures,
shards and forms, and back and forward, under both drivers.

#### Scenario: Link to another page
- **WHEN** a visitor clicks a link to another page of the application shown in place
- **THEN** `templstack:leave` fires with the link's URL while the old page's elements are still in the document, and `templstack:navigate` fires after the swap

#### Scenario: Back
- **WHEN** a visitor goes back to an entry of another page shown in place
- **THEN** `templstack:leave` fires once before that page is shown

#### Scenario: Guard kept the page
- **WHEN** a leave guard asks and the visitor chooses to stay
- **THEN** `templstack:leave` does not fire

### Requirement: Navigations without a leave event
The runtime SHALL NOT dispatch `templstack:leave` for a prefetch, for a move
that keeps the page on screen (a fragment link, a change of URL state alone,
back or forward between entries of the page on screen), nor when the
document itself goes away: a link or destination left to the browser, a
reload, closing the window. Those are covered by the browser's `pagehide`.

#### Scenario: URL state only
- **WHEN** a link changes only a URL-state key of the page on screen
- **THEN** `templstack:leave` does not fire

#### Scenario: Reload link
- **WHEN** a visitor follows a link with `data-templstack-reload`
- **THEN** `templstack:leave` does not fire

### Requirement: Leave handlers hold the swap
The destination's fetch SHALL start at once, in parallel with the page's
leave handlers. The swap SHALL wait until every leave handler has finished,
or until 2 seconds have passed since the leave began, and SHALL then go on
whatever their outcome. A navigation that is stopped or replaced SHALL stop
waiting at once. The pending marks SHALL cover the wait. Without a leave
handler nothing waits.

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

### Requirement: Leave on back and forward
Back and forward shown in place SHALL dispatch the leave event and run the
leave handlers with the same wait, under both drivers: the address already
shows the destination while the old page stays on screen until the swap.

#### Scenario: Back with a leave handler
- **WHEN** a visitor goes back from a page whose leave handler calls a procedure
- **THEN** the server gets the call before the earlier page is shown

### Requirement: One leave per page left
A second navigation started while a leave is waiting SHALL replace the
destination and SHALL NOT dispatch the event or run the handlers again. A
navigation that ends with the page still on screen (stopped, a refused
redirect destination, a document load that keeps the document) SHALL end
the leave: the next navigation is a new leave.

#### Scenario: Second click during the wait
- **WHEN** a visitor clicks a second link while a leave handler of the page is still running
- **THEN** the second destination is shown, and the event fired and the handler ran once

### Requirement: Leave when the destination loads as a document
When the destination of a navigation in place turns out not to be shown in
place (a network failure, another build or head, not HTML), the leave event
SHALL have fired once already, before the fetch; the document load SHALL
wait for the leave handlers as the swap does, with the same limit.

#### Scenario: Destination of another build
- **WHEN** a page with a leave handler is left by a link whose destination answers with another build
- **THEN** `templstack:leave` fires once, the handler runs, and the destination loads as a document after the handler finished
