## Why

The runtime starts the navigation of a link with `data-templstack-replace`, and
of a link to the entry a pending back reached, from a window listener. A
listener of the page that stopped the click kept it from there: under the
Navigation API the browser's own navigation was intercepted and added an entry,
or replaced the one reached. A navigation the page's own `navigate` listener had
cancelled was still begun.

## What Changes

- Under the Navigation API such a link, its click stopped, is followed in place
  with its history kind: the runtime cancels the browser's navigation and starts
  its own from the `navigate` event.
- A navigation a `navigate` listener of the page cancelled is left alone, a back
  or forward included, and does not count as a newer one.
- Limits: without `sourceElement` a click stopped on the link itself is left to
  the browser; without the Navigation API every stopped click is.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: ADDED "A navigation the page cancelled is left alone";
  MODIFIED "Same behavior with and without the Navigation API", "Who cancels a
  GET form or a replacing link", "A link during a pending back or forward adds
  its entry".
- `browser-runtime`: MODIFIED "The runtime's bookkeeping is heard on the window".

## Impact

`browser/navigateApi.js`, `docs/runtimeevents.md`.
