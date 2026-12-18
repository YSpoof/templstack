# Tasks

- [x] 1 A generic helper reads `Progress`, `Sent`, `Total` and `Pending`, and calls `Cancel` in a handler, in the page's package and in another, with forms of two types (`internal/templgen` `TestGenericUploads`, pages `Home` and `Kit`)
- [x] 2 A generic helper calls `Reset` in a handler (`TestGenericUploads`, page `Reset`)
- [x] 3 `At` stops with the message that lists what a generic component may do; `Values` stops with the same message (`TestGenericUploads`, page `At`; `TestGenericForms`, component `Values`)
- [x] 4 The block of the widgets renders alike on the server and in the browser, at each address of the form cases (`internal/coherence/blocks` `TestGenericUploadsCoherence`)
- [x] 5 The page of the widgets renders alike on first render and after a refused submission of each form (`internal/coherence/pages` `TestPagesCoherence`, page `/genericuploads` and its two submissions)
- [x] 6 The widget's progress and bytes follow the direct upload of its own form, and `Cancel` stops that form's upload, not another's (`browser/test/form.genericupload.test.mjs`)
- [x] 7 `docs/formfields.md`, `docs/directuploads.md`
