# Tasks

- [x] 1.1 A view's handles are read at first use: a handle whose declaration reads a variable another init assigns is read after it (`ui` `TestViewHandlesReadAtFirstUse`)
- [x] 1.2 The payload of the handles and the forms among them, each form as its capture, once, sorted (`ui` `TestViewHandlesForms`)
- [x] 2.1 `ui.Assets()` panics at start-up for a handle never created, naming the view and the handle (`ui` `TestViewHandleNeverCreated`)
- [x] 2.2 A handle the wire cannot write makes the check panic, naming the view and `handle 1` (`TestViewHandleNeverCreated`)
- [x] 2.3 A procedure, a stream, a shard, a resource and a form never created each fail the check, named or by position; created ones pass (`ui` `TestViewHandleOfEachKindNeverCreated`)
- [x] 2.4 A shard never created fails at start-up, in `ui.Assets()` (`ui` `TestViewShardNeverCreatedAtStartUp`)
- [x] 3.1 The generated registration: names and a function, `nil, nil` for none; `RegisterHandles` records `&name` (`internal/templgen` `TestPageViewsChangeOnlyTheirLines`, `TestFormHandles`)
- [x] 3.2 A late capture, in the coherence page `/latecapture` (`internal/coherence/pages` `TestPagesCoherence`)
- [x] 3.3 The refresh example, differential test over its page (`examples/refresh` `TestDifferRefresh`)
- [x] 4.1 The coherence suite's identity rule, the pages `/argstate` and the block case `ArgState` (`internal/coherence/pages` `TestSameIDs`, `TestPagesCoherence`; `internal/coherence/blocks` `TestBlocksCoherence`)
