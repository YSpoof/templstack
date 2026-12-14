# Proposal

## Why

Prefetch knows one trigger, `hover` (the pointer resting 80 ms, or touch
start). A keyboard visitor tabbing to a link gets nothing ahead, and a page
whose next step is obvious (a list of results, a "next" button) cannot ask
for links that are merely on screen. Nothing bounds how many requests a page
of prefetching links may start at once.

## What Changes

- `data-templstack-preload` takes three values, each `visible` including the
  triggers of `hover`:
  - `hover`: the pointer resting 80 ms, touch start, and now keyboard focus
    resting 80 ms (a focus the keyboard gave, `:focus-visible`);
  - `visible`: also when the link has been in the viewport for 200 ms;
  - `off`: nothing, and no value below turns it on again (unchanged).
  An unknown value prefetches nothing. The nearest element among the link and
  its ancestors decides, as today.
- Limits: at most 2 prefetches under way at once (a hover, focus or touch
  goes before waiting `visible` ones); at most 8 `visible` prefetches per
  page shown; `visible` requests are sent with low priority; the cache stays
  8 pages, 30 seconds, one use.
- `Save-Data` stops every prefetch, as today; on a connection the browser
  reports as `slow-2g` or `2g`, `visible` acts as `hover`.
- A prefetch never runs for a link that would not be followed in place
  (checked when the trigger arms and again when it fires), for a link to the
  URL on screen, or for a link that changes only URL state
  (`add-url-state`).

- A prefetch request carries `X-Templstack-Prefetch: 1` beside
  `X-Templstack-Navigate: 1`, so a server can leave it out of its page views;
  the answer must not depend on it.

Not in this change: prefetch by default, the Speculation Rules API, prefetch
for GET forms.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: "Prefetch" gains the values; new requirements for
  focus, visible links, limits, slow connections and the links never
  prefetched.

## Impact

- Code: `browser` (new `prefetch.js`, holding the cache and every trigger,
  moved out of `navigatePage.js`; `runtime.js` hands each link `walk`
  reaches to it), the new table `browser/testdata/preload.json`
  (JavaScript), `examples/hello` (a results list with `visible`).
- Docs: `docs/navigation.md`, `docs/reference.md`.
- Compatibility: additive; `hover` links now also prefetch on keyboard focus.
