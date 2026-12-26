## 1. A render's move of the focused field makes no write

Node tests are in `browser/test/runtime.movedField.test.mjs`, without
`moveBefore`; the Chrome cases in `browser/e2e/pressWriteMoved_e2e_test.go`.

- [x] 1.1 A row moved with its field makes no write, and the field left does (Node "lazy: a row moved with its field makes no write; the field left does", "debounce:20000: ..."; `TestDelayedWriteOfAMovedFieldInTheBrowser`, cases `lazy without moveBefore`, `debounce without moveBefore`)
- [x] 1.2 With `moveBefore` the field is told no event by the move (`TestDelayedWriteOfAMovedFieldInTheBrowser`, cases `lazy with moveBefore`, `debounce with moveBefore`)
- [x] 1.3 A moved field that does not get the focus back is written (Node "lazy: a moved field that does not get the focus back is written", "debounce:20000: ...")

- [x] 1.4 A handler around the rows that hears the move reads the text typed (Node "lazy: a handler around the rows that hears the move's change reads the text typed", "lazy: ... focusout ...", and the same two of "debounce:20000: ..."; `TestHandlerOfAMovedFieldsEventInTheBrowser`, `rowsChange`, `rowsFocusout`)
- [x] 1.5 Enter with nothing more typed after a move (`TestEnterInAMovedFieldInTheBrowser`, cases `without moveBefore`, `with moveBefore`)

## 2. Docs

- [x] 2.1 `docs/handleroptions.md`: no test, read against the code
