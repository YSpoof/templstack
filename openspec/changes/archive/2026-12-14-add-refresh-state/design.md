# Design

## Context

See proposal.md. `render.ShardStarts` already reads the answer's signal
table (`TableEntries`) to resolve `[id]` arguments and discards the rest.
The browser sends, with a shard request, every signal it holds whose
identity is `INSTANCE:n` or `INSTANCE.m:n` (`inScope`, `browser/wire.js`),
as `[TYPE, value]`; it holds only signals a marker captures, which are the
ones the table lists.

## Decisions

- `ShardStart` gains `Signals`, the JSON object of the instance's scope
  (`""` for none), built from the same table entries. One pass over the
  table files each scoped signal entry under its instance and every
  enclosing one, so a page of many shards stays linear.
- Derived entries (`[id, "=", ...]`) are skipped: the browser keeps no
  signal info for them. A URL state entry sends its type and value without
  its binding, as the browser does.
- `Placement` keeps `Signals` as a string, so it stays comparable;
  `link.EncodeShard` takes it and writes `{}` for `""`.
- The value is the table's, the one the page rendered first; a value a
  visitor changed in the browser cannot be reached, and no override is
  offered (identities are not stable names).
- A render without a table carries its captures inline in markers;
  `ShardStarts` does not read those, so such an answer sends none.

## Risks / Trade-offs

- A shard whose render reads its own state now renders from the page's
  value in tests, where it rendered from its initial value before; a test
  that relied on the initial value sees the page's.
