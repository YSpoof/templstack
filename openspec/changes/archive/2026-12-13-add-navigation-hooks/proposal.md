# Proposal

## Why

A page that holds unsaved input loses it to any link, a back swipe or a
`ui.Go`, and an author can do nothing about it without JavaScript:
`beforeunload` has no handler form (`docs/reactivity.md`). Links followed in
place always push an entry and scroll to the top, so tabs, filters and pagers
fill the history and jump. A `<form method="get">` (a search box) always
loads a document, although its destination is a page the runtime could show
in place.

## What Changes

- `{ ConfirmLeave(dirty.Get(), "Discard your changes?")... }` on any element
  guards the page while the element is on the page and the condition is true:
  - a document unload (leaving the site, a reload, closing the tab, a link
    with `data-templstack-reload`) gets the browser's own dialog through
    `beforeunload`;
  - a navigation in place that would replace the page (a link, a GET form,
    `ui.Go`, `ui.Replace`, `ui.Back`, back and forward) asks first with
    `window.confirm(message)`; "Cancel" leaves page, address and history as
    they were, nothing is fetched;
  - what cannot be asked is stated: back and forward under the History API
    driver, a back or forward whose `navigate` event the browser makes not
    cancelable, and a server redirect (procedure, shard, form post), which is
    the server's decision and never asks.
- Link options as attributes, on a link, a GET form or an ancestor, in the
  style of `data-templstack-reload`:
  - `data-templstack-replace`: the navigation in place replaces the current
    entry instead of adding one;
  - `data-templstack-noscroll`: the destination is shown at the current
    scroll position instead of the top or its fragment.
- A `<form method="get">` whose action is a page of the list is followed in
  place: its fields become the action's query, an entry is added, the rules
  of links apply (`target`, `data-templstack-reload`, other origin). POST
  forms stay with `add-forms`.

Not in this change: a navigation hook with code (`@BeforeNavigate`), a dialog
of the application's own, guarding server redirects, history entries for
`ui.Go` with options.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: the leave guard in both drivers and on document
  unload, the replace and noscroll options, GET forms followed in place;
  "History and scroll" and "Ordinary browser behavior is kept" change.
- `templ-integration`: `ConfirmLeave` as a spread attribute, its marker kind
  and the generator's checks.

## Impact

- Code: `rx` (new `leave.go`), `rx/ref` (`ConfirmLeaveRef`),
  `internal/templgen` (`check.go`, `rewrite.go`), `internal/transpile` (the
  condition), `browser` (new `guard.js` and `getForm.js`; `navigatePage.js`,
  `navigateApi.js`, `navigateHistory.js`, `bind.js`), shared tables
  `browser/testdata/markers.json` (kind `g`), `browser/testdata/protocol.json`
  (two attributes) and the new `browser/testdata/getforms.json`,
  `examples/hello` (an edit page with a guard, a tab bar that replaces, a
  search form).
- Docs: `docs/navigation.md`, `docs/reactivity.md` (the `beforeunload` row),
  `docs/reference.md`.
- Compatibility: additive. A GET form to a page now navigates in place where
  it loaded a document; `data-templstack-reload` on the form keeps the old
  behavior.
