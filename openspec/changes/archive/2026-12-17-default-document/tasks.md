# Tasks

- [x] 1 `ui.Document`: what it writes, with and without a stylesheet; no title, no `lang` (`ui` `TestDocument`, `TestDocumentStyles`)
- [x] 2 The head region, the head digest and the frame digest under the default document (`ui` `TestDocument`: the second page with another title and content)
- [x] 3 Children that write a document fail the render with the message; anything else is written (`ui` `TestDocumentRefusesADocument`)
- [x] 4 The generated handler renders every route with no layout, a bare page and an error page in `Document(PageRegion(page))`; `Page.Region` is true, `TreeSpec.Views` lists every page (`internal/routes` `TestDocument`; goldens of `testdata/golden`)
- [x] 5 A real tree renders in the default document, a `csr=false` page without the runtime, a Go page that writes a document answers 500 with the error page (`internal/routes/handlertest` `TestDocument`)
- [x] 6 Documentation: `docs/layouts.md`, `docs/routing.md`
