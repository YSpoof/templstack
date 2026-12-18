# Proposal

## Why

The goal is a universal template: a page or component renders alike on the
server and in the browser. A page's view could not hold a form, `templ.Raw`,
a page head of its own, an island, URL state or a storage signal, so a page
with any of them stayed on the server. The server and browser pieces for them
are built ahead of the generator, each pinned by tests that drive it with a
view written by hand in the form the generator will emit; the generator does
not write the calls yet, and a page that holds one of these still has no view.

## What Changes

- Browser: `formRender.js` writes `{ f.Attrs()... }`, `{ f.Field(path)... }`,
  `{ f.ErrorFor(path)... }` and `@templ.Raw(s)` as the server does, `f.Values`
  and `f.At` run in translated expressions, and `formAction.js` builds a
  form's action from the page's address as the server's `FormAction` does; the
  module loads only with generated code that calls it.
- Server: a page's table carries member `d`, the descriptors of the forms the
  page uses and its view reaches, and member `o`, the outcome of a failed
  submission without sensitive, stored and file fields, while the browser
  renders views.
- A view navigation answers only where the page's chain placed every form of
  the view (`viewFormsPlaced`); `ui.NotFound` in a view's page answers a
  navigation's frame 200 and a document load 404.
- The frame document's head region is written in two parts around the page
  region, and `viewHead.js` merges the layouts' elements with the view's head
  blocks as the server merges them.
- Islands (`b.island`), URL state (`$.query`, `$.queryFlag`), storage signals
  (`b.stored`) and snapshots (`b.snapshot`) in a view's render
  (`blockIsland.js`).

## Capabilities

### Modified Capabilities

- `forms`: forms and raw HTML in a render the browser makes, the form action
  of the browser, member `d`, member `o`.
- `page-views`: forms placed at navigation, `ui.NotFound`, the head region in
  two parts, islands, URL state and stored state in a view.

## Out of scope

The generator writing any of these (`b.formAttrs`, `b.formField`,
`b.errorFor`, `b.raw`, `b.headBlock`, `b.island`, `$.query`, `$.queryFlag`,
`b.stored`, `b.snapshot`): until it does, a page that holds one stops its view
with the stop it had.
