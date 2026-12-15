## ADDED Requirements

### Requirement: Refreshing the page in place
`ui.RefreshPage()` in an event handler, a trigger or the function of an
Effect, and an answer that carries `X-Templstack-Refresh-Page: 1`, SHALL make
the runtime fetch the current URL again, with the request and checks of a
navigation in place, and swap the page as a navigation swaps it: the head
region, the attributes of the html element, the body, the kept elements, the
bindings started anew.

#### Scenario: Language switched in place
- **WHEN** a handler stores another language and calls `ui.RefreshPage()`
- **THEN** the page's texts, `<html lang>` and its title come from one fetch of the current URL

### Requirement: A refresh keeps the entry and the position
A refresh SHALL add no history entry, change neither the address nor the
scroll position, not ask the leave guard, and start no view transition.

#### Scenario: No guard, no scroll
- **WHEN** a leave guard is true and the page is scrolled when `ui.RefreshPage()` runs
- **THEN** the visitor is not asked, `history.length` is unchanged and the page keeps its scroll position

### Requirement: A refresh never takes a fetched page
A refresh SHALL never take its page from the cache of fetched pages, and
SHALL empty that cache.

#### Scenario: Prefetched page bypassed
- **WHEN** the current URL was fetched ahead and `ui.RefreshPage()` runs
- **THEN** a new request is sent, and a later link to a prefetched page fetches it again

### Requirement: Where the refresh call is allowed
The translator SHALL refuse `ui.RefreshPage()` where it refuses `ui.Go`;
on the server it SHALL panic.

#### Scenario: Refused outside a handler
- **WHEN** a reactive text calls `ui.RefreshPage()`
- **THEN** the generator fails with "navigating outside a handler"

### Requirement: What a refresh keeps
A refresh SHALL carry only the value of a two-way binding (`Bind`,
`BindField`, `BindAt`, `BindGroup`, a bound `details`) on an element with a
non-empty `id`, when the value differs from the one the old page's server
render gave that binding; a radio group is carried through its checked
radio's `id`. Writes that `Lazy` or `Debounce` fields hold back SHALL be made
before the fetch and again before the values are read.

#### Scenario: Typed text kept
- **WHEN** the visitor typed "hello" into a field with an id bound to a signal whose server value was "" and the page is refreshed
- **THEN** the new field of that id shows "hello", and a text the visitor did not change shows the server's new value

#### Scenario: Lazy field
- **WHEN** a field bound with `Lazy` holds text typed while the page was fetched
- **THEN** the text is written before the values are read, and kept

#### Scenario: Handler state
- **WHEN** a handler set a signal that no control binds and the page is refreshed
- **THEN** the new page shows the server's value

### Requirement: Where a kept value lands
A carried value SHALL be written, through that binding's own write path, into
the new page's only two-way binding on an element with the same `id`, if it is
of the same kind and value type, the new server render gave it the same value
as the old one, and the control is neither disabled nor read-only (for a
select: has an option of the value); otherwise the server's value SHALL stay.
An `id` on more than one two-way binding of either page SHALL carry nothing.

#### Scenario: List that lost a row
- **WHEN** rows A, B and C have boxes with ids from their keys, the visitor ticks B, the server removes A and the page is refreshed
- **THEN** B's box is ticked and C's is not

#### Scenario: Server changed the value
- **WHEN** the visitor edited a field and the new server render gives it another value than the old one did
- **THEN** the field shows the server's new value

#### Scenario: Repeated id
- **WHEN** three rows render a box with the same written id `done`, the visitor ticks one and the page is refreshed
- **THEN** no box is ticked, every other control with an id of its own is carried, and development mode reports the id once

#### Scenario: Locked control
- **WHEN** the new page renders the control of a carried value disabled or read-only
- **THEN** the control keeps the server's value

#### Scenario: Select without the option
- **WHEN** the visitor chose an option the new page's select no longer has
- **THEN** the select keeps the server's value

#### Scenario: Equal base after a save
- **WHEN** a procedure saved a field the visitor typed into, the server renders it empty as before, and the page is refreshed
- **THEN** the typed text stays: the handler sets the field's signal to clear it

#### Scenario: Another kind of control
- **WHEN** the new page's element with the id is bound to a value of another type or by another kind of binding
- **THEN** nothing is written into it

### Requirement: A shard's echo stays the visitor's
A shard's new render that gives a signal the value its request sent SHALL NOT
make that value the server's: a refresh still carries it.

