## Why

A browser has one session and its tabs share it. A page left open while another
tab signed in as another account or tenant still shows the first one's records,
with their ids, and what it asks to do ran for the second one: "save client 5"
wrote the second one's client 5. The origin checks and the cookie do not stop
it.

## What Changes

- Every request of the runtime names its page's visitor in
  `X-Templstack-Visitor`. After the middleware chain and before the function the
  server refuses an act of another visitor's page (412,
  `X-Templstack-Session: changed`) and serves and marks a read.
- A page is told a new tag only for a sign-in in place from a page of no one, or
  for a renewal declared with the new call `ui.RenewSession`, on the answer to a
  runtime `POST` or, on a page fetch, as the pair `X-Templstack-Visitor` and
  `X-Templstack-Visitor-From`.
- `ui.StartSession` over an existing session tells nothing, and an act whose
  middleware replaced the session undeclared is refused.
- The page is marked `html[data-templstack-session="changed"]` and never
  navigates by itself. A refused act fails as `visitor changed`.
- A page that holds another visitor's content is locked: it sends only what is
  marked as a read, takes no tag and is replaced whole by the next navigation or
  refresh.
- A page is of the visitor whose tag it sends by now, adopted or rendered: that
  decides what a refresh and a render after a write keep, which layouts and kept
  elements stay and under which tag snapshots are stored.
- A visitor's tag tells its kind: its first digit is 0 to 7 for a session's, 8
  to f for a name's.
- Not guaranteed: document posts without the runtime, `ui/uitest` clients, a
  page of no visitor, names on a page fetch, a native 3xx that renews, an item
  whose chain names no visitor, and the two cases of a late renewal the
  requirement "What the visitor check does not guarantee" states.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `sessions`: ADDED the comparison, the refusal of an act, the mark of a read,
  names, `ui.RenewSession`, what an answer and a page fetch tell, and what is
  not guaranteed. MODIFIED "A guard says that a request came without a session".
- `browser-runtime`: ADDED the header on every request, adoption, no more tags,
  no act, the mark and the failure `visitor changed`. MODIFIED "The page marks a
  session that a guard says is gone", "A page told that its session is gone may
  fetch itself again", "Event on a failed request".
- `live-shards`: ADDED the lock by a frame of another visitor's connection.
  MODIFIED "The live connection tells what a live shard's guard said of the
  session".
- `direct-uploads`: ADDED the hooks of another visitor's page. MODIFIED "An
  answered hook keeps its outcome".
- `snapshots`: ADDED no snapshot of a page with another visitor's content.
  MODIFIED "Pages name their visitor", "SnapshotVisitor in a
  directory's middleware", "Snapshots belong to one visitor".
- `client-navigation`: MODIFIED "No page swap for another visitor", "What a refresh
  keeps", "A kept element stays with its visitor".
- `url-state`: MODIFIED "What a render after a write keeps".
- `forms`: MODIFIED "Failed enhanced submission".
- `client-reactivity`: MODIFIED "Failure texts".

## Impact

`ui/visitorcheck.go`, `ui/cookie.go`, `ui/session.go` (new `ui.RenewSession`),
`ui/snapshot.go`, `ui/resourceride.go`, the serving files,
`browser/visitor.js`, `browser/stale.js`, `browser/sessionGone.js`,
`browser/liveConnection.js`, `browser/navigatePage.js`, `browser/keepPage.js`,
`browser/snapshot.js`, `browser/navigateRefresh.js`,
`browser/navigateFetch.js`, `browser/navigateView.js`, `docs/visitorcheck.md`
and the pages it touches, `examples/own_session`. Applications that renew with
`ui.StartSession` move to `ui.RenewSession`, or their open pages' acts are
refused.
