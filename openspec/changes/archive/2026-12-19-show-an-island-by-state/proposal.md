# Proposal

## Why

Applications ask to show or hide a shard by client state without a server round
trip for the switch. It already works: keep the island at page level inside an
element whose `hidden` attribute follows state (`hidden?={ … }`, a reactive
attribute, not a block). Nothing documented it, and the generator's stop for a
shard inside a block only said to place it at page level.

## What Changes

- The stop of a shard placed inside a block says what to write: at page level,
  inside an element that state hides, and with `Lazy` it loads when first shown.
- Tests pin the recipe: a `Lazy` island with a fallback element behind a
  reactive `hidden` waits for its first show, `Defer` loads at bind, `Lazy`
  without a fallback element loads at once, and hiding again keeps the island
  mounted; the server's and the view's bytes agree for the wrapper.
- `docs/`: the recipe, its costs and what it does not do.

## Capabilities

### Modified Capabilities

- `page-views`

## Impact

`internal/templgen/blockisland.go` (the text of one stop); the explain goldens
of `cmd/templstack`; `docs/`; new tests in `browser/test` and the coherence
pages.
