# Proposal

## Why

Every change of a block's state renders the whole block again in the
browser: the whole markup is parsed, every binding of every row stops, the
whole region is morphed and every marker is bound again. For `/many` (1000
rows, two handlers each) that is about 250 ms at a CPU four times slower,
96 % of it parse, dispose, morph and bind, for a change of one row.

## What Changes

- The rows of a qualifying `for` of a block (in the block's own body, not in
  another `for`, one element per row, no space between rows) are rendered
  again alone: the browser compares each row with its previous render (same
  markup and same captured values) and parses, morphs and binds only the rows
  that changed or are new, under an owner per row; removed rows are disposed
  and removed; moved rows keep their elements and bindings.
- The server and the browser write one pair of comments around each such
  list, `<!--ts%r TOKEN -->` and `<!--/ts%r TOKEN-->`; test helpers strip them.
- A marker's live payload `@N` counts from the start of its row.
- Behaviour change: an unchanged or moved row keeps its bindings, so its
  `on.Visible`, `on.Interval` and `on.SizeChange` do not start again and the
  timers of its effects keep running when another row changes.
- Anything the row model does not cover (the markup outside the rows
  changed, repeated keys, rows the parser moved, a morph that fails) takes
  the whole-region path of today.
- `/many` gains change kinds and its cost test measures each.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "Block comments", "Disposal of a body"; added "Rows
  rendered again alone".
