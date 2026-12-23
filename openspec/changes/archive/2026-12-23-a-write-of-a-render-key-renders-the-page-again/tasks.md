## 1. The render after a write

- [x] 1.1 A write renders the page again, a followed key renders nothing, back over a followed key fetches nothing (`browser/test/urlState.renderWrite.test.mjs`, `urlState.renderWriteLeave.test.mjs`, `urlState.renderWriteView.test.mjs`; `navigate.renderKeys.test.mjs`)
- [x] 1.2 Typed text: rendered behind its field, held where something would be lost, looked at again (`urlState.renderWriteHeld.test.mjs`, `urlState.renderWriteLive.test.mjs`, `urlState.renderWriteLeave.test.mjs`; `internal/browsercases` `TestFileHoldsTheRenderBack`, `TestDateTypedAcrossARender`)
- [x] 1.3 A move: the page keeps its values until the next is shown (`urlState.renderWriteLeave.test.mjs`, `urlState.renderWriteScript.test.mjs`, `urlState.renderWriteTried.test.mjs`; `TestFragmentLinkDuringAMove`)
- [x] 1.4 The visitor's move and a script's (`urlState.renderWriteLeave.test.mjs`, `urlState.renderWriteScript.test.mjs`; `TestNextRecordWithADraft`, `TestTimerBesideADraft`, `TestGoToTheTextTyped`)
- [x] 1.5 Pickers and number boxes move when the choice is made (`urlState.renderWriteChoice.test.mjs`, `urlState.renderWriteLeave.test.mjs`; `TestSelectBesideADraft`, `TestNumberOfARecordTyped`, `TestSaveAfterANumberTyped`, `TestDateOfARecordTyped`, `TestDateNotWhole`)
- [x] 1.6 What the render keeps, snapshots included (`urlState.renderWriteHeld.test.mjs`, `urlState.renderWriteSnapshot.test.mjs`, `urlState.renderWriteTried.test.mjs`; `TestSearchBoxWithAHandler`, `TestSnapshotOfEachRecord`, `TestNumberTypedAcrossARender`; `examples/page_modes` `TestCaretOfAReplacedNumberField`)
- [x] 1.7 The render waits for work under way (`urlState.renderWriteHeld.test.mjs`; `TestCallDuringARender`)
- [x] 1.8 Only the written address shows; redirects (`urlState.renderWrite.test.mjs`; `TestSupersededRenderIsNeverShown`, `TestSelectWritesARenderKey`)
- [x] 1.9 No answer, an answer not shown, a hung render (`urlState.renderWrite.test.mjs`, `urlState.renderWriteLeave.test.mjs`, `urlState.renderWriteHeld.test.mjs`; `examples/page_modes` `TestFailedRenderLoadsTheAddress`)
- [x] 1.10 A page that writes its key again and again is stopped (`urlState.renderWrite.test.mjs`, `urlState.renderWriteLeave.test.mjs`; `TestRenderLoopStops`)
- [x] 1.11 The server's and the view's page agree (`examples/page_modes` `TestDifferPageModes`, `TestTypingRendersTheReportAgain`; `internal/browsercases` `TestDifferBrowserCases`)

## 2. The generator

- [x] 2.1 No warning for a write (`internal/templgen` `TestRenderKeys`, `TestRenderKeyParamWrites`, `TestSharedKeyLayoutWrites`)
- [x] 2.2 The writes of each key and their kinds (`TestRenderKeyParamWrites`, `TestRenderKeyFieldWrites`, `TestPageWritesLayoutKey`, `TestSharedKeyLayoutWrites`)
- [x] 2.3 The notes, the advice and the JSON (`cmd/templstack` `TestRenderKeyWriteNotes`, `TestExplainRenderKeys`; `internal/templgen` `TestRenderKeyAdvice`)
- [x] 2.4 The package's note names writes (`cmd/templstack` `TestRenderKeysNote`, `TestDevRenderKeysNoteOnChange`)
