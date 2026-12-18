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

### Requirement: A server event's handle in a view
A page's view and a block SHALL write `on.Window(on.Event(ev, handler,
options...))`, `ev` a `ui.Event`, as the server writes it: the marker of kind
`w` whose event is the event's name, `server` among its options in the order the
server writes them (`debounce:300,server`). The name SHALL be read from a
constant `ui.Event`, or from the declaration of a package variable of the page's
package, `var ev = ui.NewEvent("name", options...)` with a constant name, or its
one assignment among the top-level statements of a `func init`. The browser SHALL
list such an event on the live connection as for a region the server rendered:
one update of the names, no new connection. A handle whose name the generator
cannot read (a variable set by a function, a variable of another package) SHALL
stop the view or the block, class `eventName`, with `listens to the server event
EV, whose name the generator cannot read: declare it in the page's package as var
NAME = ui.NewEvent("name", options), with a constant name, or set it so in a func
init`, followed by the place.

#### Scenario: Handles the generator reads
- **WHEN** a page listens to `arrived` (declared with `ui.NewEvent("serverevent:arrived")`) at page level and in a block with `on.Debounce(300*time.Millisecond)`, to `late` (assigned in an `init` that also runs other statements), and to the constant `ui.Event("serverevent:arrived")`
- **THEN** each page has a view with no stop, whose markers are `b.on("w", "serverevent:arrived/server", ...)`, `b.on("w", "serverevent:arrived/debounce:300,server", ...)` and `b.on("w", "serverevent:late/server", ...)` (`internal/templgen` `TestServerEventHandles`)

#### Scenario: A name the generator cannot read
- **WHEN** a page listens to `made`, declared as `var made = makeEvent()`, and another to `other.Elsewhere`, a server event of another package
- **THEN** each view stops, class `eventName`, with the message above, naming `made` and `other.Elsewhere` (the name `Elsewhere` in the rewrite) and the place of the handler (`internal/templgen` `TestServerEventHandles`)

#### Scenario: A block and a page equal the server's
- **WHEN** the case page `/serverevents` listens to `Arrived` and to an event set in an `init`, with `on.Debounce`, `on.Once` and `on.Throttle`, at page level and in a block, and the block case `ServerEvents` listens inside a block to one declared with a constant name, to one set in `init` (with `on.Once`, `on.Debounce`) and to a constant `ui.Event` (with `on.Throttle`, `on.Stop`)
- **THEN** each page region, with the state identities, and each block's markup and signals equal the server's (`internal/coherence/pages` `TestPagesCoherence`, page `/serverevents`; `internal/coherence/blocks` `TestBlocksCoherence`, cases `ServerEvents`)

#### Scenario: A navigation the browser renders
- **WHEN** a view navigation to a page that listens to the server event `app:two` is rendered by the browser, and the page's connection lists `app:one`
- **THEN** one names update with `events: ["app:two"]` is sent, no new connection opens, and an `event` frame of `app:two` reaches the view's handler (`browser/test/navigate.viewEvent.test.mjs`: "a view navigation to a page that listens to another server event ...")
