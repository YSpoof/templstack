# Design

## Context

Navigation in place: `show` in `createPages` (`browser/navigatePage.js`)
resets prefetch (`browser/prefetch.js`), swaps the head region, the `html`
attributes and the body (`swapPage`), binds the body (`startPage` inside
`showing`, which marks current links) and ends the pending marks in a
`finally`. The leave guard asks before a navigation begins (`mayGo`), and
every document load or reload the runtime starts goes through one helper,
`loadDocument`, which suspends the guard. The Navigation API driver calls
`show` in its intercept handler, then `event.scroll()` unless the link said
`noscroll`, and announces `templstack:navigate` once the navigation's
transition finished; the browser resets focus after the handler. The
History driver calls `show`, then `scrollTo` or the fragment, then
announces. Links, `ui.Go`, replacing links and GET forms all reach `show`
through the drivers' `navigate`.

Shards: `bindShard`'s `replace` (`browser/runtime.js`) notes the focus,
disposes the old bindings, morphs (`browser/morph.js`, with the keep rule of
`browser/keep.js`: a whole kept element is left as it is), binds, restores
focus, all in one task; its helpers are in `browser/shardRequest.js`. A
shard updates after a signal change, a `Refresh()`, a deferred or lazy load
and, with `ui.Every`, a poll (`browser/shardTiming.js`). Optimistic writes
(`browser/optimistic.js`) show a guess through bindings, not through a
morph. A page of an older build reloads as a document (`browser/stale.js`).

Two changes are being built in `show` and the drivers now: keeping elements
across a navigation (`add-keep-navigation`: kept nodes move from the old body
into the new one inside the swap) and URL state (`add-url-state`: a change
of URL-state keys only fetches nothing and swaps nothing).

Browser support: same-document view transitions in Chrome 111, Safari 18,
Firefox 144; types (`startViewTransition({ update, types })`) in Chrome 125
and Safari 18.2. The Navigation API is in Chrome, Safari 26.2 and Firefox
147, so the History driver runs in browsers that may have view transitions
(Safari 18 to 26.1, Firefox 144 to 146).

Status: the questions at the end are decided as this design recommends
(main agent); the specs follow them. Built in two steps: the attribute, the
decision to animate and the shard half first; the navigation half (decision
4) after `add-keep-navigation` and `add-url-state` landed in `show`.

## Goals / Non-Goals

**Goals:** animated navigations and shard updates from CSS alone; no change
for pages that do not ask; the same result in both drivers; nothing breaks
where the API is missing; one function around "the swap", whoever fills it.

**Non-Goals:** cross-document transitions (the author's CSS,
`@view-transition { navigation: auto; }`), element names chosen by the
runtime (but decision 6), animation choices per link, transitions around
procedure results, effects or optimistic guesses.

## Decisions

### 1. Opt-in: one attribute

| Change | Elements that decide | Without the attribute |
| --- | --- | --- |
| navigation started by a link or GET form | the link (form) and its ancestors, `html` included | none |
| navigation without one (back, forward, `ui.Go`, `ui.Replace`, `ui.Back`, a redirect) | the `html` element | none |
| shard update | the elements around the shard's start comment, `html` excluded | none |

`data-templstack-transition`, any value but `off`, turns it on; `off` on the
element or any ancestor wins, as for `data-templstack-preload`. It is read on
the page being left when the update is about to start. It joins `attributes`
in `browser/testdata/protocol.json`; the lookup's cases are pinned in
`browser/testdata/transitions.json` (ancestor chains, `off`, a shard chain
reaching `html`, verdict), read by the runtime's test only: the server never
decides it. `swapPage` copies the attribute on `html` like any attribute, so
the destination's `html` decides its own later navigations.

Rejected: on by default (a default cross-fade changes every page, holds input
for its duration and costs a capture per navigation); detecting CSS rules
(stylesheets of another origin cannot be read, and a rule is not a decision);
`html` counting for shards (a search shard renders again on every pause in
typing).

### 2. The runtime starts, CSS names and animates

The runtime calls `document.startViewTransition({ update, types })`, or
`startViewTransition(update)` where an object is refused. It names nothing,
but the kept elements of decision 6. Types, pinned in `protocol.json` as
`transitionTypes`:

| Type | When |
| --- | --- |
| `forward` | a navigation that adds or replaces an entry, a forward traversal |
| `back` | a back traversal, `ui.Back` |
| `shard` | a shard update |

