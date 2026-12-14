# Proposal

## Why

A search term, a filter, a sort order or a page number lives in a signal,
so it is lost on reload, cannot be shared as a link, and back does not undo
it. Putting it in the URL today means a link or a GET form per change and a
full fetch of the page each time, and the server render, the address bar and
the signal can disagree.

## What Changes

- `{{ q := Query(ctx, "q", "") }}` declares a signal that lives in the URL's
  query under the key `q`. It is a `Signal[T]` like `State`, for `int`,
  `float64`, `string` and `bool`, used with `Bind(q)`, in expressions and as
  a shard argument.
- The server starts it from the page request's URL: exactly one well-formed
  pair with the key, in the value's canonical text form; anything else
  (absent, repeated, malformed, too long) gives the initial value, never an
  error page. A visitor without JavaScript and a search engine get the
  server render of that URL.
- The browser writes a change back to the address bar, replacing the current
  entry, 300 ms after the last change; a value equal to the initial value
  removes the key. Other query pairs keep their text and order.
- Back and forward between entries of the same page that differ only in the
  page's query keys set the signals again, without a fetch, at the entry's
  scroll position. A link or GET form to the page on screen that changes only
  those keys pushes an entry and sets the signals in place; anything else
  navigates as today.
- Keys are constants: an ASCII letter, then letters, digits, `-`, `_`, `.`,
  at most 32 bytes; one key per page render. `Query` belongs to the page
  render, not to a shard's own render: a shard takes it as an argument.

Not in this change: slices and structs in the URL, path parameters as
signals, pushing an entry per change, URL state in shard renders.

## Capabilities

### New Capabilities

- `url-state`: declaring URL state, the server's initial value, the text
  forms, writing back, back and forward, links that change only URL state,
  limits, generator and render checks.

### Modified Capabilities

- `client-navigation`: "Back and forward fetch again" excepts entries that
  differ only in URL state.

## Impact

- Code: `rx` (new `query.go`), `internal/render` (`payload.go`, the request
  URL in `context.go`, new `query.go`), `ui` (`render.go` hands the request
  URL to the render), `internal/templgen` (`check.go`, `shards.go`),
  `browser` (new `urlState.js`; `wire.js` (the fourth member only), `navigatePage.js`,
  `navigateApi.js`, `navigateHistory.js`), shared tables: new
  `browser/testdata/query.json` (parse and text forms, Go and JavaScript),
  new `browser/testdata/urlstate.json` (which navigations change only URL
  state, JavaScript), `names.json` (`stateKeys`), `markers.json`
  (`signalBindings`), `limits.json` (`queryValueBytes`), `examples/urlstate` (a search page with `q` and `page`, server tests), a
browser test of its own in `browser/`. `runtime.js` is not touched.
- Docs: new section in `docs/reactivity.md`; `docs/navigation.md`,
  `docs/shards.md`, `docs/reference.md`.
- Compatibility: additive. A signal entry gains an optional fourth member;
  an older runtime refuses such an entry, which only a page of the new
  build writes.
