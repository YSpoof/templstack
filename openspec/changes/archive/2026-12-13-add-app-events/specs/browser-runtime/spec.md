## ADDED Requirements

### Requirement: Emitted events are dispatched on the window
The runtime SHALL dispatch each event of a call's `X-Templstack-Emit` header
on the page's window, in order, as a custom event that does not bubble, with
the detail text. For a 200 answer it SHALL do so after the result decoded and
before the call resolves; for a redirect answer after the destination is
shown in place. It SHALL dispatch none for another status, and none for a
call that was dropped, replaced or whose page part was released.

#### Scenario: Before the handler resumes
- **WHEN** a handler runs `n.Set(save.Call(1))` and the answer emits `app:toast`
- **THEN** the window listeners of `app:toast` have run when `n` is set

#### Scenario: After a redirect
- **WHEN** a call is answered with a redirect and an emitted `app:toast`
- **THEN** the event is dispatched after the destination is shown

#### Scenario: Failed call
- **WHEN** an answer with status 500 carries the header
- **THEN** no event is dispatched

### Requirement: The emit header is checked
The runtime SHALL accept the header only when its value is at most 4096
characters of JSON, an array of at most 8 pairs of texts, each name following
the application event name rule and each detail at most 256 bytes of UTF-8.
Otherwise it SHALL dispatch no event of the answer, report it once in the
console, and still deliver the call's result.

#### Scenario: Forged standard event
- **WHEN** an answer's header holds `[["click",""]]`
- **THEN** no event is dispatched, the console names the header, and the handler receives the result

#### Scenario: Object as detail
- **WHEN** an answer's header holds `[["app:toast",{"a":1}]]`
- **THEN** no event is dispatched
