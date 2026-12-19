# Proposal

## Why

An application saw a debounced shard send two identical requests: an effect
changed one of the shard's arguments (a sort) and called `Refresh()` in the
same function. The refresh's request left at once and carried the new value,
since a queued request reads its arguments when it is sent; but the shard's
argument binding ran afterwards in the same update, armed the debounce, and a
second request for the same values left after the delay (2 s later).

## What Changes

- A refresh covers the argument changes of its own turn. A shard remembers
  the argument values of the latest request it sent while that request is
  under way or its answer is shown; a change of an argument arms no debounce,
  and sends nothing, while a request is queued (it reads the values when it
  leaves) or the latest one sent carries the current values. A later change
  waits as before; a change that brings back the values of that request ends
  the wait without a request. `Refresh()`, polling and live frames always
  send, as before. A request sent inside a procedure's call (`ui.Refreshes`)
  covers no change: its answer may carry no content of the shard.
- A debounced resource already sends a want of its turn with the refresh:
  tests pin it.

## Impact

`browser/shardSend.js` (`requestBody`, `send`, `covered`, `forget`),
`browser/shardTiming.js` (`changed`, `ride`, `endWait`),
`docs/shardoptions.md`, `docs/resources.md`.
