# Proposal

## Why

A navigation in place swaps the body in one frame, and a shard morph changes
its content in one frame. The browser's View Transitions API animates such a
change from CSS alone (`view-transition-name`, `::view-transition-*`), but
only when the change runs inside `document.startViewTransition`, which an
author of a templstack page cannot call: there is no hand-written
JavaScript.

## What Changes

- `data-templstack-transition` opts in, any value but `off`:
  - on the `html` element: every navigation in place of the page (links,
    GET forms, back and forward, `ui.Go`, redirects);
  - on a link, a form or an ancestor: navigations started by it;
  - on an element around a shard: that shard's morphs (the `html` element
    does not count for shards);
  - `off` on any of these or an ancestor wins, as for preload.
- The runtime only starts the transition; naming elements and animating is
  CSS. Transitions carry a type the CSS can select with
  `:active-view-transition-type()`: `forward` (a new entry, a replace, a
  forward), `back` (back, `ui.Back`) or `shard`.
- Nothing happens without the API, when the visitor prefers reduced motion,
  when the document is hidden, when the browser already animated the
  traversal (a swipe back), and for navigations that keep the page (fragment,
  URL state).
- Inside the transition's update the runtime swaps, binds, scrolls and
  restores focus, so the new state is captured complete; the navigation
  counts as done (event `templstack:navigate`, pending marks, focus reset)
  when the update ran, not when the animation ends. A newer navigation
  skips the running animation.

Not in this change: cross-document transitions (pure CSS,
`@view-transition { navigation: auto; }`, the author's own), names set by
the runtime, transitions for procedure results, per-link animation choice.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: opt-in, types, skipped cases, timing with scroll,
  focus and the navigation's end, both drivers.
- `shards`: opt-in for a shard's update, focus inside the transition, which
  updates are animated (not an unchanged answer; a first load is), kept
  elements named for the transition.

## Impact

- Code: `browser` (new `transition.js`; `navigatePage.js` (`show`),
  `navigateApi.js`, `navigateHistory.js` (direction from an index in its
  mark), `runtime.js` (a hook in `bindShard`)), `browser/testdata/protocol.json`
  (the attribute and the three types), `browser/testdata/transitions.json`,
  the isolated example `examples/transitions`.
- Docs: `docs/navigation.md`, `docs/shards.md`, `docs/reference.md`.
- Compatibility: additive; nothing changes for a page without the attribute.
