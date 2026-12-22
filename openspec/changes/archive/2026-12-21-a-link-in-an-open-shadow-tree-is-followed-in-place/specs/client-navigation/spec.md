## MODIFIED Requirements

### Requirement: Links inside shadow roots
A link inside an open shadow tree SHALL be followed in place like any link to
a listed page, under both drivers. The link of a click SHALL be the first
`a[href]` or `area[href]` element of the event's composed path: a shadow link
that wraps slotted content is found when its slotted light-DOM child is
clicked, a light-DOM link slotted into a host is found, and an inner shadow
link inside an outer light-DOM link wins, as in the browser. The attributes of
the link's ancestors (`data-templstack-reload`, `data-templstack-replace`,
`data-templstack-noscroll`, the preload setting) SHALL be read on the link's
own parent chain, crossing a shadow root to its host: an ancestor outside the
shadow tree counts; for a light-DOM link slotted into a host its light-DOM
ancestors count and the shadow elements around the slot do not. Under the
Navigation API driver the click's own link SHALL be trusted before the
navigate event's `sourceElement` (which may be the shadow host), an
intercepted navigation SHALL go to the navigate event's destination, and a
navigate event that is not the click's (no source element where the browser
gives one, or another destination) SHALL NOT use up the recorded click. A link
inside a closed shadow tree SHALL be left to the browser, a document load,
except under the Navigation API driver when the navigate event names that
link, not its host, as its source. Known limit: a click on a link inside a
closed shadow tree whose host sits inside a link of the page cannot be told
from a click on that outer link, so the outer link's address is followed in
place, under the History driver for any such outer link and under the
Navigation API driver only when the outer link has `data-templstack-replace`
or leads to the address of the entry a pending back or forward reached.

#### Scenario: Link in a shadow root
- **WHEN** a visitor clicks a link to a listed page inside an open shadow root
- **THEN** the page is shown in place and the entry is added, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: a link in an open shadow tree is followed in place`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Attributes outside the shadow tree
- **WHEN** a visitor clicks such a link that carries `data-templstack-replace`, or whose host has a light-DOM ancestor carrying it, or two shadow trees deep with it around the outer host
- **THEN** the entry is replaced, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: data-templstack-replace on the link replaces`, `history: data-templstack-replace on a light-DOM ancestor of the host replaces`, `history: a link two shadow trees deep, data-templstack-replace around the outer host: replaced`, and the `api: ...` and `apiNoPrecommit: ...` rows)

#### Scenario: Reload outside the shadow tree
- **WHEN** a visitor clicks such a link whose host has a light-DOM ancestor with `data-templstack-reload`, or clicks it with a modifier key held
- **THEN** the browser loads it as a document, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: data-templstack-reload on a light-DOM ancestor of the host loads a document`, `history: a modified click is the browser's`, and the `api: ...` and `apiNoPrecommit: ...` rows)

#### Scenario: Shadow link inside a light-DOM link
- **WHEN** a visitor clicks a link inside an open shadow root whose host is inside a light-DOM link to another page, with or without `data-templstack-replace` on the outer link
- **THEN** the inner link's page is shown in place, the outer link's address is not followed, and the outer link's attributes count, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: inside a light-DOM link around the host, the inner link wins`, `history: open root inside a light-DOM link with data-templstack-replace: the inner link replaces`, and the `api: ...` and `apiNoPrecommit: ...` rows)

#### Scenario: Slotted content of a shadow link
- **WHEN** a visitor clicks a light-DOM element slotted into a shadow link
- **THEN** the shadow link is followed in place, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: slotted content of a shadow link: the shadow link is followed in place`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Light-DOM link slotted into a host
- **WHEN** a visitor clicks a light-DOM link slotted into a shadow host, and a shadow element around the slot carries `data-templstack-replace`
- **THEN** the link is followed in place and adds an entry: only its light-DOM ancestors' attributes count, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: a light-DOM link slotted into a host is followed in place, its own ancestors' attributes counted`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Link detached by its handler
- **WHEN** a click handler of a link in the page removes the link and the click goes on
- **THEN** the link is followed in place and nothing is reported as a failure, under both drivers (`browser/test/navigate.shadowLink.test.mjs`: `history: a link its handler detached is followed in place, nothing thrown`, and `api: ...`, `apiNoPrecommit: ...`)

