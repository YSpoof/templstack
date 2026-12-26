## MODIFIED Requirements

### Requirement: Debounced and lazy fields
`{ Bind(q, Debounce(d))... }` SHALL write what the visitor types to `q` once
the visitor has stopped typing for `d`, or earlier when the field reports a
`change` or is left, and `{ Bind(q, Lazy)... }` when the field is left, also
where the browser reports no `change` because the text is again what it was at
focus, or when it reports one while it keeps the focus (Enter). Meanwhile the
field SHALL show what is typed, and a change of `q` made elsewhere SHALL
still be shown in the field.

The write of a `change`, of a `Debounce` whose delay ends, or one made due by
the field's loss of focus, SHALL wait while
a primary press is held on another element than the field (a press:
capability `browser-runtime`, "A shard's answer waits for a held pointer").
The first handler that runs SHALL make the waiting write, and the bindings,
blocks and effects that follow from it SHALL be up to date before that
handler's code runs, but for a handler run from inside an update of the page,
which goes on. A click on a link, a form's submit and `pagehide` SHALL do the
same in the capture phase. With none of these the press's end SHALL make the
write, and it SHALL be made at most 1 second after it was due. Every handler
the event had SHALL run once; one whose element that render removed SHALL run
with the detached element.
Another control's write of the same signal, a navigation, a refresh and a
snapshot SHALL make it earlier. When another control bound to the same signal
(the same field of a row or a struct, where the binding names one) writes, the
unwritten text of a `Lazy` or `Debounce` field that still has the focus SHALL
be written first, so that the control touched last holds the signal and the
field then shows it; a field of another signal, or of another row or field,
SHALL NOT be written. A write that waited for a press, made then, is no such
write: it SHALL leave the focused field's text, which is newer. A `Set` by
code is not a control's write and SHALL NOT of itself write that text (a
handler finds it written already, as any waiting write of a focused field).
A reset of a form that holds a control of the signal counts as that control's
write: a focused field outside the form SHALL be written first and then show
the reset value.
A field that an update removes, or binds
elsewhere, SHALL make its write without waiting for the press. Typing on in
the field SHALL start the wait anew: a `Debounce` waits for its delay again, a
`Lazy` field for its next `change` or for losing the focus.

A `Lazy` or `Debounce` field that loses the focus while it still holds
unwritten text SHALL have its write made due at that moment, in its order
among the waiting writes, also where the browser fires no `change` (the text
typed and undone), but for a render's move of the field (below). A window that
loses the focus leaves the field focused and SHALL NOT make its write due.

A render that moves the focused field is not the visitor leaving it. While a
render moves the focused field of a `Lazy` or `Debounce` binding, also in a
browser without `moveBefore`, the runtime SHALL NOT make the field's waiting
write because of the `change` or `blur` the move causes, unless a handler hears
an event of the move; the field SHALL keep its focus, selection and text, and
the write SHALL wait for the next `change`, the field being left or the end of
its delay. Where the field stays bound while it is moved (a row a block keeps),
the write SHALL be made due after the render, as for a field left, when the
field did not get the focus back. When a handler of the field or of an element
around it hears a `change`, `blur` or `focusout` that the move causes, the
runtime SHALL make the field's waiting write before the handler runs, so that
the handler reads the text typed; this too holds where the field stays bound
while it is moved.

Enter with nothing more typed since a move without `moveBefore` tells no
`change`: it makes no write, which waits until the field is left, or a
`Debounce` field's delay ends, unless Enter submits the field's form. A field
of a changed row or of a shard's render is not bound while it is moved, so
there the move makes nothing due, and a handler that hears it gets no write
made for it. Safari's events during a move were not measured.

A checkbox or radio button whose click makes the waiting write SHALL keep the
choice clicked through the render made before the click's handlers run, bound
one way or two, also when no handler writes its signal; a render or a signal
change after that, during the same click or later, SHALL show what the signal
says, so a choice its handler refuses is taken back. A radio button without a
name SHALL count as a group of its own. A click put back SHALL leave its signal
as before the click. Of two waiting writes of one signal, the one due last
SHALL land last; a delayed control's own write that did not wait for the press
SHALL come after those that did. A form reset during the wait SHALL leave the default in field and
signal. A `Set` of the same signal during the wait by code no handler starts
then (after an `await`, a live update, `ui.After`) SHALL be replaced by the
typed text.

