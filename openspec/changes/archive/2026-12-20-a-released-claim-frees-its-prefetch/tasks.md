# Tasks

## 1. A released claim frees its prefetch

- [x] 1.1 A claimed prefetch is not given up after 30 seconds (`browser/test/prefetch.viewClaim.test.mjs`: `a prefetch claimed by a navigation is not given up after 30 seconds`)
- [x] 1.2 A claim released without a take gives the prefetch back to the stall rule (`browser/test/prefetch.viewClaim.test.mjs`: `a claim released without a take gives the prefetch back to the stall rule: given up after 30 seconds`)
- [x] 1.3 A press making room applies again to a released prefetch (`browser/prefetch.js` `release`: no test of its own)
- [x] 1.4 A take drops the claim held under the page's other address form (`browser/prefetch.js` `take`: no test of its own)

## 2. A prefetch given up while its view's module loads ends at once

- [x] 2.1 It sends nothing once the module loads, and the click sends its own page data request (`browser/test/prefetch.viewClaim.test.mjs`: `a prefetch given up while its view's module loads ends at once and sends nothing: the click sends its own request`)
- [x] 2.2 Its slot frees at once, and a click after a module that has not loaded is a server navigation in place (`browser/navigateView.js` `ahead`: no test of its own)

## 3. The destination's copy survives a leave handler's call (documentation)

- [x] 3.1 No requirement in `client-navigation` says the opposite; the behaviour is covered by "Leave event before the fetch" (`browser/test/prefetch.viewPress.test.mjs`: `history: a press, then its click on a page whose leave handler calls a procedure: one request for the page`, and `api: ...`), nothing to correct
