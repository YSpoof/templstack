## Why

An application reported a regression of the session news across tabs: a tab
nobody had touched navigated to the login page after a sign-out in another
tab. The news makes it ask its live parts again, a guard answers the
anonymous request with a redirect, and the runtime followed it. Tabs did
navigate on their own before the news existed (polls, frames, lost
connections); only what the news added must not.

## What Changes

- The redirect of a request that only another tab's news caused is not
  followed: the content stays until the visitor acts. Development mode says so
  once per part.
- Everything a tab asked before it heard other tabs has its redirect followed
  as before, this tab's own session change included.
- What follows from the news stays the news': a connection made again for the
  answer to such a request, the first frames on it, and an ask made again for
  the failure of one.
- A request's cause is two bits: do not follow, do not tell the other tabs.
- A shard argument, refresh or resource fetch that an `Effect` makes of a news
  answer is now flagged too.
- The requirement on another tab's news states why a page restored from the
  back-forward cache knows no tag, and what that costs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `live-shards`: ADDED "What only another tab's news makes a tab ask never navigates it"; MODIFIED
  "What a tab does with another tab's news", "Requests whose answers are no
  news", "News is spaced and causes no news".
- `shards`: MODIFIED "Shard redirects in the browser".
- `resources`: MODIFIED "Failed resource requests".
- `procedures`: MODIFIED "Redirected calls in the browser".
- `browser-runtime`: MODIFIED "Stream redirects and pending state", "Planned
  ends restart quietly", "Falling back to a direct stream".
- `client-navigation`: MODIFIED "A redirect answer is never dropped".

## Impact

Browser runtime only (`browser/stale.js`, `liveConnection.js`, `live.js`,
`shardSend.js`, `shardTiming.js`, `resource.js`, `procedure.js`,
`liveStreams.js`, `streamRestart.js`, `wire.js` and their neighbours); no API or wire change. A tab nobody
touches can still be led to the login by a poll, a server frame, a lost
connection or what later code asks (`docs/sessions.md`, What navigates a tab
nobody touched).