A click is still lost where its press outlasts the second; where a handler
runs between the press and the click and the block moves the control (the
field's own `on.Change` or `on.Blur`, an `on.MouseDown`, an `on.PointerDown`,
an `on.PointerMove`, an `on.Scroll`, one of a server event, a delayed one
whose time comes); and where a block renders for another reason, which waits
for no press.

#### Scenario: Search box
- **WHEN** a search input is bound with `Debounce(300*time.Millisecond)`, `@Text(q.Get())` is on the page, and the visitor types `abc` quickly
- **THEN** the text shows `abc` 300 ms after the last key and was not updated in between

#### Scenario: Lazy field
- **WHEN** a text input is bound with `Lazy` and the visitor types `x` and leaves the field
- **THEN** the signal holds `x` only after the field lost focus

#### Scenario: A press on a button the text moves or takes away
- **WHEN** text is typed into a field bound with `Lazy` or `Debounce`, and a button is pressed that a block reading the signal moves, or takes away, once the signal holds the text
- **THEN** the click reaches the button, the text is written and the block rendered, then the button's handler runs once and reads the typed text; where the block leaves the button in the page the events come as `pointerdown`, `mousedown`, `change`, `blur`, `focusout`, `pointerup`, `mouseup`, `click` (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, cases `moved lazy`, `moved debounce:20000`, `gone lazy`, `gone debounce:20000`; `browser` `runtime.pressWrite.test.mjs`, "the first handler that runs makes the write, and reads it")

#### Scenario: Two handlers for one click
- **WHEN** the pressed button has two click handlers, or stands in an element with one, and the block that reads the typed text moves it, takes it away or leaves it in place
- **THEN** each handler runs once, both reading the typed text (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, cases `twoMoved lazy`, `twoGone lazy`, `twoStill lazy`, `inner lazy`, `innerStill lazy`; `browser` `runtime.pressWrite.test.mjs`, "each handler of the click runs once, also when the write takes the button away between two")

#### Scenario: An outside-click handler
- **WHEN** the page has a `click` handler with `on.Outside` and the pressed button stands in a block that takes it away once it reads the typed text
- **THEN** the signal is written and the block rendered before the outside handler's code, which reads the typed text, and the button's handler still runs once (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, case `outsideGone lazy`)

#### Scenario: A radio button in the block
- **WHEN** the pressed control is a bound radio button in a block that the typed text moves, with or without an outside-click handler on the page
- **THEN** the click lands, the radio's signal holds its value, the text is written and the radio button shows checked (`browser/e2e` `TestPressKeepsItsClickOverADelayedWriteInTheBrowser`, cases `radio lazy`, `outsideRadio lazy`)

#### Scenario: A tap
- **WHEN** text is typed into a `Lazy` field and a button that the text moves or takes away is tapped with a finger
- **THEN** its handler runs once with the typed text and the signal is written (`browser/e2e` `TestTapKeepsItsClickOverADelayedWriteInTheBrowser`)

#### Scenario: The delay ends during a press
- **WHEN** a field bound with `Debounce` keeps the focus, another element is pressed, and the delay ends while the press is held
- **THEN** nothing is written until the click, whose handler runs and reads the typed text (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, case `the delay over while held`; `browser` `runtime.pressWrite.test.mjs`, "debounce:300: a change during a press on another element waits for its end")

#### Scenario: Typing on while the write waits
- **WHEN** a waiting write is held by a press and the visitor types on in the field
- **THEN** a `Debounce` field writes the new text its delay after the last input, and a `Lazy` field at its next `change` (`browser` `runtime.pressWrite.test.mjs`, "a debounce that ends during a press waits for the press, and typing on begins it anew", "a lazy field typed in again waits for its next change")

#### Scenario: Released outside the button
- **WHEN** the pressed pointer is moved off the button and released
- **THEN** nothing is written while the press is held, and the signal is written at the release (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, case `released outside`; `browser` `runtime.pressWrite.test.mjs`, "lazy: a change during a press on another element waits for its end")

