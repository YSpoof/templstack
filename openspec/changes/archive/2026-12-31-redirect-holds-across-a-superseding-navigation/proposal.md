## Why

A call or a submission answered with a redirect released its pending state as
soon as another navigation took the place of the redirect's, before any page
was shown: the button worked again on a page about to be replaced. Under the
History driver, a page shown while the redirect's waited for its view
transition also got the redirect's events.

## What Changes

- A redirect superseded before its page was shown stays pending until the
  last navigation that took its place ended; its events are dropped. Calls,
  streams, forms, shards and resources alike.
- The History driver tells whether its own page was shown, so another page
  never gets a redirect's events.
- Under the Navigation API, a navigation left to the browser still releases
  at once.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `procedures`: ADDED "A redirect whose place another navigation takes";
  MODIFIED "Redirected calls in the browser".
- `forms`: MODIFIED "Redirect after an enhanced submission".
- `shards`: MODIFIED "Request state of a shard".
- `resources`: MODIFIED "Pending resource requests".
- `browser-runtime`: MODIFIED "Emitted events are dispatched on the window",
  "Stream redirects and pending state".

## Impact

`browser/navigatePage.js`, `browser/navigatePending.js`,
`browser/navigateHistory.js`, `browser/procedure.js`, `browser/form.js`.
