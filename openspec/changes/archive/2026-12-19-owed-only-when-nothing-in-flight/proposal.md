# Proposal

## Why

`owed-requests-and-rules-redirects` made what arrives during a debounced wait
(a poll that came due, a shard shown while a poll was due, a live frame) owed to
the wait, which sent its request although a change back covered the values.
That also holds when a request is really in flight: its end schedules the next
poll and follows a frame once, so the wait owed nothing, and the change back
sent a request that carried nothing more. The wait now owes only what no
request in flight carries.

The requirement on the values a shard remembers as sent named `cancel`, a
placement that forgets the instance and the owner's release, but had no
scenario for them.

## What Changes

- What arrives during a debounce wait is owed only when no request is in
  flight (under way and not waiting between two tries). With a request in
  flight a poll sends nothing, that request's end scheduling the next poll,
  and a frame follows that request once; a change back to covered values then
  sends nothing and aborts nothing.
- A wait's request that replaces the request in flight carries the frame that
  was to follow the replaced request: nothing is sent after it for that
  frame, and each frame's completion is reported exactly once.
- A request in flight that fails and rests while a poll is due: a change back
  sends nothing; the retry carries the poll and its end schedules the next.
- Scenarios for the values forgotten by `cancel`, a placement that forgets
  the instance, and the owner's release followed by a new instance: the
  values sent are sent again on a change to them, and a late answer of the
  abandoned request is not shown.
- Pinned limit: `cancel` during a wait with a frame pending sends the frame's
  follow-up at the cancelled request's end, which the wait's request then
  replaces: one redundant request.

## Impact

`browser/shardTiming.js` (`owed`, `inFlight`, `ask`, `pushed`, `sendWaiting`);
specs `shards`, `live-shards`. The module splits of `resource.js` and
`docs/templates.md` name nothing a spec names.