#### Scenario: A press held for more than a second
- **WHEN** a press that took the focus from a `Lazy` field is held, also where a second press begins meanwhile
- **THEN** the signal is written 1 second after the field's `change`, not before (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, case `held past the limit`; `browser` `runtime.pressWrite.test.mjs`, "a press never let go holds a write for a second", "a second press begun meanwhile holds the write on, within the same second")

#### Scenario: A press on the field itself
- **WHEN** the field reports a `change` during a press on the field itself, or after a press has ended
- **THEN** the signal is written at once (`browser` `runtime.pressWrite.test.mjs`, "lazy: a change during a press on the field itself, or after one, writes at once", "debounce:300: ...")

#### Scenario: Enter and Tab
- **WHEN** text is typed into a `Lazy` field and Enter or Tab is pressed
- **THEN** the signal is written at once (`browser/e2e` `TestDelayedWriteWithoutAClickInTheBrowser`, cases `Enter`, `Tab`)

#### Scenario: Two fields a press left
- **WHEN** two `Lazy` fields report a `change` during one press
- **THEN** both are written at the press's end (`browser` `runtime.pressWrite.test.mjs`, "two fields a press left are written at its end")

#### Scenario: A field that is gone
- **WHEN** the field whose write waits is removed and its part of the page released
- **THEN** the write is made at once, and only once (`browser` `runtime.pressWrite.test.mjs`, "a write of a field that is gone, or bound no more, is made at once")

#### Scenario: A control of the same signal
- **WHEN** the pressed control is bound to the signal the field's write waits for: a radio button, one whose click is prevented, or a range input
- **THEN** the typed text is written first and the control's value comes last; a prevented click leaves the typed text in the signal (`browser/e2e` `TestDelayedWriteBeforeAnotherOfItsSignalInTheBrowser`, cases `amount`, `amountRefused`, `range`; `browser` `runtime.pressWrite.test.mjs`, "another control of the signal writes after the write that waits, and a click put back leaves it")

#### Scenario: A link under a leave guard
- **WHEN** a link is pressed on a page whose leave guard depends on the typed text, under the Navigation API driver, under the History driver, or to another document
- **THEN** the guard is asked about the typed text: a navigation in place asks and the page stays when answered no, and leaving for another document runs the guard's `beforeunload` (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, cases `a link in place, api`, `a link in place, history`, `a link to another document`)

#### Scenario: A link from URL state
- **WHEN** the field is bound to URL state, a link is pressed, and the visitor goes back
- **THEN** the entry gone back to has the typed text in its address (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, cases `a link from URL state, api`, `a link from URL state, history`)

#### Scenario: A form with a hidden field
- **WHEN** a form's submit button is pressed, the form holding a hidden field whose value follows the signal
- **THEN** the server receives the typed text (`browser/e2e` `TestDelayedWriteBeforeThePageIsLeftInTheBrowser`, case `a form`)

#### Scenario: The page is left while a write waits
- **WHEN** the document gets `pagehide`, a click from inside an `a` or `area` with `href` or a form's submission while a write waits for a press
- **THEN** the write is made then, and a click elsewhere, one on an `a` or `area` without `href` included, leaves it to the click's handlers (`browser` `runtime.pressWrite.test.mjs`, "the end of the document, a link's click and a form's submission make the write")

#### Scenario: What follows from the text
- **WHEN** the pressed button's handler calls `RequestSubmit()` on a form whose hidden field shows the typed text, or reads a signal that an effect sets from it
- **THEN** the server receives the typed text, and the handler reads what the effect set (`browser/e2e` `TestHandlerFindsWhatFollowsFromADelayedWriteInTheBrowser`, cases `a hidden field`, `an effect's signal`; `browser` `runtime.pressWrite.test.mjs`, "what follows from the text is there before the handler's code: an effect's signal")

#### Scenario: A choice clicked while the write is made
- **WHEN** the pressed control is a checkbox checked one way, with an `on.Change`, or the second of two radio buttons of a signal that starts at `y`, bound with `BindGroup` or checked one way, in a block that the write renders
- **THEN** the box or radio button stays checked and its signal gets the choice (`browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`, cases `wayBox`, `wayRadios`, `boundRadios`)

