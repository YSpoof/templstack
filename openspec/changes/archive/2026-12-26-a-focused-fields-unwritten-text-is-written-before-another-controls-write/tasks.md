## 1. The focused field's text goes before another control's write

- [x] 1.1 A control's write of the signal writes the focused field's unwritten text first (Node `runtime.pressWrite.test.mjs`, "lazy: a slider moved while the field of its signal keeps the focus has the last word", "lazy: a slider as delayed ...", "lazy: a slider with a handler ...", "lazy: a control that gives the signal the value it has takes the focused field's text back", and the same of "debounce:300: ...")
- [x] 1.2 A field of another signal or row is left, and so is the focused text by a write that waited for a press (Node "lazy: the focused field's text waits on when a control of another signal, or row, writes", "debounce:300: ...", "a write that waited for a press leaves the newer text of the focused field")
- [x] 1.3 A finger's tap on a slider after a typed number (`browser/e2e` `TestSliderUnderAFingerAfterATypedNumberInTheBrowser`)
- [x] 1.4 The same field of a row or a struct (Node "lazy: a slider of the same field of a row, or of a struct, has the last word over the focused field's text", "debounce:300: ...")
- [x] 1.5 A form reset with a control of the signal (Node "a form reset with a control of the signal gives the focused field outside it the default")

## 2. A field left has its write due

- [x] 2.1 A text typed and undone is written as its field is left (Node "debounce:300: a text typed and undone is written as its field is left, not over what is typed next", "lazy: a text typed and undone is not written over a later one by its form's submission"; `browser/e2e` `TestTextUndoneBeforeAnotherFieldOfItsSignalInTheBrowser`)
- [x] 2.2 A window that loses the focus leaves the write waiting (Node "a window that loses the focus leaves the write of its focused field waiting")
- [x] 2.3 A field left by a press waits for it, also with its text undone (Node "a text typed and undone whose field a press leaves waits for the press, as a changed one does")

## 3. Docs

- [x] 3.1 `docs/handleroptions.md`: no test, read against the code
