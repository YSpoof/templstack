# Proposal

## Why

The re-check of layouts-stay-bounds found that a layout shard's request
under way across a page swap lands its older render afterwards, that a
failed request after a page swap leaves the old content for good, that the
content put in place reset the visitor's values and fired no event, and that
a second navigation of the same leave asked a layout's guard again.

## What Changes

- A layout shard's request under way counts as replaced: cancelled when the
  destination's content is put in place, aborted by the new request
  otherwise.
- A failed or refused request after a page swap shows the destination's
  placeholder.
- Content put in place keeps the visitor's values and is announced.
- One question per leave for a layout's guard.

## Capabilities

### Modified Capabilities

- `client-navigation`.
