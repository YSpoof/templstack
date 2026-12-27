## Why

Under the Navigation API the browser aborts a navigation under way before the
runtime hears the next one. When the visitor then refused that one at a leave
guard, it still counted as a newer navigation: a pending back, which had moved
the address already, was never shown, so the address and the page on screen
stayed apart.

## What Changes

- A navigation the runtime cancels, at a refused leave guard or to start its own
  in its place, is not counted as a newer one.
- A navigation under way aborted for a refused one is treated as one the visitor
  stopped: the page the address shows is loaded when the address had moved, and
  nothing when it had not.
- With precommit handlers, a navigation stopped or refused before it commits
  (a redirect's destination, a layout's guard) loads the page of a back or
  forward it aborted.
- Limits: a replacing link refused without precommit handlers, and a link a
  layout's guard or a refused redirect ends under the History driver, leave the
  back's address over the page left.
- Limit: a `navigate` listener of the page added after the runtime's cancels
  late; the guard has asked, and that navigation still counts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: ADDED "A navigation the runtime cancels takes no one's
  place", "A navigation that ends during a pending back or forward"; MODIFIED "Leave guard on navigations in place", "Leave guards of the
  layouts", "A redirect answer is never dropped".

## Impact

`browser/navigateApi.js`, `docs/leaving.md`, `docs/runtimeevents.md`.
