# Proposal

## Why

Three commits landed with no change of their own:

- A navigation that claimed the prefetch of its destination and ended without
  taking it (leave work first, an abort) left the prefetch marked as waited
  for, so the 30-second stall rule and a press's room skipped it until the
  network settled. Releasing the claim now frees it; taking a claimed answer
  drops the claim held under the page's other address form.
- A prefetch of a page the browser renders waits for its view's module. Given
  up meanwhile (its signal aborted) it stayed pending until the module
  loaded, holding its slot. It now ends at once, declined, and sends nothing
  once the module loads; a later click sends its own request.
- The documentation (`docs/navigation.md`) said a procedure a leave handler
  calls forgets the copy fetched ahead for the destination under the
  Navigation API. It does not, under either driver: the navigation keeps that
  copy from its start, so the destination may show what was fetched before
  the call unless the handler uses `on.BeforeFetch`. The specification already
  says so ("A prefetch sends what its click would send", "Leave event before
  the fetch"); no requirement says the opposite.

## What Changes

- `client-navigation`: MODIFIED "A prefetch sends what its click would send":
  a dropped claim frees its prefetch (the stall rule and a press's room apply
  again), a take drops the claim under the other address form, and a prefetch
  given up while its view's module loads ends at once and sends nothing.

## Impact

`browser/prefetch.js` (`release`, `mark`, `take`), `browser/navigateView.js`
(`ahead`), `docs/navigation.md`. No other change to the code: this change only
writes down what is built.
