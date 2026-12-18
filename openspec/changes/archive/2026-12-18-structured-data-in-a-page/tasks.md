# Tasks

- [x] 1.1 The development check does not report a data block and reports every executable script, also beside a data block (`browser/test/formRender.test.mjs`: `an executable script element is one whose type is no data block's, as the HTML parser decides`, and the one case in `templ.Raw goes in unescaped; a script element is reported once in development`)
- [x] 2.1 `ui.Head` refuses a data block at render with its own message, any other script as before (`ui` `TestPageHeadRefused`, `TestPageHeadDigestTwin`)
- [x] 2.2 `ui.Head` stops the page's view at generation with the same message, an executable script with its own stop (`internal/templgen` `TestHeadDigestAgrees`, pages `HeadDataBlock`, `HeadDataBlockSpaced`, `HeadScript`)
- [x] 3.1 A whole element returned by a resource and written with `templ.Raw` renders with the server's bytes for hostile data (`internal/coherence/pages` `TestStructuredDataBytes`)
- [x] 3.2 The view's render of the page equals the server's (`internal/coherence/pages` `TestPagesCoherence`, the page `/structureddata`)
- [x] 4 `docs/migrationrecipes.md` 3.21, `docs/reference.md`, `docs/templates.md`
