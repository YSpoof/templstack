# Proposal

## Why

The audit of single flight found that a ride released without an entry
dropped the instance's own pending work (a change queued, a debounced
change, a request under way), that the order between the code after an
awaited call and the riders' content held only by microtask counts, and
that the JSON answers that carry HTML lacked `nosniff`.

## What Changes

- A released ride sends the work it took over as the instance's own
  request.
- The riders of an answer land in a task of their own, after the code that
  awaits the call ran up to its next wait.
- The answers that carry shard content are sent with
  `X-Content-Type-Options: nosniff`.

## Capabilities

### New Capabilities

### Modified Capabilities

- `single-flight`: instances without an entry; the order of a handler and
  the riders; the header of the answers.

## Impact

- Browser runtime: `shardSend.js`, `shardRefresh.js`. `ui`: the envelope
  writer. Docs: `docs/singleflight.md`.
