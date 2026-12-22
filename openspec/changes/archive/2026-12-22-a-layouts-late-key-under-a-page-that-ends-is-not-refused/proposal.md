## Why

A branch of tests found that the check of `templstack generate` for a key a
layout and the page under it both declare left out a layout's key after its
children only for the layout directly around a page that ends the render
unconditionally. Under a root layout, an inner layout and such a page, the
inner layout's late key (which the server never reaches) was refused against
the root's. The same tests pin four edges of the check that no scenario
named, the order of the errors of one place, and three other behaviours
(the canonical path behind `http.StripPrefix`, a link in a shadow tree and
the browser's 413) that had a test and no scenario.

## What Changes

- `url-state` MODIFIED "A page and its layouts declare a key once between
  them": a key a layout declares after `{ children... }` is left out of the
  check of a chain whenever the page of the chain ends the render
  unconditionally, whichever layout around the page declares it; the errors of
  one place are sorted by their text. Scenarios: an inner layout's late key
  under a page that ends in `@ui.Redirect`; three layouts and a page that
  declare one key (the later two and the page are refused, each naming the
  first layout); a `csr=false` page is refused; a page written as a Go
  function and a key declared through a component of another package are not
  refused; three errors at one place come in one order.
- `url-state` MODIFIED "A return that may run, between declarations": the
  scenario of a page's key after a return that may run.
- `forms` MODIFIED "The application words a form's problems": the scenario of
  a server's 413 in place (`Failed()` `status 413`, the body neither read as
  errors nor shown).
- `routing` MODIFIED "The canonical path is exported": the scenario of the path
  behind `http.StripPrefix`.
- `client-navigation` MODIFIED "Prefetch": the scenario of visible links not
  being watched inside a shadow tree while a press, a hover and a touch fetch.

The text of `forms`, `routing` and `client-navigation` is unchanged, only a
scenario is added. `snapshots` restates the rule only by reference to URL
state ("as it does for URL state") and needs no change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `url-state`, `forms`, `routing`, `client-navigation`.

## Impact

`internal/templgen/keytree.go` (`layoutKeys`: `ends`, `k.late && i < ends`),
`internal/templgen/keytree_test.go` with `testdata/keyedge` and
`testdata/keyoneplace`, `browser/test/form.test.mjs`,
`ui/canonicalpath_test.go`, `browser/test/navigate.shadowLink.test.mjs`.
Specification only: no code is changed here.
