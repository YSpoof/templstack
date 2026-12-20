# Proposal

## Why

Four commits merged after the last specification pass (`orch/nav2/build`),
with no change of their own:

- The current-link marks of a page did not follow every change of the address:
  back and forward within URL state and a field's write of a `Query` signal
  left the links marked for the old address until the next navigation (a limit
  the archived change `2026-12-19-worker-network-paths-and-query-current-marks`
  stated). A listener of `templstack:navigate` re-marked after a change by a
  link only.
- A script of a layout could not tell that the page shown in place was an error
  page, so it could not recover (reset a service worker, load the page again):
  a page shown in place runs no script of its own.
- A field that wrote a render key to the address left the page on screen the
  old address's, so back to that entry from another page loaded a document, and
  a change of URL state alone after the write did not end a navigation under way.

## What Changes

- `client-navigation`: the links are marked again where the address changes
  without a page navigation, in one pass per change: a change of URL state
  alone by a link, a GET form or `ui.Go`, back or forward within the page, and
  a field's write after its debounce; the listener of `templstack:navigate`
  that marked after a change by a link is gone. The two limits of the archived
  change are lifted; the application's own `history.pushState` and
  `replaceState` still do not mark. `templstack:navigate` carries `status`, the
  HTTP status of the answer the page on screen came from.
- `url-state`: the address a field or `Set` writes becomes the page on screen
  under both drivers, so back to that entry shows the page in place and a
  change of URL state alone after the write ends a navigation under way.

## Impact

`browser/current.js`, `browser/navigatePage.js`, `browser/navigateFetch.js`,
`browser/navigateApi.js`, `browser/navigateHistory.js`; docs `currentlinks.md`,
`reference.md`, `routing.md`, `scripts.md`, `navigation.md`. Specs
`client-navigation`, `url-state`. No code in this change.
