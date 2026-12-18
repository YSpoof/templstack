# Tasks

- [x] 1.1 A block's forms at four addresses: `internal/coherence/blocks` `TestFormBlocksCoherence` (case `Forms`)
- [x] 1.2 A page's forms, normal and after a failed submission, an instance, `ui.Again`: `internal/coherence/pages` `TestPagesCoherence` (`/forms`, its three `POST` paths)
- [x] 1.3 The form's descriptor noted for a block: `rx/ref` `TestUseForm`
- [x] 1.4 A navigation to `/join` renders the form in the browser, the action of the destination, the module loaded once and only there, errors in place, the flash (build tag `e2e`): `examples/forms` `TestJoinRenderedByTheBrowser`; `TestDifferForms`; `examples/toasts` `TestDifferToasts`
- [x] 1.5 A field marker's capture differs by design in the differential comparison: `internal/differ` `TestDifferCompare` (cases `field capture`, `field path`)
- [x] 2.1 Each stop of a form's spreads, in a block: `internal/templgen` `TestWarnings` (`forms.templ`); in a page's verdict: `cmd/templstack` `TestExplain` (`/profilestop`)
- [x] 3.1 `ui.NotFound` in a view and in a block: `internal/coherence/pages` `TestPagesCoherence` (`/notfound`, `404 /notfound`); `internal/coherence/blocks` `TestBlocksCoherence` (case `NotFound`); `cmd/templstack` `TestExplain` (`/notfound`, `/notfoundstop`); `examples/statuses` `TestDifferStatuses` (`/notfound`, `/thing/nope`)
- [x] 4.1 `templ.Raw` in a view and in a block: `TestPagesCoherence` (`/raw`); `TestBlocksCoherence` (case `Raw`); the stops: `TestWarnings` (`raw.templ`), `TestExplain` (`/rawstop`)
- [x] 5.1 The ctx rule, a function given ctx, a value of ctx, a function of ui, a callee's body: `TestExplain` (`/ctxuse`, `/ctxvalue`, `/cookieuse`, `/request`), `TestExplainAll`, `internal/templgen` `TestWarnings` (`list.templ`)
- [x] 5.2 `ui.Fail`, a package variable, a page in Go name what to write instead: `TestWarnings` (`stops.templ:305`), `TestExplain` (`/fail`, `/pkgvar`, `/gofunc`)
- [x] 6.1 A component marked `//templstack:server`: `internal/templgen` `TestServerMarkedComponent`; `TestWarnings` (`marked.templ`); `TestExplainAll`, `TestExamplesExplainAll`
- [x] 7.1 `docs`: none changed by this unit; `openspec validate forms-notfound-raw-in-views`
