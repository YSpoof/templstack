## MODIFIED Requirements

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

#### Scenario: Visible links are not watched inside a shadow tree
- **WHEN** the body carries `data-templstack-preload="visible"`, a link of a host's light DOM and three links inside the host's open shadow tree are on the page, and then a press on the first shadow link, a resting pointer on the second and a touch start on the third happen, each as an event whose composed path begins at the link
- **THEN** the intersection observer watches the light-DOM link and none of the shadow links, and the destinations of the three shadow links are requested, one each, in that order (`browser/test/navigate.shadowLink.test.mjs`: `a link inside a shadow tree is not watched for visible; a press, a hover and a touch fetch it`)