#### Scenario: A click put back
- **WHEN** the pressed control is a bound checkbox whose click a handler prevents, with or without an outside-click handler on the page
- **THEN** the text is written, and the box and its signal are as before the click (`browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`, cases `cancelled`, `outsideCancelled`)

#### Scenario: Two waiting fields of one signal
- **WHEN** two `Lazy` fields of one signal report a `change` during one press, which ends or whose click runs a handler
- **THEN** the signal holds the text of the field whose write was due last (`browser` `runtime.pressWrite.test.mjs`, "of two fields of one signal the one left last has its text land")

#### Scenario: A form reset while the write waits
- **WHEN** the reset button of the field's form is pressed, the field bound with `Lazy` or `Debounce`
- **THEN** the field and its signal hold the default, also after the limit of the wait (`browser/e2e` `TestResetOverADelayedWriteInTheBrowser`; `browser` `runtime.pressWrite.test.mjs`, "a form reset while the write waits leaves the default in the field and its signal")

#### Scenario: A press inside a shadow tree
- **WHEN** the press is on an element inside an open shadow tree
- **THEN** it counts as one on another element than the field, and the write waits for its end (`browser` `runtime.pressWrite.test.mjs`, "a press inside an open shadow tree, whose host is the target, is one on another element")

#### Scenario: A navigation, a refresh, a snapshot or a render of another key
- **WHEN** while a write waits for a press the page is navigated in place or back, refreshed, stored as a snapshot, or rendered anew for another render key
- **THEN** the write is made first, once (`browser` `navigate.waitingWritePress.test.mjs`; `navigate.refresh.test.mjs`, "a Lazy write that waits for a press is made before the fetch"; `snapshot.test.mjs`, "the waiting write of the focused field, or of one a press left, is made before the store"; `urlState.renderWriteControls.test.mjs`, "a Lazy field a press left makes its write before another key's render takes it away")

#### Scenario: A slider after a typed number
- **WHEN** `40` is typed into a field, and a slider of the same signal is tapped by mouse, both bound with `Lazy` or both with `Debounce`, also where the slider's `change` comes before the press ends
- **THEN** the field, the slider and the signal hold the slider's value (`browser/e2e` `TestSliderAfterATypedNumberInTheBrowser`; `browser` `runtime.pressWrite.test.mjs`, "a slider of the signal, itself delayed, whose change comes before the press's end has the last word")

#### Scenario: A choice no handler writes
- **WHEN** a checkbox checked one way, with no handler that writes its signal, is clicked beside an outside-click handler in a block that the write renders, or the other of two such radio buttons of a signal that starts at `y`
- **THEN** it stays checked, and its form posts it (`browser/e2e` `TestUnsavedChoiceOverADelayedWriteInTheBrowser`, cases `plainBox`, `plainRadios`)

#### Scenario: A Set while the write waits
- **WHEN** a timer or a resolved promise sets the signal while a field's write waits
- **THEN** the signal shows the set value meanwhile and the field its text, and the press's end writes the typed text into both (`browser` `runtime.pressWrite.test.mjs`, "a Set of the signal while the write waits, by a timer or after an await, is replaced by the text")

#### Scenario: A control of another field of the same struct or row
- **WHEN** a write into one field of a struct, or of a row, waits, and a checkbox bound to another field of it is clicked
- **THEN** the waiting write is made first, and both values are kept (`browser` `runtime.pressWrite.test.mjs`, "a box bound to another of a struct's fields makes the waiting write first", "a box bound to another of a row's fields makes the waiting write first")

#### Scenario: A field bound anew during the press
- **WHEN** a block that holds the field renders again while its write waits, keeping the field
- **THEN** the write still waits, and lands once at the press's end (`browser` `runtime.pressWrite.test.mjs`, "a render that binds the field anew during the press takes the write over: it lands once")

