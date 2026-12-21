# Proposal

## Why

Two commits changed `browser/prefetch.js` with no change of their own:

- A prefetch a navigation took (its answer is awaited by that navigation) lived
  until the network settled even when the navigation ended (superseded,
  stopped, a back): with a request that never answers it held one of the two
  slots for good, and the stall rule skipped it. It now lives as long as its
  navigation waits for it: when the navigation's signal aborts, the prefetch is
  aborted, its slot is free at once and a waiting prefetch starts.
- A prefetch a navigation only claimed and released without a take was handed
  back to the 30-second stall rule. The claim took it out of the cache, so
  nothing can take it again: it is now given up when the claim is released.

The requirement "A prefetch sends what its click would send" said the first
(a released claim goes back to the stall rule) and had nothing on the second.

## What Changes

- `client-navigation` MODIFIED "A prefetch sends what its click would send":
  a released claim gives its prefetch up at once (the stall-rule sentence and
  its scenario's text are replaced, the scenario keeps its name); a paragraph on the take (aborted with its
  navigation, also when the signal is already aborted at the take; not
  aborted at the cache's lifetime while the navigation waits; only what the
  navigation took; a declined prefetch of an ended navigation is not fetched
  again); the module-wait prefetch also ends at a navigation's end. Scenarios
  added for each.

## Impact

Specification only: `browser/prefetch.js` (`start`, `mark`, `giveUp`, `claim`,
`release`, `take`) is unchanged here.
