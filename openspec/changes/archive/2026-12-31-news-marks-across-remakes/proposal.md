## Why

Another tab's news could still navigate a tab nobody touched: a connection
made again for what followed from the news (a stale attach of a stream it cut,
a refused update of the names its content caused) counted as the tab's own,
and an attempt that something before the framework answered counted as a loss.
A wrapper's HTTP redirect of the live request was followed or a network error.

## What Changes

- A connection made again for a stale attach of a stream news cut, or for a
  names update of news content that the server answered below 500, is made for
  the news; no answer or a 5xx stays a loss.
- An attempt for news that the server answered below 500 is no loss for the
  restarting streams, and the next attempt is the news' too.
- The live request follows no HTTP redirect: it shows `lost`, navigates
  nothing and is retried after 1, 2, 4, 8 s and so on.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `live-shards`: MODIFIED "The live connection request", "What only another
  tab's news makes a tab ask never navigates it".
- `browser-runtime`: MODIFIED "Stream redirects and pending state".

## Impact

Browser runtime only (`browser/live.js`, `liveStreams.js`,
`liveConnection.js`); no API or wire change. `docs/sessions.md` says it.
