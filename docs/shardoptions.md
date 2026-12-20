# When a shard asks: debounce, polling, lazy loading

Options after the function of `ui.NewShard0` to `ui.NewShard3` say when the
browser asks; they hold wherever the shard is placed:

```go
var results = ui.NewShard1("shardoptions.results", Results, ui.Debounce(300*time.Millisecond))
var clock = ui.NewShard0("shardoptions.clock", Clock, ui.Every(time.Second))
```

- `ui.Debounce(d)`, from 1 ms to 10 s: a change of a signal argument waits `d`
  without a further change before the request goes out, so a search field
  bound to the argument sends one request for a burst of keystrokes. The signal
  and everything that reads it update at once; only the request waits, and it
  carries the latest values. `results.Pending()` is true from the change: a
  spinner bound to it shows while the visitor types and until the answer for
  the last keystroke is shown. `Refresh()`, a deferred or lazy load and polling
  do not wait. `Refresh()` ends a change's wait: its request carries the latest
  values, and a change of an argument made in the same handler is covered by
  that request, before or after the call, so no second request follows. A change
  made later waits as any does; one that brings back the values of the request
  last sent, while that request is under way or its answer is shown, sends
  nothing. A procedure that renders the shard with its answer (`ui.Refreshes`)
  does not cover a change in this way: a change of an argument in the handler
  of its call may still be followed by one request after the delay. Without
  `ui.Debounce` a change waits as if `d` were 0: its request leaves once the
  task is over, after every listener of the event (`docs/handleroptions.md`).
- `ui.Every(d)`, from 1 s to 24 h: each instance on the page renders again `d`
  after its last request ended, so requests never overlap and any other
  request restarts the interval. The first poll comes up to a tenth of `d`
  later, by chance, so tabs and instances do not poll in step. No poll goes out while the document is
  hidden; one that came due goes out when it shows. After a failure the wait
  doubles, up to 8 times `d`, and returns to `d` after a success. An answer
  with a 4xx status other than 408 and 429 (signed out, gone) stops the
  polling until the next argument change or `Refresh()`. A released
  instance (its part of the page replaced, the page left) stops. A poll keeps
  navigation's prefetched pages, as a deferred load does. The render can
  choose the next wait (`ui.PollIn`, below); an unchanged answer comes
  without a body ("Unchanged answers").
- `ui.Live()`: the server renders the shard again on every visible page that
  shows it when it calls `ui.Invalidate(s)`, from any goroutine
  (`docs/liveshards.md`).
- Each kind at most once; out-of-range values panic when the program starts.

`@comments.Lazy(post, Placeholder())` places a shard like `Defer`, but loads it
when the fallback's first element comes within 200 px of the viewport. Give
the fallback an element with the height the content will have. A fallback
without an element, or a browser without `IntersectionObserver`, loads at
once, as `Defer` does. Before its first load a lazy shard ignores
`Refresh()` and changes of its arguments (nothing is shown that could be
stale); its load carries the values of that moment. Inside an element that
is not shown (`display: none`, or one that state hides with `hidden?={ … }`:
a closed tab, a collapsed panel) the fallback has no box and does not come
near the viewport: the shard loads when the element is first shown, once, and
stays mounted afterwards: the way to show a shard by client state
(`docs/migrationrecipes.md` 3.24); use `Defer` to load it while hidden. One
way it never loads: the runtime watches the
fallback's first element as it was bound, so code that replaces that element
(a script of the application, a widget that rebuilds it) leaves it watching
a removed node: keep the fallback's first element in place. Inside a render again `Lazy` renders like `Component`. A
polled lazy or deferred shard starts polling after its load.

The options travel as words of the shard's start comment (`debounce=300`,
`every=5000`, `lazy`, and `live=GEN`, the live shard's generation); a shard
without options writes the same comments as before.

### When the render chooses: `ui.PollIn`

[`ui/shardpoll.go`, `browser/shardTiming.js`]

`@ui.PollIn(d)` in a polled shard's render asks for the next poll in `d`, so
a shard polls fast while a job runs and stops when it is done:

```templ
templ Cards() {
	if jobs.Running() {
		@ui.PollIn(time.Second)
	} else {
		@ui.PollIn(0)
	}
	...
}
```

It renders nothing; the answer carries `X-Templstack-Poll: MS`. A positive
`d` below 1 s counts as 1 s, above 24 h as 24 h, then is rounded to
milliseconds; of
several asks the shortest positive one counts, zero only when every ask was
zero. Zero stops polling until the shard's arguments change, `Refresh()` or a
frame of a live shard. An answer without the header goes back to the
interval of `ui.Every`; failures back off from the current interval, and
zero stays zero. It counts only in the render again the request asks for:
in a page's first render the first poll waits the interval of `ui.Every`,
and a nested shard's ask is ignored. The render fails, as a failing
component does, when `PollIn` is rendered outside every shard, in a shard
registered without `ui.Every`, or with a negative `d`. The browser ignores a
header that is not 0 or whole milliseconds from 1000 to 86400000, and
reports it once per instance in development mode.

### Unchanged answers

[`ui/shardpoll.go`, `browser/shardDigest.js`]

Every successful answer of a render again carries `X-Templstack-Digest`, 22
characters: the first 16 bytes of the SHA-256 of the content, with the
render's token removed and each ` nonce="N"` of the render's own nonce
written as ` nonce=""`, so two renders of the same content under new tokens
and nonces have one digest. After the browser applied an answer in which it
kept no value of its own, it keeps the digest with the request body it would
send then; a later request carries the digest only when its body is that
text (the visitor typed nothing since). When the new render has the same
digest the answer is 204 with it, `Cache-Control: no-store`, the poll header
when asked, no body and no token: the checks, the middleware and the render
ran as always, the transfer, the morph and `templstack:shard` do not, and
the shard ends as a success. A 204 with another digest, or to a request
without one, is a `malformed response`. A script's changes to text or
attributes inside the shard survive an unchanged answer, since nothing is
morphed; a changed answer resets them as before. The nonce is replaced as a
whole attribute only; content that shows the nonce otherwise never matches,
which costs the 204 only.

### Polling: load and sessions

[`ui/shardoptions.go`, `browser/shardTiming.js`]

- `ui.Every` is at least 1 s: every visible tab with a polled shard sends one
  request per instance per interval, each a full render on the server. Polls
  pause while the document is hidden, never overlap a request of the same
  instance, and back off to 8 times the interval after failures; budget the
  server for the visible tabs times the instances. A 4xx answer other than
  408 and 429 (a guard's 401 or 403 after sign-out) stops an instance's
  polling until its arguments change or it is refreshed, so a tab left open
  after sign-out stops asking.
- A poll is an ordinary shard request: it carries the session cookie and
  passes the shard's middleware. A store that extends a session on each use
  keeps it alive for as long as a tab with a polled shard stays open: renew on
  a visitor's action instead, or give a polled shard no reason to read the
  session.
- The option words travel in the shard's start comment, which carries the
  page's token: data cannot add a poll or shorten an interval, and the
  browser refuses a number outside the limits of
  `browser/testdata/shards.json`.
