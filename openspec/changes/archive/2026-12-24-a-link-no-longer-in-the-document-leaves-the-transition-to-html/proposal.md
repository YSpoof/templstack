## Why

The marks that decide a navigation's view transition are read when the page
is swapped. A link that its own handler took out of the document (a menu or a
dialog that closes) has no `html` element above it by then, so its navigation
ran without a transition although `html` asks for one.

## What Changes

- A link or form no longer in the document counts with the marks left on it
  and around it; the `html` element decides the rest, as for a navigation
  without a link. `off` anywhere still wins.
- For a link in a shadow tree the marks above its host count, as its other
  attributes do: the walk went no further than the shadow root.

- The value `paths` of the mark starts no transition for a navigation within
  one path (one that would carry `same`): stilling it in CSS still made the
  browser capture both states, during which the page takes no pointer.
  **BREAKING** for a page that used `paths` as an arbitrary value.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `client-navigation`: MODIFIED "View transitions are opted in" and "When no
  view transition starts".

## Impact

`browser/transition.js` (`optedIn`, `aroundSwap`), `docs/transitions.md`
("Who decides").
