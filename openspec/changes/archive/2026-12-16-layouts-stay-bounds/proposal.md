# Proposal

## Why

The audit of keep-layouts-on-navigation found where a page swap kept too
much: a layout's shard showing content of an earlier session, another
visitor's page, a layout's guard and leave work skipped on a fallback to a
document load and on back and forward, a layout's URL state drifting from
the address, a region the parser moved, and in-band boundaries in the frame
digest.

## What Changes

- A layout's shard whose content changed since its frame was rendered takes
  the destination's content, or asks again.
- No page swap for a page of another visitor.
- A fallback to a document load asks the layouts' guards and runs their
  leave work; back and forward ask every guard up front.
- A layout's URL state takes the new address's values.
- A region whose comments stand in a table or select is none.
- The frame digest hashes each section after its length.

## Capabilities

### Modified Capabilities

- `client-navigation`, `page-rendering`.
