# Proposal

## Why

A layout that shows a value something keeps current in the browser (a
player bar's position fed by a restarting stream) declares it with a
server-computed initial value, so the first paint is right. That value
differs on every render, so the layout's frame digest differed on every
navigation and the body was replaced, although the kept layout's value is
newer than either render's. And a layout's live shards were left out of the
frame for every page, also for pages of no named visitor, where another
visitor's content could stay on screen.

## What Changes

- `rx.LiveState(ctx, initial)`: State whose value something on the page
  keeps current. In the frame of a page that names its visitor, its table
  entry counts by identity and type, and each place the browser follows it
  (a reactive text, an attribute's value, a Class toggle, a Style property,
  a Bind's value, checked or open, a block's body and the state it
  declares, a rewritten Derived) counts without its value. Everywhere else
  it is State.
- `templstack generate` warns at each read of live state the browser does
  not follow, in a component that is not a page, an error page or a shard.
- Values leave the frame (live shards, live state) only for a page that
  names its visitor; on others a deferred live shard asks again at each
  page swap.
- Development mode names the first part of the frame that differs.

## Capabilities

### New Capabilities

### Modified Capabilities

- `client-navigation`: the frame digest of a page that names its visitor,
  live state, the development report.
- `templ-integration`: the warning for a read of live state.

## Impact

`rx/signal.go`, `rx/ref` (forms, toggles, binds, blocks), `internal/render`
(`live.go`, `block.go`, `frame.go`, `table.go`), `ui` (`render.go`,
`snapshot.go`, `shard.go`, `frameparts.go`, `head.go`),
`internal/templgen/livestate.go`, `browser/region.js`,
`browser/navigatePage.js`, `browser/regionScroll.js`, `browser/bind.js`;
docs layouts, templates, streams, liveshards, securityanswers;
`examples/live_layout`. Pages of no named visitor keep comparing every byte
of their frame.
