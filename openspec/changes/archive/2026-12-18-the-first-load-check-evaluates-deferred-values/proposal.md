# Proposal

## Why

The server evaluates a `Derived` expression where it is declared, an `Effect`'s
value and a `ConfirmLeave` condition at render. The view computes a derived
value once something reads it, and the other two once the page is bound. A page
whose resource was read only by one of them was reported in development as "the
server read resource X, which the browser's view does not read", though the
view's reads listed it, and a derived value that a closed block shows later
could open on a first load without the results the server had read.

## What Changes

- After its render, the development check of a first load evaluates what the
  view defers: each derived value, each `Effect`'s value and each leave guard's
  condition, so their reads count as the view's (`evaluateDeferred` in
  `browser/blockPage.js`), still with no request.
- The generator lists the reads inside `Derived(ctx, EXPR)`, an `Effect`'s value
  and a `ConfirmLeave` condition in the view's reads, whether or not the first
  render shows the value, and such a page navigates in the browser.
- A block that opens later shows the derived value on a first load and after a
  navigation the browser renders, from the results the server read.
- The coherence driver uses the same rule; its exemption of an `Effect`'s reads
  is gone.

## Impact

`browser/blockPage.js` (`evaluateDeferred`), `internal/templgen` (reads of a
derived value, an `Effect` and a guard), `internal/coherence/pages` (driver, case
pages `DerivedHidden` and `EffectsReads`), documented in `docs/dev.md`,
`docs/pageviews.md` and `docs/reactivity.md`. Modified: `The development check
on first load`, `The reads of a view`.
