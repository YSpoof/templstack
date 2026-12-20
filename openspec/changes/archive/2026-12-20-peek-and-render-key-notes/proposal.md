# Proposal

## Why

Three branches merged with no change of their own:

- `Peek()` on `Signal` and `Computed`, a read that does not follow its value,
  and the generator's notes about render keys. A key read in a `State`'s seed
  made the key a render key, and the warnings of its `Set` and `Bind` gave no
  way out. A dialog opened by its address, or a search that keeps the last
  settled view, could not seed from the address without a render key.
- A shard instance over a call's room still took over what it owed, and a ride
  that ended after its owner was released, or took over a load or a poll,
  scheduled the wrong work. A constant option value read CRLF, CR and NUL
  otherwise than the browser's input stream.
- Seven behaviours that were requirement text with no scenario got their
  tests: a ride over a request under way, a link inside a kept element, the
  status after a back within URL state, a failed and an aborted navigation, the
  application's own `pushState` and `replaceState`, a handler's `Set`,
  `ui.OncePerRequest`'s function as a read of a key, and the eight fields a
  path through form helpers is followed.

## What Changes

- `reactive-expressions` "Signals": `Peek` gives the value `Get` gives on the
  server; in the browser an untracked read; an expression that only peeks is
  not reactive; through a pointer it is refused as `Get` is.
- `url-state`: "Render keys": a `Peek` is no use that makes a key, the limit of
  a seed an `Effect` keeps current, scenarios of peeked keys, a dialog, a
  search and `OncePerRequest`; "The generator warns of a Set of a render key"
  and "... of a field bound to a render key": the seed form names `Peek()` or a
  constant seed with a `Derived`, scenarios of the seed and of a component the
  generator does not read; ADDED "Peek reads a value without following it" (where it
  stands, the error where it does not) and "The generator notes the render keys
  of a package" (one note line per package).
- `page-views` ADDED "Explain lists the render keys": a line per key under each
  page and component, `renderKeys` in `-json`.
- `client-reactivity` "Derived value that reads no state": a peek is no read.
  "An option's value as a bound select reads it": CRLF, a lone CR and NUL.
- `templ-integration` "A declaration from state that the browser does not follow
  is warned": a peek is no read.
- `single-flight`: "The runtime sends the declared instances with a mutation":
  an instance over the room takes over nothing it owes. "A ride covers a change
  of the values it carries": a request under way that the ride aborts, a
  released owner, a load or a poll that goes out again as a load, a cancelled
  ride.
- `client-navigation`: "Navigation request and event": the status after a back
  within URL state, a failed and an aborted navigation. "Links to the page on
  screen": a kept element after each kind of swap, a handler's `Set`, the
  application's own `pushState` and `replaceState`.
- `forms` "Paths through generic form helpers": a path of eight fields is
  followed, one of nine is not.

## Impact

`rx/signal.go`, `rx/derived.go`, `internal/transpile/call.go`,
`browser/expr.js`, `internal/templgen/renderkeys.go`,
`internal/templgen/renderkeyrewrite.go`, `internal/templgen/staledecl.go`,
`internal/templgen/boundselect.go`, `cmd/templstack/renderkeys.go`,
`cmd/templstack/explain.go`, `cmd/templstack/explainall.go`,
`browser/shardSend.js`, `browser/shardRefresh.js`, `docs/urlstate.md`,
`docs/reactivity.md`, `docs/reference.md`. No other change to the code: this
change only writes down what is built.
