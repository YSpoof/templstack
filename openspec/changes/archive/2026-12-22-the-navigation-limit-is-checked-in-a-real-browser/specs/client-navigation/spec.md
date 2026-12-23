## MODIFIED Requirements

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

#### Scenario: A held answer in a real browser
- **WHEN** headless Chrome follows a link on `/a` to `/b` by a click, under each driver, the server holds the runtime's fetch of `/b` without an answer and answers a document request for `/b`, and the visitor goes back after the document of `/b` loaded
- **THEN** 1 s after the fetch reached the server the address is still `/a`, its document is the same one, it carries the pending mark and the console has no error or warning; `/b` loads as a document no sooner than 29 s after the click, the server sees the held request cancelled, and it has had one fetch and one document request for `/b`; the console has the one warning `templstack: loading the page instead Error: ORIGIN/b was not ready within 30000 ms`, with no error and no unhandled rejection; and Back returns to `/a`, the page left, from the back-forward cache (`browser/e2e` `TestNavigationLimitLoadsDocumentInTheBrowser`: `api`, `history`)
