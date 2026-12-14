# Design

## Context

`bindShard` (`browser/runtime.js`) watches a shard's signal arguments and
calls `queue()`, which coalesces the changes of one flush into one request
and aborts an older request when a newer one goes out. `add-shard-refresh`
added `Refresh()` through the same `queue()`; `add-shard-defer` added a
marker word list between the instance and the payload
(`browser/shardMarker.js`, `browser/testdata/shards.json`), the `defer` word
and `ctx.loadFetch`, the fetch that leaves navigation's prefetched pages
alone. `add-pending-state` counts an instance busy from the queue to the
answer. A parallel change gives procedures a policy as an optional last
argument of an option type, `ui.NewProc1(name, fn, ui.Drop)`.

Status: **decided** as recommended (project owner); open questions at the
end, built on the recommendations.

## Goals / Non-Goals

**Goals:** one request for a burst of keystrokes; a shard that follows server
data on its own without wasting requests in a hidden tab; deferred parts that
load only when seen; bounded timers, observers and requests per page; no
change for shards without options.

**Non-Goals:** "not modified" answers, throttling, per-placement options,
options for procedures.

## Decisions

### 1. Options at registration, an optional last argument

```go
var results = ui.NewShard1("hello.results", Results, ui.Debounce(300*time.Millisecond))
var stats = ui.NewShard0("hello.stats", Stats, ui.Every(5*time.Second))
var feed = ui.NewShard0("hello.feed", Feed, ui.Every(10*time.Second), ui.Debounce(200*time.Millisecond))
```

`NewShard0` to `NewShard3` take `options ...ui.ShardOption` after the
function, in the style of the procedures' policy. `ui.Debounce(d)` and
`ui.Every(d)` return a `ShardOption`; it is a struct with unexported fields,
so only they make one. Reason: when a shard asks is a property of what it
shows (a search, a live counter), the same wherever it is placed; and an
option of the registration costs no change to `Component`'s arguments.
Rejected: options per placement (`results.Component(q).Debounce(...)`, a
second way to say the same, and a `templ.Component` has no methods to add);
a `ShardOptions` struct (a zero value with unclear meaning).

Out-of-range durations panic in `Debounce`/`Every`, so the mistake shows when
the program starts; one kind given twice panics in `NewShard*`, naming the
shard.

### 2. How the options reach the browser: marker words

Every start comment of a shard with options carries them as words after the
placement word: `ts# TOKEN hello.results 1 debounce=300 [..]`,
`ts# TOKEN hello.feed 2 defer debounce=200 every=10000 []`. Order: `defer` or
`lazy`, then `debounce`, then `every`; values in whole milliseconds. Words
are written in a page render and in a render again alike, so a nested
shard's instance keeps its options after its parent renders again. A shard
without options writes no word: today's markers stay byte-identical.

Reason: the instance already reads its marker; the registration's options
would otherwise need a second channel (a table in `exprs.js`, a header).
The marker carries the page's token, so data cannot add or change options
(fail closed: a word the runtime does not know, a duplicate, or a number out
of range makes the marker malformed). Rejected: the options in the payload
(the payload is the arguments, read by the server too); a registry script
(a new asset and a name lookup for a few words).

The word grammar and the limits are pinned in `browser/testdata/shards.json`
(`limits`: `debounceMaxMs` 10000, `everyMinMs` 1000, `everyMaxMs` 86400000),
read by the Go writer's test, the option constructors' test and the
runtime's reader.

### 3. Debounce

A change of a signal argument starts (or restarts) a timer of the debounce
delay; when it fires, the instance queues its request, which reads the
current values: latest values win as before. Changes of one flush are one
change. The signal itself, and every binding that reads it, update at once:
only the request waits. A request under way is not aborted by a change; it is
superseded when the next request goes out, as today, and its answer is
ignored once a newer request is out.

- `results.Pending()` is true from the change, not from the request: the
  shown content is stale from the moment the input changed. A spinner bound
  to `results.Pending()` therefore shows while the visitor types and until
  the answer for the last keystroke is shown; one that should show only
  during the request is not offered (rejected: a third state the vocabulary
  would need to name).
- `Refresh()`, a deferred or lazy load, polling and the follow-up request
  after a kept value are not debounced: they go out in the next flush and
  cancel a waiting timer, since their request carries the latest values.
- Maximum 10 s, minimum 1 ms; zero or less panics. Reason for the maximum: a
  longer delay looks like a broken page.

### 4. Polling

`ui.Every(d)` renders each instance again `d` after its last request ended
(an answer, a failure or a refusal), so requests never overlap and a signal
change or `Refresh()` restarts the interval. The timer:

- is paused while `document.visibilityState` is `hidden`: a poll that comes
  due while hidden is sent when the document becomes visible again;
- after a failed request doubles the wait, up to 8 times `d`; a success
  returns to `d`;
- stops after an answer with a 4xx status other than 408 and 429 (signed
  out, gone, refused) until the instance's next argument change or
  `Refresh()`: a tab left open after sign-out would otherwise poll for ever,
  with one console error per poll (review finding, decided);
- comes the first time up to a tenth of `d` later, by a random part, so the
  instances of many tabs, and of one page, do not poll in step (review
  finding, decided);
