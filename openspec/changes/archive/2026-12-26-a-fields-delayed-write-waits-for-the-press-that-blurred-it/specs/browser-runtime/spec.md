## MODIFIED Requirements

### Requirement: A shard's answer waits for a held pointer

A press SHALL start at the `pointerdown` of a primary pointer (a mouse, a finger or a pen) with the main button, without Ctrl. An answer that changes a shard SHALL wait, 5 seconds at most, for a press held on an element that the shard contains or that comes after the shard's start in document order; a shard that comes entirely after the pressed element SHALL NOT wait, also where layout (flex `order`, a reversed column, centering, positioning) lets it move that element. The content of nested shards is content of the shard around them. The instance SHALL stay pending while the answer waits, whatever asked for it. `templstack:beforeshard` SHALL be dispatched as the answer arrives; the answer SHALL be applied after the release and after the handlers its click runs, and then `templstack:shard` SHALL be dispatched. Answers that wait for the same press and for nothing else SHALL be applied in the order they arrived. A press on an element before the shard's start that the shard does not contain, an element around the shard and content of a shard around it included, SHALL hold nothing, as SHALL one with another button, with Ctrl or of a pointer that is not primary.

A press SHALL end as its pointer goes up (a finger's or a pen's after its click, or 350 ms later without one) or is cancelled, as a context menu opens, as the window loses the focus, as the pressed element itself has an `input` or a `change`, as a key other than a modifier alone (Shift, Control, Alt, AltGraph, Meta) goes down anywhere in the document, a key's repeats not counted, as its pointer moves with no button down, as the next primary press begins, and 10 seconds after it began. Any next primary `pointerdown` ends it, also one with another button or with Ctrl. A click a script dispatches, `isTrusted` false, SHALL NOT end the wait for a finger's or a pen's click, nor SHALL a key or a move. While the pointer is down, the `input` or `change` of another element, a `click` and the `pointerup` of another pointer SHALL NOT end it.

An answer SHALL wait at most 5 seconds from its arrival, what listeners hold included, a press begun while it waits being waited for within the same 5 seconds; then it SHALL be applied under the pointer. The waiting answer is a held one (requirement "A held shard update"): a newer request of the instance SHALL drop it.

An update that runs in a view transition SHALL wait for a press held as its answer arrives before the transition starts. It SHALL NOT wait for a press that begins after the answer arrived, or after its wait ended for one that waited, and before the browser runs the update.

An answer equal to the last one the instance received and a 204 SHALL NOT wait, and no answer SHALL wait for a press whose pressed element has left the page when the answer looks for one. A navigation, a region swap and a refresh of the page SHALL NOT wait for a press on this account; the render after a write of a render key waits by its own requirement (capability `url-state`, "A render waits for what is under way in the part it replaces").

Not covered: a block that renders again during the press for another reason than the delayed write (`Lazy`, `Debounce`) of the field the press left, because a handler ran before the click, or because the press outlasted the 1 second that write waits (capability `client-reactivity`, "Debounced and lazy fields"); a shard that comes entirely after the pressed element and still moves it through layout; a shard in a shadow tree, for a press outside that tree; a press inside an `iframe`, which the page is not told of. A key typed while the button is really held ends the press, Caps Lock and a key of an input method included, so the answer may be applied under the pointer and that press's click be lost. A custom slider, a resize handle or a repeating button that feeds a shard containing it or before it shows nothing new until the release or 10 seconds after the press began. A held answer keeps its live-request slot, so frames for other shards may be delayed until the press ends.

#### Scenario: A taller answer under the pressed button
- **WHEN** a button below a shard is pressed, the shard's argument is then given a number through a field bound without a delay, and the answer, taller above the button, arrives while the button is down
- **THEN** nothing of the shard changes while it is down, and on the release the button's handler runs once, the click before `templstack:shard`, and the answer is applied (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `moved`; `browser` `runtime.shardhold.press.test.mjs`, "the answer waits, pending, for the release of a press inside the shard, and comes after its click")

#### Scenario: An answer that removes the pressed button
- **WHEN** the waiting answer no longer holds the pressed button
- **THEN** the click still runs the button's handler once, and then the answer takes the button away (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `gone`)

