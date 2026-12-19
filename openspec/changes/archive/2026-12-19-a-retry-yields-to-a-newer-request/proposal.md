# Proposal

## Why

Reads asked again after a network failure (`reads-asked-again-after-a-network-failure`)
and a refresh that covers its turn (`refresh-covers-its-turn`) were written
and tested apart. Tested together, three things were wrong or unpinned:

- A live frame that arrived while a shard's retry waited was queued behind
  the retry, as behind a request under way: the page showed nothing new for
  up to the retry's wait.
- A resource read's retry went on for a set that nothing shows any more (a
  page the visitor left), and reported its failure over the content shown.
- How a retry meets a change of an argument, a `Refresh()`, a ride, a poll
  and the debounce had no scenario.

## What Changes

- A request waiting between two tries is not a request under way: a change of
  an argument, `Refresh()`, a live frame and a call that carries the instance
  send their own request at once (after the delay for a change of a debounced
  shard) and drop the waiting retry. A frame that arrives while a try is in
  flight follows it once, as it follows any request (`browser/shardSend.js`
  `resting`, `browser/shardTiming.js` frame handling).
- An argument that changes and changes back during the retries is covered by
  the retry; after the retries are used up a change away and back sends again.
  A retry's waits are its own, never the debounce; a poll is neither doubled
  nor stopped by a retry. A retry already set to send the old values still
  goes during a debounce (pinned, as a request already in flight).
- A resource read is retried only while something reads its set: a set nothing
  shows or waits for leaves the cache, is not retried, reports no failure over
  the content shown, and is read anew when shown again
  (`browser/resource.js` `request`).

## Impact

`browser/shardSend.js`, `browser/shardTiming.js`, `browser/resource.js`;
specs `shards`, `live-shards`, `single-flight`, `resources`.
