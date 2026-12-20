## MODIFIED Requirements

### Requirement: Dispatching an event from a handler
`Dispatch(name)` and `Dispatch(name, detail)` of package `rx` in an event
handler SHALL dispatch a custom event that bubbles from the element the
handler is on, or from the window or the document for a handler bound with
`on.Window` or `on.Document`. Its detail SHALL be the text given, the empty
string when none. Listeners SHALL have run when the handler's next statement
runs. A handler's run belongs to the page: when an update (a live shard, a
block) removed the element from the document while the handler awaited, the
event SHALL be dispatched from the first node of the path the element had when
the handler started (its nearest ancestor) that is still in the document, else
from the document, so that the ancestors and the page's scripts hear it and a
listener inside the new content at the same position does not. An element
still in the document, moved elsewhere included, SHALL dispatch from itself,
and a handler bound with `on.Window` from the window. On the server `Dispatch`
SHALL panic with a message naming it.

#### Scenario: Event to a parent
- **WHEN** a button's handler runs `Dispatch("todo:saved", "7")` and its list element binds `on.Event("todo:saved", fn)`
- **THEN** the list's handler runs before the button's handler continues, and reads `7` from `e.Detail()`

#### Scenario: An element replaced while the handler awaited
- **WHEN** a button's click handler awaits, a live swap replaces the list row that holds the button with new content whose elements listen for the same event, and the handler then runs `Dispatch("app:copied", "row 1")`
- **THEN** the event is dispatched from the list that held the row: the list, `main`, `body` and the document hear it `row 1` and the `on.Event` handler of `main` runs, and no element of the new row does (`browser/test/dispatch.replaced.test.mjs`: `an element replaced during the await: its nearest connected ancestor dispatches, and the document hears it`)

#### Scenario: An element still in the document
- **WHEN** the same handler runs `Dispatch` with its button still in the document
- **THEN** the event starts at the button and bubbles through `li`, `ul`, `main`, `body` and the document (`browser/test/dispatch.replaced.test.mjs`: `an element still connected dispatches itself`)

#### Scenario: An element moved while the handler awaited
- **WHEN** the button is moved into `main` while the handler awaits
- **THEN** the event starts at the button in its new place and bubbles through `main`, `body` and the document (`browser/test/dispatch.replaced.test.mjs`: `an element moved elsewhere in the document dispatches from its new place`)

#### Scenario: The whole chain replaced
- **WHEN** the `body` that held the button is replaced while the handler awaits
- **THEN** the document alone hears the event (`browser/test/dispatch.replaced.test.mjs`: `the whole chain up to body replaced: the document dispatches`)

#### Scenario: A window handler
- **WHEN** a handler bound with `on.Window` removes the element the marker stands on while it awaits and then dispatches
- **THEN** the event is dispatched from the window (`browser/test/dispatch.replaced.test.mjs`: `a window handler dispatches from the window, as before`)

#### Scenario: Dispatch on the server
- **WHEN** server code calls `Dispatch("todo:saved")`
- **THEN** it panics and the message names `Dispatch`

### Requirement: Dispatching from an Effect
`Dispatch` in the function of an `Effect` SHALL dispatch its event, as in a
handler, from the element the effect's marker stands in, and in an
`on.SizeChange` handler from that trigger's element, with the limits of a
handler's `Dispatch`. In the handler of a trigger (`on.SizeChange`,
`on.Mount`) whose element an update removed while it awaited, the event SHALL
start where it does for any handler: at the first node still in the document
of the path the element had when the trigger started. One limit stands: an
`Effect`'s function that awaits keeps no path, so after its element left the
document it dispatches from that element, which is outside the document.

#### Scenario: Event from an Effect
- **WHEN** `<main>` holds `@Effect(status.Get(), func(s string) { Dispatch("app:status", s) })` and binds `on.Event("app:status", fn)`, and `status` changes to `done`
- **THEN** the handler of `<main>` reads `done` from `e.Detail()`, and a listener of the window gets the event too

#### Scenario: A trigger with values whose element was removed
- **WHEN** an `on.SizeChange` handler awaits and the element's row is removed from the list, and the handler then dispatches `app:sized` with `20`
- **THEN** the list and the document hear it `20` (`browser/test/dispatch.replaced.test.mjs`: `a trigger with values whose element was removed during the await dispatches from its old parent`)

#### Scenario: A trigger without values whose element was removed
- **WHEN** an `on.Mount` handler awaits and the element's parent list is removed from `main`, and the handler then dispatches `app:mounted`
- **THEN** `main` hears it (`browser/test/dispatch.replaced.test.mjs`: `a trigger without values whose element was removed during the await dispatches from its old parent`)
