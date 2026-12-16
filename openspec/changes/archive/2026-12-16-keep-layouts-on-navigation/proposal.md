# Proposal

## Why

A navigation in place fetches the destination's whole document and swaps
the whole `<body>`: every layout is thrown away and bound again, so layout
state is lost on every click: a player stops, a sidebar loses its scroll and
open groups, a search box its text, a layout's streams, timers and live
connection work restart. SvelteKit and Nuxt keep the layouts on screen and
replace the page only.

## What Changes

- The server brackets the output of the page component inside its layouts,
  the **page region**, with `<!--ts& TOKEN page-->` and `<!--/ts& TOKEN-->`
  (`ui.PageRegion`, placed by the generated route handler around every page
  and error page with at least one layout). A page without layouts has none.
- The region has a **scope of identities of its own**: its signals are
  `"0:N"`, its shards `"0.1"`, `"0.2.1"`, ...; the layouts' identities no
  longer depend on what the page declares.
- Each page with a region announces the **frame digest**, 128 bits of
  SHA-256 over everything the document holds outside the head and the
  region (the doctype and html tag, the body's markup, the layouts' table
  entries), without the token and the nonce, on the framework's script
  element (`data-templstack-frame`).
- A navigation in place whose destination passes the head check, has
  exactly one well-formed region and announces the frame digest of the page
  on screen replaces only the region and binds only it; anything else swaps
  the body as before. Every way of replacing a page goes through the rule
  (links, `ui.Go`, redirects, GET forms, Back and Forward, the pages cache
  and prefetch, `cx.RefreshPage()`).
- Leave work and guards are scoped: those of the region run on every
  navigation that replaces it, those of a layout only when the layout is
  replaced. Handlers' runs in the region end with it; in a layout they go
  on. Links in kept layouts get their current marks for the new address.
- `templstack:navigate` gains `detail.swap`: `"page"` or `"body"`.
- **BREAKING** (behaviour): layout signals keep their values across
  navigations within a frame; `on.Mount` of layout elements does not run
  again; a layout's `on.Leave` and `ConfirmLeave` run only when the layout
  is replaced; identities and shard instances of pages with layouts change
  form in the rendered HTML.

## Capabilities

### New Capabilities

### Modified Capabilities

- `client-navigation`: region swap, frame rule, scoped leave work and
  guards, current marks of kept layouts, `detail.swap`.
- `page-rendering`: the page region, its identity scope, the frame digest.

## Impact

`ui/region.go` (new), `ui/head.go`, `ui/render.go`, `internal/render`
(scope, table, comment kinds, identity forms), `internal/routes` (the
region in generated handlers; support packages provide `PageRegion`),
`browser/region.js` (new), `browser/navigateSwap.js` (new, moved out of
`navigatePage.js`), `navigatePage.js`, `parsePage.js`, `runtime.js`,
`keepPage.js`, `leave.js`, `guard.js`, `current.js`, `reactive.js`,
`storageState.js`, `model.js`, docs and one example.