Direction: the Navigation API driver compares the destination's `index` with
the current entry's. The History driver adds an optional `index` to its mark
(`{ key, scroll, index }`, a non-negative safe integer, checked by `markOf`):
a push writes the shown entry's index + 1, a replace keeps it, entries
without one count as `forward`. Indexes are an order, not positions. The
push, replace or rewrite of the mark runs at the start of the swap (an
`enter` step of `show`, before the new body goes in), not before the
transition: a navigation superseded while the old page is captured leaves
no entry, and the next push takes the right index.

### 3. When nothing is started

The update runs at once, as without the attribute, when:
`startViewTransition` is missing; `matchMedia("(prefers-reduced-motion:
reduce)")` matches; the document is hidden; the Navigation API event has
`hasUAVisualTransition` true (the browser animated a swipe back already);
the navigation keeps the page (a fragment, a URL-state change of
`add-url-state`, entries of the page on screen: no swap, so the wrapper is
never reached); the navigation loads a document (`loadDocument`: a page of
another build, a refused or failed fetch, the reload of a stale page); a
shard's answer is the content it already shows (decision 5).

Reduced motion is honored by the runtime rather than left to CSS: a page that
forgot the media query would animate for visitors who asked not to.

A transition the browser does not start in time is abandoned. The browser
calls the update only after it captured the old state, at a rendering
opportunity; where none comes, the swap would wait for ever with the address
already on the destination: headless Chrome under `--virtual-time-budget`
(the repository's dump-the-DOM tests and every example's) renders no frame,
and a visible but occluded, minimised or throttled window may render none
for long. So `aroundSwap` bounds the wait: `updateWait`, 500 ms (long against
a frame, short for a visitor), after which it calls `skipTransition()`. The
standard's "skip the view transition" step says "If transition's phase is
before "update-callback-called", then schedule the update callback for
transition", so a conforming browser calls the update at once, without
animating. If it still has not `skipWait`, 100 ms, later (an engine that
does not follow that), the runtime runs the swap itself and removes the
temporary names. The swap is guarded to run once: the browser's call may
come late. The promise the caller awaits is the runtime's own, settled when
the swap ran, not `updateCallbackDone`, which may never settle.

### 4. One wrapper around the swap

`browser/transition.js` exports one function, `aroundSwap(document, swap, {
type, decidedBy, skip })`: it decides (decision 1 with `decidedBy`, the
element whose chain decides; decision 3), names the kept elements (decision
6), and either runs `swap()` at once or runs it as the update of
`startViewTransition`. In a transition it returns a promise that settles
when the swap ran (`updateCallbackDone`): resolved, or rejected with the
swap's error. Without one the swap runs at once and nothing is returned (its
error is thrown): the caller awaits nothing and goes on in the order it had
before view transitions (a page's binding that calls `ui.Go` still sees its
arrival announced; a shard's success is recorded before the follow-up
request its replacement queued). A browser that refuses the transition
(both forms of `startViewTransition` throw) gets the swap at once, as
without one, and the temporary names are removed: a page must still be
shown. Whoever fills the swap uses it unchanged:

- a shard update (built): `replace`, after a re-check inside that the
  shard's owner is not released and its request is still the latest; it notes
  focus before and restores it inside, so focus and caret are in place when
  the new state is captured;
- a navigation (step two, after `add-keep-navigation` and `add-url-state`):
  `show` with whatever those changes put in it (kept nodes moved from the old
  body to the new, snapshots), the end of the pending marks, and the scroll
  (`event.scroll()`, `scrollTo`, the fragment, nothing for `noscroll`), after a
  re-check that the navigation is still the latest. The leave guard asked
  before; nothing in the swap asks.

Before the update runs (the browser captures the old state first, about one
frame) the old page stays bound and live; after it the new page is bound and
live during the animation. `::view-transition` takes the pointer's hits
during the animation; the documentation gives `::view-transition {
pointer-events: none; }` for long animations.

### 5. Shard updates: which are animated

- Any update of an opted-in shard is a candidate: after a signal change, a
  `Refresh()`, a poll, a deferred or lazy load. A deferred or lazy part's
  first load, the fallback turning into the content, is animated: it is the
  change the author asked to soften.