#### Scenario: A choice its handler refuses
- **WHEN** a checkbox checked one way whose `on.Change` sets a message the block shows and leaves its signal false is clicked, or the other of two radio buttons of a signal at `y` whose `on.Change` sets it to `z`
- **THEN** the clicked box or radio button ends unchecked (`browser/e2e` `TestChoiceOverADelayedWriteInTheBrowser`, cases `refusedBox`, `refusedRadios`)

#### Scenario: A radio button without a name
- **WHEN** the clicked radio button and another one, checked one way by the same signal, are rendered anew by the write, the two sharing a name or having none
- **THEN** with a name the group stays as clicked, and without one the other radio button shows what the signal says (`browser` `runtime.pressWrite.test.mjs`, "a click on a radio button leaves its group as it is, and one without a name follows its signal")

#### Scenario: A control moved while the typed field keeps the focus
- **WHEN** `40` is typed into a field bound with `Lazy` or `Debounce`, the field keeps the focus and reports no `change`, and a slider of the same signal is moved to `70` with no press: a slider without a delay, one delayed as the field is, whose `change` comes, or one with an `on.Input` handler
- **THEN** the field, the slider and the signal hold `70`, the handler reads `70`, an effect reading the signal runs for `70` and not for `40`, and all stay so after the field's later `change` and its delay (`browser` `runtime.pressWrite.test.mjs`, "lazy: a slider moved while the field of its signal keeps the focus has the last word", "lazy: a slider as delayed ...", "lazy: a slider with a handler ...", and the same three of "debounce:300: ...")

#### Scenario: A finger on a slider after a typed number
- **WHEN** `40` is typed into a field bound with `Lazy` or `Debounce` and a slider of the same signal is tapped with a finger, and the field is then left
- **THEN** the focus stays in the field through the tap, and the field, the slider and the signal hold the slider's value, after the tap and after the field was left (`browser/e2e` `TestSliderUnderAFingerAfterATypedNumberInTheBrowser`)

#### Scenario: A control that gives the signal the value it has
- **WHEN** a focused `Lazy` or `Debounce` field holds unwritten text and a radio button is clicked whose value the signal already holds
- **THEN** the signal holds that value, the field shows it and the radio button is checked, also after the delay (`browser` `runtime.pressWrite.test.mjs`, "lazy: a control that gives the signal the value it has takes the focused field's text back", "debounce:300: ...")

#### Scenario: A control of another signal or row
- **WHEN** a focused `Lazy` or `Debounce` field holds unwritten text and a control of another signal, or of the same field of another row, writes
- **THEN** the field keeps its text and its signal or row its value until the field's `change`, which writes the text and leaves what the control wrote (`browser` `runtime.pressWrite.test.mjs`, "lazy: the focused field's text waits on when a control of another signal, or row, writes", "debounce:300: ...")

#### Scenario: A write that waited for a press, and newer text
- **WHEN** a `Lazy` field's write waits for a press and another field of the same signal has the focus and holds newer unwritten text as the press ends
- **THEN** the signal gets the older text, the focused field keeps the newer, and its `change` writes that into the signal and both fields (`browser` `runtime.pressWrite.test.mjs`, "a write that waited for a press leaves the newer text of the focused field")

#### Scenario: A slider of the same field of a row or a struct
- **WHEN** a text field and a slider are bound to the same field of a row, or of a struct, the text field bound with `Lazy` or `Debounce` keeps the focus with `40` unwritten, and the slider is moved to `70`
- **THEN** the row or struct and the field hold `70`, also after the field's later `change` and its delay (`browser` `runtime.pressWrite.test.mjs`, "lazy: a slider of the same field of a row, or of a struct, has the last word over the focused field's text", "debounce:300: ...")

#### Scenario: A text typed and undone, then another field of its signal
- **WHEN** a letter is typed into a `Debounce` field and deleted, the field is left without a `change`, and text is typed into a second `Debounce` field of the signal within the delay
- **THEN** the first field's write is made as it is left, so the second field keeps the typed text when the first field's delay ends, and the signal and both fields end with it (`browser` `runtime.pressWrite.test.mjs`, "debounce:300: a text typed and undone is written as its field is left, not over what is typed next"; `browser/e2e` `TestTextUndoneBeforeAnotherFieldOfItsSignalInTheBrowser`)

