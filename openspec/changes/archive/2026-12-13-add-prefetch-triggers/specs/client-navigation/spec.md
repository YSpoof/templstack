## ADDED Requirements

### Requirement: Prefetch on keyboard focus
A link whose preload value is `hover` or `visible` SHALL be fetched ahead when
it has kept a focus given by the keyboard for 80 ms. A focus given by a
pointer SHALL NOT start a prefetch.

#### Scenario: Tabbing to a link
- **WHEN** a visitor tabs to a link to a listed page inside `<nav data-templstack-preload="hover">` and stays on it
- **THEN** the destination is requested once, before any click

#### Scenario: Tabbing past
- **WHEN** the visitor tabs past the link within 50 ms
- **THEN** nothing is requested

### Requirement: Prefetch of visible links
A link whose preload value is `visible` SHALL also be fetched ahead once it
has been in the viewport for 200 ms, at most once per page shown, with low
request priority where the browser supports it. Links of a shard's new
content SHALL be watched as well, and SHALL stop being watched when that
content is released.

#### Scenario: Results list
- **WHEN** a page shows three links to listed pages inside `<ul data-templstack-preload="visible">` in the viewport
- **THEN** after 200 ms the three destinations are requested, without any pointer or focus

#### Scenario: Scrolled past
- **WHEN** a `visible` link stays in the viewport for 100 ms while the visitor scrolls
- **THEN** it is not requested

### Requirement: Prefetch limits
At most 2 prefetches SHALL be under way at once; a prefetch started by a
pointer, a touch or a focus SHALL go before waiting `visible` ones. At most 8
`visible` prefetches SHALL be made per page shown. Waiting prefetches SHALL
be dropped when a navigation starts. A fetched destination SHALL be kept for
30 seconds and one use, 8 at most.

#### Scenario: Long list
- **WHEN** twenty `visible` links to listed pages are in the viewport
- **THEN** 8 are requested, never more than 2 at the same time

#### Scenario: Hover during visible prefetches
- **WHEN** two `visible` prefetches are under way and more wait, and the pointer rests on a `hover` link
- **THEN** that link is requested next, before the waiting `visible` ones

### Requirement: Prefetch on slow connections
When the visitor asked to save data, nothing SHALL be fetched ahead. When the
browser reports the connection as `slow-2g` or `2g`, `visible` SHALL act as
`hover`.

#### Scenario: 2G connection
- **WHEN** the browser reports `2g` and `visible` links are in the viewport
- **THEN** nothing is requested until the pointer, a touch or a focus selects one

### Requirement: Links never prefetched
A link SHALL be fetched ahead only when it would be followed in place when
the trigger arms and still when it fires. A link to exactly the URL on screen
and a link that changes only URL state SHALL NOT be fetched ahead.

#### Scenario: Link to the page on screen
- **WHEN** the pointer rests on a `hover` link to the URL on screen
- **THEN** nothing is requested

#### Scenario: Excluded after arming
- **WHEN** a `visible` link gains `data-templstack-reload` within its 200 ms
- **THEN** it is not requested

### Requirement: Prefetch requests are marked
A request that fetches a page ahead SHALL carry `X-Templstack-Prefetch: 1`
beside `X-Templstack-Navigate: 1`; a navigation's own request SHALL NOT.

#### Scenario: Hover, then a click elsewhere
- **WHEN** the pointer rests on a `hover` link to `/b` and the visitor then clicks a link to `/c`
- **THEN** the request for `/b` carries `X-Templstack-Prefetch: 1` and the one for `/c` does not

## MODIFIED Requirements

### Requirement: Prefetch
Fetching ahead SHALL be off by default. The nearest element among a link and
its ancestors that carries `data-templstack-preload` SHALL decide: `hover`
fetches on a resting pointer, a touch start or a keyboard focus; `visible`
also once the link is in the viewport; `off` turns it off below for good;
any other value fetches nothing. A fetched destination SHALL be used for a
click within 30 seconds.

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
- **THEN** nothing is requested until the click
