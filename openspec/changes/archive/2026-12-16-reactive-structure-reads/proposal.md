# Proposal

## Why

The capture rule counted any use of a struct it did not name as reading
every field: a list passed to a helper that took only its length, an alias,
a filter or a comparison published every field of every element.

## What Changes

- Only field selectors read fields: in the block, in the components it
  calls and in the bodies of the package's functions they call, followed
  transitively; a function of another package reads nothing.
- A struct counts as read whole only when a handler or effect of the block
  hands it to a call.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "A block publishes only what it reads".
