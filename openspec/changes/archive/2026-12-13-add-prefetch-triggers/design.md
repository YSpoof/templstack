# Design

## Context

Prefetch lives in `createPages` (`browser/navigatePage.js`, 608 lines):
`preloadOf` reads the nearest `data-templstack-preload` (`off` anywhere above
wins), `prefetches(link)` requires `hover` and `followsInPlace`, a
`pointerover` timer of 80 ms and `touchstart` call `prefetch`, which skips
when `navigator.connection.saveData` is true or the URL is cached, and puts
the promise of `fetchPage` into `createCache` (8 entries, 30 s, one use,
keyed by URL without fragment). A redirect answer stays cached; a network
failure is dropped. Procedure and shard calls empty the cache. Every page
shown and every shard's new content is walked by `walk` in
`browser/runtime.js`. `add-pending-state` adds `begin`/`end` per navigation;
`add-url-state` adds `onlyUrlState`.

Status: draft; the four open questions below are **open** and the specs
follow the recommended answers.

## Goals / Non-Goals

**Goals:** keyboard parity with the pointer; an eager mode for obvious next
steps; a hard bound on requests; nothing fetched that is not used in place.

**Non-Goals:** prefetch on by default, prerendering, cross-origin prefetch,
prefetching GET form results.

## Decisions

### 1. Values

| Value | Triggers |
| --- | --- |
| `hover` | pointer resting 80 ms; `touchstart`; keyboard focus resting 80 ms |
| `visible` | those of `hover`; in the viewport for 200 ms |
| `off` | none; no value below turns it on |
| other, empty | none |

Focus counts when the link matches `:focus-visible` (the keyboard gave it):
a mouse press focuses too, and the click follows anyway. 80 ms filters
tabbing through a menu. "In the viewport": an `IntersectionObserver` with
threshold 0 and no margin; the 200 ms filter skips links scrolled past.
`touchstart` stays part of `hover`: on a touch screen it is the only
intent there is.

Rejected: a separate `focus` or `touch` value. Each trigger is the same
intent on another device; an author never wants hover without focus.
Rejected: `tap` (pointer down only). 100 ms of gain, one more name.
Rejected: the Speculation Rules API. It prefetches documents, without
`X-Templstack-Navigate`, so the fetch in place could not use them; it needs
an inline script (a strict CSP needs a nonce) and is Chrome-only.

### 2. One module

`browser/prefetch.js` takes the cache, the triggers, the queue and the
limits out of `navigatePage.js` (which drops under 500 lines and is shared
with four other changes). `createPages` keeps `fetchPage` and passes it in;
`take(url)` and `forgetPages` keep their names. `walk` calls
`prefetch.observe(el)` for each `a[href]` and `area[href]` whose preload
resolves to `visible` (`browser/runtime.js`, one line where links are
reached), so links of a page shown in place and of a shard's new content are
observed; they are unobserved when their owner is released. Rejected: a
`MutationObserver` (rejected the same way by `add-pending-state`).

### 3. Limits

- At most 2 prefetches under way at once. Triggers from intent (pointer,
  focus, touch) go to the front of the queue; `visible` ones wait behind
  them. A touch start that finds both slots taken by `visible` prefetches
  aborts the older one.
- A prefetch that has not answered within the cache lifetime (30 s) is
  aborted and frees its slot, unless a navigation took it: it could never be
  used, and two stalled ones would block every later prefetch.
