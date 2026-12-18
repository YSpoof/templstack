# Proposal

## Why

Three late pieces of the names batch were built after its changes were
written:

- `templstack:content` of cause `shard` did not say which shard, which
  `templstack:shard` does; the rule that no element is listed twice or inside
  another had a test for `block` alone.
- The stale-declaration warning fired for a seed that a component of another
  package passes through two or more components of its own package or of a
  third, because the body of the second component was read with objects of the
  importer's check, not of the package's own. Variadic and hand-written
  components were built without a test.
- The end check of a client past the guards was written for a client of one
  kind of request; its rule for a client that mixes paths, uses only a live
  connection or sends nothing was not pinned.

## What Changes

- The detail of `templstack:content` of cause `shard` carries the shard's
  `name` and `instance`, as `templstack:shard` does.
- The list rule (each element once, none inside another, in document order)
  is tested for the causes `shard`, `navigate` and `ready` and for a call that
  names an element twice.
- A seed relayed through any number of components of another package, and
  across two packages, makes no stale warning; a relay that shows the value
  still warns; a variadic component's parameter warns; a hand-written Go
  component stops the block first. `Loader.Source` remembers the package it
  checked, so `Loader.Dir` knows it.
- Fields read, and a shard placed, through two components of another package
  count in the view and its unread-fields warning.
- The end check of a client past the guards is per client: a client that
  mixes a public and a guarded path, one used only for a live connection and
  one without requests do not fail.

## Capabilities

### New Capabilities

### Modified Capabilities

- `browser-runtime`: the requirement "Event for content that appeared or
  changed".
- `templ-integration`: the requirement "A declaration from state that the
  browser does not follow is warned".
- `page-views`: "The unread-fields warning counts what the page renders",
  "Shard placements in a view".
- `test-helpers`: "A client past the guards".

## Impact

`browser/appEvents.js`, `browser/runtime.js`, `browser/shardSend.js`;
`internal/gosrc/gosrc.go`, `internal/templgen/staledecl.go`. Tests for the
rest.
