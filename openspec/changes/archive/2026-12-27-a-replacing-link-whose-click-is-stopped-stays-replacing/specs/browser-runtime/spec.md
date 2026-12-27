## MODIFIED Requirements

### Requirement: The runtime's bookkeeping is heard on the window

The runtime SHALL hear the events of its own bookkeeping on the document's window in the capture phase, or on the document itself where it has no window, so that a listener of the page on the document that stops such an event hides nothing from it. That bookkeeping is: following a press (requirement "A shard's answer waits for a held pointer"), making a waiting write (`Lazy`, `Debounce`) before a click on a link or a form's submission leaves the page, noting a press inside an element with a click `Outside` handler and the click that follows it, following a choice being made in a control and text being edited, and noting the visitor's acts. An event a script dispatches on the window itself SHALL NOT be heard by these listeners.

A click from inside an `a` or `area` with `href` SHALL make the writes that wait for a press. The submission of any form of the page outside a shadow tree SHALL make those and the focused field's waiting write before the submission leaves, also of a field the form does not hold, also when a script calls `requestSubmit()`, and also when the page then prevents the submission. A form inside a shadow tree, whose `submit` the window does not hear, SHALL make only the writes of its own bound fields at its submission. Either SHALL be made as the event is heard on the window, before a listener of the page on the document hears the click or the submit.

The page's handlers (`on.*`, `on.Document` and `on.Window` included) and the following of links and forms SHALL respect what the page stops, except that under the Navigation API a link whose click is stopped from propagating can still be followed in place (`client-navigation`, "Who cancels a GET form or a replacing link"). So SHALL `Bind`, which listens for `input` and `change` on the field itself: text whose `input` the page stops on the document SHALL NOT be written into the signal by that `input`.

A write made at a submission renders at once. Where it makes a block take the submitted form out of the page, the browser drops the submission, of a visitor and of a script alike.

Not covered: a capture listener that the page puts on the window before the runtime's, which the runtime adds as it first needs them, and that stops the event.

#### Scenario: A stopped click on a link
- **WHEN** a write waits for a press, a capture listener of the page on the document, there before the runtime's, stops every `click`, and a button and then a link are clicked
- **THEN** the button's click leaves the write waiting and the link's makes it, and the leave guard over the typed text is asked as the browser follows the link (`browser` `stoppedEvents.test.mjs`, "a stopped click on a link makes the write that waits for the press, before the link is followed"; `browser/e2e` `TestStoppedClickOnALinkMakesTheWaitingWriteInTheBrowser`)

#### Scenario: A stopped submit
- **WHEN** the page's listener on the document stops the `submit` of a form with a hidden field that follows the signal, while the text of a `Lazy` or `Debounce` field waits, the field focused or left by a press
- **THEN** the signal and the hidden field hold the typed text, and the server receives it, also when a script called `requestSubmit()` (`browser` `stoppedEvents.test.mjs`, "lazy: a stopped submit has the hidden field carry what is typed in the focused field, and what waits for a press", "debounce:300: ..."; `browser/e2e` `TestStoppedSubmitSendsTheTypedTextInTheBrowser`)

#### Scenario: A submission of a form the focused field is not in
- **WHEN** a focused `Debounce` field holds unwritten text and another form, with a hidden field that follows the signal, is submitted, the page preventing the submission
- **THEN** the signal and the hidden field hold the typed text (`browser` `stoppedEvents.test.mjs`, "a submit makes the waiting write of the focused field outside its form, also a script's and one the page prevents")

#### Scenario: A write at a submission that takes the form out of the page
- **WHEN** a block shows a form only while the signal is empty, a `Debounce` field, in the form or outside it, holds unwritten text, and the visitor presses the form's button or a script calls `requestSubmit()`
- **THEN** the form hears its `submit` when it is already out of the page, and nothing is sent (`browser/e2e` `TestSubmitWhoseWriteRemovesItsFormInTheBrowser`, the four cases)

#### Scenario: The write comes before the document's listeners
- **WHEN** a link is pressed while a `Lazy` field holds unwritten text, and a listener of the page on the document notes the click
- **THEN** the signal is written before the listener hears the click (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, cases `a link in place, api`, `a link in place, history`)

#### Scenario: A stopped pointerdown inside an element with an outside handler
- **WHEN** the page stops the `pointerdown`, and a drag begins inside an element with a click `Outside` handler and ends outside it
- **THEN** the drag's click does not run the handler, and the next press that starts outside does (`browser` `stoppedEvents.test.mjs`, "a drag begun inside with a stopped pointerdown and released outside is no click outside"; `browser/e2e` `TestStoppedPointerdownInsideIsNoClickOutsideInTheBrowser`)

#### Scenario: A drag whose pointerdown and click are both stopped
- **WHEN** the page stops the `pointerdown` inside an element with a click `Outside` handler and the click that follows it, and a click elsewhere then comes with no `pointerdown`, a script's or a key's
- **THEN** that click runs the handler (`browser` `stoppedEvents.test.mjs`, "a drag begun inside whose pointerdown and click are both stopped leaves the next click outside, a script's or a key's, one")

#### Scenario: A stopped change of a select
- **WHEN** the page stops the `change` of a select bound to a render key
- **THEN** the choice is finished and the page is rendered for it (`browser` `stoppedEvents.test.mjs`, "a stopped change of a select finishes the choice, and its move starts"; `browser/e2e` `TestStoppedChangeOfASelectMovesInTheBrowser`)

#### Scenario: A stopped input in editable content
- **WHEN** the page stops the `input` of editable content, and typed text then asks for a render of the part that holds it
- **THEN** the content counts as edited and the render does not drop it: the address changes and the page stays (`browser` `stoppedEvents.test.mjs`, "a stopped input in editable content counts as edited: a render does not drop it")

#### Scenario: A stopped end of a composition
- **WHEN** a render waits for an input method's composition and the page stops its `compositionend`
- **THEN** the render is made at once (`browser` `stoppedEvents.test.mjs`, "a stopped end of a composition has the render that waited for it made at once")

#### Scenario: A stopped act of the visitor's
- **WHEN** the renders for a written render key stopped, and the page stops the visitor's `keydown`
- **THEN** the act starts the count again, and a script's event does not (`browser` `stoppedEvents.test.mjs`, "the brake counts a stopped act of the visitor's")

#### Scenario: The order of the window's listeners
- **WHEN** the runtime follows presses and choices of controls
- **THEN** of the listeners on the window the press is noted first, and a control's choice before the move it makes (`browser` `stoppedEvents.test.mjs`, "the window's listeners run in order: the press, what holds a render, the brake, the choice, its move")

#### Scenario: A document without a window
- **WHEN** an event is dispatched on an element of a document without a window, and one on the window itself of a document that has one
- **THEN** the first is heard on the document, and the second is not heard (`browser` `stoppedEvents.test.mjs`, "watch listens on the window, not to what is dispatched on it, until its remover runs; on a document without one")
