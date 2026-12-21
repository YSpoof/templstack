## MODIFIED Requirements

### Requirement: Query pairs are compared by key
When the runtime decides whether two addresses of one page differ only in URL
state (a link, a GET form, `ui.Go`, `ui.Replace`, back and forward), or name
the same page, it SHALL compare the pairs of the query that no `Query` of the
page declares as the server reads them: each pair decoded by the rule of "Text
forms of URL state" (`+` is a space, percent escapes in either case), the pairs
ordered by key, and the values of one key kept in their order. Another order
between keys SHALL be the same state, with nothing fetched; `?tag=a&tag=b`
SHALL differ from `?tag=b&tag=a`; `+` SHALL equal `%20` and `%2f` equal `%2F`;
`?a=` SHALL differ from no pair, and `?a` SHALL equal `?a=`; a pair that cannot
be decoded (a malformed escape, invalid UTF-8, a `;`) SHALL be compared as its
text. An undeclared pair that changed, and a render key that changed, SHALL
still be fetched. On a page that declares no key every destination SHALL still
be fetched. The address writer SHALL be unchanged.

An entry SHALL be its address's text, whatever two addresses name, under both
drivers. A link or a GET form followed in place to the address of the current
entry, as written (the URL asked for equals `location.href` as serialised:
`href=""` on a page without a fragment is that address, `href="?"` is another
text; on a page with a fragment `href=""` is the address without it, which the
browser loads as a document and the runtime leaves alone), SHALL re-mark and
replace that entry, as a normal load does, whether the runtime or the
application made it (its own `history.pushState` or `replaceState` while the
page is on screen), under both drivers. The replacement SHALL write the
runtime's mark alone: the entry's state, the application's members included, is
gone, as after a load (`data-templstack-replace` and `ui.Replace` do the
same). While a back or forward is under way, until the page of the entry it
reached is on screen, the current entry is another page's, and a link to its
address adds an entry, under both drivers (the Navigation API driver, whose
browser commits a traversal at once, decides it itself: capability
`client-navigation`, requirement "A link during a pending back or forward adds
its entry"). A
replaced entry SHALL keep its place: one the application pushed sits after the
runtime's entry of the page (index + 1), one it made in place keeps the entry's
index. The History driver's note of an address SHALL stay "not pushed" once one
of the page's entries at that address was not pushed, so the index can be wrong
only low: `ui.BackOr` then shows its destination instead of going back, and it
never leaves the site from the first entry. A link or GET form to any other
text SHALL add an entry: also when only the order of its pairs, a URL-state
key, or a URL-state key and a fragment differ. The address the link asked for
SHALL decide, not a redirect's: a link to `/r` that redirects to the address on
screen adds an entry, as an HTTP redirect in a normal load does. `ui.Go` and a
mutation's redirect SHALL push. A link to a fragment of the address on screen
is the browser's. What decides the notes the History driver keeps for an
application entry SHALL be the same text: the address as written, without
fragment, with every pair as text and in its order, not by key and not without
the pairs of the page's followed keys, so two application entries whose pairs
differ only in order keep their own notes. The same STATE, which compares the
pairs by key, SHALL decide only what is FETCHED: a link to the same pairs in
another order adds an entry and, on a page with followed keys, fetches nothing,
on a page that declares no key it is fetched, as any destination of such a
page; a link that changes a followed key and adds a fragment is fetched and
adds an entry; back and forward between such entries SHALL fetch nothing under
both drivers; and the History driver SHALL keep the scroll position of each
entry by the entry, two entries whose pairs differ only in order keeping their
own.

#### Scenario: Another order, other escapes
- **WHEN** the shared table holds a move from `?tag=go&sort=new` to `?sort=new&tag=go`, from `?tag=go` to `?tag=%67o`, from `?u=a+b` to `?u=a%20b&page=2`, from `?u=%2f` to `?u=%2F&page=2`, and from `?tag=a&x=1&tag=b` to `?x=1&tag=a&page=2&tag=b`, with `page` declared
- **THEN** each is a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; `browser/testdata/urlstate.json`, the cases "other pairs in another order: the same pairs, nothing else changes", "other pairs compared decoded", "a space as + or as an escape", "escapes in either case", "the values of one key in their order, other keys between them")

