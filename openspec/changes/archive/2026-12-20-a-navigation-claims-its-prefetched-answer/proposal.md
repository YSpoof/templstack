# Proposal

## Why

Four branches merged with no change of their own, and the Chrome suites moved
with the prefetch rule:

- A prefetch's data request that was refused (a rate limiter's `429`, a proxy's
  `503`, a `200` without the page header) or lost to the network marked its
  route as failed, so one refused prefetch sent every later navigation of that
  route to the server. A prefetch also decided too early: the page on screen
  could lose its region while the view's module loaded, and the click that
  waited for it was a `TypeError` that loaded the page as a document.
- A press and its release with no gap sent the page's request twice (a server
  `GET` while the view's module loaded, then the orphaned prefetch): under the
  Navigation API Chrome runs the leave listeners' work before the navigation's
  handler takes the page, and a procedure a leave handler calls forgets the
  pages fetched ahead.
- The differential test failed a known entry whose page came out equal, also
  when its difference is driven by the time (a clock, a ticker), where two
  quick runs may coincide.
- The Chrome suites that follow the rule: a real press renders the first
  navigation to a route in the browser, a click made by script before the
  module loads is the server's.

## What Changes

- `client-navigation`: MODIFIED "A prefetch sends what its click would send": a
  refused or lost prefetch is dropped as a decline and decides nothing about its
  route (a click's refusal still does); the prefetch decides again once the
  view's module loaded; a navigation claims its destination's fetched answer as
  it begins, and the claim is dropped by leave work first and by the
  navigation's end. MODIFIED "A view's module loads after any server answer": a
  real press renders the first navigation in the browser; a click by script is
  the server's until the module loads (Chrome scenarios).
- `differential-test`: MODIFIED "The known differences": an entry marked
  `sometimes` (time-driven) passes when its page is equal.

## Impact

`browser/navigateView.js`, `browser/prefetch.js`, `browser/navigatePage.js`,
`internal/differ/known.go`, `internal/differ/differ.go`,
`internal/differ/report.go`, the Chrome suites of `examples/universal`,
`examples/files`, `examples/page_modes` and `internal/browsercases`. No other
change to the code: this change only writes down what is built.
