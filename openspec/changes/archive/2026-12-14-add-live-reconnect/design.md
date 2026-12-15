# Design

## Context

`browser/live.js` holds one registry per document: the live instances, the
connection, and `retry`, the timer of the next attempt. `decide()` returns
early while `retry` is pending, so a page shown again only connects at once
because hiding it closed the wait. The wait after a loss is
`backoff({first: 1000, max: 30000}, n)`: up to 33 s with its random part.
Every runtime request that carries `X-Templstack-Request` (shard, procedure,
stream, live) passes `staleFetch` (`browser/stale.js`), which knows the
page's window. A navigation fetch (`navigatePage.js`, `fetchPage`) does not;
it reads `X-Templstack-Page` and compares it with the page's build.

## Goals / Non-Goals

**Goals:** a page shows the current state within a bound the application
sets after the server answers again; at once when the runtime learns it.

**Non-Goals:** a new event, a new attribute, a new marker word, shortening
the `capped` wait.

## Decisions

1. **The bound travels in the open frame**, `["open", [KEPT...], MS]`,
   written only when a kept shard has `ui.Reconnect`, MS the smallest.
   Alternative: a marker word `reconnect=MS` beside `live=GEN`. Rejected:
   both marker readers (`internal/render/markerparse.go`,
   `browser/shardMarker.js`) and the shared table would change, and the
   runtime would have to pass the word to `live.js`. The frame needs no
   marker change, and the server already knows the kept names, so "the
   smallest among the page's shards" is computed once. Cost: a page learns
   its bound from its first open frame; one whose first attempt fails waits
   by the default until a connection opens. A page always rendered by the
   server that answers its first connection, so this is rare.
2. **The bound is stored per shard name** in `ui/live.go` (a map filled when
   the shard registers, read by `openFrame`, called by `serveFrames`), not
   in the shard table of `ui/shard.go`. `ui.Reconnect` returns a
   `LiveOption`; `ui.Live` checks for a repeat and carries the bound in its
   `ShardOption` (`ms`), which `optionWords` records under the shard's name.
3. **Jitter below the bound**: `backoff(range, n, bound)` adds up to a tenth;
   when that passes the bound it subtracts it instead. Waits keep their
   spread at the cap and never pass it. The `capped` wait keeps its old
   formula (no bound).
4. **Early attempts** go through one function, `hurry()`: when a retry after
   `lost` is pending, the page is visible and no early attempt ran in the
   last second, it clears the timer and connects. Callers: the window's
   `online`, `visibilitychange`, `pageshow`, and the framework's answers
   (through `answered()`, decision 7). The attempt goes through
   `connect`/`ended` as any: a failure counts one more backoff step, so the
   backoff continues where it was. The waits after `capped` and `shutdown`
   are never shortened: the first is the server's request, the second
   spreads the pages of a restart.
5. **Successful answers reach live.js through `stale.js`**: `staleFetch`
   tells the window's answer listener on a 2xx answer; `onServerAnswer`
   (in `stale.js`) sets it; `live.js` sets `answered` for its
   document's window. `navigatePage.js` calls the same `serverAnswered` on a
   page answer of this build. `stale.js` imports nothing new, so no import
   cycle (`live.js` imports `procedure.js`, which imports `stale.js`).
   `runtime.js` is not touched.
6. **Failed instances ask again on open**: `live.js` reads the shard's state
   (`shardState(name, ctx).failed()` of `wire.js`, the state `Failed()`
   reads) for each instance when an open frame is accepted and pushes those
   with a failure, through the bounded queue of frame-caused requests.
7. **An answer of the server hurries only after a network error**: `live.js`
   records whether the last attempt got an HTTP answer (`reached`), and
   `answered()` calls `hurry()` only when it did not. A server that answered
   the live request with any status, or opened it before the cut, is known
   to be reachable: the live endpoint itself fails, as behind a proxy that
   answers it 502 or cuts it, and other requests answering 2xx is no news.
   Alternative: any 2xx answer hurries. Rejected: on a page with a polled
   shard that made about one live attempt per second per tab without end.
   `online` and the page shown hurry as before.

## Risks / Trade-offs

- A low bound on a public site makes every open page try that often while
  the server is down → documented; the bound is from 1 s, the default stays
  30 s, early attempts are one per second at most.
- A 2xx from something else than the framework on the same origin → only
  requests with `X-Templstack-Request` count, and a proxy does not invent
  2xx answers; the worst case is one extra attempt per second.
- A frame and the failed-instance push for the same instance in one open →
  the queue drops a repeat while waiting; one under way gets one follow-up,
  as for frames.
