# Proposal

## Why

The seed rules of "The page's State is kept across a navigation that changes a
render key" now have a test, `TestStateSeedRules`, and it shows two lines of the
requirement wrong or missing: the generator refuses a `Query` whose key is not
a constant of type string, so "a key whose name is not a constant" does not
restart a `State`; and a `State` that another `State`'s seed reads starts again
too. The children fix also landed (`Repeated`, `Cut`, `Whole`, `keepRepeat`).

## What Changes

- `url-state` MODIFIED "The page's State is kept across a navigation that
  changes a render key", whole: the non-constant key is removed from the list
  of what restarts a `State`, the read `State` is added, one scenario for each
  seed rule group names `TestStateSeedRules`, and the exits scenario and the
  KeepServer scenario list the children rows and `keepRepeat`.

## Impact

- Specs: `url-state`. Code: none.
