# Proposal

## Why

A view with no code group is named by the hash of its text, so the views of two
route trees whose texts are equal (a static page's) have the same module name.
The index from a name to a view kept one of them, chosen by map order: the
other tree's request for that module was answered 404, and its pages went to
the server's render instead of the browser's (found by the differential test,
whose landing tree runs beside the drift tree).

## What Changes

- The index from a module name to its views keeps every view of that name.
- `view-X.js` is answered, to a request of a tree, with the view of that name
  that the tree serves; never with another tree's view, which the tree would
  refuse.

## Capabilities

### Modified Capabilities

- `page-views`: where views are served, for views of equal text in two trees.

## Impact

`ui/view.go` (`viewsNamed`, `treeSet.viewNamed`, `serveView`).
