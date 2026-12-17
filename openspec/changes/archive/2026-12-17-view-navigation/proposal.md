# Proposal

## Why

Pages with a view are rendered by the server alone. The gates measured a
data answer 2.5x smaller and 5x cheaper than a navigation's; this stage lets
navigations render such pages in the browser, behind the experimental
switch `ui.ServerNavigation(false)`, so it can be measured and judged
before it could ever be the default. A security audit of the first version
asked for six fixes, made here.

## What Changes

- The generator writes each view's reads, a function of the page's
  parameters, or null with the reason the page navigates through the server
  (`-explain`).
- With `ui.ServerNavigation(false)`: `pages.js` names the views that
  navigate; view modules are served in production, public and immutable, or
  guarded and revalidated under a name of their group and key.
- A navigation in place to such a page sends the page data request with the
  frame and visitor on screen; the server answers the frame document, which
  the view fills, or the page's `GET` answer; anything the browser cannot do
  falls back on the `GET`.
- `templstack:navigate` carries `detail.render`.
- The audit's fixes: guarded view names, no reads without a frame, a chain's
  redirect as a page's, transient misses and network errors not marking the
  route, prefetched pages taken, frames only for views `pages.js` names.

## Capabilities

### New Capabilities

### Modified Capabilities

- `page-views`: reads, views named and served for navigation, the view
  navigation request.
- `client-navigation`: navigations the browser renders, `detail.render`.

## Impact

`ui/view.go`, `ui/viewnav.go`, `ui/render.go`, `ui/middleware.go`,
`ui/treeserve.go`, `internal/templgen/pagereads.go`,
`browser/navigateView.js`, `browser/blockNavigate.js`,
`browser/navigateCheck.js`, `browser/navigatePage.js`,
`browser/navigateFetch.js`, `browser/prefetch.js`; `docs/pageviews.md`,
`docs/reference.md`.
Off by default: with `ui.ServerNavigation(true)` nothing of it is served or
loaded.
