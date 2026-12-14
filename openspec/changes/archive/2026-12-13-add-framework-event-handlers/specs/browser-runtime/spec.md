## ADDED Requirements

### Requirement: Flash trigger
A trigger marker named `flash`, which takes no option, SHALL register its
handler with its element's document while the element's part of the page
lives. The handler SHALL be called with an object `{ Kind, Text }` of two
strings for each flash announced on that document. A `flash` marker with an
option SHALL bind nothing and be reported, on the server and in the runtime
alike.

#### Scenario: Value of a flash
- **WHEN** the runtime announces the flash `{ kind: "info", text: "Saved" }` and an element carries `t flash`
- **THEN** its handler gets `{ Kind: "info", Text: "Saved" }`

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t flash/once`
- **THEN** nothing is bound and the console names the reference

### Requirement: Failure trigger
A trigger marker named `failure`, which takes no option, SHALL register its
handler with its element's document while the element's part lives. The
handler SHALL be called with `{ Kind, Name, Status, Reason }`, three strings
and `Status` a 64-bit integer, for each failure announced on that document. A
`failure` marker with an option SHALL bind nothing and be reported.

#### Scenario: Value of a failure
- **WHEN** the runtime announces a failure `{ kind: "procedure", name: "posts.remove", status: 500, reason: "status 500" }` and an element carries `t failure`
- **THEN** its handler gets `Kind` `procedure`, `Name` `posts.remove`, `Status` the integer 500 and `Reason` `status 500`

#### Scenario: Marker with an option
- **WHEN** a trigger marker reads `t failure/debounce:100`
- **THEN** nothing is bound and the console names the reference

### Requirement: Announcing to flash and failure handlers
When the runtime announces a flash or a failure, it SHALL first dispatch the
document event as before, then call the handlers registered on that document
when the dispatch returned, in registration order, each with its own copy of
values read before the dispatch, skipping a handler whose part was released
meanwhile. A handler's failure SHALL be reported and SHALL NOT stop the
others.

#### Scenario: Script listener unchanged
- **WHEN** a call made by a failure handler fails and a page script listens for `templstack:error` on the document
- **THEN** the script gets the event with the same detail, not bubbling, not cancelable, as for any failure

#### Scenario: A handler throws
- **WHEN** the first of two failure handlers throws
- **THEN** the console reports it and the second handler runs

### Requirement: A shard over the limits is announced once
A shard request refused in the browser as too large SHALL be announced, to
the document's listeners and to failure handlers alike, when the shard first
goes over the limits, and again only after a request of it fitted, as its
console report is.

#### Scenario: Shard still over the limits
- **WHEN** a failure handler appends to a signal that is the argument of a shard over the server's limits
- **THEN** the handler runs once, a further write while the shard stays over announces nothing, and after a request of it fitted, going over again runs the handler once more

## MODIFIED Requirements

### Requirement: Emitted events are dispatched on the window
The runtime SHALL dispatch each event of a call's `X-Templstack-Emit` header
on the page's window, in order, as a custom event that does not bubble, with
the detail text. For a 200 answer it SHALL do so after the result decoded,
after the call's pending state and policy turn ended, and before the call
resolves; for a redirect answer after the destination is shown in place. It
SHALL dispatch none for another status, and none for a call that was dropped,
replaced or whose page part was released.

#### Scenario: Before the handler resumes
- **WHEN** a handler runs `n.Set(save.Call(1))` and the answer emits `app:toast`
- **THEN** the window listeners of `app:toast` have run when `n` is set

#### Scenario: After the bookkeeping
- **WHEN** a window listener of an event emitted by a `drop` procedure's answer reads its pending state and calls it again
- **THEN** it reads not pending and the new call is sent

#### Scenario: After a redirect
- **WHEN** a call is answered with a redirect and an emitted `app:toast`
- **THEN** the event is dispatched after the destination is shown

#### Scenario: Failed call
- **WHEN** an answer with status 500 carries the header
- **THEN** no event is dispatched
