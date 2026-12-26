## MODIFIED Requirements

### Requirement: A render waits for what is under way in the part it replaces
A render after a write SHALL wait, without a limit of its own, while the part of
the page it replaces has a procedure call or a form's submission under way, and
while in that part an input method composes text (until 2 s without an event of
it), a primary pointer is held down, or the focused number field shows
what is not whole, one its type does not take or ending in a decimal point (until
the next input, the loss of the focus, or 2 s without input). A pointer is held from the
`pointerdown` of a primary pointer with the main button, without Ctrl, until
that press ends: at its pointer's `pointerup` (for a finger or a pen at the
click after it, not one a script dispatches, or 350 ms later without one) or
`pointercancel`, at a
`contextmenu`, as the window loses the focus, at an `input` or `change` of the
pressed element itself, as a key other than a modifier alone (Shift, Control,
Alt, AltGraph, Meta) goes down anywhere in the document, a key's repeats not
counted, as its pointer moves with no button down, or at the next primary `pointerdown`; the `input` or
`change` of another element SHALL NOT end it, and a key or a move SHALL NOT end
the wait for the click of a finger or a pen. Here a press holds the render only
when the replaced part contains the pressed element. A press SHALL hold nothing 10 s
after it began, nor once its pressed element has left the page. After a release
the render SHALL come after the handlers the click runs, and a call they make
SHALL be waited for in its turn. What is under way
outside that part SHALL hold back nothing. An answer that arrives meanwhile SHALL
be kept and shown when the work ends, unless the address it was asked for is no
longer the one wanted. In development mode the console SHALL name once per page
a call or submission waited for longer than 2 s.

#### Scenario: A call of the page
- **WHEN** a button of the page calls a procedure while the page is asked for
- **THEN** the call is not aborted, the page is not swapped under it, and the answer is shown when it ends, with no second request (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a call made while the page is asked for is not aborted: the answer is kept and shown after it`, and `api: ...`)

#### Scenario: A newer write while an answer waits
- **WHEN** the key is written again while the answer waits for the call
- **THEN** the kept answer is dropped and the newest address is asked for once, after the call (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a newer write drops an answer that waits for a call, and is asked for once after it`, and `api: ...`)

#### Scenario: A page that polls
- **WHEN** a call each second meets every answer, over seven writes
- **THEN** each write is rendered once and no brake stops the page (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a page that polls is rendered, once per write, and trips no brake`, and `api: ...`)

#### Scenario: A long call
- **WHEN** in development a render waits longer than 2 s for a call
- **THEN** the console names it (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: development mode names a call the render waits for long`, and `api: ...`)

#### Scenario: A call of the layout
- **WHEN** a button of the layout calls a procedure while the page is asked for
- **THEN** the page is rendered and the call goes on (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a call of the layout holds back no render of the page`, and `api: ...`)

#### Scenario: Save while the render is on its way
- **WHEN** Save is clicked while the render of a typed filter is under way
- **THEN** it saves once, its answer is shown with no error, and then the filter's page (`internal/browsercases` `TestCallDuringARender`, build tag `e2e`)

#### Scenario: A composition
- **WHEN** a composition starts in the page before the answer, ends or stays 2 s without an event, and one starts in the layout
- **THEN** the render waits for the first two and not for the layout's (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a composition in the page is waited for, for two seconds without an event; one in the layout is not`, and `api: ...`)

#### Scenario: A pointer held
- **WHEN** a pointer is held on a button of the page when the answer arrives
- **THEN** the page is swapped only once it is let go (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a pointer held on the page is waited for, so its click is not lost`, and `api: ...`)

#### Scenario: Another field's change while a pointer is held
- **WHEN** a pointer is held on a button of the page and another field tells its `change`
- **THEN** the page is swapped only once the pointer is let go (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: another field's change does not end the wait for a pointer`, and `api: ...`)

#### Scenario: The click of the release
- **WHEN** the pointer is let go and its click, in the same task, calls a procedure
- **THEN** the page is not swapped before the click, the call is not aborted and the page is swapped after it ends (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: the answer comes after the click of the release, not in a microtask of it`, and `api: ...`)

#### Scenario: A number not yet one
- **WHEN** a focused number field ends in a decimal point, typed or uncovered by a deletion, or holds text its type does not take
- **THEN** the render waits for the next input (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a decimal point typed is waited for until the next input`, `history: a decimal point uncovered by a deletion is waited for until the next input`, `history: text a number field does not take yet is waited for until the next input`, and `api: ...`)

#### Scenario: A pointer never let go
- **WHEN** a pointer is pressed on a button of the page and its release is never told
- **THEN** the answer is shown after 10 s and not before, with no second request (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a pointer never let go is waited for ten seconds`, and `api: ...`)

#### Scenario: A form in submission
- **WHEN** a render key is written while a form of the page is being submitted, or the form is submitted while the page is asked for
- **THEN** the submission is not aborted and the page is not swapped under it; when it ends the page is asked for, or the answer already there is shown (`browser/test/urlState.renderWriteHeld.test.mjs`: `history: a render waits for a form's submission, then asks for the page`, `history: a form submitted while the page is asked for is not aborted: the answer is shown after it`, and `api: ...`)

#### Scenario: A key or a move without a button ends the press
- **WHEN** a key that is no modifier goes down, or the pressed pointer moves with no button down, while a press is held
- **THEN** the press is over and holds nothing more (`browser` `press.test.mjs`, "the key Tab ends a press, after the timers its handlers set", "a move of the pressed pointer without a button ends the press at once: its release was not told")
