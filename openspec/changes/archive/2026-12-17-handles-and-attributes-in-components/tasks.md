# Tasks

- [x] 1.1 A component's handles are hidden parameters, passed by name in the same package, in children and in an island's fallback (`internal/templgen` `TestFormHandles`; `internal/coherence/blocks` `TestBlocksCoherence` cases `FormHandles`; `internal/coherence/pages` `TestPagesCoherence` page `/formhandles`)
- [x] 1.2 A handle of another package by its registered name, `RegisterHandles` from the forms file (`TestFormHandles`: the golden and the type-check of the root's files)
- [x] 1.3 Forms read as handles (`internal/coherence/blocks` `TestFormHandleBlocksCoherence`, `HandleForms`; `TestPagesCoherence` page `/formhandles`)
- [x] 1.4 A resource read through a component makes the view navigate through the server, a guarded callee stays refused (`TestFormHandles`: verdicts of `Feed` and `public.Status`)
- [x] 1.5 A caller's variable that hides the handle's name stops the block (`TestFormHandles`: the warning of `Shadowed`)
- [x] 1.6 A form's fingerprint covers its handles (`TestFormPrintCoversHandles`)
- [x] 1.7 A `csr=false` page and the handles of its components (`TestNoRuntimeAllowed`, `TestNoRuntimeRefused`: `handles.templ`)
- [x] 2.1 Attributes passed to a component and spread by it: handlers, triggers, a ref's `Attr`, `Join`, `nil` (`TestBlocksCoherence` cases `AttrArgs`; `TestPagesCoherence` page `/attrargs`)
- [x] 2.2 The stops of attributes: a loop they were not made in, a component value, a Go function's result (`TestWarnings`, `testdata/golden/blockstops/stops.templ`)
- [x] 2.3 `Bind`, `BindGroup`, `BindField`, `Class`, `Style`, `Keep` and `ConfirmLeave` passed to a component are an error (`TestErrors`, `testdata/errors/forwarded`)
- [x] 2.4 A handler passed to a component marked `//templstack:server` stops at the call (`TestServerMarkedWithAttributes`)
- [x] 3.1 A component in a field of a struct stops with its rewrite (`TestWarnings`: `stops.templ:420`)
- [x] 4.1 Documentation: `docs/pageviews.md`, `docs/structure.md`
