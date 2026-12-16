# server-events Specification

## Purpose

Server events tell the open pages of a happening, from any goroutine and
with no request from the page: declared with `ui.NewEvent`, sent with
`ui.Emit` or `ui.EmitFor` over each page's live connection, heard by
`on.Window(on.Event(ev, ...))` handlers, at most once.

## Requirements

### Requirement: Declaring a server event
`ui.NewEvent(name, options...)` SHALL return a `ui.Event`, a string type,
and register the event, guarded by the middleware and served by the route
tree of the package whose code calls it, as a shard is. The name SHALL
follow the rule of `cx.Emit` (it holds `-`, `:` or `.`, at most 64 bytes, not
starting with `templstack:`). The options SHALL be at most one
`ui.Audience` and one `ui.Reconnect`. A name declared twice, a refused name
or an option given twice SHALL panic when the program starts.

#### Scenario: Declared event
- **WHEN** a package declares `var toast = ui.NewEvent("player:toast")`
- **THEN** `toast` is `"player:toast"` and the event is registered

#### Scenario: Refused name
- **WHEN** a package declares `ui.NewEvent("click")` or `ui.NewEvent("templstack:x")`
- **THEN** the program panics when it starts, naming the rule

#### Scenario: Declared twice
- **WHEN** two packages declare `ui.NewEvent("player:toast")`
- **THEN** the program panics when it starts, naming the event

### Requirement: Emitting a server event
`ui.Emit(ev, detail)` SHALL write `["event", NAME, DETAIL]` to every open
live connection that kept the event, whatever its audience;
`ui.EmitFor(ev, audience, detail)` SHALL write it only to the connections
that kept it for that audience. Both SHALL be safe from any goroutine and
SHALL never wait for a connection. The detail SHALL be text of at most 256
bytes; invalid UTF-8 SHALL be replaced. The frame of one emit SHALL be
encoded once. Events of one caller SHALL arrive in call order.

#### Scenario: Toast for everyone
- **WHEN** `ui.Emit(toast, "Saved")` is called while two pages that listen to it are connected
- **THEN** each connection receives `["event","player:toast","Saved"]` once

#### Scenario: Event for one account
- **WHEN** `ui.EmitFor(joinAsk, "a1", "room 7")` is called while pages of `a1`, of `a2` and a signed-out page listen to `room:join`
- **THEN** only the connection of `a1` receives the frame

### Requirement: Misuse of a server event
`ui.Emit` or `ui.EmitFor` of an `ui.Event` not made by `ui.NewEvent`, with a
detail over 256 bytes, or `ui.EmitFor` of an event without `ui.Audience`,
with an empty audience or one over 256 bytes, SHALL panic in development
mode and in a test binary; otherwise it SHALL drop the event, log an error
once per message and tell the error hook once, with kind `live`.

#### Scenario: Event converted by hand
- **WHEN** a test calls `ui.Emit(ui.Event("x:y"), "a")`
- **THEN** it panics, naming the event and `ui.NewEvent`

#### Scenario: Production
- **WHEN** a production program calls `ui.Emit` with a detail of 300 bytes twice
- **THEN** nothing is sent, one error is logged and the hook is told once with kind `live`

### Requirement: Delivery of server events
A server event SHALL be delivered at most once, only to pages connected
when it is emitted; it SHALL NOT be replayed after a hidden page is shown,
a reconnect, a restart or a full queue. The page SHALL dispatch it on its
window as a `CustomEvent` that does not bubble, its detail the text, as
the events of `cx.Emit`.

#### Scenario: Hidden page
- **WHEN** an event is emitted while a page that listens to it is hidden, and the page is shown
- **THEN** the page never receives that event

#### Scenario: Layout handler across a region swap
- **WHEN** a layout's handler listens to an event and a region swap changes the connection's other names
- **THEN** each emit of the event during and after the update arrives once, and the old region's handlers hear none

### Requirement: Listening to a server event
`on.Event` SHALL take the event's name as `N ~string`, so
`on.Window(on.Event(ev, func(e Event) { ... }))` listens to a declared
event. A page that renders such a handler SHALL list the event on its live
connection while the handler's part of the page lives, and connect for it
when visible, also without a live shard.

#### Scenario: Toast handler
- **WHEN** a template writes `on.Window(on.Event(toast, func(e Event) { msg.Set(e.Detail()) }))` and the server emits `toast` with `Saved`
- **THEN** the page's live connection lists `player:toast`, and `msg` reads `Saved`

### Requirement: Generating a server event handler
`templstack generate` SHALL refuse a declared event bound to an element or
the document, and SHALL write the handler with the marker option `server`,
valid on a window handler only. A render SHALL fail for an event not
declared with `ui.NewEvent` or not served by its route tree.

#### Scenario: Element handler
- **WHEN** a template writes `on.Event(toast, func() {})` on a button
- **THEN** `templstack generate` fails: a server event arrives on the window

#### Scenario: Constant name unchanged
- **WHEN** a template writes `on.Window(on.Event("app:saved", fn))`
- **THEN** the generated code is as before and opens no live connection

### Requirement: No event from the page
No endpoint SHALL take an event from a page: only server code emits, and a
page cannot make the server emit to another page.

#### Scenario: Forged frame name
- **WHEN** a page posts to `/_templstack/event/player:toast`
- **THEN** the answer is 404 and nothing is emitted
