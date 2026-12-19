# Proposal

## Why

Two late pieces were built without a change of their own, after
`refresh-covers-its-turn`, `a-retry-yields-to-a-newer-request` and
`cross-site-before-the-method` were written.

Shards: an application-style test of a covered argument change found the
values a shard remembers as sent wrong in four places. A change covered by a
request sent nothing even when a poll or a live frame had been skipped for
the same debounced wait, and was lost when the change was undone; an aborted
or cancelled request, or one refused as too large, still counted as covering
its values, so asking for them again sent nothing; a frame sent in a resting
retry's place was followed by a redundant request for the frame it took
over; and a forced resource read, which nothing shows, lost its retry.

Routing: `ui.Rules` answered another spelling of a path with its own 307, and
a path of a redirect rule with the rule's redirect, before any cross-site
check, so a cross-site unsafe request got a redirect there and the one 403
elsewhere.

## What Changes

- A change of an argument that a request covers sends nothing only when
  nothing else was folded into its debounce wait: a poll that came due, a
  shard shown while a poll was due, or a live frame that arrived during the
  wait is owed, and the waiting request is sent although the values are
  covered; polling goes on afterwards.
- The values a shard remembers as sent are those of a request whose answer
  will be shown or was shown: forgotten before any request is aborted, by
  `cancel`, `forget`, a ride, the owner's release and a request refused as
  too large; a late answer of an aborted request is not shown and remembers
  nothing.
- A frame sent in a resting retry's place takes over the follow-up an earlier
  frame asked for; a frame while a debounced shard's retry waits is sent at
  once.
- `Refresh()` during a try aborts it on a shard; on a resource the try is
  kept and its answer ignored. A forced read and a handler's read keep their
  retry while nothing shows the set.
- A cross-site unsafe request to a path in another spelling and to a path a
  `ui.Rules` redirect rule matches gets the one 403 before any redirect.

## Impact

`browser/shardSend.js`, `browser/shardTiming.js`, `browser/resource.js`,
`ui/rules.go`, `ui/slash.go`; specs `shards`, `live-shards`, `resources`,
`routing`.
