# Design

## Context

See proposal.md. Today the hub (`ui/livehub.go`) keeps per name one
generation (a random epoch and a frame counter), the time of the last frame
and one set of connections; a frame is addressed by name only. At connect
each name's chain runs with a stub `next` (`handsOn`, `ui/liveserve.go`), so
the context after the shard's middleware exists inside that stub. The marker's
`live=GEN` comes from `placedWords` (`ui/shardoptions.go`). The browser lists
the lowest generation of a name's instances (`browser/live.js`).

## Goals / Non-Goals

**Goals:** frames for one audience only; a page hidden across an
invalidation still renders when it connects; a bounded program-wide state;
the wire unchanged.

**Non-Goals:** values over the connection, arguments as the key, a shared
state between replicas (the application's bus calls `ui.InvalidateFor` in
each replica), any other public API.

## Decisions

1. **One kind of listener set.** `liveAudience` holds a set of listeners,
   its generation, the time of its last frame and a count of the frames
   that reached it. `liveName` embeds one, the shard's own (listeners
   without an audience), and keeps `audiences`, a map from audience to
   another, whose generation is 0 when the shard's applies. An audience
   exists while it has listeners or a generation. `release` deletes one
   left with neither; a frame for everyone clears every audience's
   generation and deletes those without listeners. A connection keeps the
   audience of each kept name.
2. **Every generation random**, the shard's own and an audience's alike:
   drawn from crypto/rand, 53 bits, never 0, never the one it replaces. A
   counter, even per shard, would let a visitor count frames written for
   others through the gaps; with no order there is nothing to count. The
   server compares generations for equality only.
3. **The browser's rule.** The page lists the generation all instances of a
   name share, else 0, which matches no generation (0 is never drawn), so
   the server sends a refresh frame.
4. **Bound per shard.** `liveName.owned` counts the audiences with a
   generation of their own, at most `liveMaxAudiences` (100 000, a variable
   for tests), so reaching the bound always frees it. One switch: an
   audience with a generation draws a new one; else below the bound it
   takes one and `owned` grows; else the shard drops its audiences'
   generations and draws a new one of its own without marking anyone, and
   the invalidated audience's listeners, when it still exists, are marked
   with it. Pages of other audiences render once at their next connect: an
   extra render, never a missed change, and at most one signal per 100 000
   fresh audiences of that shard.
5. **Rate per (name, audience).** The audience's own last time and trailing
   timer, as the shard's: a call within the interval arms a timer that
   frames the audience when no frame reached its listeners since the call
   (its frame count unchanged); an entry deleted meanwhile is made again
   with a generation. A frame for everyone counts as a frame of each
   audience, so it starts each audience's interval.
6. **Audience at connect** runs inside the stub `next` of `handsOn`, with
   its own recover, so a panic or an oversized audience refuses that name
   with its own log line and error-hook failure (kind `shard`), as a
   panicking chain does, without the chain's message.
7. **Audience at placement.** `placedWords` takes the context; a panic of
   `fn` propagates as a panic of the shard's own function would, and an
   audience over 256 bytes is an error of the placement, so the render
   fails as for any error of the shard's content. Falling back to the shared
   generation would hide a mistake.
8. **Option checks as Reconnect's.** `ui.Live` panics on `Audience` given
   twice and `ui.Audience` on a nil function, without the shard's name, as
   `ui.Reconnect` and `ui.Live` do for theirs.
9. **Misuse** goes through `misusedLive`, generalized to a message: one log
   line and one hook call per message, keyed by the message.
10. **Session change header** `X-Templstack-Live: reconnect`, set in the
    cookie writer, on any status, when the written cookies hold the session
    cookie set, or its deletion while the request carried one. A deletion
    without a carried session is no change, so an application that calls
    `ui.EndSession` on every anonymous request does not remake the
    connection. A start always counts: each makes a new token, so an
    application that starts a session on every request remakes the
    connection after every answer (documented). `stale.js` tells its
    listener (`onServerAnswer`) of every answer, with the response and
    whether it is a success; `navigatePage.js` of each page of the build it
    fetches. The browser acts on the header on any of them but the live
    connection's own answer, whose checks already saw the new session.

## Risks / Trade-offs

- [Bound] → other pages of a shard can tell that its bound was reached, once
  per 100 000 fresh audiences: call `ui.InvalidateFor` only for audiences
  that exist.
- [Other tabs, middleware cookies, other changes of audience] → wait for
  the connection's maximum age.
- [Sign-out] → frames of the old audience may arrive until the reconnect;
  they only cause renders, which see the signed-out session.
- [Several replicas] → no shared state: a page that reconnects to another
  replica renders once, as across restarts.
