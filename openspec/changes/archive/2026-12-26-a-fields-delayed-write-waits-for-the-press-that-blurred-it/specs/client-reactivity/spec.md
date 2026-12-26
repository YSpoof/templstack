## MODIFIED Requirements

### Requirement: Debounced and lazy fields
`{ Bind(q, Debounce(d))... }` SHALL write what the visitor types to `q` once
the visitor has stopped typing for `d`, and `{ Bind(q, Lazy)... }` when the
field reports a change (on leaving it or pressing Enter). Meanwhile the
field SHALL show what is typed, and a change of `q` made elsewhere SHALL
still be shown in the field.

The write of a `change`, or of a `Debounce` whose delay ends, SHALL wait while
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
snapshot SHALL make it earlier. A field that an update removes, or binds
elsewhere, SHALL make its write without waiting for the press. Typing on in
the field SHALL start the wait anew: a `Debounce` waits for its delay again, a
`Lazy` field for its next `change`.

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