#### Scenario: Link in a closed shadow root
- **WHEN** a visitor clicks a link to a listed page inside a closed shadow root, which the click shows as its host
- **THEN** the browser loads it as a document under the History driver and under the Navigation API driver when the navigate event's source is the host; it is shown in place under the Navigation API when the navigate event names the inner link as source (`browser/test/navigate.shadowLink.test.mjs`: `history: a link in a closed shadow tree`, `api: a link in a closed shadow tree, sourceElement the host`, `api: a link in a closed shadow tree, sourceElement the inner link`, and the `apiNoPrecommit: ...` rows)

#### Scenario: Closed shadow root inside a link, Navigation API
- **WHEN** a visitor clicks a link inside a closed shadow root whose host is inside a light-DOM link, and the navigate event names the inner link's address
- **THEN** the navigation is shown in place at the navigate event's destination, not the outer link's address, whether its source element is the host or the inner link (`browser/test/navigate.shadowLink.test.mjs`: `api: closed root inside a light-DOM link, sourceElement the host: the destination the browser names, not the outer href`, `api: closed root inside a light-DOM link, sourceElement the inner link: ...`, and `apiNoPrecommit: ...`)

#### Scenario: Source element is the host
- **WHEN** under the Navigation API driver the navigate event of a click on an open shadow link names the host as its source element, with or without a light-DOM link around the host
- **THEN** the click's own link decides and the inner link is followed in place (`browser/test/navigate.shadowLink.test.mjs`: `api: a shadow link, sourceElement the host: the inner link is followed in place`, `api: a shadow link inside a light-DOM link around the host, sourceElement the host: the inner link is followed in place`, and `apiNoPrecommit: ...`)

#### Scenario: Pending back to the same address
- **WHEN** a back has reached the entry of `/a` and its page is not on screen yet, and a visitor clicks an open shadow link to `/a`
- **THEN** an entry is added after it, under the Navigation API driver (`browser/test/navigate.shadowLink.test.mjs`: `api: a shadow link to the address of the entry a pending back reached adds an entry after it`, and `apiNoPrecommit: ...`)

#### Scenario: Navigate event that is not the click's
- **WHEN** under the Navigation API driver the application's window click listener calls `replaceState` before the click's own navigate event, which has a source element or none
- **THEN** the click's link is still followed in place by its navigation (`browser/test/navigate.shadowLink.test.mjs`: `api: a replaceState in a window click listener leaves the click's link to its navigation, sourceElement the host`, `api: ..., no sourceElement`, and `apiNoPrecommit: ...`)

#### Scenario: Click event without a composed path
- **WHEN** a click event that has no composed path comes from a shadow host
- **THEN** no link is found and the browser loads it, under the History driver (`browser/test/navigate.shadowLink.test.mjs`: `history: a click without composedPath on the host is the browser's`)

### Requirement: Prefetch
Fetching ahead SHALL be off by default, except on press (see "Prefetch on press"). The nearest element among a link and its ancestors that carries `data-templstack-preload` SHALL decide: `hover` fetches on a resting pointer, a press, a touch start or a keyboard focus; `visible` also once the link is in the viewport; `off` turns every prefetch off below for good, the press's included; any other value fetches on press only. A fetched destination SHALL be used for a click within 30 seconds. A link inside an open shadow tree SHALL be found for hover, press, touch and focus prefetch as for a click (the first link of the event's composed path), and its ancestors SHALL be read across the shadow root to its host; the scan of visible links does not look inside shadow trees.

#### Scenario: Hover without the attribute
- **WHEN** the pointer rests on a link to a listed page with no `data-templstack-preload` on it or its ancestors
- **THEN** nothing is requested until the click

#### Scenario: Hover with preload
- **WHEN** the pointer rests on a link to a listed page inside `<nav data-templstack-preload="hover">` and the visitor then clicks it
- **THEN** the destination is requested once, before the click

#### Scenario: Turned off below
- **WHEN** that link carries `data-templstack-preload="off"`
- **THEN** nothing is requested until the click

#### Scenario: Unknown value
- **WHEN** a link carries `data-templstack-preload="eager"`
- **THEN** nothing is requested on hover, touch or focus, and a press requests the destination

#### Scenario: Hover over a shadow link
- **WHEN** the pointer rests on a link inside an open shadow root whose host is inside an element with `data-templstack-preload="hover"`
- **THEN** the destination is requested once (`browser/test/navigate.shadowLink.test.mjs`: `a hover over a shadow link fetches it ahead, preload on a light-DOM ancestor`)

#### Scenario: Hover over slotted content of a shadow link
- **WHEN** the pointer rests on a light-DOM element slotted into a shadow link, with `hover` preload on the body
- **THEN** the shadow link's destination is requested once (`browser/test/navigate.shadowLink.test.mjs`: `a hover over slotted content of a shadow link fetches the shadow link ahead`)
