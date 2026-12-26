## 1. A delayed write waits for the press

- [x] 1.1 The write of a `change` or an ended delay waits for a press elsewhere, a second at most; typing on starts anew (Node `runtime.pressWrite.test.mjs`, "lazy: a change during a press on another element waits for its end", "a press never let go holds a write for a second", "a second press begun meanwhile holds the write on, within the same second", "a debounce that ends during a press waits for the press, and typing on begins it anew", "a lazy field typed in again waits for its next change", "two fields a press left are written at its end", "a write of a field that is gone, or bound no more, is made at once")
- [x] 1.2 The click is kept over a block that moves or removes the control (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, `TestTapKeepsItsClickOverADelayedWriteInTheBrowser`, `TestDelayedWriteWithoutAClickInTheBrowser`)
- [x] 1.3 Every handler of the event runs once (Node "the first handler that runs makes the write, and reads it", "each handler of the click runs once, also when the write takes the button away between two"; `browser/e2e` cases `twoMoved`, `twoGone`, `inner`, `outsideGone`)
- [x] 1.4 A radio button keeps its choice (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, cases `radio`, `outsideRadio`)
- [x] 1.5 The page and its effects follow before the handler's code (Node "what follows from the text is there before the handler's code: an effect's signal", "flushNow within an update leaves it to go on"; `browser/e2e` `TestHandlerFindsWhatFollowsFromADelayedWriteInTheBrowser`)
- [x] 1.6 A box or radio button keeps its choice, a click put back its signal (`browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`)
- [x] 1.7 Two fields of one signal, a form reset, a press inside a shadow tree (Node "of two fields of one signal the one left last has its text land", "a form reset while the write waits leaves the default in the field and its signal", "a press inside an open shadow tree, whose host is the target, is one on another element"; `browser/e2e` `TestResetOverADelayedWriteInTheBrowser`)
- [x] 1.8 A `Set` during the wait is replaced by the typed text (Node "a Set of the signal while the write waits, by a timer or after an await, is replaced by the text")
- [x] 1.9 The control touched last wins; a choice no handler writes stays; a field bound anew writes once (Node "a slider of the signal, itself delayed, whose change comes before the press's end has the last word", "a box bound to another of a struct's fields makes the waiting write first", "a box bound to another of a row's fields makes the waiting write first", "a render that binds the field anew during the press takes the write over: it lands once"; `browser/e2e` `TestSliderAfterATypedNumberInTheBrowser`, `TestUnsavedChoiceOverADelayedWriteInTheBrowser`)
- [x] 1.10 The choice clicked holds only for the render before the handlers; a radio without a name is its own group (Node "a click on a radio button leaves its group as it is, and one without a name follows its signal"; `browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`, cases `refusedBox`, `refusedRadios`)

## 2. What makes the write earlier

- [x] 2.1 Another control of the signal (Node "another control of the signal writes after the write that waits, and a click put back leaves it"; `browser/e2e` `TestDelayedWriteBeforeAnotherOfItsSignalInTheBrowser`)
- [x] 2.2 A link, a form's submit and `pagehide` (Node "the end of the document, a link's click and a form's submission make the write"; `browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`)
- [x] 2.3 A navigation in place, back, a refresh, a snapshot and a render of another key (Node `navigate.waitingWritePress.test.mjs`, `navigate.refresh.test.mjs`, "a Lazy write that waits for a press is made before the fetch", `snapshot.test.mjs`, "the waiting write of the focused field, or of one a press left, is made before the store", `urlState.renderWriteControls.test.mjs`, "a Lazy field a press left makes its write before another key's render takes it away")

## 3. Shard answers

- [x] 3.1 The press cases of a shard's answer feed it through a field without a delay (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`)

## 4. Docs

- [x] 4.1 `docs/handleroptions.md`, `docs/bindings.md`, `docs/runtimeevents.md`: no test, read against the code