- At most 8 `visible` prefetches per page shown (counted from the page's
  start; a shard's links count against the page). A link is prefetched for
  `visible` at most once per page shown, also after its cache entry expired.
  A link counts when its request starts: one dropped while it waited, or
  aborted by a touch, may come again. A navigation that ends with the page
  still on screen (stopped, refused) arms the links in view again, since the
  observer reports no link that stayed in view.
- `visible` requests carry `priority: "low"` (ignored where unsupported).
- Every prefetch carries `X-Templstack-Prefetch: 1` besides
  `X-Templstack-Navigate: 1` (in `browser/testdata/protocol.json`), so logs,
  analytics and rate limits can tell it from a click; the framework ignores
  it and the answer must not depend on it, since a prefetched answer is shown
  as the page. A prefetch a navigation takes stays what it was.
- The waiting queue is emptied, and its timers cleared, when a navigation
  starts (`begin` of `add-pending-state`) and when a page is shown.
  A waiting `visible` prefetch is dropped when its link leaves the viewport
  or its owner is released.
- Cache unchanged: 8 pages, 30 seconds, one use. Raising it was rejected: 8
  `visible` pages already fill it, and pages are tens of kilobytes each.

The numbers (`prefetchDelay` 80, `visibleDelay` 200, `prefetchConcurrent`
2, `visiblePerPage` 8) are constants of `prefetch.js`, read by the node tests
from `browser/testdata/preload.json`, which also pins the value resolution
(ancestor chains, verdict) and the trigger rules. JavaScript only.

### 4. Save-Data and slow connections

`navigator.connection.saveData === true`: no prefetch at all (as today).
`effectiveType` `slow-2g` or `2g`: `visible` acts as `hover`. Without
`navigator.connection` (Firefox, Safari): no information, the values apply.
Both read when a trigger fires, so a change of network counts at once.

### 5. Never for a link not followed in place

Checked when a trigger arms and again when it fires (an `href` may change
reactively; the page list may load in between): the link must pass
`followsInPlace`, must not lead to exactly the URL on screen (that click
reloads in place and would get a stale page; a hover over the current page's
own link wastes a request), and must not change only URL state
(`onlyUrlState` of `add-url-state`: nothing is fetched for it). A leave guard
(`add-navigation-hooks`) does not stop prefetches: the fetch has no effect
on the page.

### 6. Tests

Node, with the fake DOM, a fake clock, a fake `IntersectionObserver` and a
fake `fetch` resolving on demand: every row of the values table and the
resolution table; focus by keyboard and by mouse; visible for 150 ms and for
250 ms; concurrency 2 with intent jumping the queue; the per-page bound;
queue cleared on navigation; `saveData` and `2g`; no prefetch for a link
not in place, to the current URL, or changing only URL state; shard content
observed and released. Both drivers share `prefetch.js`; the drivers' node
tests run one hover and one `visible` case each. Headless Chrome, once per
driver: a `visible` list requests at most 8 pages, two at a time; tabbing to
a `hover` link prefetches; a click uses the prefetched page (one request).

## Risks / Trade-offs

- [Wasted requests with `visible`] → Opt-in, bounded per page, low priority,
  off on slow and save-data connections.
- [Server load] A prefetched page runs its page function. → Documented as
  for `hover`: pages must be safe to fetch (GET); `visible` multiplies it.
- [Order] Moving prefetch out of `navigatePage.js` first shortens a file four
  other changes edit; this change goes first.

## Migration Plan

Additive. Rollback: remove the new values; `hover` keeps its old triggers.

## Open Questions

All four are **open**; the specs assume the recommended answer.

1. **Keyboard focus as part of `hover`, or its own value?** Recommended:
   part of `hover`; keyboard parity should not need a second attribute.
   Affects: "Prefetch on keyboard focus".
2. **Concurrency 2 and 8 visible per page, or other numbers?** Recommended:
   2 and 8; 2 leaves the browser's six connections per origin (HTTP/1.1) to
   the visitor's own requests, 8 matches the cache. Affects: "Prefetch
   limits".
3. **Slow connections: `visible` as `hover`, or no prefetch at all?**
   Recommended: as `hover`; a hover is a strong signal, worth its request
   on any connection but a save-data one. Affects: "Prefetch on slow
   connections".
4. **Prefetch the URL on screen?** Recommended: no; its click reloads in
   place on purpose and must get a fresh page. Affects: "Links never
   prefetched".
