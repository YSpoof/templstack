# Proposal

## Why

- A sign-in or a sign-out reached only the tab that did it and the live
  connections of the same server process that carried the old session. A tab
  connected to another replica, or with no session before a sign-in, showed
  the old account's live content until the connection's maximum age.
- The tabs of one browser can tell each other (`browser/tabChannel.js`,
  capability `browser-tabs`).

## What Changes

- New base module `browser/sessionNews.js`: a tab sends news when an answer
  says the session changed and when its document starts (the visitor's tag),
  over the channel `templstack:session`.
- A tab that takes news drops the pages it fetched ahead, makes its live
  connection again and asks every live shard and live resource again, on its
  own where no connection will frame them; a hidden tab when shown, a page
  from the back-forward cache too. The asks are spaced 1 s doubling to 30 s,
  and news never causes news: a request that news alone, or a change every tab
  was told of, causes is flagged, and its answer sends none.

## Impact

- No server change and no new exported name. A page restored from the
  back-forward cache now asks every live part again, not only what moved.
- What is not live, and pages without live parts, show the old account's
  content until the visitor acts.
- Without `BroadcastChannel`, behaviour is as before.
