# Proposal

## Why

A page cannot show that something is loading or where the visitor is without
writing JavaScript. A link followed in place gives no feedback until the new
page appears, there is no hook for a loading bar, links to the page on screen
are not marked for assistive technology or styles, and a shard that is being
rendered again has no state an expression can read, while a procedure has
`Pending()` and `Failed()`.

## What Changes

- The runtime marks the application's own elements with attributes, so CSS
  alone can show the state:
  - `data-templstack-pending` on the link being followed in place, from the
    click until the destination is shown or a document load starts;
  - `data-templstack-pending` on the `html` element while any navigation in
    place is under way, set only after 200 ms so fast navigations do not
    flash;
  - `aria-current="page"` on links that point at the page on screen. Exact
    match of the path by default; `data-templstack-current="prefix"` on a
    link or an ancestor asks for a prefix match, `"off"` for none.
- The marks are removed when the navigation ends, fails, or turns into a
  document load, and on a return from the back-forward cache. The runtime
  never changes or removes an attribute it did not write: an element that
  already carries one is left alone. The swap neither copies nor removes
  `data-templstack-pending` on `html`. The server writes none of them, so the
  head digest never sees them.
- A shard variable reads its request state like a procedure:
  `results.Pending()` and `results.Failed()` on `ui.Shard0` to `ui.Shard3`,
  `false` and empty on the server, per page and per shard name in the browser.
  `Failed()` takes the procedure texts (`status N`, `network`,
  `malformed response`) and `too large` for a request the browser did not send.
- Without JavaScript nothing is marked and nothing changes. Both navigation
  drivers mark alike.

Not in this change: a progress value, marks for procedure calls or form
submissions, `aria-busy`, a configurable delay, marks on links inside shadow
roots, statuses chosen by the application (`add-status-flow`).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: the pending marks on the link and the document, the
  current-page mark, their removal, and the `html` swap leaving the runtime's
  marks alone.
- `shards`: `Pending()` and `Failed()` of a shard, per page; structure that
  reads them warns inside a shard.
- `reactive-expressions`: shard state accepted in expressions like
  procedure state.
- `expression-translation`: the descriptor `h` for a shard and shard state
  counted as reactive.
- `client-reactivity`: shard state counts as state in the generator's checks.

## Impact

- Code: `browser` (new `current.js`; `navigatePage.js`, `navigateApi.js`,
  `navigateHistory.js`, `runtime.js`, `bind.js`, `wire.js`), `ui/shard.go`,
  `internal/render/payload.go`, `rx/ref/captures.go`, `internal/transpile`
  (`proc.go`, `types.go`, `expr.go`), `internal/templgen/implicit.go`, the
  shared tables `browser/testdata/protocol.json` and the new
  `browser/testdata/current.json`, and `examples/hello` (a loading bar, a
  navigation with current links, a search box that shows the shard's state).
- Docs: `docs/navigation.md`, `docs/shards.md`, `docs/reactivity.md`,
  `docs/reference.md`.
- Compatibility: additive in Go. In the browser, links to the page on screen
  gain `aria-current="page"` unless the application wrote one or turned it
  off; a style keyed on `[aria-current]` now matches them too.