- An answer whose content equals what the shard shows, the render's token
  aside, is not animated: a poll of a clock-less dashboard that returns the
  same rows every second would otherwise capture and cross-fade the page each
  second for nothing. The runtime keeps, per instance, the HTML of the last
  answer it put in place (recorded once the replacement ran; a superseded or
  failed one is not shown) with its token removed and compares; the first
  update of a shard always
  counts as a change. The morph runs as without a transition.
- An optimistic guess (`optimistic.js`) is a binding update, not a morph: no
  transition; the server's answer that follows is a morph of the shard only
  when the procedure refreshes it.

### 6. Kept elements are not cross-faded

A whole kept element (`{ Keep()... }`, a mark verified with its render's
token: `keepsWhole` in `browser/keep.js`) is the same node before and
after: in a shard it is left in place; across a navigation
(`add-keep-navigation`) it is moved from the old body into the new. Captured
with the rest of the page, its old state would be a still image that
cross-fades into its live new state (a playing video would stutter). So the
wrapper gives each whole kept element that takes part, and has no
`view-transition-name` of its own, a temporary name, `templstack-keep-N`
(unique in the document), set before the transition starts, so both
captures have it, and removed when the transition finished or was skipped.
Named, it is captured on its own and placed from its old to its new box; in
a shard that box is the same, so it does not move. The elements that take
part: for a shard, the whole kept elements between its comments; for a
navigation, those of the old body the swap will keep (the keep change gives
the wrapper the list it computes). The author's own name wins; the
documentation says how to animate a kept element differently. An inline
`templstack-keep-*` name is the runtime's own (a previous transition that a
new one skips is still animating): the new transition names the element
anew, and the older transition's end removes a name only while it is still
the one it set.

### 7. When a navigation counts as done

When the update ran (`updateCallbackDone`), not when the animation ends: the
Navigation API handler awaits it, so the browser resets focus and finishes
the navigation then; `templstack:navigate` fires and the pending marks end as
without a transition. A failure inside the update rejects
`updateCallbackDone` and takes the existing fallback path (a document load,
or for a shard the "update failed" state). A newer navigation or shard
update calls `startViewTransition` again, which skips the running animation;
its update still runs. Rejected: waiting for `finished` (a 300 ms animation
would hold the navigation, its marks and the next click).

### 8. Tests

Node, with a fake `startViewTransition` (records types, runs the update on a
later tick, exposes `updateCallbackDone` and `finished`): the opt-in table,
each skip case, the shard re-checks (a superseded answer, a released shard),
focus restored inside, an unchanged answer not animated, a first load
animated, kept elements named and unnamed, the failure path; for step two,
types per driver, the index in the History mark, event and marks at
`updateCallbackDone`. Headless Chrome in real time: a shard that opted in
updates inside a view transition of type `shard` and keeps focus in its
input; reduced motion (emulated) starts none; step two adds a navigation per
driver and `back` on back. The abandoned transition: the fake's `stall`
modes (the update called only on `skipTransition()`, or never) show the swap
runs once, the page is shown, the marks end and the names go, for a
navigation per driver and a shard; headless Chrome under a virtual time
budget (no frame) completes a navigation per driver
(`TestNavigationTransitionUnderVirtualTime`).

## Risks / Trade-offs

- [Input held during the animation] → Opt-in; the documentation gives the
  `pointer-events` rule.
- [Old page live for one frame after the click] → Released by `show`; its
  pending requests are aborted as today.
- [History mark gains a member] Marks of an older build have no `index`. →
  They count as `forward`; `markOf` still accepts them.
- [Order] `show` is edited by `add-keep-navigation` and `add-url-state`; the
  navigation half wraps it after both.
- [A name set by the runtime] The temporary keep names could clash with an
  author's `templstack-keep-*` names. → The prefix is the framework's,
  documented.

## Migration Plan

Additive. Rollback: remove the calls; the attribute does nothing.

## Open Questions

All decided as recommended by this design (main agent):

1. **Opt-in by attribute on `html`, links and shard ancestors?** Decided: the
   attribute as in decision 1.
2. **Reduced motion: skipped by the runtime or left to CSS?** Decided:
   skipped.
3. **Does `html` count for shards?** Decided: no.
4. **History driver direction: an index in its mark?** Decided: the index.
5. **Navigation done at the update or at the animation's end?** Decided: the
   update.
6. **An unchanged shard answer: animated?** Decided: no (decision 5).
7. **A deferred or lazy part's first load: animated?** Decided: yes.
8. **Kept elements: a temporary name set by the runtime?** Decided: yes, when
   the author gave none (decision 6).
