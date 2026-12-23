## MODIFIED Requirements

### Requirement: Explain lists the render keys
`templstack generate -explain` and `-explain=all` SHALL print, under the line
of each page, one line per render key its template writes, a `Query` or `QueryFlag`
call with a constant key declared by a statement or written where its signal
is used (capability `url-state`, requirement "Render keys"), in source
order, also under a page the server alone renders: `  render key "KEY"
(at FILE:L:C): USE (at FILE:L:C): a link, a GET form, a history move or a write that changes it renders the page
again`, the first place being the key's `Query` or
`QueryFlag` call, USE the use the browser does not follow that makes it a
render key as written, followed by what that use is, and for a key written as
a component's argument the parameter it lands in (`step in orderBody, a read in
a statement`; `given to kit.SearchBox, which the generator does not read
(...)`; `a read in a block that stops, which the server alone renders`; `page.Get(), a read in a
statement`; `q.Get(), an argument of the resource read search.Get`; `v.Get()
in Results, the seed of State shown, through v, a Derived of it`), and the
second place that use, with files from the working directory. Below the line of a key, except on a `csr=false` page, the
command SHALL print `  note: ...` with the way out where there is one, then a
`note:` per write of the key (capability `url-state`, requirement "The generator
notes the render keys of a package"). A page without a render key SHALL get no
line. In the section of a package's components, a
component that is no page SHALL carry the lines of the keys it declares under
its own line. `-explain=all -json` SHALL carry them as the member `renderKeys`
of the page's object, a list of objects with `key`, `file`, `line`, `col`,
`use`, `useFile`, `useLine` and `useCol`, `advice` where there is a way out,
`writes`, for a key that is written, a list of objects with `write`, `file`,
`line` and `col`, and `inLayout`, true where a layout reads the key so that its frame counts it; and
SHALL leave `renderKeys` out for a page without any.

#### Scenario: Keys under a page and a component
- **WHEN** `-explain` runs over a tree with a page `Home` that reads `page` in a statement and calls the component `Filter`, which reads its own key `tag` in a statement, a page `Search` whose key seeds the `State` of `Results` through a `Derived`, and a page `Dialog` with no render key
- **THEN** a line for `page` follows `/home`, a line for `q` with the use `v.Get() in Results, the seed of State shown, through v, a Derived of it` follows `/search`, none follows `/dialog`, and the line for `tag` follows `Filter` in the components section, as the pinned golden has (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys in the JSON
- **WHEN** `-explain=all -json` runs over the same tree
- **THEN** the objects of `/home` and `/search` carry `renderKeys` with the key, its place and the use and its place, the object of `/order` carries the write `step.Set` with its place, that of `/search` the `advice` of a seed and the write `Bind(q, Debounce(300 * time.Millisecond))`, and the object of `/dialog` has no such member (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys of an example
- **WHEN** `-explain=all` runs over the examples
- **THEN** the page `Home` of `examples/get_forms` lists `q` and `page` with the use `an argument of the resource read search.Get` at the call (`cmd/templstack` `TestExamplesExplainAll`, `testdata/examples_explainall.golden`)

#### Scenario: A key given to a component, under a page the server renders
- **WHEN** `-explain` and `-explain=all -json` run over a tree whose page `Order` gives `Query(ctx, "step", 1)` to `orderBody`, which reads it in a statement, and whose page `QueryBlock` declares `q` in a block that stops
- **THEN** `/order` and `/queryblock` carry the lines `render key "step" (at cmd/templstack/testdata/renderkeys/order.templ:16:13): step.Get() in orderBody, a read in a statement (at cmd/templstack/testdata/renderkeys/order.templ:21:10): ...` and `render key "q" (at internal/templgen/testdata/pageviews/queryblock.templ:11:11): a read in a block that stops, which the server alone renders (at internal/templgen/testdata/pageviews/queryblock.templ:10:5): ...`, and `renderKeys` in the JSON; the verdict of `/order` is `SSR+CSR`, the page's view declaring the call it writes (requirement "A page signal written where it is used"), and that of `/queryblock` is `SSR: declares Query inside a block, which renders again in the browser: declare it at page level (at queryblock.templ:11:6)` (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`, the lines of `/order`, its verdict and the footer `pages: 4; SSR+CSR: 4`; `TestExplain`, `testdata/explain.golden`; `TestExplainAll`, `testdata/explainall_json.golden`, the lines of `/queryblock`)
