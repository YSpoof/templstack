# Proposal

## Why

An application that changes something the whole page renders from (its
language, say) has one way to show it without a document load: a replace to
the same URL. That starts the page over: what the visitor typed in bound
fields is lost, since a navigation binds the new page with the server's
values, and snapshots are restored only by back and forward. Next.js has
`router.refresh()` and SvelteKit `invalidateAll()` for this: the server
renders the page afresh while client state stays in the browser.

## What Changes

- New `ui.RefreshPage()`: browser-only, like `ui.Go` and `ui.Replace`
  (handlers, triggers, Effect functions); translated to the helper module's
  `refreshPage()`; it panics on the server.
- New `(*ui.Cx).RefreshPage()`: a procedure's successful answer, and the
  stay answer of a form submitted by the runtime, carry
  `X-Templstack-Refresh-Page: 1`; a redirect wins; a document submission
  loads its page anyway.
- The runtime refreshes the page: the current URL fetched again as a
  navigation fetch, never from the prefetch cache, which is emptied; the
  page swapped as a navigation swaps it, without a history entry, a URL
  change, a scroll, the leave guard or `templstack:leave`;
  `templstack:navigate` fires with `refresh: true`.
- What the visitor entered stays: the value of each two-way binding on an
  element with an `id` is written into the new page's binding of the same
  kind and type on the element with that `id`, unless the server rendered
  another value for it; focus and selection return by `id`.
- A page that cannot be swapped in place loads as a document after the
  leave guard asks; a redirect answer is followed as a replace; refreshes in
  a row are slowed to one a second.
- `uitest.Answer.RefreshesPage()`.
- Example `examples/language`, documentation in `docs/navigation.md`,
  `docs/reactivity.md` and `docs/reference.md`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: refreshing the page in place, what it carries, its
  fallbacks; the navigate event's `refresh` member; no leave event for it.
- `procedures`: `cx.RefreshPage` and its header.

## Impact

- `ui`: `RefreshPage`, `Cx.RefreshPage`, the header written beside
  `X-Templstack-Refresh`; `ui/uitest` one reader.
- `internal/transpile`: the mapping of `ui.RefreshPage()`.
- `browser`: navigatePage.js (the refresh), a new module for the values and
  focus carried, model.js (the page's two-way bindings), wire.js (the
  server's value of each signal), runtime.js (the carried values applied
  after a refresh's start), expr.js,
  procedure.js, form.js, navigateDocument.js, protocol.json.
- No server change beyond the two functions and the header: the server never
  receives page state.
