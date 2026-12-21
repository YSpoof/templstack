## MODIFIED Requirements

### Requirement: Link to the page already shown
A click on a link to a listed page whose URL equals the current URL as
written, with no fragment, SHALL load that page again in place and replace the
current history entry instead of adding one. A link to any other text SHALL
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
