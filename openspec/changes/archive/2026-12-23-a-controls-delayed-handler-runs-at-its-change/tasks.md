## 1. A control's delayed handler

- [x] 1.1 A debounced or throttled handler of a number box runs at its change and moves once (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a number box left before its debounced handler ran moves once, at its change, with the last number; what is typed next stays`, `history: a number box left before its throttled handler ran moves once, at its change, with the last number; what is typed next stays`, and `api: ...`)
- [x] 1.2 A date's debounced handler runs once, as the date is left (`browser/test/urlState.renderWriteChoice.test.mjs`: `history: a date typed with keys runs its debounced handler once, as it is left`, and `api: ...`)

## 2. Built behaviour pinned by tests

- [x] 2.1 Clipboard events (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a copy without an act of the visitor's is a script's`, `history: a copy after one, or while the handler of one runs, is the visitor's`, and `api: ...`)
- [x] 2.2 A focus, a blur and a scroll are a script's (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a focus is a script's, also after an act of the visitor's`, `history: a blur is a script's, also after an act of the visitor's`, `history: a scroll is a script's, also after an act of the visitor's`, and `api: ...`)
- [x] 2.3 A write a navigation or a page replacement drops (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a write made while a navigation is under way makes no move and says so once`, `history: a write made right before the next page is shown makes no move and says so once`, and `api: ...`)
- [x] 2.4 A link of a followed key ends a move (`browser/test/urlState.renderWriteScript.test.mjs`: `history: a link that changes a followed key alone ends the move under way`, and `api: ...`)
- [x] 2.5 The fields of a date or a time and a number box's arrows (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a month typed with keys moves once, when the focus leaves it within the page`, `history: a week typed with keys moves once, with Enter`, `history: a time picked from the popup moves at once`, `history: each step of a number box's arrows is one move`, and `api: ...`)
- [x] 2.6 A checkbox and a radio button bound (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a checkbox bound to a render key moves once, at its change`, `history: declined, a radio button bound to a render key shows the page's choice again`, and `api: ...`)
- [x] 2.7 Editable content is typed text (`browser/test/urlState.renderWriteControls.test.mjs`: `history: what the input handler of editable content sets is typed text: held beside a draft, never asked`, and `api: ...`)
- [x] 2.8 A focused Lazy field writes before the swap (`browser/test/urlState.renderWriteControls.test.mjs`: `history: a focused Lazy field makes its write before another key's render takes it away`, and `api: ...`)
- [x] 2.9 What holds no render back, and a State after a held render (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: an element kept with Keep keeps what was entered and holds nothing back`, `history: a field of a stored value keeps what was entered and holds nothing back`, `history: a field of the layout's State keeps what was entered and holds nothing back`, `history: after a render held back a link to /a?page=2 keeps a State of the text`, `history: after a render held back a link to /a?page=2&q=a starts a State of the text again`, and `api: ...`)
- [x] 2.10 Dialogs, popovers and the scroll are kept (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: an open dialog, a shown popover and the scroll are kept over the render of typed text`, `history: an open dialog, a shown popover and the scroll are kept over the render of a move`, and `api: ...`)
- [x] 2.11 A held pointer and a submission are waited for (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a pointer never let go is waited for ten seconds`, `history: a render waits for a form's submission, then asks for the page`, `history: a form submitted while the page is asked for is not aborted: the answer is shown after it`, and `api: ...`)
- [x] 2.12 A view that fails leaves the render to the server (`browser/test/urlState.renderWriteView.test.mjs`: `a view that fails leaves a write's render to the server`)

## 3. Docs

- [x] 3.1 `docs/urlstate.md` ("Writing a render key"): no test, read against the code
