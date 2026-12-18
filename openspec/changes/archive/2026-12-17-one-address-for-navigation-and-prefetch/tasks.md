# Tasks

- [x] 1.1 A link without the slash in a slash tree is fetched at the slash address, the click takes that answer: `browser/test/navigate.viewSlashPrefetch.test.mjs` ("a link without the slash marked hover is fetched once on hover, at the address with the slash ...")
- [x] 1.2 A link at its own address is fetched as before: same file ("a link with the slash marked hover is fetched once on hover ...")
- [x] 1.3 A route without a view: same file ("a link without the slash whose route has no view ...")
- [x] 1.4 Outside a slash tree: same file ("outside a slash tree a link with the slash is fetched on hover without it ...")
- [x] 1.5 A redirect the server answers a prefetch with is followed by the click: same file ("a redirect the server answers a prefetch with is followed by the click, as before")
- [x] 1.6 A file-like page of a slash tree is fetched as written: same file ("a press on a file-like page's link fetches it ahead ...")
- [x] 2.1 `HasView` and `RendersInBrowser` answer for the client's tree, two trees with one pattern: `ui/uitest` `TestTwoTreesOnePattern`; `ui` `TestViewTrees`
- [x] 2.2 A pattern the client's tree does not have fails the test: `ui/uitest` `TestHasView`; the slash tree's fixture: `TestSlashTreeDefaultMode`
- [x] 3.1 `docs/navigation.md`, `docs/testing.md`, `docs/reference.md`; `openspec validate one-address-for-navigation-and-prefetch`