#### Scenario: Echoed value
- **WHEN** the visitor typed "abc" in a shard's bound field, the shard's request sent it and the answer rendered "abc", and the page is refreshed with "" for the field as before
- **THEN** the field shows "abc"

### Requirement: What a refresh does not keep
A control without an `id` or without a binding, an optimistic value, state
set by handlers, and a deferred or lazy shard not loaded when the refresh
ends SHALL NOT be carried.

#### Scenario: Control without an id
- **WHEN** the visitor typed into a bound control without an id and the page is refreshed
- **THEN** the control shows the server's value

### Requirement: Focus after a refresh
Focus and selection SHALL return to the element with the same `id`; an
element without an `id` is not found again.

#### Scenario: Focused field
- **WHEN** the visitor's cursor is in a field with an id and the page is refreshed
- **THEN** the new field of that id is focused with the same selection

#### Scenario: Focused field without an id
- **WHEN** the focused control has no id and the page is refreshed
- **THEN** the focus does not move to its new counterpart

### Requirement: When a refresh cannot stay in place
A refresh whose answer cannot be shown in place (another head digest, a
`noscript` outside the head, another build, not a page) or whose fetch fails
SHALL reload the document after the leave guard's question; a visitor who
stays SHALL end the refresh with the page as it is. A failure once the new
body is in SHALL reload without the question. Before the runtime
navigates in place, a refresh SHALL be that reload. A framework redirect
answer SHALL be followed as a replace, nothing carried.

#### Scenario: Head changed
- **WHEN** the refreshed page has another head digest and a leave guard is true
- **THEN** the visitor is asked; staying keeps the page and ends the refresh, leaving reloads the document

#### Scenario: Failure after the swap
- **WHEN** binding the new page throws once its body is in and a leave guard is true
- **THEN** the document reloads without the question

#### Scenario: Redirect answer
- **WHEN** the refresh is answered with a redirect answer to `/login`
- **THEN** `/login` replaces the current entry

### Requirement: Refreshes in a row are slowed
After five refreshes in a row, each starting within one second of the end of
the one before, further refreshes SHALL run at most once a second, the ones
asked for meanwhile making one, and the runtime SHALL report it once in the
console: "more than five page refreshes in a row; slowed to one per second". A pause longer than a second SHALL start the count again.

#### Scenario: A page that refreshes itself
- **WHEN** a mounted handler calls a procedure that answers with `cx.RefreshPage` on every page
- **THEN** after five refreshes the page refreshes once a second and the console says so once

### Requirement: Refreshes and navigations under way
A refresh started while a navigation in place is under way SHALL do
nothing; a navigation that starts while a refresh is under way SHALL abort
it; of two refreshes the later one SHALL win.

#### Scenario: Two refreshes
- **WHEN** `ui.RefreshPage()` runs twice before the first answer arrives
- **THEN** the first request is aborted and the page is swapped once

## MODIFIED Requirements

### Requirement: Navigation request and event
The runtime's page requests SHALL carry the header `X-Templstack-Navigate: 1`.
After a page was shown in place, the event `templstack:navigate` with
`{url, driver}` SHALL fire on the document. After a refresh of the page the
detail SHALL carry one more member, `refresh: true`.

#### Scenario: Request header
- **WHEN** a link is followed in place
- **THEN** the request carries `X-Templstack-Navigate: 1`

#### Scenario: Event after the swap
- **WHEN** a page was shown in place
- **THEN** `templstack:navigate` fired on the document with the page's URL and the name of the driver

#### Scenario: Event after a refresh
- **WHEN** the page was refreshed in place
- **THEN** `templstack:navigate` fired with the page's URL, the driver and `refresh: true`

### Requirement: Navigations without a leave event
The runtime SHALL NOT dispatch `templstack:leave` for a prefetch, for a move
that keeps the page on screen (a fragment link, a change of URL state alone,
back or forward between entries of the page on screen, a refresh of the
page), nor when the document itself goes away: a link or destination left to
the browser, a reload, closing the window. Those are covered by the browser's
`pagehide`.

#### Scenario: URL state only
- **WHEN** a link changes only a URL-state key of the page on screen
- **THEN** `templstack:leave` does not fire

#### Scenario: Reload link
- **WHEN** a visitor follows a link with `data-templstack-reload`
- **THEN** `templstack:leave` does not fire

#### Scenario: Page refreshed
- **WHEN** `ui.RefreshPage()` runs
- **THEN** `templstack:leave` does not fire
