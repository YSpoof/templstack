## ADDED Requirements

### Requirement: Dispatching an event from a handler
`Dispatch(name)` and `Dispatch(name, detail)` of package `rx` in an event
handler SHALL dispatch a custom event that bubbles from the element the
handler is on, or from the window or the document for a handler bound with
`on.Window` or `on.Document`. Its detail SHALL be the text given, the empty
string when none. Listeners SHALL have run when the handler's next statement
runs. On the server `Dispatch` SHALL panic with a message naming it.

#### Scenario: Event to a parent
- **WHEN** a button's handler runs `Dispatch("todo:saved", "7")` and its list element binds `on.Event("todo:saved", fn)`
- **THEN** the list's handler runs before the button's handler continues, and reads `7` from `e.Detail()`

#### Scenario: Dispatch on the server
- **WHEN** server code calls `Dispatch("todo:saved")`
- **THEN** it panics and the message names `Dispatch`

### Requirement: Dispatched details are limited
A detail of `Dispatch` over 256 bytes of UTF-8 SHALL make the handler fail at
the call, reported in the console, without dispatching the event.

#### Scenario: Long detail
- **WHEN** a handler dispatches a detail of 300 bytes
- **THEN** no event is dispatched and the console reports the handler's failure

### Requirement: Reading an event's detail
`e.Detail()` SHALL return the event's detail when it is a text and the empty
string otherwise: for an event without a detail and for a detail of any other
kind, which SHALL never reach the handler. The text is data: shown through a
binding, it SHALL be escaped as any text. On the server it SHALL be empty.

#### Scenario: Toast on the window
- **WHEN** a procedure emits `app:toast` with `saved` and a page binds `on.Window(on.Event("app:toast", func(e Event) { msg.Set(e.Detail()) }))`
- **THEN** `msg` holds `saved`

#### Scenario: Object detail from another script
- **WHEN** a script dispatches `app:toast` with the detail `{ "html": "<b>x</b>" }`
- **THEN** `e.Detail()` returns the empty string
