## ADDED Requirements

### Requirement: A shard's answer waits for a held pointer

A press SHALL start at the `pointerdown` of a primary pointer (a mouse, a finger or a pen) with the main button, without Ctrl. While it is held on something inside a shard, the content of nested shards included, an answer that changes the shard SHALL wait, the instance staying pending, whatever asked for it. `templstack:beforeshard` SHALL be dispatched as the answer arrives; the answer SHALL be applied after the release and after the handlers its click runs, and then `templstack:shard` SHALL be dispatched. A press outside the shard, also one on the content of a shard around it, SHALL hold nothing, as SHALL one with another button, with Ctrl or of a pointer that is not primary.

The press SHALL end at its pointer's `pointerup` (for a finger or a pen at the click after it, or 350 ms later without one; a click a script dispatches, `isTrusted` false, SHALL NOT end it meanwhile) or `pointercancel`, at a `contextmenu`, as the window loses the focus, at an `input` or `change` of the pressed element itself, and at the next primary `pointerdown`. While the pointer is down, the `input` or `change` of another element, a `click` and the `pointerup` of another pointer SHALL NOT end it.

An answer SHALL wait at most 5 seconds from its arrival, what listeners hold included, a press begun while it waits being waited for within the same 5 seconds; then it SHALL be applied under the pointer. A press SHALL hold nothing 10 seconds after it began. The waiting answer is a held one (requirement "A held shard update"): a newer request of the instance SHALL drop it.

An update that runs in a view transition SHALL wait for a press held as its answer arrives before the transition starts. It SHALL NOT wait for a press that begins after the answer arrived, or after its wait ended for one that waited, and before the browser runs the update.

An answer equal to the last one the instance received and a 204 SHALL NOT wait, and no answer SHALL wait for a press whose pressed element has left the page when the answer looks for one. A navigation, a region swap and a refresh of the page SHALL NOT wait for a press on this account; the render after a write of a render key waits by its own requirement (capability `url-state`, "A render waits for what is under way in the part it replaces").

Two cases are not covered: a block that renders again in the browser during the press, and an update of another shard above the pressed control, which moves it.

#### Scenario: A taller answer under the pressed button
- **WHEN** a number is typed into a field that feeds its shard, a button below it is pressed, and the answer, taller above the button, arrives while the button is down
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
- **THEN** the click runs its handler, then the answer is applied, and the frames that came meanwhile make one request more (`browser/e2e` `TestTouchTapOverALiveFrameInTheBrowser`)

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
- **WHEN** a pointer is held on a button of an inner shard, or on a button of the outer shard or outside both
- **THEN** in the first case an answer of the outer shard waits; a press outside a shard, or on the outer shard's own content for the inner one's answer, holds nothing (`browser` `runtime.shardhold.press.test.mjs`, "a press in an inner shard holds the answer of the shard around it", "a press outside the shard holds nothing", "a press in the shard around it holds nothing")

#### Scenario: A press that holds nothing
- **WHEN** the pointer goes down with another button, with Ctrl, or is not the primary one
- **THEN** no answer waits, and a second finger leaves the first one's press (`browser` `press.test.mjs`, "a press with another button holds nothing", "a press with Ctrl, which opens a menu on macOS holds nothing", "a press with a second finger holds nothing", "a second finger leaves the first one's press"; `browser/e2e` `TestShardHoldInTheBrowser`)

#### Scenario: What ends a press
- **WHEN** the pointer goes up, also elsewhere, or is cancelled, a context menu opens, the window loses the focus, or the pressed field has an `input` or a `change`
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

## MODIFIED Requirements

### Requirement: Holding a shard update

`hold(value)` of a `templstack:beforeshard` detail, called during dispatch any number of times by any listener, SHALL delay the update until every held thenable settled, fulfilled or rejected, or 5 seconds passed, whichever comes first. A pointer held inside the shard (requirement "A shard's answer waits for a held pointer") SHALL delay it further, within the same 5 seconds. A value that is not thenable SHALL be ignored. A call after dispatch SHALL do nothing and, in development mode, be reported once. Without a hold, and with no pointer held inside the shard, the answer SHALL be applied in the same task as without a listener.

#### Scenario: No hold

- **WHEN** a listener of `templstack:beforeshard` holds nothing, or no listener is registered, and no pointer is held inside the shard
- **THEN** the answer is applied in the same task in which it was read, as before this event existed

#### Scenario: One hold

- **WHEN** a listener calls `e.detail.hold(p)` and `p` is still pending
- **THEN** no node of the shard changes and `Pending()` stays true until `p` settles; then the update is applied and `templstack:shard` follows

#### Scenario: Several holds

- **WHEN** two listeners each hold a promise
- **THEN** the update waits until both settled

#### Scenario: Rejected promise

- **WHEN** a held promise rejects
- **THEN** the update is applied as for a fulfilled one, with no failure

#### Scenario: Bound

- **WHEN** a held promise never settles
- **THEN** the update is applied 5 seconds after the event

#### Scenario: Late hold

- **WHEN** a listener keeps `hold` and calls it after dispatch, in development mode
- **THEN** nothing waits and the console reports it once

#### Scenario: Pointer held on a control

- **WHEN** a page script holds a shard's updates while a pointer is down inside it and a live frame or poll brings new content
- **THEN** no node of the shard changes until the pointer is released, the click reaches its handler, and the update is applied after
