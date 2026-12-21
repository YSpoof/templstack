# Tasks

## 1. Every Query is followed wherever it is written

- [x] 1.1 A key written as a component's argument is judged by the callee's parameter, through any chain; given to a component of another package, a method template or a Go function, it is a render key naming it (`internal/templgen` `TestRenderKeyShapes`, the rows `inlineMarkup`, `inlineStatement`, `otherPackage`, `methodTemplate`, `goFunction`, `chain`, `twoCallSites`)
- [x] 1.2 A key in a struct literal's field, a helper's argument, `.Get()` in a component's argument, `children` or a function literal a statement calls is a render key (`internal/templgen` `TestRenderKeyShapes`, the rows `structField`, `helperArgument`, `getInArgument`, `children`, `funcLiteral`)
- [x] 1.3 A key declared or read inside a block that stops is a render key; `q = Query(...)` is traced as a declaration; a bare `{{ Query(...) }}` is no use (`internal/templgen` `TestRenderKeyShapes`, the rows `blockStops`, `blockRead`, `assigned`, `assignedRead`, `bare`; `cmd/templstack` `TestExplain`, `testdata/explain.golden` `/queryblock`)
- [x] 1.4 A cycle of components that pass a parameter around is resolved with no unfinished answer kept (`internal/templgen` `TestRenderKeyShapes`, the rows `cycleFirst`, `cycleThroughB`)
- [x] 1.5 The server's `RenderKey`, the page's table, the call site and the use are those of a declared key for the keys of `inline.templ`, a presence flag included (`internal/templgen` `TestRenderKeyInline`)
- [x] 1.6 The keys the server marks, the keys the view passes `true` for and the keys `-explain` lists are the same in every tree and fixture (`cmd/templstack` `TestRenderKeysAsListed`)
- [x] 1.7 `-explain` and `-json` `renderKeys` list the keys with the parameter they land in, also under a page the server alone renders (`cmd/templstack` `TestExplainRenderKeys`, `TestExplain`, `TestExplainAll`; the goldens `explain_renderkeys.golden`, `explain.golden`, `explainall_json.golden`)
- [x] 1.8 A `Set` of a signal parameter warns for the render key given to it (`internal/templgen` `TestRenderKeyInline`, `testdata/renderkeys/renderkeys.golden`, line `inline.templ:39:30`)

## 2. Query pairs are compared by key

- [x] 2.1 Another order between keys, `+` and `%20`, `%2f` and `%2F`, `?u` and `?u=` are the same state; the values of one key in another order, `?u=` and no pair, and a page without URL state are not (`browser/test/urlState.test.mjs`: `navigations that change only URL state follow the shared table`, over `browser/testdata/urlstate.json`)
- [x] 2.2 A link, back and forward between the same pairs in another order fetch nothing, under both drivers; each entry keeps its own address (`browser/test/navigate.pairOrder.test.mjs`: the two titles beginning `history: a link and back and forward ...`, `history: back to the same pairs ...`, and the `api:` ones)
- [x] 2.3 A render key or an undeclared pair that changed in another order is fetched (`browser/test/navigate.pairOrder.test.mjs`: `history: a render key that changed in another order is fetched`, `history: a pair no key declares that changed is fetched`, and the `api:` ones)

## 3. Docs

- [x] 3.1 `docs/urlstate.md`, "Render keys" (the first three paragraphs), says the same: no test, read against the code