#### Scenario: Released outside the button
- **WHEN** the pointer is moved off the button and released
- **THEN** no click happens and the answer is applied (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `released outside`)

#### Scenario: A press never released
- **WHEN** the release never comes
- **THEN** the answer is applied at the limit, 5 seconds after it arrived, not before and not long after (`browser/e2e` `TestShardAnswerOfAPressNeverReleasedInTheBrowser`, with a shorter limit; `browser` `runtime.shardhold.press.test.mjs`, "a press never let go holds an answer for 5 seconds")

#### Scenario: A range dragged in the shard it feeds
- **WHEN** a range input inside a shard, bound to the shard's argument, is pressed and dragged
- **THEN** the shard keeps updating with the button down, its `input` having ended the press (`browser/e2e` `TestRangeDraggedInItsShardInTheBrowser`)

#### Scenario: A touch tap over a live frame
- **WHEN** an answer of a live shard lands under a finger on its button, and more frames come before the finger is lifted
- **THEN** the finger lifted once the page has read both frames, the click runs its handler, then the answer is applied, and the frames that came meanwhile make exactly one request more (`browser/e2e` `TestTouchTapOverALiveFrameInTheBrowser`)

#### Scenario: A finger or a pen
- **WHEN** a finger or a pen goes up on the shard and its click comes in a later task, or none comes
- **THEN** the press ends after the click, or 350 ms after the pointer went up (`browser` `press.test.mjs`, "a touch's click may come in a later task: it is waited for, for 350 ms", "a pen's click may come in a later task: it is waited for, for 350 ms", "a click's own input and change do not end the wait earlier")

#### Scenario: A script's click while a finger's click is waited for
- **WHEN** a finger went up on the shard and a script dispatches a click before the finger's own
- **THEN** the press goes on, and ends after the finger's click (`browser` `press.test.mjs`, "a script's click while a finger's is waited for does not end the wait")

#### Scenario: A prevented click on a bound checkbox
- **WHEN** a bound checkbox of the shard is pressed while an answer arrives, and the click's default is prevented
- **THEN** the signal and the checkbox are as before the click once the answer is applied (`browser/e2e` `TestPressRefusedOverAnAnswerInTheBrowser`)

#### Scenario: Nested shards
- **WHEN** a pointer is held on a button of an inner shard, or on a button of the outer shard before the inner one, or before both
- **THEN** in the first case an answer of the outer shard waits; a press before a shard, or on the outer shard's own content before the inner one for the inner one's answer, holds nothing (`browser` `runtime.shardhold.press.test.mjs`, "a press in an inner shard holds the answer of the shard around it", "a press before the shard holds nothing", "a press in the shard around it, before it, holds nothing")

#### Scenario: A press that holds nothing
- **WHEN** the pointer goes down with another button, with Ctrl, or is not the primary one
- **THEN** no answer waits, and a second finger leaves the first one's press (`browser` `press.test.mjs`, "a press with another button holds nothing", "a press with Ctrl, which opens a menu on macOS holds nothing", "a press with a second finger holds nothing", "a second finger leaves the first one's press"; `browser/e2e` `TestShardHoldInTheBrowser`)

#### Scenario: What ends a press
- **WHEN** the pointer goes up, also elsewhere, or is cancelled, a context menu opens, the window loses the focus, a key that is no modifier goes down, or the pressed field has an `input` or a `change`
- **THEN** the press ends after the timers the handlers of that event set (`browser` `press.test.mjs`, the cases "... ends a press, after the timers its handlers set")

#### Scenario: What leaves a press
- **WHEN** another field has a `change`, a script clicks, or another pointer goes up while the pointer is down
- **THEN** the press goes on (`browser` `press.test.mjs`, "the change of a field that lost the focus leaves the press", "a script's click leaves the press", "the pointerup of another pointer leaves the press")

#### Scenario: A new press
- **WHEN** a press whose end was never told is followed by another one
- **THEN** the wait for the first ends and the second one holds (`browser` `press.test.mjs`, "a new press ends the wait for one whose end was never told, and holds in its turn")