#### Scenario: Values of one key in another order
- **WHEN** the table holds a move from `?tag=a&tag=b` to `?tag=b&tag=a&page=2`
- **THEN** it is not a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the case "the values of one key in another order")

#### Scenario: An empty value and a key without a value
- **WHEN** the table holds a move from `?u=` to `?page=2`, and from `?u` to `?u=&page=2`
- **THEN** the first is not a change of URL state alone, an empty value being no absent pair, and the second is one (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the cases "an empty value is not an absent pair", "a key without = has an empty value")

#### Scenario: A page without URL state
- **WHEN** the table holds a move from `?tag=go&sort=new` to `?sort=new&tag=go` on a page that declares no key
- **THEN** it is not a change of URL state alone (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`; the case "the same pairs on a page without URL state")

#### Scenario: Back and forward between the same pairs
- **WHEN** a link, back and forward move between `/a?a=1&utm=x&b=2` and `/a?b=2&utm=x&f=1&a=1`, and, after the address was written by a field, back moves to the entry whose pairs a link gave in another order, under both drivers
- **THEN** nothing is fetched, each entry keeps its own address, and the signals are those of the entry (`browser/test/navigate.pairOrder.test.mjs`: `history: a link and back and forward between the same pairs in another order fetch nothing`, `history: back to the same pairs in the order a link gave them, from the order a write gave them, fetches nothing`, and `api: ...`)

#### Scenario: A pair that changed is fetched
- **WHEN** a link changes the value of a render key while the pairs are in another order, or changes the value of a pair no key declares
- **THEN** the destination is fetched (`browser/test/navigate.pairOrder.test.mjs`: `history: a render key that changed in another order is fetched`, `history: a pair no key declares that changed is fetched`, and `api: ...`)

#### Scenario: An entry is its address's text, on a page with followed keys
- **WHEN** a page on `/a?x=1&y=2` with the followed keys `f` and `g` follows a link to `/a?y=2&x=1`, then goes back, under both drivers
- **THEN** the address is `/a?y=2&x=1` with two entries and nothing fetched, and after back it is `/a?x=1&y=2`, two entries and nothing fetched (`browser/test/navigate.pairOrder.test.mjs`: `history: with followed keys, a link to the same pairs in another order adds an entry and fetches nothing; back neither`, and `api: ...`)

#### Scenario: An entry is its address's text, on a page without a key
- **WHEN** a page on `/a?x=1&y=2` that declares no key follows a link to `/a?y=2&x=1`, then goes back and forward, under both drivers
- **THEN** the link is fetched once and adds an entry, and back and forward fetch nothing, the addresses being `/a?x=1&y=2` and `/a?y=2&x=1` (`browser/test/navigate.pairOrder.test.mjs`: `history: without keys, a link to the same pairs in another order is fetched and adds an entry; back and forward fetch nothing`, and `api: ...`)

#### Scenario: A link to the address on screen
- **WHEN** a page without keys on `/a?x=1&y=2` follows a link to `/a?x=1&y=2`, under the History driver
- **THEN** the link is fetched and the entry is replaced: one entry, the same address (`browser/test/navigate.pairOrder.test.mjs`: `history: a link to the address on screen as written is fetched and replaces the entry`)

#### Scenario: A link to the address on screen, under both drivers
- **WHEN** a page with followed keys `j` and `k` on `/a?j=0&k=1` follows a link to `/a?j=0&k=1`, under both drivers
- **THEN** the link is taken over and fetched, the address is the same and there is one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address on screen as written replaces the entry`, and `api: ...`)

