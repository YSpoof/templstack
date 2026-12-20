## ADDED Requirements

### Requirement: A page that showed a flash is marked
A page whose render got a flash from `ui.Flashed`, in a layout or in the page
itself, SHALL announce it with the attribute `data-templstack-flashed`, which
has no value, on the framework's script element, next to the head and frame
attributes. A page whose render called `ui.Flashed` and got none, and a page
whose render did not call it, SHALL NOT carry it. The attribute tells the
runtime that the next render of the same address shows no flash, so the next
navigation from the page is fetched (capability `url-state`, requirement "A
flash goes with the next navigation"). Where a layout shows the flash, the
frame digest of the render SHALL differ from the digest of the next render of
the same address, which shows none, so the layouts are replaced by that
navigation. The runtime SHALL read the attribute only from its own script
element, as it reads the other announcements.

#### Scenario: A layout's flash
- **WHEN** a layout that shows `ui.Flashed` around the page region renders a request that carries the flash `success`, `Saved`, and then one that carries none
- **THEN** the first page shows `Saved` and its script element carries `data-templstack-flashed`; the second carries neither a flash nor the attribute, and its frame digest differs from the first's (`ui` `TestFlashedPageMarked`)

#### Scenario: A flash the region reads
- **WHEN** a page reads `ui.Flashed` in its region, in a document whose layout does not, and the request carries a flash, and then no flash
- **THEN** the first page's script element carries `data-templstack-flashed` and the second's does not (`ui` `TestFlashedPageMarked`)
