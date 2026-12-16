# Proposal

## Why

An application ported to templstack reported three gaps of a page's lasting
connections: the server cannot start a toast or a dialog without a request
from the page; a page with a live shard and a restarting stream holds two
lasting requests, so three visible pages fill HTTP/1.1's six connections to
the origin and the third page's calls wait; each stream frame repeats the
value's type descriptor (66 bytes of 188). The settled design is the build
handover `.templstack/design-live-connection.md`; this change builds its
commits 1 to 3 (`ui.WhileHidden` is dropped by the owner).

## What Changes

- The live connection is bound to its session: the connect records the id
  of the session cookie the request carried (never one a chain set), and
  each connection gets a 128-bit id. An answer that starts or ends a
  session tells every other connection of the old session in this process
  `["reconnect"]`.
- One frame format: every frame a JSON array whose first element is the
  kind; the open frame becomes `["open", SHARDS, EVENTS, BOUND, CONN]`,
  the bound always written (30000 by default).
- **Server events (A)**: `ui.Event` (a string type), `ui.NewEvent(name,
  options...)`, `ui.Emit(ev, detail)` and `ui.EmitFor(ev, audience,
  detail)` from any goroutine; `on.Event` takes `N ~string`, so
  `on.Window(on.Event(ev, func(e Event) { ... }))` listens to a declared
  event. The page lists the events its handlers listen to; each is kept
  after the tree check and the event's chain (the declaring package's),
  with its audience. Frames `["event", NAME, DETAIL]`; at most once, never
  replayed, 256 bytes of text, at most 64 queued per connection (beyond,
  the connection ends as lost). `uitest.RecordEmits` records emits;
  `Client.Live(page)` observes a page's live frames.
- **Attached streams (B, C)**: a stream declared with `ui.Restart` attaches
  to the page's live connection with its ordinary request plus
  `X-Templstack-Attach: CONN.ID`: every check of a stream request first,
  then the connection by id and the same session. Its values travel on the
  connection as `["value", ID, VALUE]` after one `["attach", ID, TYPE]`;
  it ends with `["end", ID]` or `["fail", ID]`; `POST
  /_templstack/live/detach` stops it. At most 32 per connection. The
  browser falls back to a direct stream when the connection is capped or
  refused, or the attach is refused by the framework.
- **Behaviour change**: a restarting stream stops while its page is hidden
  and restarts quietly when it is shown, on a planned reconnect (about
  every 10 minutes) and after a sign-in or sign-out of its session; a page
  with only a restarting stream sends two requests at start (connect,
  attach); the stream's request answers 200 empty once started.

## Capabilities

### New Capabilities

- `server-events`: declaring, emitting and receiving server events.

### Modified Capabilities

- `live-shards`: the connection's body, frames, open frame, who may listen,
  session binding, names that make a connection, refusals.
- `procedures`: restarting streams attach to the live connection, detach,
  limits.
- `browser-runtime`: a restarting stream rides the live connection, stops
  while hidden, restarts quietly on planned ends, falls back.
- `test-helpers`: `uitest.RecordEmits`, `Client.Live`.

## Impact

`ui/live*.go`, `ui/event.go` (new), `ui/streamserve.go`,
`ui/streamattach.go` (new), `ui/cookie.go`, `ui/session.go`,
`ui/assets.go` (one route), `on/on.go`, `internal/templgen`,
`rx/ref/forms.go`, the handler option tables, `browser/live.js`,
`browser/liveStreams.js` (new), `browser/procedure.js`,
`browser/streamRestart.js`, `browser/handlers.js`, `ui/uitest`, docs and
`examples/live`. The wire between runtime and server changes together; the
412 stale-build check covers mixed versions.
