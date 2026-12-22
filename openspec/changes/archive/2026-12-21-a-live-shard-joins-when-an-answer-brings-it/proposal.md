# Proposal

## Why

A branch was built without a change of its own. An application shows a live
shard only while some content is shown (a dialog, shown while a URL flag is
present) by rendering a plain shard whose answer holds it. The page's
connection followed the live shards that bound and unbound with such answers
already, but no scenario said so, and the docs gave no rule for content that
should exist only while shown.

## What Changes

- `live-shards` ADDED "A live shard that a shard's answer brings joins the
  connection": the live shard that a plain shard's answer brings is listed by
  the page, opening the connection when none is open and adding its name by a
  names update when one is; it leaves when a later answer renders it out, the
  connection closing when nothing live is left and the page making no update
  of zero names; a frame of the arrived shard renders it again, one after it
  left is ignored; a live shard that renders nothing still holds the
  connection, so content shown only for a while belongs inside a plain shard.
- Documentation only (no requirement): `docs/liveshards.md` says the same
  (near "Names changed in place").

## Impact

`browser/test/live.arrives.test.mjs` (seven tests, one scenario each),
`docs/liveshards.md`. The behaviour is `browser/liveConnection.js` (`decide`),
`browser/liveNames.js` and `browser/live.js`, unchanged. Specification only:
no code is changed here.
