# Proposal

## Why

Two applications need the server to change what open pages show without a
call from the page: a local tool that runs jobs and shows their progress in
every open window, and a desktop application whose phone page (a second
route tree on a plain HTTP LAN listener) uploads photos that must show on
the desktop page. Today the only way is `ui.Every`: one render and one morph
per tab and interval, also when nothing changed, an interval fixed at
registration, changes seen up to one interval late, and no way to tell pages
that the server is stopping.

## What Changes

- **Server push by name.** New shard option `ui.Live()` and
  `ui.Invalidate(shard)`, callable from any goroutine with no request at
  hand. A visible page that shows live shards holds one connection,
  `POST /_templstack/live`, listing their names with the generation it last
  saw of each. `Invalidate` writes the name and its new generation to every
  connection that kept it; the page then asks for that shard again with an
  ordinary shard request, so middleware and rendering stay those of a shard
  request. Only names and generations travel, never content.
- One connection per visible page: a page closes it when
  `document.visibilityState` turns `hidden` and connects again when shown.
  At connect the server sends a refresh frame for each name whose
  generation moved, so a page renders exactly what changed while it was
  hidden or disconnected.
- At connect, each name passes the tree check and its shard's middleware
  chain, run as for a request to that shard; the first frame lists the
  names kept. After 10 minutes the server asks for a planned reconnect, so
  the checks run again. The connection sets no cookie but a session
  deletion.
- Every end has a cause from a closed list (`reconnect`, `capped`,
  `refused`, `shutdown`, `lost`, `hidden`), shown on the page and in the
  server's log. Check refusals are final for the page; 429 and 503 retry
  slowly; a lost connection retries from 1 s to 30 s. Live connections end
  when `http.Server.Shutdown` starts; a documented recipe ends a local tool
  so that every visible page learns it.
- Fixed limits: 1000 connections in total, 64 names per connection, at
  most one frame per shard per 100 ms, 4 frame-caused requests under way per
  page. `ui.Invalidate` of a shard that is not live panics in development
  mode and tests, and logs and reports otherwise.
- **Poll interval chosen by the render.** `@ui.PollIn(d)` inside a shard
  registered with `ui.Every` sets the wait before the next poll through the
  answer header `X-Templstack-Poll`; zero stops polling until the next
  refresh.
- **Unchanged answer without a body.** Every successful shard answer
  carries `X-Templstack-Digest` (token and the render's own nonce
  normalized). The browser sends the digest of the last answer it applied
  when the instance's values did not change since; the server answers `204`
  with the digest when the new render is the same. The render runs; the
  transfer, the morph and `templstack:shard` do not.
- New example `examples/live`: a job whose progress shows in two windows,
  with a stop button that follows the quit recipe.

Not in this change, each left open by the design: a connection shared by the
tabs of a browser; an audience key (`ui.Key`, `ui.KeyFrom`); `ui.AtMost` and
configurable limits (per session, per address); an idle pause; sharing the
connection with the development event stream; ending streams at shutdown
(`add-lasting-streams`).

## Capabilities

### New Capabilities

- `live-shards`: the live option, generations, `ui.Invalidate` and its
  misuse, the rate floor, the connection and its checks, kept names,
  cookies, frames and causes, the maximum age and planned reconnects, the
  total limit, dead clients, the read timeout, shutdown, and the browser's
  side: visible pages only, the back-forward cache, refresh on a frame and
  what moved, the request bound, reconnecting, refusals, a server that does
  not come back.

### Modified Capabilities

- `shards`: `ui.Live` among the options; polling at an interval the render
  chooses (`ui.PollIn`, `X-Templstack-Poll`); the digest of an answer and
  the unchanged answer.
- `browser-runtime`: the marker word `live=GEN`; a refresh caused by a push
  leaves the busy mark; no `templstack:shard` for an unchanged answer.
- `tree-isolation`: a live connection keeps only shards of its handler's
  tree; `ui.Invalidate` reaches the connections of every tree.

## Impact

- Code: `ui` (new `live.go`, `livehub.go`, `liveserve.go`, `shardpoll.go`;
  `shardoptions.go`, `shard.go`, `shardserve.go`, `assets.go`, `session.go`
  for the development warning, `failure.go` for kind `live`),
  `internal/render` (the poll ask, the shard name and live flag of a scope),
  `browser` (new `live.js`; `runtime.js`, `shardTiming.js`, `shardMarker.js`,
  `embed.go`), the shared tables `browser/testdata/shards.json` and
  `browser/testdata/protocol.json`, new `examples/live`,
  `internal/integration`.
- Docs: `docs/shards.md`, `docs/server.md`, `docs/security.md`,
  `docs/reference.md`.
- Wire: new path `/_templstack/live`, new headers `X-Templstack-Poll` and
  `X-Templstack-Digest`, a `204` shard answer without a redirect header, the
  marker word `live=GEN`.
- The error hook can be told of a failure with a nil request (kind `live`).
- No new dependency; nothing breaks: a program without `ui.Live` and
  `ui.PollIn` opens no connection and gets the same answers plus the digest
  header.