#### Scenario: Another text adds an entry
- **WHEN** the same page follows a link to `/a?k=1&j=0` (the same pairs in another order), to `/a?j=0&k=2` (a followed key changed), or to `/a?j=0&k=2#sec` (a followed key changed and a fragment added), under both drivers
- **THEN** each is taken over and adds an entry, the first two fetch nothing and the third fetches `/a?j=0&k=2` once, and the addresses are the ones written (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the same pairs in another order adds an entry`, `history: a link to a changed followed key adds an entry`, `history: a link to a changed followed key and a fragment adds an entry`, and `api: ...`)

#### Scenario: Back from a followed key and a fragment
- **WHEN** after the link to `/a?j=0&k=2#sec` the visitor goes back, under both drivers
- **THEN** the address is `/a?j=0&k=1`, two entries remain and nothing more is fetched (`browser/test/navigate.sameEntry.test.mjs`: `history: back from the entry a changed followed key and a fragment added fetches nothing`, and `api: ...`)

#### Scenario: A fragment alone is the browser's
- **WHEN** the same page follows a link to `/a?j=0&k=1#sec`, under both drivers
- **THEN** the runtime does not take it over, nothing is fetched and no entry is added by it (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to a fragment alone is the browser's`, and `api: ...`)

#### Scenario: The address the link asked for decides
- **WHEN** the same page follows a link to `/r`, which answers a redirect to `/a?j=0&k=1`, the address on screen, under both drivers
- **THEN** `/r` and `/a?j=0&k=1` are fetched, the address is `/a?j=0&k=1` and a second entry was added (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an address a redirect brings back to the one on screen adds an entry`, and `api: ...`)

#### Scenario: A link that changes a followed key and adds a fragment, in Chrome
- **WHEN** a page on `/search` follows a link to `/search?page=2#sec`, with `page` followed, then goes back, under the Navigation API driver and under the History driver
- **THEN** the link is fetched and adds one entry, `page 2` is shown at `?page=2#sec`, and back shows `/search` again without a fetch; `/search` was requested twice in all, the document load and the link (`browser/e2e` `TestSameEntryInTheBrowser`, the subtests `api` and `history`)

#### Scenario: Notes of two application entries
- **WHEN** a page `/a` that follows `x` and `y` is on screen under the History driver, the application pushes `/a?x=1&y=2`, a link to `/b` is followed, the application pushes `/a?y=2&x=1` on `/b`, and the visitor goes back two entries
- **THEN** the address is `/a?x=1&y=2`, the page of `/a` is shown in place and no document is loaded (`browser/test/navigate.notes.test.mjs`: `history: two application entries whose pairs differ only in order keep their own notes`)

#### Scenario: Scroll positions are per entry
- **WHEN** a page on `/a?x=1&y=2`, with followed keys or without, is scrolled to 100, follows a link to `/a?y=2&x=1`, is scrolled to 300, goes back and forward, under the History driver
- **THEN** back restores 100 and forward restores 300 (`browser/test/navigate.pairOrder.test.mjs`: `history: two entries whose pairs differ only in order keep their own scroll positions (followed keys)` and `(no key)`)

#### Scenario: A link with an empty href
- **WHEN** the page with followed keys `j` and `k` on `/a?j=0&k=1` follows a link with `href=""`, under both drivers
- **THEN** it is taken over and fetched, the address is the same and the entry is replaced: one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an empty href (the address on screen) replaces the entry`, and `api: ...`)

#### Scenario: A link with an empty href on an address with a fragment
- **WHEN** the same page on `/a?j=0&k=1#x` follows a link with `href=""`, under both drivers
- **THEN** the runtime does not take it over, nothing is fetched and no entry is added by it (`browser/test/navigate.sameEntry.test.mjs`: `history: at an address with a fragment, a link with an empty href is the browser's`, and `api: ...`)

#### Scenario: A link with an href of a question mark
- **WHEN** the same page on `/a?j=0&k=1` follows a link with `href="?"`, which is `/a?`, another text than `/a`, under both drivers
- **THEN** it is taken over and adds an entry, the address is `/a?` and nothing is fetched, the same state being on screen (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to an href of ? (an empty query, another text) adds an entry`, and `api: ...`)

#### Scenario: A GET form to the address on screen
- **WHEN** the same page submits a GET form whose action is `/a` with the fields `j=0` and `k=1`, which make the address on screen, under both drivers
- **THEN** the submit is taken over and fetched, the address is `/a?j=0&k=1` and the entry is replaced: one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: a GET form whose action makes the address on screen replaces the entry`, and `api: ...`)

#### Scenario: ui.Go to the address on screen
- **WHEN** the same page follows `ui.Go` to `/a?j=0&k=1`, under both drivers
- **THEN** the address is fetched once and an entry is added: two entries (`browser/test/navigate.sameEntry.test.mjs`: `history: ui.Go to the address on screen adds an entry`, and `api: ...`)

#### Scenario: Known difference: a link to the address of the application's own current entry
- **WHEN** the application calls `history.pushState` to `/a?app=1` on the page on `/a?j=0&k=1` and a link to exactly `/a?app=1` is followed, under both drivers
- **THEN** there is no difference between the drivers any more: the link is taken over and fetched once, the address is `/a?app=1` and the entry the application pushed is replaced, two entries under both (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the application's own current entry replaces it`, and `api: ...`)

#### Scenario: A replaced entry keeps no state and keeps its place
- **WHEN** a link to exactly the address of the current entry is followed under the History driver, the entry being one the application pushed with an object state or with a string state, one the runtime made that the application gave members, or one the application made in place with its state cleared
- **THEN** the entry's state is the runtime's mark alone and the number of entries is the same; the index in the mark is 1 for an entry the application pushed (after the runtime's entry of the page at index 0) and 0 for the others (`browser/test/navigate.sameEntry.test.mjs`: `history: the entry the application pushed with an object state, replaced by a link, keeps none of its state and its place`, `...the application pushed with a string state...`, `...the runtime's, with the application's members...`, `...the application made in place, its state cleared...`)

#### Scenario: Going back from a replaced application entry
- **WHEN** the application pushed `/a?app=1`, a link to exactly it replaced that entry, and the page calls `ui.BackOr("/list")`, under the History driver with view transitions
- **THEN** the browser goes back one entry to `/a?j=0&k=1`, the transition typed `back` after the link's `forward` (`browser/test/navigate.sameEntry.test.mjs`: `history: backOr from a replaced application entry goes back, typed back`)

#### Scenario: A pending back
- **WHEN** a visitor on `/b` follows a link to `/a`, goes back so that `/b` is requested and still pending while `/a` is shown, and a link to the address of the entry reached, `/b`, is followed; or the same with an entry the application made on `/b` before the link to `/a`, under the History driver
- **THEN** the link adds an entry, as a navigation to another address does: the entries are `/b`, `/b` for the runtime's entry and `/b`, `/b`, `/b` for the application's (`browser/test/navigate.sameEntry.test.mjs`: `history: a link to the address of the runtime's entry of another page during a pending back to it adds an entry`, `history: a link to the address of the application's entry of another page during a pending back to it adds an entry`)

#### Scenario: Entries of one address share a note
- **WHEN** the first entry of the page was made the application's in place (its state cleared with `replaceState(null, "")`, or an unmarked entry with the state `"home"` at load), the application then pushed an entry at the same address (at a fragment of it in one of the tests), the visitor went back to the first entry, followed a link to its address and the page calls `ui.BackOr("/list")`, under the History driver
- **THEN** the replaced entry's index is 0 and `ui.BackOr` does not go back (`browser/test/navigate.sameEntry.test.mjs`: `history: the first entry cleared in place, then pushed at its address: a link to its address keeps index 0 and backOr does not go back`, `...cleared in place, then pushed at a fragment of its address...`, `...unmarked at load, then pushed at its address...`)

#### Scenario: A replace of URL state keeps the place of a pushed entry
- **WHEN** the application pushed an entry at the address on screen and `ui.Replace` then changes URL state only, under the History driver
- **THEN** the entries are two and `ui.BackOr("/list")` goes back one entry (`browser/test/navigate.sameEntry.test.mjs`: `history: ui.Replace of URL state on a pushed application entry keeps its place`)
