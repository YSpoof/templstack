# Tasks

- [x] 1 An `ssr=false` page with no view, or one that navigates through the server, is an error (`internal/templgen` `TestErrors`, case `ssrfalse`)
- [x] 2 An `ssr=false` page that qualifies has a view and is listed as such (`cmd/templstack` `TestExplain`: `/browseronly`; `TestExamplesPageViews`: `examples/page_modes /tool`)
- [x] 3 A `csr=false` page has no view (`TestExplain`: `/plainpage`; `TestExplainAll`: its `csrFalse` stop)
- [x] 4 Each construct a `csr=false` page cannot run is an error at its line, once for a shared component; what works without the runtime is no error (`TestErrors`, case `nojs`)
- [x] 5 A page template that writes the document is an error (`TestErrors`, case `pagedocument`)
- [x] 6 `-explain` shows each page's mode and counts them (`TestExplain`, `TestExplainAll`, `TestExamplesPageViews`; `internal/routes` `TestDocument`: each page's mode)
- [x] 7 Documentation: `docs/pageviews.md` "SSR and CSR", `docs/reference.md`
