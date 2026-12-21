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
`url-state`, requirement "Query pairs are compared by key").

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

### Requirement: History state is not destroyed
The framework SHALL NOT destroy history state it did not write. It SHALL add
its own member `templstack` to a plain-object state and keep the application's
members through its later writes, and write nothing into any other state;
applications SHALL NOT use that member. A navigation that replaces the current
entry SHALL write the framework's mark alone, so the entry's state, the
application's members included, is gone, as after a load of the address: a link
or a GET form to exactly the address of the current entry, whether the runtime
or the application made it, and `data-templstack-replace` and `ui.Replace`.

#### Scenario: Plain-object state
- **WHEN** the application set the state `{ tab: 2 }` on an entry and the framework records its position there
- **THEN** the state is `{ tab: 2, templstack: ... }` and `tab` is unchanged

#### Scenario: State that cannot hold the member
- **WHEN** the application's state for an entry is a string or `null`
- **THEN** the framework leaves it as it is and treats the entry as the application's

#### Scenario: A link to the current entry's address drops its state
- **WHEN** the entry on screen is one the application pushed with the state `{ app: 1 }` or `"app"`, one the runtime made that the application gave the members `{ app: 1 }`, or one the application made of the runtime's entry with `replaceState(null, "")`, and a link to exactly its address is followed, under the History driver
- **THEN** the entry's state is the framework's mark alone, `{ templstack: { key, index } }`, with none of the application's members, and the number of entries is the same (`browser/test/navigate.sameEntry.test.mjs`: `history: the entry the application pushed with an object state, replaced by a link, keeps none of its state and its place`, `...the application pushed with a string state...`, `...the runtime's, with the application's members...`, `...the application made in place, its state cleared...`)

## ADDED Requirements

### Requirement: A navigation in place has a time limit
A navigation in place whose destination is not ready 30 seconds after its
preparation began (once the leave work asked first is done) SHALL load, as a document, the address its preparation had reached, by `GET`.
The destination's preparation is its answer, a prefetched answer the navigation
took, its view module and the code modules it names. The address reached is
the destination of the last redirect the preparation followed, else the address
asked for: a one-time address that redirected is not asked again. A form's or a
procedure's `POST` that led to the destination SHALL NOT be sent again. A back
or forward SHALL load the entry reached without adding an entry, a navigation
that replaces (`data-templstack-replace`) SHALL replace the entry, and the
leave handlers' own wait SHALL stay as it is. A newer navigation SHALL end the
wait at once, Stop and a back too, and the wait SHALL leave no timer and no
listener behind once the preparation settled or was abandoned. The
History driver SHALL abort the preparation it gave up, so that a late answer
swaps nothing and renders nothing. A page restored from the back-forward cache
SHALL drop the limits still pending.

#### Scenario: A code module that never loads
- **WHEN** a link to `/b`, whose code module never loads, is followed
- **THEN** nothing loads before 30 s; at 30 s `/b` loads as a document (`assign`), `/b` was fetched once and not again in place and the pending marks are removed, under both drivers and for the Navigation API driver with and without precommit (`browser/test/navigate.limit.test.mjs`: `history: a destination whose code module never loads loads as a document after the limit`, `api: ...`, `api without precommit: ...`)

#### Scenario: A preparation that settles in time
- **WHEN** the module loads 1 ms before the limit
- **THEN** `/b` is shown in place, no timer is left and nothing loads when the limit would have passed (`browser/test/navigate.limit.test.mjs`: `history: a preparation that settles before the limit swaps in place and leaves no timer`)

#### Scenario: A newer navigation
- **WHEN** a second link is followed while the first destination's module still loads
- **THEN** the second is shown at once, the first leaves no timer and nothing loads at 30 s, under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a second click during the wait wins at once; the first leaves no timer`, `api: a second navigation during the wait wins at once; the first leaves no timer`, `api without precommit: ...`)

#### Scenario: The listener goes
- **WHEN** a preparation settles within the limit under the History driver
- **THEN** the abort listener the limit put on the navigation's signal is removed (`browser/test/navigate.limit.test.mjs`: `history: the limit's abort listener goes once the preparation settles`)

#### Scenario: A redirect followed in place
- **WHEN** a link to `/r`, answered with a redirect to `/b`, is followed and the code module of `/b` never loads
- **THEN** `/b` loads as a document and `/r` was fetched once, under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a redirect followed in place to a destination that hangs loads the redirect's destination as a document`, `api: ...`, `api without precommit: ...`)

#### Scenario: A form's redirect
- **WHEN** a form submitted in place is answered with a redirect to `/b` whose page never answers, or whose module never loads
- **THEN** `/b` loads as a document by `GET` and the form's `POST` was sent once, under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a form's redirect whose destination never answers loads the destination as a document, never a second POST`, `api: a form's redirect whose destination hangs loads the destination as a document, never a second POST`, `api without precommit: ...`)

#### Scenario: A replacing navigation
- **WHEN** a link with `data-templstack-replace` to a destination that hangs is followed
- **THEN** the document load replaces the current entry (`replace`), under both drivers (`browser/test/navigate.limit.test.mjs`: `history: a replacing link whose destination hangs replaces the entry with the document load`, `api: a replacing navigation whose destination hangs replaces the entry with the document load`, `api without precommit: ...`)

#### Scenario: A back to an entry that hangs
- **WHEN** back or forward goes to an entry whose page never loads its code
- **THEN** after 30 s the entry loads as a document and no entry is added: under the History driver by a `replace` of its address, under the Navigation API driver by a reload (`browser/test/navigate.limit.test.mjs`: `history: a back to an entry whose page never loads its code loads that entry as a document after the limit`, `api: a back to an entry whose page never loads its code reloads that entry after the limit`, `api without precommit: ...`)

#### Scenario: A prefetched page whose view never loads
- **WHEN** a link to `/b`, a page whose view the browser renders, was fetched ahead by a press, its view module never loads, and the link is clicked
- **THEN** after 30 s `/b` loads as a document and nothing was fetched in place; a second click before that is shown at once and leaves no timer (`browser/test/navigate.limit.test.mjs`: `a taken prefetch whose view module never loads: the destination loads as a document after the limit`, `a taken prefetch whose view module never loads: a second click wins at once and the first leaves no timer`)

#### Scenario: A late answer
- **WHEN** the request of a view navigation is still unanswered at the limit and the document load starts, then the answer comes, under the History driver
- **THEN** the abandoned request was aborted, nothing is rendered and nothing is swapped (`browser/test/navigate.limit.test.mjs`: `history: after the limit's document load, a late answer of the view's request renders nothing`)

#### Scenario: The back-forward cache
- **WHEN** a page whose preparation is pending is restored from the back-forward cache (`pageshow` with `persisted`)
- **THEN** its limit timer is dropped and nothing loads later (`browser/test/navigate.limit.test.mjs`: `history: a page restored from the back-forward cache drops the limit of a pending preparation`)