#### Scenario: A listener's hold and a press
- **WHEN** a listener of `templstack:beforeshard` holds the answer and a pointer goes down in the shard before the held promise settles, or a press is followed by another while the answer waits
- **THEN** the answer waits for both, and is applied 5 seconds after it arrived at the latest (`browser` `runtime.shardhold.press.test.mjs`, "a listener's hold and a press share the 5 seconds, and each is waited for", "a press begun while the answer waits is waited for too, within the same 5 seconds")

#### Scenario: A press held for long
- **WHEN** an answer arrives 8 seconds after a press began
- **THEN** it is applied 10 seconds after the press began (`browser` `runtime.shardhold.press.test.mjs`, "a press holds no answer 10 seconds after it began")

#### Scenario: The click changes the shard's argument
- **WHEN** the click of the release writes an argument of the shard while its answer waits
- **THEN** that answer is never applied, and the new request's answer dispatches its own `templstack:beforeshard` and is applied (`browser` `runtime.shardhold.press.test.mjs`, "a click that writes the argument drops the held answer for its own")

#### Scenario: What waits for nothing
- **WHEN** during a press an answer equals the last one the instance received, the instance leaves the page, or the pressed element has left the page before the answer
- **THEN** the equal answer dispatches no `templstack:beforeshard`, the released instance's answer is dropped without an error, and the last is applied at once (`browser` `runtime.shardhold.press.test.mjs`, "an answer equal to the last, and one of an instance that left the page, wait for nothing", "a pressed element that left the page holds nothing")

#### Scenario: A shard above the pressed control
- **WHEN** a button of another shard is pressed, and the answer of a shard above it, taller than before, arrives while the button is down
- **THEN** nothing changes while it is down, the button's handler runs once on the release, and then the answer is applied (`browser/e2e` `TestShardAnswerWaitsForAPressInTheBrowser`, case `in a shard above`)

#### Scenario: A shard below the pressed control
- **WHEN** a button is pressed and the answer of a shard that comes after it in the document arrives
- **THEN** the answer is applied with the button down, and the release still runs the button's handler (`browser/e2e` `TestShardAnswerBelowAPressInTheBrowser`)

#### Scenario: Contains, precedes, follows
- **WHEN** the press is inside a shard, on an element after it, or on an element around it
- **THEN** the first holds that shard and not one that starts after the pressed element, the second holds both, and the third does not hold it (`browser` `press.test.mjs`, "a part without an end holds what it contains and what comes after its start, not what comes before")

#### Scenario: Several answers for one press
- **WHEN** the answers of the pressed element's shard and then of a shard above it arrive during a press, and one of a shard below
- **THEN** the one below waits for nothing, and the other two are applied after the release in the order they arrived (`browser` `press.test.mjs`, "the answers of a shard above the press and of its own come after it, as they came; a shard below waits for nothing")

#### Scenario: A release the page is not told of, then a key
- **WHEN** a `select` or a scrollbar is pressed, its release is left out, a key goes down, and then an answer arrives
- **THEN** the answer is applied as it comes, not at the limit (`browser/e2e` `TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser`, cases `a select's list closed with Escape, then a key`, `a scrollbar, then a key`; `browser` `press.test.mjs`, "the key Tab ends a press, after the timers its handlers set")

#### Scenario: A move without a button
- **WHEN** a `select` is pressed, its release is left out, and its pointer moves with no button down
- **THEN** the press ends at once and a later answer is applied as it comes (`browser/e2e` `TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser`, case `a select's list closed with Escape, then a move`; `browser` `press.test.mjs`, "a move of the pressed pointer without a button ends the press at once: its release was not told")

#### Scenario: A scrollbar let go
- **WHEN** the scrollbar of a scrolled list is pressed and released, and then an answer arrives
- **THEN** the answer is applied as it comes (`browser/e2e` `TestShardAnswerAfterAPressWithoutAReleaseInTheBrowser`, case `a scrollbar let go`)

#### Scenario: A modifier alone, another pointer's move, a move with a button held
- **WHEN** Shift, Control, Alt, AltGraph or Meta goes down, another pointer moves without a button, or the pressed one moves with a button down
- **THEN** the press goes on (`browser` `press.test.mjs`, the cases "... alone leaves the press", "a move of another pointer leaves the press", "a move with the button down leaves the press")

#### Scenario: A Shift-click over an answer
- **WHEN** Shift goes down, also repeated, while a button is held and an answer waits
- **THEN** nothing changes until the release, and the click runs before the answer is applied (`browser/e2e` `TestShiftClickOverAnAnswerInTheBrowser`)

