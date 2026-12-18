# Proposal

## Why

Every page rendered on the server, then ran in the browser. An application
had no way to say that a page needs no browser runtime (a printable page, a
legal text), or that a page is a tool the browser renders from its view and
whose server render would be wasted work. Next.js, Nuxt and SvelteKit give
each page both choices.

## What Changes

- Words on `//templstack:page`, besides the layout word and in any order:
  `ssr=false` and `csr=false`, each once and only as `false`. The route
  handler lists the marked routes in `TreeSpec.Modes`; each refusal has its
  message.
- `csr=false`: the page is rendered on the server alone: no script element,
  no preload link, no head or frame attribute, no signal table, no region
  comments. A navigation to it is a document load; it has no view, its page
  data request is refused and it is not in `pages.js`. An error page it falls
  back to keeps the runtime.
- `ssr=false`: a document load gets the layouts and an empty page region
  whose page never runs, with the `modulepreload` link of the page's view
  module; the runtime fills it at boot by the view navigation of the page's
  own URL in place (`browser/bootView.js`), falls back to the server's whole
  page, bounds the fallback with a mark in session storage and keeps the
  URL's fragment. Navigations, view navigations, prefetches and form posts
  get the page whole.
- `ui.CheckModes`, called at start-up by the route handler, panics for an
  `ssr=false` route that has no view that navigates in the browser or is in a
  slash tree; the registration panics for a mode that is none or a route that
  is no page.
- `pages.js` lists the patterns of the `ssr=false` pages in `export const
  csr`, and names their views and serves their view module, page data request
  and view navigation also with `ui.ServerNavigation(true)`; a tree without
  such a page has the files it had.

## Capabilities

### New Capabilities

- `page-modes`: the words, `csr=false`, `ssr=false`, `CheckModes`, `pages.js`
  `csr`, the boot.

## Out of scope

The generator's checks of the words (what a `csr=false` page may contain; a
page whose view the browser cannot render), a mode on a layout or an error
page, and `ssr=false` pages of a slash tree.
