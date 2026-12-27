## 1. A press is followed on the window

Node cases are in `browser/test` `press.test.mjs`.

- [x] 1.1 A page's capture listener on the document that stops the `click`, the `pointerup` or every type does not delay the held answer (Node "a finger's click has the held answer applied, whatever the page's own listener stops: ...")
- [x] 1.2 The same in Chrome, a touch tap whose click the page stops (`browser/e2e` `TestTouchTapWhoseClickThePageStopsInTheBrowser`)
- [x] 1.3 What a script dispatches on the window itself is no press and ends none (Node "what a script dispatches on the window itself is no press and ends none")
- [x] 1.4 A document without a window is listened to itself (Node "the presses of a document without a window are followed on the document")
- [x] 1.5 The window is listened to once, and a press adds no listener (Node "a document's window is listened to once, and a press adds no listener")

## 2. Docs

- [x] 2.1 `docs/runtimeevents.md`, "What is not covered": no test, read against the code