#### Scenario: A key or a move while a finger's click is waited for
- **WHEN** a finger has gone up and a key goes down or a move without a button comes before its click
- **THEN** the wait for the click goes on (`browser` `press.test.mjs`, "a key or a move while a finger's click is waited for does not end the wait")

#### Scenario: A shard before the pressed control, on the Node page
- **WHEN** a button after a shard is pressed and the shard's answer arrives
- **THEN** the answer waits for the release (`browser` `runtime.shardhold.press.test.mjs`, "a press after the shard, which its answer would move, holds the answer")

#### Scenario: A held key's repeats
- **WHEN** a key held down repeats during a press
- **THEN** the press goes on (`browser` `press.test.mjs`, "the repeat of a key held down leaves the press")

#### Scenario: A select's list closed by a key in a headed Chrome
- **WHEN** a click opens a `select`'s list and Escape or Enter closes it with nothing chosen, the page told no `pointerup`
- **THEN** the move Chrome reports ends the press, and the next answer is applied as it comes (`browser/e2e` `TestSelectClosedByAKeyInAHeadedBrowser`, run with `TEMPLSTACK_HEADED=1`)

### Requirement: Pending field writes
A two-way binding with `lazy` SHALL write the signal on `change` only; one
with `debounce:N` SHALL write it N milliseconds after the last `input` and
at once on `change`; the write of
a `change`, and of a delay that ends, waits for a press held on another
element (capability `client-reactivity`, "Debounced and lazy fields"). A
pending write SHALL be made before a handler of the same element runs, before
any handler while the field has the focus or the write waits for a press, and
before the form's `submit` reaches any handler. Each
listener of an event SHALL be a turn of its own: on one `change` the binding
writes its signal and the page updates, then a handler on the same element
runs and the page updates again. On a
checkbox, radio button or select, such a binding SHALL be skipped and
reported.

#### Scenario: Enter reads the typed text
- **WHEN** a field is bound with `debounce:300` and has a `keydown` handler that reads the signal, and the visitor types `ab` and presses Enter at once
- **THEN** the handler reads `ab`

#### Scenario: Submit flushes
- **WHEN** a lazy field's form is submitted before the field fires `change`
- **THEN** a submit handler of the form reads the typed text

### Requirement: A navigation in place writes the focused field
A navigation in place SHALL make the waiting write (`lazy`, `debounce:N`) of
the focused field when it begins, before the page's part leaves, so the
effects of the leaving page see what was typed, also when no `blur`
happens (a `ui.Go` from a timer). It SHALL make a write that waits for a press
(capability `client-reactivity`, "Debounced and lazy fields") likewise. A back or forward SHALL make it first too,
for the effects of the state left, then drop the URL-state write those effects
cause, and show the entry reached as it was (capability `url-state`,
requirement "Pending writes and navigation"). Only the focused field, or one a press has
just left, can hold a waiting write: leaving a field is a `change`, which makes
it.

#### Scenario: Navigation inside a debounce
- **WHEN** a debounced field has the focus and typed text, and a link to another page of the same layout is followed before the wait ends
- **THEN** the region's effect that saves the field is called once with the typed text before the swap, and not again (`browser` `model.handoverNavigate.test.mjs`)

#### Scenario: Back inside a debounce
- **WHEN** a debounced field has the focus and typed text, and the visitor goes back within URL state before the wait ends
- **THEN** the effect that saves the field is called once with the typed text, then with the entry's value, and nothing is saved late (`browser/test/navigate.waitingWrite.test.mjs`: `history, debounce:300: back with typed text waiting shows the entry reached as it was; the typed text reaches the effects first`, and `api, debounce:300: ...`)

#### Scenario: Navigation while a write waits for a press
- **WHEN** a field bound with `Lazy` or `Debounce` lost the focus to a press, its write waits, and the page is navigated in place
- **THEN** the effects of the page left see the typed text once, before the swap, and not again (`browser` `navigate.waitingWritePress.test.mjs`: `history, lazy: a navigation in place makes the write that waits for a press, once`, `history, debounce:300: ...`, `api, lazy: ...`, `api, debounce:300: ...`)
