# Server events

A server event is a happening the server tells the open pages about, from
any goroutine, with no request from the page: a toast when a job ends, a
dialog when someone asks to join, a hint that a list changed. It travels on
the page's live connection (`docs/liveshards.md`) and reaches the same
window handlers as the events of an answer (`cx.Emit`, `docs/server.md`).
`examples/live` shows a toast per account on its `/inbox` page.

```go
var toast = ui.NewEvent("player:toast")                          // every page that listens
var joinAsk = ui.NewEvent("room:join", ui.Audience(accountOf))   // one account's pages

ui.Emit(toast, "Saved "+title)          // from any goroutine
ui.EmitFor(joinAsk, account, room.Name) // only the pages of account
```

```templ
<div { on.Window(on.Event(toast, func(e Event) { msg.Set(e.Detail()) }))... }>{ msg.Get() }</div>
<dialog { ref.Bind(dlg)... } { on.Window(on.Event(joinAsk, func(e Event) { room.Set(e.Detail()); dlg.ShowModal() }))... }></dialog>
```

[`ui/event.go`, `ui/livehub.go`, `ui/liveserve.go`, `browser/live.js`]

## Declaring

- `ui.NewEvent(name, options...)` returns a `ui.Event`, a string type, and
  registers it: declare each event once, as a package-level variable. The
  name follows the rule of `cx.Emit`: it holds `-`, `:` or `.`, is at most
  64 bytes and does not start with `templstack:`, so a server event is
  never taken for a browser's or the framework's own.
- The options are at most one `ui.Audience` and one `ui.Reconnect`, as for
  `ui.Live`. A refused name, a name declared twice or an option given twice
  panics when the program starts.
- The event is guarded as a shard is: by the middleware of the package
  whose code declares it, and served by that package's route tree
  (`docs/middleware.md`, `docs/routing.md`).

## Emitting

- `ui.Emit(ev, detail)` reaches every connected page that listens to `ev`,
  whatever its audience; `ui.EmitFor(ev, audience, detail)` only the pages
  whose audience is `audience` (an event declared with `ui.Audience`).
- Both are safe from any goroutine, inside a request or not, and never wait
  for a connection: each frame is encoded once and queued for each page's
  connection.
- The detail is one text of at most 256 bytes; an invalid UTF-8 sequence
  becomes U+FFFD. It reaches the page as `e.Detail()` and renders escaped,
  never as markup.
- A `ui.Event` not made by `ui.NewEvent` (`ui.Event("x:y")`), a longer
  detail, `ui.EmitFor` of an event without `ui.Audience`, an empty audience
  or one over 256 bytes is a mistake: it panics in development mode and in a
  test binary; otherwise the event is dropped, one error is logged per
  mistake and the error hook is told once, with kind `live`, the event's
  name, status 0 and a nil request.
- No endpoint takes an event from a page: only server code emits, and a page
  cannot make the server tell another page anything.

## Listening

`on.Event` takes a declared event as its name (its name parameter is any
string type), always inside `on.Window`: `templstack generate` refuses a
server event bound to an element or the document, `e.PreventDefault()` in
its handler (it has no default action) and `on.Keys`. The render fails for
an event not declared with `ui.NewEvent` or not served by the page's route
tree.

A page that renders such a handler lists the event on its live connection
while the handler's part of the page lives, and holds the connection while
it is visible, also without a live shard: listening costs one lasting
request per visible page (the same one its live shards and restarting
streams use). A handler of a constant name (`on.Event("app:saved", ...)`)
opens nothing.

A view, and a block that renders again in the browser, write the handler
as the server does, so a navigation the browser renders listens to the
event as one the server renders (the live connection's names change in
place). The generator reads the event's name from its handle: a package
variable of the page's (or the block's) package set by `ui.NewEvent` with a
constant name, in its declaration or in its one assignment in a `func
init`, or a constant `ui.Event("name")`. Any other handle (one built by a
function, one of another package) stops the view: "listens to the server
event X, whose name the generator cannot read: declare it in the page's
package as var X = ui.NewEvent("name", options), with a constant name, or
set it so in a func init" (class `eventName` in `-explain=all`).

The page dispatches each event as a `CustomEvent` that does not bubble on its
window, its detail the text: the same event `cx.Emit` gives, so one handler
hears both.

## Delivery

- At most once, and only to pages connected when it is emitted: a page
  hidden, reconnecting, or not yet connected misses it, and nothing is
  replayed. When the page's live names change, the connection changes them
  in place (`docs/liveshards.md`): an event of a name in both sets, a
  layout's handler's, arrives once; one of a name only the new set lists
  arrives from the moment the update applies. Show state with a shard or a
  stream; use an event for what may be missed.
- The events of one caller arrive in call order. There is no order across
  sources: an event and a live shard's frame, or a stream's value, may
  arrive either way.
- A page that does not read its connection holds at most 64 frames of
  events in the server's queue; one more ends its connection as lost, the
  queued events dropped, and the page connects again after its wait.

## Who hears

At each connect the page lists the events it listens to; each is kept only
when the handler's route tree serves it and its chain hands on a request
for `/_templstack/event/NAME` with an empty body (a path that serves
nothing), then the audience is read with `ui.Audience`'s function, as for a
live shard (`docs/liveshards.md`, "Who may listen"). Unknown, other-tree and
refused names are left out alike. Unlike a live shard's frame, an event's
detail is content: keep it to what every listener of its audience may see.

A sign-in or sign-out ends at once the other connections of this process
that carried the old session, so a tab of a signed-out visitor stops
hearing the account's events; on other replicas the connection's maximum
age bounds it (11 minutes at most).

## Limits

| Limit | Value |
| --- | --- |
| a detail | 256 bytes of UTF-8 |
| names per connection | 64, live shards and events together |
| events queued per connection | 64; beyond, the connection ends as lost |
| an audience | 256 bytes |

## Testing

`uitest.RecordEmits(t)` records the accepted emits without a connection, and
`Client.Live(page)` opens a page's live connection and returns its frames,
events included (`docs/testingfeatures.md`).
