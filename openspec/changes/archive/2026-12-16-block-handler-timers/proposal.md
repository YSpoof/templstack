# Proposal

## Why

"Disposal of a body" stopped every timer of the markup a block renders
again, while "Timers of ui.After belong to their part of the page" keeps a
handler's timers with the page across a shard's render. One rule fits both:
a handler's run belongs to the page.

## What Changes

- A handler's `ui.After` timer inside a block fires after the block renders
  again without its element, as inside a shard.
- Timers of an `Effect` and of the triggers the new content runs again still
  end with the body.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "Disposal of a body".
