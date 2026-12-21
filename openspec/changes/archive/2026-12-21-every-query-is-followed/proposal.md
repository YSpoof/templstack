# Proposal

## Why

Two branches were built without a change of their own.

- Render keys: only a `{{ x := Query(...) }}` statement outside blocks was
  registered. A `Query` or `QueryFlag` call with a constant key written as a
  component's argument, a helper's argument, a struct literal's field, with
  `.Get()` on it, assigned with `=`, or declared inside a block that stops was
  followed by nobody: no render-key wrap on the server, no mark in the page's
  table, no `-explain` line, no warning, so a page showed a stale read after a
  link changed the key.
- Query pairs: on a navigation or traversal to the same page, render-key pairs
  and pairs no `Query` declares were compared as raw text in order. The same
  state written in another order or with other escapes fetched the page again.

## What Changes

- `url-state` MODIFIED "Render keys": every `Query` or `QueryFlag` call with a
  constant key is judged wherever it is written, by its use, as a declared one
  is (an argument follows the callee's parameter, through any chain; a component
  the generator does not read, a struct field, a helper's argument, `.Get()` in
  an argument, `children`, a function literal a statement calls, and a block that
  stops make a render key; `=` is a declaration; a bare `Query` is no use; a
  cycle of components is resolved without keeping a partial answer); the view,
  the server and `-explain` mark the same keys.
- `url-state` MODIFIED "The generator warns of a Set of a render key" and "The
  generator warns of a field bound to a render key": also on a signal
  parameter, once for each render key given to it, through any chain.
- `page-views` MODIFIED "Explain lists the render keys": the keys a template
  writes, with the parameter a key lands in, also under a page the server alone
  renders.
- `url-state` MODIFIED "Links that change only URL state" (the other pairs
  compared by key), ADDED "Query pairs are compared by key": decoded pairs
  ordered by key, the values of one key in their order, `+` is `%20`, `?a` is
  `?a=` and differs from no pair, an undecodable pair is its text; a changed
  undeclared pair or render key still fetches; entries keep their text.

## Impact

`internal/templgen/renderkeys.go`, `renderkeyuses.go`, `renderkeyrewrite.go`,
`renderkeywarn.go`, `browser/urlState.js`, `docs/urlstate.md` ("Render keys").
Specification only: no code is changed here.
