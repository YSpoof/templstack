# Spec Delta

## ADDED Requirements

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
