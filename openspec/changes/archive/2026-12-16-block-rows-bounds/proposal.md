# Proposal

## Why

An audit of lists of rows found silent wrong results: rows in SVG or MathML
inside an HTML block parsed as HTML, a list inside `Keep` shifting which
live lists the other lists bound, server rows taken for the first run's when
a value changed during the bind, and a render with repeated keys recorded.
A count beside the rows sent every add and remove down the whole path.

## What Changes

- A list's rows are parsed in the context of the list's parent; a row of
  another namespace than the one it replaces renders the block whole.
- A list inside an element kept whole renders the block whole.
- The first run records the server's rows only when every signal it read
  holds its declared value, the rows' keys match and the development check
  found no difference.
- A render whose keys repeat is not recorded.
- Markup outside the rows that changed is morphed around the rows, which
  keep their fast path, unless a list's comments leave its rows.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "Rows rendered again alone".
