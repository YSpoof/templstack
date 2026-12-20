## ADDED Requirements

### Requirement: Explain lists the render keys
`templstack generate -explain` and `-explain=all` SHALL print, under the line
of each page, one line per render key its template declares (capability
`url-state`, requirement "Render keys"), in source order: `  render key "KEY"
(at FILE:L:C): USE (at FILE:L:C): a link, a GET form or a history move that
changes it renders the page again`, the first place being the key's `Query` or
`QueryFlag` call, USE the use the browser does not follow that makes it a
render key as written, followed by what that use is (`page.Get(), a read in a
statement`; `q.Get(), an argument of the resource read search.Get`; `v.Get()
in Results, the seed of State shown, through v, a Derived of it`), and the
second place that use, with files from the working directory. A page without
a render key SHALL get no line. In the section of a package's components, a
component that is no page SHALL carry the lines of the keys it declares under
its own line. `-explain=all -json` SHALL carry them as the member `renderKeys`
of the page's object, a list of objects with `key`, `file`, `line`, `col`,
`use`, `useFile`, `useLine` and `useCol`, and SHALL leave the member out for a
page without any.

#### Scenario: Keys under a page and a component
- **WHEN** `-explain` runs over a tree with a page `Home` that reads `page` in a statement and calls the component `Filter`, which reads its own key `tag` in a statement, a page `Search` whose key seeds the `State` of `Results` through a `Derived`, and a page `Dialog` with no render key
- **THEN** a line for `page` follows `/home`, a line for `q` with the use `v.Get() in Results, the seed of State shown, through v, a Derived of it` follows `/search`, none follows `/dialog`, and the line for `tag` follows `Filter` in the components section, as the pinned golden has (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys in the JSON
- **WHEN** `-explain=all -json` runs over the same tree
- **THEN** the objects of `/home` and `/search` carry `renderKeys` with the key, its place and the use and its place, and the object of `/dialog` has no such member (`cmd/templstack` `TestExplainRenderKeys`, `testdata/explain_renderkeys.golden`)

#### Scenario: Keys of an example
- **WHEN** `-explain=all` runs over the examples
- **THEN** the page `Home` of `examples/get_forms` lists `q` and `page` with the use `an argument of the resource read search.Get` at the call (`cmd/templstack` `TestExamplesExplainAll`, `testdata/examples_explainall.golden`)
