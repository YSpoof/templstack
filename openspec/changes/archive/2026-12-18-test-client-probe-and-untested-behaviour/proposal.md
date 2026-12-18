# Proposal

## Why

`uitest`'s `HasView` and `RendersInBrowser` found a page's route tree by a
panic, which an application's recovering middleware around the client's
handler caught, logged and answered 500. And a round of tests over what the
earlier specs had marked untested proved behaviour the specs did not
state, or stated without a scenario.

## What Changes

- `HasView` and `RendersInBrowser` find the tree by a request the tree's
  handler ends at once, answered 400, before any middleware or page runs:
  no panic reaches an application's middleware.
- Scenarios for behaviour proven by tests and not yet specified: a nil
  optional string dereferenced in a view falls back to the server; an
  optional string in a handler's capture, a function value and a keyed row;
  a page's `HEAD`, a render that reads a resource and a live connect's
  shards and events in the runs of a middleware; a resource's context value
  stays with its run; a page render that fails sends no cookie; a flush
  after the read answered is dropped; a riding read that ends its request
  rides in no answer; a connect that starts a session and a names update
  that ends one carry the reconnect header and the 409; a switch's tag that
  cannot be compared and its initializer; a struct passed whole to a Go
  function, a component value, a component of another module or of a
  package that does not generate; `Client.Resources()` on a handler without
  a tree and `ZeroArgs` of slice, struct, bool and float arguments.

## Capabilities

### Modified Capabilities

- `test-helpers`, `page-views`, `expression-translation`,
  `browser-runtime`, `reactive-structure`, `resources`, `single-flight`,
  `sessions`, `live-shards`.

## Impact

`ui/uitest/view.go`, `ui/treeserve.go`, `ui/internal/link/link.go`;
`docs/testing.md`. The other scenarios add no code.
