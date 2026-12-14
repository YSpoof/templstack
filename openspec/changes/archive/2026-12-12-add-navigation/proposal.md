# Proposal

## Why

Moving between pages reloads the whole document: scripts are fetched and run
again and the page flashes. Topcoat and SvelteKit both replace the page's
content in place. This change adds that for every link to a page of the
application, as SvelteKit does, with nothing written on the link.

## What Changes

- Every same-origin link whose path is a page of the application is
  followed without reloading the document: the browser runtime fetches the
  destination, replaces the title and the body, starts the new page's
  bindings, and updates the address bar and history. The runtime learns the
  pages from a list the generated route handler registers and the framework
  serves as `/_templstack/pages.js`. A program without a list has no in-place
  navigation. A destination is swapped in only when its response carries
  `X-Templstack-Page` with the current page's build value.
- `data-templstack-reload` on a link or an ancestor, with any value, makes links
  load as documents.
- Back and forward work, including the scroll position.
- Fetching ahead is off by default; `data-templstack-preload="hover"` on a link
  or an ancestor fetches on hover and on touch start.
- Anything unusual falls back to a normal load: another origin, a modifier
  key, `rel="external"`, a download, a failed or non-HTML response.
- The runtime uses the browser's Navigation API (`navigate` event,
  `intercept()`) where it offers interception, and the History API
  (`pushState`, `popstate`) otherwise, with the same behavior. With the
  Navigation API the browser restores scroll, handles fragments and focus,
  and aborts superseded navigations. Support: Chrome and Edge 105, Firefox
  147, Safari 26.2 (MDN, read 2026-12-12).

Not in this change: prefetch when a link scrolls into view or gets focus, keeping state
across navigations, morphing instead of replacing, streaming.

## Capabilities

### New Capabilities

- `client-navigation`: following links without a document reload.

### Modified Capabilities

None.

## Impact

- Code: new `browser/navigate.js` with a shared core and two drivers, a start hook in `browser/runtime.js`,
  `browser/embed.go` and `ui/assets.go` serve the new file; the example gets
  links between pages and its end-to-end test follows them.
- Server: `ui.RegisterPages` and the module `/_templstack/pages.js`; the
  generated route handler registers its patterns (change `add-routing`). A
  navigation request is an ordinary `GET` with the header
  `X-Templstack-Navigate: 1`.