#### Scenario: A text typed and undone, then a submit
- **WHEN** a letter is typed into a `Lazy` field of a form and deleted, the field is left without a `change`, another `Lazy` field of the signal is typed into and reports its `change`, and the form is submitted
- **THEN** the signal and both fields hold the second field's text (`browser` `runtime.pressWrite.test.mjs`, "lazy: a text typed and undone is not written over a later one by its form's submission")

#### Scenario: The window loses the focus
- **WHEN** a `Lazy` or `Debounce` field with unwritten text gets a `blur` and stays the document's active element
- **THEN** its write goes on waiting (`browser` `runtime.pressWrite.test.mjs`, "a window that loses the focus leaves the write of its focused field waiting")

#### Scenario: A form reset with a control of the signal
- **WHEN** a `Lazy` field outside a form keeps the focus with unwritten text, and the form, holding a slider of the signal, is reset
- **THEN** the signal and the field hold the reset value, also after the field's later `change` (`browser` `runtime.pressWrite.test.mjs`, "a form reset with a control of the signal gives the focused field outside it the default")

#### Scenario: A text typed and undone in a field a press leaves
- **WHEN** a letter is typed into a `Lazy` or `Debounce` field and deleted, code sets the signal to another value, and a press on a button takes the focus from the field, which reports no `change`
- **THEN** the signal keeps the code's value while the button is pressed, and holds the field's text once the press ends (`browser` `runtime.pressWrite.test.mjs`, "a text typed and undone whose field a press leaves waits for the press, as a changed one does")


#### Scenario: A list put in another order around the typed field
- **WHEN** in a browser without `moveBefore`, text is typed into the focused `Lazy` or `Debounce` field in the last row of a block's list, the list is rendered reversed, and no handler hears an event of the move
- **THEN** the signal is not written, the field is the same element and keeps its focus, caret and text, and the text is written once the field is left (`browser` `runtime.movedField.test.mjs`, "lazy: a row moved with its field makes no write; the field left does", "debounce:20000: ..."; `browser/e2e` `TestDelayedWriteOfAMovedFieldInTheBrowser`, cases `lazy without moveBefore`, `debounce without moveBefore`)

#### Scenario: The same move with moveBefore
- **WHEN** the same list is rendered reversed in a browser with `moveBefore`
- **THEN** the field is told no `blur`, `focusout`, `change` or `focus`, keeps its focus, caret and text, and its text is written only once it is left (`browser/e2e` `TestDelayedWriteOfAMovedFieldInTheBrowser`, cases `lazy with moveBefore`, `debounce with moveBefore`)

#### Scenario: A moved field that does not get the focus back
- **WHEN** in a browser without `moveBefore`, a row a block keeps is moved with its typed `Lazy` or `Debounce` field, and the field refuses the focus after the move
- **THEN** the signal holds the typed text after the render (`browser` `runtime.movedField.test.mjs`, "lazy: a moved field that does not get the focus back is written", "debounce:20000: ...")

#### Scenario: A handler around the list hears the move
- **WHEN** in a browser without `moveBefore`, a list with the typed `Lazy` or `Debounce` field in a kept row is rendered reversed, and an element around the list has a handler for `change` or for `focusout`
- **THEN** the handler reads the typed text, the signal holds it, and the field keeps its focus (`browser` `runtime.movedField.test.mjs`, "lazy: a handler around the rows that hears the move's change reads the text typed", "lazy: ... focusout ...", and the same two of "debounce:20000: ..."); in Chrome, with `Lazy`, the handler runs once and the caret and text are kept too (`browser/e2e` `TestHandlerOfAMovedFieldsEventInTheBrowser`, `rowsChange`, `rowsFocusout`)

#### Scenario: Enter after a move
- **WHEN** a typed `Lazy` field's row is moved and Enter is pressed with nothing more typed, the field in no form and with no handler
- **THEN** without `moveBefore` nothing is written until the field is left, and with it Enter writes the text (`browser/e2e` `TestEnterInAMovedFieldInTheBrowser`, cases `without moveBefore`, `with moveBefore`)
