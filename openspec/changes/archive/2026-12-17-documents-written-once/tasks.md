# Tasks

- [x] 1 A page or an error page that writes a doctype, `html`, `head` or `body`, itself or in an `if`, is an error, with the `bare` sentence for a `bare` page (`internal/templgen` `TestErrors`, `testdata/errors/pagedocument`)
- [x] 2 A component of the page's package that writes the document is an error at the call, with its place (`TestErrors`: `pagedocument` lines 33, 61)
- [x] 3 A component of another package that writes the document is an error at the call, with its place from the module's root; a component that writes none is no error (`TestPageDocumentOtherPackage`)
- [x] 4 An error page is checked as a page (`TestErrors`: `pagedocument`, `Failed`)
- [x] 5 `ui.Styles` and `ui.Scripts` in a page, or through a component, are an error at the call (`TestErrors`: `pagedocument` lines 45, 46)
- [x] 6 `ui.Styles` and `ui.Scripts` write once per render, the default document claims both (`ui` `TestScriptsOncePerRender`)
- [x] 7 `ui.Document` refuses children that start with `<head` or `<body` as with a doctype (`ui` `TestDocumentRefusesADocument`)
- [x] 8 `ui.Scripts` in a block stops with its own message (`TestWarnings`, `testdata/golden/blockstops/stops.templ`)
- [x] 9 A statement's stop is classed by the statement (`TestStatementStopClasses`)
- [x] 10 Documentation: `docs/layouts.md`, `docs/structure.md`, `docs/pageviews.md`
