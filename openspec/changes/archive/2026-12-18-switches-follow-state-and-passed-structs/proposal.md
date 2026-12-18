# Proposal

## Why

A `switch` whose tag reads no state rendered once on the server, silently,
even when its `case` expressions read state: a tagless `switch { case
v.Get()... }` never followed `v`. A tagged switch compared with a hand-made
test that took a struct tag by identity. And the unread-fields warnings named
a field of a result as read nowhere when the page handed the result whole to
a component that shows it, or stayed silent about a value that travels whole
to code the generator cannot read.

## What Changes

- A `switch` is a block whenever its tag or any of its `case` expressions
  reads state (a `State`, a derived value, a followed resource read): a
  tagless switch, a plain tag with a state case, a switch in a row.
- A tagged switch compares as Go's `==` does, a struct tag field by field
  (`transpile.Equal`). `fallthrough`, a tag of type `any` and a tag the
  translator cannot compare stop with their messages.
- The unread-fields warnings (the view's and the followed read's) count a
  struct passed to a component: a component the generator can read adds the
  fields its form reads, through the components it renders; anything else
  counts every field; calls of `rx`, `on` and `templ` count nothing.

## Capabilities

### New Capabilities

### Modified Capabilities

- `reactive-structure`: which switches are blocks, how a tag compares.
- `resources`: the warning about published fields counts passed structs.
- `page-views`: the unread-fields warning of a view counts passed structs.

## Impact

`internal/templgen` (`implicit.go`, `blockjs.go`, `blockcheck.go`,
`resourcefields.go`, `blockpublic.go`), `internal/transpile` (`Equal`),
`docs/structure.md`, `docs/resources.md`, the coherence trees of
`internal/coherence/blocks` and `internal/coherence/pages`.
