# Time limits: how long the browser waits for an answer

For someone who has read `docs/server.md` (procedures). A procedure call
waits at most 30 seconds for its answer: from the moment its request is sent
until its answer is read whole, so a slow body counts too. A call waiting in
a `ui.Queue` behind another uses none of it; each gets its own once it is
sent (`ui/timelimit.go`, `browser/policy.js` `withTimeLimit`).

## Per procedure

```go
var export = ui.NewProc1("reports.export", exportFn, ui.TimeLimit(3*time.Minute))
var wait = ui.NewProc0("jobs.wait", waitFn, ui.TimeLimit(ui.NoLimit))
```

`ui.TimeLimit(d)` sets the limit of one procedure's calls;
`ui.TimeLimit(ui.NoLimit)` lifts it. It travels last in the procedure's
payload entry, in whole milliseconds rounded down, -1 for no limit; the
default travels as nothing, so a page rendered before needs nothing new
(`browser/testdata/procedures.json`). A duration below 1 ms or above
2^31-1 ms (about 24.8 days, the longest a browser timer holds), other than
`ui.NoLimit`, panics at declaration, and so does a second `ui.TimeLimit` in
one declaration. `ui.NoLimit` is an untyped -1: `ui.TimeLimit(-1 *
time.Nanosecond)` is the same value.

## What the page sees

Past the limit the browser aborts the request, which cancels the function's
`cx.Context()`, and the call fails with the reason `timeout`, as a call that
got no answer fails with `network`: the handler stops at `.Call()`,
`Failed()` reads `timeout`, `templstack:error` fires with `{ kind:
"procedure", name, status: 0, reason: "timeout" }`, `Pending()` turns false
once no other call is under way, an optimistic value goes back to the value
from before, `ui.Drop` takes the next call and `ui.Queue` sends it. A leave
handler's call has the limit too; once its page is released it ends
silently, as its other failures do (`docs/leaving.md`). Its limit holds while
the document lives, a navigation in place included; after a real document
unload the browser keeps the `keepalive` request on its own terms.

A call stopped by its page's release (a navigation in place), by `ui.Latest`,
by `ui.Drop` or by a redirect stays silent, also when its limit passes at the
same moment or later: its timer ends with its request.

A timeout is an unknown outcome, as `network` is: the server may already have
run the call, or may still run it to its end; aborting the request cancels
`cx.Context()`, which only a function that watches it notices. A call is never
sent again: show a retry, or make the procedure safe to run twice
(`docs/server.md`).

The server enforces nothing new: a proxy whose read timeout is shorter than
the limit answers first (a `status 504`, say), and the call fails with that.
Shard requests, resource reads and form submissions in place have no such
limit yet.
