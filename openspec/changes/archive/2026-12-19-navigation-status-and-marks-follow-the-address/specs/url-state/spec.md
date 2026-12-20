## MODIFIED Requirements

### Requirement: A navigation that changes a render key shows the page
A link, a GET form, `ui.Go`, `ui.Replace`, back or forward to an address of
the page on screen that changes a render key, alone or with other URL state,
SHALL be an ordinary navigation in place to the same page, as between two
addresses of one page with other path parameters: the page SHALL be fetched
from the server, or rendered by its view, for the new address, with its reads
and its head (the title too), under the pending mark and after the leave
guard's question, scrolled to the top unless the link says
`data-templstack-noscroll`, and `templstack:navigate` SHALL fire with the
swap and the renderer it had. A page whose every changed key is followed SHALL
stay a change of URL state alone. A change of the signal of a render key by
`Set`, from a handler or a bound field, SHALL write the address as for any key
and SHALL render nothing and fetch nothing, add no history entry, so a search
field keeps its focus while the visitor types. The address so written SHALL be
the page on screen's, under both drivers: back to that entry from another
page SHALL show its page in place, not load a document, and a change of URL
state alone after the write SHALL end a navigation under way. Both drivers
SHALL behave alike.

#### Scenario: A link
- **WHEN** a visitor on `/a`, whose `page` is a render key, follows a link to `/a?page=2`, under the History driver and under the Navigation API driver
- **THEN** the address is `/a?page=2`, one request was made for `/a?page=2`, a second history entry exists, the body and the title are those answered for it, and `templstack:navigate` fired once with `swap` `body` and `render` `server` (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a render key shows the page again with its title, and announces it`, and `api: ...`)

#### Scenario: A render key and a followed key at once
- **WHEN** the visitor follows a link to `/a?page=2&add=`, where `add` is a followed flag
- **THEN** the page is fetched for `/a?page=2&add=` and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: a link that changes a render key and a followed key at once shows the page again`, and `api: ...`)

#### Scenario: A GET form
- **WHEN** a GET form to `/a` submits the field `page` with `4`
- **THEN** the default is prevented, the page is fetched for `/a?page=4` and shown (`browser/test/navigate.renderKeys.test.mjs`: `history: a GET form that changes a render key shows the page again`, and `api: ...`)

#### Scenario: A view renders the page again
- **WHEN** a page rendered by its view in the browser has `page` as a render key and `sort` as a followed key, and navigations go to `/a?page=3`, then `/a?page=3&sort=new`
- **THEN** the first is one request to `/a?page=3` whose reads get the query `page=3` and the page shows `3`; the second makes no request, shows `new` for `sort` and announces `swap` `none` (`browser/test/blockIsland.renderKey.test.mjs`: `a view's render key: a navigation that changes it renders the page again for the new address; a followed key changes alone`)

#### Scenario: Set of a render key
- **WHEN** the signal of the render key `page` is set to 3 on `/a`, as a handler or a bound field does
- **THEN** 300 ms later the address is `/a?page=3`, no request was made and history holds no new entry, under both drivers (`browser/test/navigate.renderKeys.test.mjs`: `history: a change of a render key's signal writes the address and fetches nothing`, and `api: ...`)

#### Scenario: Back to an entry a field wrote
- **WHEN** a field wrote `page=3`, a render key, to the address of `/a`, the visitor followed a link to `/b` and went back
- **THEN** the address is `/a?page=3`, the page is shown in place with no document load, and the body is the one of `/a?page=3` (`browser/test/navigate.renderKeys.test.mjs`: `history: back to an entry whose render key a field wrote shows its page in place`, and `api: ...`)

#### Scenario: A change of URL state after a field's write
- **WHEN** a field wrote `page=3` to the address, a link to `/b` is followed and its request is still open, and the visitor follows a link to `/a?page=3&add=` where `add` is a followed flag
- **THEN** the request for `/b` is aborted, the address is `/a?page=3&add=` and `add` is set (`browser/test/navigate.renderKeys.test.mjs`: `history: after a field wrote a render key, a change of URL state alone ends a navigation under way`, and `api: ...`)
