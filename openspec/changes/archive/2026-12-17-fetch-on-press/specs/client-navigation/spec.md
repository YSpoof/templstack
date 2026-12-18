## MODIFIED Requirements

### Requirement: Prefetch
Fetching ahead SHALL be off by default, except on press (see "Prefetch on press"). The nearest element among a link and its ancestors that carries `data-templstack-preload` SHALL decide: `hover` fetches on a resting pointer, a press, a touch start or a keyboard focus; `visible` also once the link is in the viewport; `off` turns every prefetch off below for good, the press's included; any other value fetches on press only. A fetched destination SHALL be used for a click within 30 seconds.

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

### Requirement: Links never prefetched
A link SHALL be fetched ahead only when it would be followed in place when the trigger arms and still when it fires. A link to exactly the URL on screen, a link that changes only URL state, a link that downloads, one with a `target`, one with `data-templstack-reload` and one to another origin SHALL NOT be fetched ahead.

#### Scenario: Link to the page on screen
- **WHEN** the pointer rests on a `hover` link to the URL on screen
- **THEN** nothing is requested

#### Scenario: Excluded after arming
- **WHEN** a `visible` link gains `data-templstack-reload` within its 200 ms
- **THEN** it is not requested

#### Scenario: Links the browser handles
- **WHEN** `visible` links that download, open in `_blank` or lead to another origin are in the viewport
- **THEN** none is requested

## ADDED Requirements

### Requirement: Prefetch on press
When the primary button (button 0) of a mouse or a pen goes down, without a modifier key (meta, control, shift, alt), on a link followed in place, its destination SHALL be fetched ahead at once, without a mark on the link, as any prefetch (header `X-Templstack-Prefetch: 1`, one use, 30 seconds). The click that follows on release SHALL use that page and send no second request. A press that does not become a click SHALL leave one page fetched ahead, which a later click within 30 seconds uses; a press on a link whose page is fetched or under way SHALL start no other request.

#### Scenario: A press, then the click
- **WHEN** the visitor presses the mouse on a link to `/b`, a listed page, and the click follows
- **THEN** one request for `/b` carries `X-Templstack-Prefetch: 1`, and the click shows `/b` in place with no second request

#### Scenario: A pen
- **WHEN** a pen presses the link
- **THEN** `/b` is requested

#### Scenario: No click
- **WHEN** a press is followed by another press on the link, and later by a click
- **THEN** one request is sent in all, and the click uses its page

#### Scenario: Already fetched on hover
- **WHEN** a link marked `hover` was fetched ahead by the pointer, and the press and the click follow
- **THEN** no second request is sent

### Requirement: What a press never fetches
A press SHALL NOT fetch ahead: with a modifier key, with a button other than the primary, from a touch (a touch fetches only for a link marked `hover` or `visible`, on its touch start), for a link that is not followed in place (another origin, a `download`, a `target`, `data-templstack-reload`, a route outside the page list), for a link to the URL on screen, for a link with `data-templstack-preload="off"` on it or an ancestor, and when the visitor asked to save data.

#### Scenario: Presses that fetch nothing
- **WHEN** the link to `/b` is pressed with control, meta, shift or alt held, with button 1 or 2, or by touch, and links to a page of another route tree, to another origin, with `download`, with `target="_blank"` and to the page on screen are pressed
- **THEN** nothing is requested

#### Scenario: Off and reload
- **WHEN** a press is on a link with `data-templstack-preload="off"`, on one with `data-templstack-reload`, and on one under a `body` with `data-templstack-preload="off"`
- **THEN** nothing is requested

#### Scenario: Save data
- **WHEN** the browser reports `saveData` and a link is pressed
- **THEN** nothing is requested

#### Scenario: A touch
- **WHEN** a touch starts on an unmarked link, and then on a link marked `hover`
- **THEN** the first requests nothing and the second is requested

### Requirement: Presses on routes the browser renders from a view
A press SHALL NOT fetch a link whose route the browser renders from a view (`views` in `pages.js`); the click SHALL send the view's page data request and no `GET`. A link marked `hover` or `visible` SHALL be fetched ahead on those triggers (not on press) also when its route has a view, and the click SHALL take that answer without a request.

#### Scenario: A press on a view route
- **WHEN** a link to a route with a view is pressed by a mouse and then clicked
- **THEN** the press requests nothing, and the click sends `POST /a`

#### Scenario: A press on a view route marked hover
- **WHEN** the link is marked `hover`, is pressed by a pen before the pointer rested on it, and is then clicked
- **THEN** the press requests nothing, and the click sends `POST /a`

#### Scenario: Hover or visible on a view route
- **WHEN** the link to a route with a view is marked `hover` (or `visible`) and the pointer rests on it, and the visitor clicks
- **THEN** one `GET /a` is sent on the hover, and the click takes its answer

### Requirement: A page fetched on press is a prefetch
A page fetched on press SHALL be a prefetch in every respect: whatever empties the fetched pages (see "When fetched pages are forgotten") between the press and the click SHALL empty it, so the click fetches the page again, without `X-Templstack-Prefetch`; a `204` without `X-Templstack-Redirect` as its answer SHALL be dropped, and the click SHALL fetch the page, with nothing loaded as a document and nothing reported.

#### Scenario: A mutation between press and click
- **WHEN** a press fetches `/b`, the fetched pages are then forgotten (`forgetPages`, as a procedure call does), and the visitor clicks
- **THEN** two requests are sent, the first with `X-Templstack-Prefetch: 1` and the second without, and `/b` is shown in place

#### Scenario: The server declines
- **WHEN** the answer to the press's prefetch is `204` without `X-Templstack-Redirect`, and the visitor clicks
- **THEN** the click fetches the page, `/b` is requested twice, the second without the header, and no document load happens

### Requirement: A press makes room among visible prefetches
A press SHALL make room, as a touch start does: when `visible` prefetches take every slot, the oldest of them that no navigation uses SHALL be aborted, and a link without any preload value SHALL fetch on press.

#### Scenario: Two visible prefetches under way
- **WHEN** two `visible` prefetches are under way, and an unmarked link is pressed
- **THEN** the oldest `visible` prefetch is aborted and the pressed link is requested

### Requirement: The triggers of each preload value
The triggers that fetch a link SHALL be: for `hover`, a resting pointer, a press, a touch start and a keyboard focus; for `visible`, those and the viewport (on a connection the browser reports as `slow-2g` or `2g`, those without the viewport); for `off`, none; for any other value, empty or no value, the press only; and none whatever the value when the visitor asked to save data.

#### Scenario: The table
- **WHEN** each row of the shared table `browser/testdata/preload.json` is resolved
- **THEN** the triggers are the row's: for example `[press]` for `eager`, `""` and no value, `[pointer, press, touch, focus]` for `hover`, and none for a visitor who asked to save data

#### Scenario: The press by default
- **WHEN** the link is followed in place and its preload is unset or `eager`
- **THEN** the link is fetched ahead on press