- is cleared, and its `visibilitychange` listener removed, when the
  instance's owner is released (its part of the page replaced, the page left);
- starts after a deferred or lazy shard's first load, not before it.

A poll is the ordinary request of a render again, sent through
`ctx.loadFetch`: it changes nothing on the server, so it keeps navigation's
prefetched pages, as a deferred load does. `Pending()` is true during a poll
(it is a request under way); `Failed()` follows its outcome.

Minimum 1 s: a shorter interval is a denial of service on one's own server.
Maximum 24 h, the timer's range with margin.

An unchanged answer costs one render on the server and a morph that changes
nothing in the browser. A cheap "not modified" answer (a digest of the
content sent with the request, 304 when equal) would save the transfer and
the morph but not the render, and adds a header pair to the protocol:
recommended for later (question 2).

### 5. Lazy placement: `Lazy`, a sibling of `Defer`

`@results.Lazy(args..., fallback)` places the shard as `Defer` does, with the
word `lazy`; the browser loads it when the fallback comes within 200 px of
the viewport. Reason for a method rather than an option of `Defer`: `Defer`'s
last parameter is the fallback, so an option there would need a second form;
and "lazy" describes where the shard is placed, not the shard (the same shard
may be deferred at the top of one page and lazy at the bottom of another).

- The runtime observes the first element between the shard's comments (the
  fallback's), with one `IntersectionObserver` per lazy instance, disconnected
  at the load or when the owner is released. A fallback without an element
  (nil, or text only), or a browser without `IntersectionObserver`, loads like
  `Defer`. The documentation asks for a fallback element with the expected
  height.
- Before its first load a lazy instance ignores `Refresh()` and argument
  changes as requests: nothing is rendered that could be stale, and a
  procedure that names a shard would otherwise load every unseen lazy
  instance at once (review finding, decided). The load when it comes near
  carries the values of that moment.
- Inside a render again `Lazy` renders like `Component`, as `Defer` does
  (decision 6 of `add-shard-defer`): content already on screen does not turn
  into a fallback again.

### 6. Browser layout

`bindShard` keeps the request itself (`send`, `queue`, the state); a new
module `browser/shardTiming.js` decides when to call `queue()`: it receives
the marker's words, the instance's comments and owner, and the functions to
queue a request (quiet or not) and to mark the instance waiting, and gives
back `changed()` (a signal argument changed), `now()` (a refresh), `bound()`
(at the end of binding) and `ended(ok)` (a request ended). Every timer,
listener and observer it creates is released with the owner.

### 7. Bounded work

Per instance at most one debounce timer, one poll timer, one
`visibilitychange` listener and one observer; instances are bounded by the
shard limits already in force (`render.ErrShardNesting`). No request is ever
sent while one of the same instance is under way because of a poll.

### 8. Generator

`templstack generate` finds a shard's component as the last argument of
`ui.NewShard*`; with options it is the second. The rule becomes "the second
argument", which is the same for calls without options.

### 9. Tests

Go: option constructors (limits from the shared table, panics), duplicates,
words in the marker for `Component`, `Defer`, `Lazy` and in a render again,
no word without options (byte-identical). Generator: golden case of a shard
registered with options. Node with `mock.timers`: a burst of changes sends
one request after the delay; `Pending()` from the change; `Refresh()` skips
the delay; polls at the interval, never overlapping, paused while hidden and
sent on becoming visible, backing off after failures, stopped on release;
lazy loads when the fake observer reports an intersection, loads at once
without an observer or element, disconnects on release; the reader refuses
out-of-range numbers. Headless Chrome: a debounced search sends one request
for a burst of keystrokes; polling pauses while the document is hidden; a
lazy shard waits below the fold. Chrome under `--dump-dom` renders no frames,
so `IntersectionObserver` never reports there: the load when near is tested
in node only.

## Risks / Trade-offs

- [Older runtime] A marker with option words is malformed for an older
  runtime: the shard's content stays as rendered and never renders again. →
  A page and its runtime come from one build; navigation to a page of
  another build loads a document.
- [Polling cost] Every visible tab polls. → Minimum 1 s, paused while
  hidden, backoff after failures, documented in `docs/security.md`.
- [Spinner during typing] `Pending()` is true while the visitor types. →
  Documented; it is the honest state of the content.

## Migration Plan

Additive. Rollback: drop the options; the markers return to today's form.

## Open Questions

All **decided** as recommended (project owner, 2026-12-12).

1. **Where options go: registration or placement?** Decided: registration,
   an optional last argument of `NewShard*` (decision 1).
2. **A "not modified" answer for polls now?** Decided: later; the morph of an
   unchanged answer changes nothing, and the server renders either way.
3. **`Pending()` during the debounce wait?** Decided: true from the change
   (decision 3).
4. **Lazy as `Lazy` or an option of `Defer`?** Decided: `Lazy`, a sibling of
   `Defer` (decision 5).
5. **Limits:** Decided: debounce at most 10 s; polling at least 1 s, at most
   24 h; backoff up to 8 times the interval.
6. **Does a poll keep navigation's prefetched pages?** Decided: yes, it goes
   through `ctx.loadFetch` like a deferred load (decision 4).
