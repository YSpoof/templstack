# Proposal

## Why

A link inside a shadow tree was left to the browser: a custom element's links
(a card, a nav component) loaded as documents while every other link of the
page was followed in place. The owner decided the rule changes: a link inside
an open shadow tree is followed in place like any link to a listed page,
under both drivers.

## What Changes

- `client-navigation` MODIFIED "Links inside shadow roots": a link inside an
  open shadow tree is followed in place; a link inside a closed shadow tree is
  left to the browser. The link of a click is the first `a[href]` or
  `area[href]` element of the event's composed path (a shadow link around
  slotted content is found when the slotted child is clicked; a light-DOM
  link slotted into a host is found; an inner shadow link inside an outer
  light-DOM link wins, as in the browser). The link's ancestor attributes
  (`data-templstack-reload`, `data-templstack-replace`,
  `data-templstack-noscroll`, the preload setting) are read on the link's own
  parent chain, crossing a shadow root to its host. Under the Navigation API
  driver the click's own link is trusted before the navigate event's
  `sourceElement` (a source retargeted to the host), an intercepted navigation
  goes to the navigate event's destination, and a navigate event that is not
  the click's does not use up the recorded click.
- `client-navigation` MODIFIED "Prefetch": hover, press and focus prefetch
  find such links the same way. Known note: the scan of visible links does not
  look inside shadow trees.

Code: `browser/prefetch.js` (`targetOf`, `closestAcross`),
`browser/navigatePage.js` (`linkOf`, `linkAt`), `browser/navigateApi.js`
(click and window listeners, `pageLink`), `browser/navigateHistory.js` (click
listener). Docs: `docs/navigation.md`.

## Known limit

A click on a link inside a closed shadow tree whose host sits inside a link of
the page cannot be told from a click on that outer link, so the outer link's
address is followed in place: under the History driver for any such outer
link, under the Navigation API driver only when the outer link has
`data-templstack-replace` or leads to the address of the entry a pending back
or forward reached. Tests record it as `known limit` rows; no scenario asserts
it as desired.

## Impact

Specification only: the code, its tests and the docs are built.
