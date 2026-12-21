## MODIFIED Requirements

### Requirement: Link to the page already shown
A click on a link to a listed page whose URL equals the current URL as
written, with no fragment, SHALL load that page again in place and replace the
current history entry instead of adding one, whether the runtime or the
application (its own `history.pushState` or `replaceState` on the page on
screen) made that entry, under both drivers. A link to any other text SHALL
add an entry, also when it names the same state (its pairs in another order, a
URL-state key changed, a fragment added) and when a redirect brings it back to
the address on screen: an entry is its address's text (capability
`url-state`, requirement "Query pairs are compared by key"). While a back or
forward has reached its entry and its page is not on screen yet, the address
on screen is not that entry's: a link to it adds an entry, under both drivers
(requirement "A link during a pending back or forward adds its entry").

#### Scenario: Same URL twice
- **WHEN** a visitor on `/about` clicks a link to a listed page to `/about` and then goes back
- **THEN** the page is loaded again in place, history holds one entry for `/about`, and going back shows the page visited before `/about`

#### Scenario: Another text of the same page
- **WHEN** a visitor on `/a?j=0&k=1` follows a link to `/a?k=1&j=0`, to `/a?j=0&k=2#sec`, or to `/r`, which redirects to `/a?j=0&k=1`
- **THEN** each adds a history entry, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: the rows `history: a link to the same pairs in another order adds an entry`, `history: a link to a changed followed key and a fragment adds an entry`, `history: a link to an address a redirect brings back to the one on screen adds an entry`, and `api: ...`)

#### Scenario: A link with an empty href
- **WHEN** a visitor on `/a?j=0&k=1` follows a link with `href=""`
- **THEN** it is taken over, fetched, and replaces the current entry: one entry, the same address, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an empty href (the address on screen) replaces the entry`, and `api: ...`)

#### Scenario: A link with an empty href on an address with a fragment
- **WHEN** a visitor on `/a?j=0&k=1#x` follows a link with `href=""`, which is the address without its fragment
- **THEN** the runtime does not take it over, nothing is fetched and no entry is added by it: the browser loads it, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: at an address with a fragment, a link with an empty href is the browser's`, and `api: ...`)

#### Scenario: A link with an href of a question mark
- **WHEN** a visitor on `/a?j=0&k=1` follows a link with `href="?"`, which is `/a?`, another text than `/a`
- **THEN** it is taken over and adds an entry, the address is `/a?` and, the same state being on screen, nothing is fetched, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an href of ? (an empty query, another text) adds an entry`, and `api: ...`)

#### Scenario: The application's own entry
- **WHEN** the application calls `history.pushState` to `/a?app=1` on the page on `/a?j=0&k=1` and the visitor follows a link to exactly `/a?app=1`
- **THEN** the link is taken over and fetched once, the address is `/a?app=1` and the entry the application pushed is replaced: two entries, under both drivers (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the application's own current entry replaces it`, and `api: ...`)


## ADDED Requirements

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
guard SHALL be asked once, by the back or forward, not again by that link. A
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
