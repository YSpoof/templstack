## Why

The runtime noted its own bookkeeping through listeners on the document. A
page's capture listener on the document, added first, that stopped an event
hid it from the runtime: a click on a link or a submission left the page with
a waiting write unmade, a press inside an element with an `Outside` handler
counted as a click outside it, and a choice, an edit or an act of the
visitor's went unnoticed.

## What Changes

- The runtime hears the events of its bookkeeping on the document's window in
  the capture phase; on the document itself where it has no window.
- A click on a link makes the writes that wait for a press, and a form's
  submission those and the focused field's, before a listener of the page on
  the document hears the event; a submission of any form of the page makes the
  focused field's write, also one the page then prevents. A form in a shadow
  tree writes only its own bound fields.
- Limit: where that write takes the submitted form out of the page, the
  browser drops the submission.
- The page's handlers, `Bind`'s listeners and the following of links and forms
  respect what the page stops.
- Not covered: a capture listener on the window added before the runtime's,
  which stops the event.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `browser-runtime`: ADDED "The runtime's bookkeeping is heard on the window".

## Impact

`browser/dom.js`, `handlers.js`, `model.js`, `press.js`, `picker.js`,
`navigateMove.js`, `renderHold.js`, `refreshBrake.js`,
`docs/runtimeevents.md`, `docs/handleroptions.md`.
