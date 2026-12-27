## 1. The runtime's bookkeeping is heard on the window

Node cases are in `browser/test` `stoppedEvents.test.mjs`, Chrome's in
`browser/e2e` `stoppedEvents_e2e_test.go`.

- [x] 1.1 A stopped click on a link makes the write that waits for a press (Node "a stopped click on a link makes the write that waits for the press, before the link is followed"; Chrome `TestStoppedClickOnALinkMakesTheWaitingWriteInTheBrowser`)
- [x] 1.2 A stopped submit carries the focused field's text and what waits for a press (Node "lazy: a stopped submit has the hidden field carry what is typed in the focused field, and what waits for a press", "debounce:300: ..."; Chrome `TestStoppedSubmitSendsTheTypedTextInTheBrowser`)
- [x] 1.3 The write on a link's click comes before the document hears the click (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, cases `a link in place, api`, `a link in place, history`)
- [x] 1.4 A stopped `pointerdown` inside is no click outside (Node "a drag begun inside with a stopped pointerdown and released outside is no click outside"; Chrome `TestStoppedPointerdownInsideIsNoClickOutsideInTheBrowser`)
- [x] 1.5 A stopped `change` of a select finishes the choice (Node "a stopped change of a select finishes the choice, and its move starts"; Chrome `TestStoppedChangeOfASelectMovesInTheBrowser`)
- [x] 1.6 A stopped `input` in editable content counts as edited (Node "a stopped input in editable content counts as edited: a render does not drop it")
- [x] 1.7 A stopped end of a composition is heard (Node "a stopped end of a composition has the render that waited for it made at once")
- [x] 1.8 The brake counts a stopped act (Node "the brake counts a stopped act of the visitor's")
- [x] 1.9 A choice is noted before its move (Node "the window's listeners run in order: the press, what holds a render, the brake, the choice, its move")
- [x] 1.10 A script's event on the window is not heard, and a document without a window is listened to itself (Node "watch listens on the window, not to what is dispatched on it, until its remover runs; on a document without one")
- [x] 1.11 A submit makes the write of a focused field outside its form, also one the page prevents (Node "a submit makes the waiting write of the focused field outside its form, also a script's and one the page prevents")
- [x] 1.12 A drag whose `pointerdown` and click are stopped leaves the next click outside one (Node "a drag begun inside whose pointerdown and click are both stopped leaves the next click outside, a script's or a key's, one")
- [x] 1.13 A write that takes the submitted form out of the page drops the submission (Chrome `TestSubmitWhoseWriteRemovesItsFormInTheBrowser`)

## 2. Docs

- [x] 2.1 `docs/runtimeevents.md`, `docs/handleroptions.md`: no test, read against the code
