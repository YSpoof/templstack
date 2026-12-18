# Tasks

- [x] 1.1 A struct travels without its file and stored file fields at any depth: descriptor, encoding, decoding, a sent one refused, a sensitive field blank (`internal/render` `TestLeftOutFieldsDoNotTravel`)
- [x] 1.2 The outcome of a 422 carries the text values and the input without the left-out fields (`internal/render` `TestOutcomeMemberLeavesStoredOut`; `browser/testdata/signaltable.json` row `failed submission of a form with a stored file field: the input without it`)
- [x] 2.1 `f.Values` of such an input translates, and the reads, literal and `==` that stop (`internal/transpile` `TestLeftOutFields`)
- [x] 2.2 `f.Values` of such an input builds in a page's view, and the read of a left-out field stops with its stop (`internal/templgen` `TestLeftOutValues` and its golden)
- [x] 2.3 The server and the view give the text back alike after a refused submission (`internal/coherence/pages` `TestValuesBackBesideFiles`, `TestPagesCoherence`)
- [x] 2.4 A form with both a file field and a stored file field is still refused (`ui` `TestDirectOptionPanics`, case `fileField`)
- [x] 3.1 The pure helpers of `rx` in a `{{ }}` declare a plain value (`internal/templgen` `TestValueHelpers`)
- [x] 4.1 A component's signature change with its callers generates in one run (`cmd/templstack` `TestSignatureChangeGeneratesInOneRun`)
- [x] 4.2 Hand-written Go that the change breaks still fails (`cmd/templstack` `TestSignatureChangeBreaksHandWrittenGo`)
- [x] 5 `docs/`: `f.Values` beside file and stored file fields
