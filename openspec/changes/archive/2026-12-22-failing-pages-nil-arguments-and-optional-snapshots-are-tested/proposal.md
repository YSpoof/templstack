# Proposal

## Why

Four pieces of behaviour were built and pinned by tests without a change of
their own, and the specs state them in a sentence or not at all:

- a view navigation to a page that ends in `ui.Fail(status)` answers as the
  navigation in place does, and a bare data request to it answers the reads'
  items (`ui/viewnavfail_test.go`);
- a shard parameter that is an optional value takes a literal `nil` as it
  takes a typed nil (`ui/shardnil_test.go`);
- a snapshot of an optional value is written and read back, on the server
  (`rx/snapshotoptional_test.go`) and in the browser
  (`browser/test/snapshot.optional.test.mjs`).

The same work added a sentence to `docs/navigation.md`: a link is fetched
ahead once visible only in the page's own tree, a shadow tree's links on
hover, press, touch and focus. No behaviour is changed here.

## What Changes

- `routing` MODIFIED "An error answer follows Accept": scenarios for a view
  navigation to a page that ends in `Fail(404)` and `Fail(403)`, and for
  `Fail(404)` answering as a path that names no page.
- `page-views` MODIFIED "The page data request": a scenario for a bare data
  request to a page that ends in `Fail`.
- `shards` MODIFIED "Shard parameters": the text says an optional parameter
  takes the literal `nil` as a typed nil, with a scenario.
- `snapshots` ADDED "A snapshot of an optional value": the entries, the
  stored forms of `null` and of a set value, the restore, and the entries
  left out alone.
- Documentation only (no requirement, no test of its own): the sentence of
  `docs/navigation.md` on links fetched ahead once visible. The requirement
  "Prefetch" of `client-navigation` already says the scan of visible links does
  not look inside shadow trees.

## Impact

Specification only: no code, no docs are changed here.
