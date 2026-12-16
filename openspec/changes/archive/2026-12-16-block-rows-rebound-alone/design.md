# Design

## Measured before

`/many`, one render again of the same 1000 rows at a CPU four times slower:
247 ms, of which parse 20, dispose 9, morph 140, bind 67 (96 %); the
function 4 ms. The cost is in the work per row, not in the function.

## The unit: a row of a row list

A `for` of a block is a row list when it stands in the block's own builder
(not in a component's function, whose Go other renders share), not inside
another `for` of the block, its body after the white space at its ends is one
element or one call of a component of the file whose body is one element,
and templ writes no space after each row (`spaceBetween(row, next)` false).

## Marking rows

The generated function writes `b.list(keyed)` before the loop,
`b.row(o.length, KEY)` and `b.rowEnd(o.length)` around each row (replacing
the `b.enter`/`b.leave` of row state), and `b.listEnd()` after. Each row has
its own live list: `@N` counts from the row's start, so a row's markup does
not depend on the rows before it. The function still returns the whole
string; the skeleton is the markup with each row's range cut out.

## Unchanged

A row is unchanged when its markup string is equal and its live entries
are: the same reference and function, and the same captures, compared by
value for plain data (arrays and plain objects holding no function: decoded
values and translated code never mutate in place) and by identity for
anything else (signals, procedure, shard, form and ref objects, which carry
functions). `Object.is` decides scalars: `-0` and `0` differ.

## Row boundaries

One comment pair per list instance (78 bytes with a token, nothing per row):
the first walk finds rows before the function ran, an empty list has a place
for its first row, every row has a previous and a next sibling.

## Per render

The skeleton and its live list must be equal, the lists as many, keys
unique; then rows are classified (keep, change, add, remove), the changed
and added rows parsed in one parse through `renderedHtml`, removed rows
disposed and removed, changed rows disposed and morphed in their range, the
order made by moves, changed and added rows bound under a new owner each.
Any failed condition, or a throw during the update, takes the whole-region
path, which rebuilds the record.

## Fallback

The whole-region path is today's code: it disposes the block's content owner,
under which every row owner lives.
