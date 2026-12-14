# Design

## Context

The framework logs a failure with `slog.ErrorContext` at these places:

- `servePage` (`ui/render.go`): "ui: page render failed" for an error or a
  panic of the page; `renderErrorPage` logs "ui: error page render failed"
  for each error page that fails. A chosen status (`failStatus`) and
  `errNoPage` are not logged.
- `runCall` (`ui/call.go`): "ui: procedure failed"; `writeEmits`
  (`ui/emit.go`): "ui: emitted events refused". A chosen status is not
  logged; refusals are logged at debug level by `checkPost` and `refuseBody`
  (`ui/endpoint.go`), which `serveChecked` (`ui/endpointcall.go`) runs for
  calls and streams before the middleware and the target.
- `answerShard` (`ui/shardserve.go`): "ui: shard failed"; `errBadSent` and
  `render.ErrShardNesting` are the client's 400. Deferred and lazy shards
  and polls are ordinary shard requests.
- `runStream` (`ui/streamserve.go`): "ui: stream failed" (a panic, a status
  outside 400 to 599, a broken limit, a returned error, `cx.Emit` or
  `cx.Refresh`), "ui: stream redirect refused after its first value", "ui:
  stream failure status refused after its first value"; `outlived`: "ui:
  stream outlived its limit". The function runs in a goroutine; before the
  first frame a panic answers 500, after it every failure ends with the
  frame `["fail"]` under status 200. A client that went away is not logged.
- `refuseRedirect` (`ui/redirect.go`): "ui: redirect destination refused",
  for pages, endpoints, a middleware's redirect (`redirectWriter`) and a
  path rule's redirect (`ui/rules.go`; unreachable for a checked rule, kept
  as a guard).
- `ui/middleware.go`: `serveTarget` logs a middleware that hands the request
  on twice or with a context not derived from its own (500); `conflicted`
  refuses a procedure or shard created by code of two chains (500). A panic
  in a middleware is not recovered by the framework: net/http logs it.

A panic becomes `fmt.Errorf("panic: %v\n%s", v, stack())` in `recoverPanic`
(`ui/call.go`), the stack written as function and file:line without
argument values.

Every framework entry (`Assets`, `servePage`, the generated `Handler`)
installs the request record (`ui/cookie.go`); its writer drops the cookies
of an answer with a 5xx status, and `ui.SetCookie` panics once the header is
written.

## Goals / Non-Goals

**Goals:** one place where the application learns of every failure the
framework logs, with what the log has (kind, name, status, error, panic,
stack) as values instead of text; no change of any answer; nothing that
outlives the request.

**Non-Goals:** failures of route endpoints and middleware themselves
(application handlers: a wrapper around `Handler()` sees them), browser
failures, refused requests, sampling, several hooks, work after the answer
(decision 8).

## Decisions

### 1. One hook, registered once

```go
// OnError makes hook the error hook of the program: it is told of every
// failure the framework logs at level error, after the answer is written.
// It panics when a hook is already registered or hook is nil. It is safe
// for concurrent use; register it before serving.
func OnError(hook func(r *http.Request, f Failure))
```

- One function, not a list: an application composes two reporters in one
  line of Go; a list adds an order to define and a way for a library to
  report silently behind the application's back.
- A second call panics instead of replacing: a replaced hook drops reports
  without a word, as two procedures with one name would; the panic happens at
  start-up, where registration belongs.
- Stored in an `atomic.Pointer`, so a registration racing a request is safe;
  tests of `ui` reset it through an unexported function.

Rejected: a field on a config struct (no such struct exists; one name is
less); an `slog.Handler` the application filters (the error, panic value and
stack would still be text).

### 2. What a failure holds

```go
// Failure is a failure the framework logged.
type Failure struct {
	Kind   string // "page", "error page", "procedure", "shard", "stream" or "middleware"
	Name   string // the procedure's, shard's or stream's name; "" otherwise
	Status int    // the status of the answer
	Err    error  // the error, as the log writes it
	Panic  any    // the value the panic carried; nil when the failure was not a panic
	Stack  string // a panic's stack as the log writes it: function and file:line, no argument values; "" otherwise
}
```

- `Kind` is a string with six documented values, not a type with
  constants: six fewer names, and a `switch` on it reads the same.
- `Kind` names where the bug is: `page`, `error page`, `procedure`, `shard`,
  `stream`; `middleware` for a middleware that hands a request on twice or
  with a context not derived from its own. A refused redirect destination,
  also a middleware's or a path rule's, and a procedure or shard created by
  code of two chains, take the kind of the request, by its path: `procedure`,
  `shard` or `stream` under the framework's paths, `page` otherwise (a rule
  answers as a page that redirects does).
- Forms, when they land (`add-forms`, `ui/formserve.go`): a form whose
  function panics or fails with a 500 is reported through `logFailure` with
  kind `form` and `Name` the form's name as given to `ui.NewForm`.
- `Name` is empty for pages: the hook has the request (`r.Pattern`,
  `r.URL.Path`), which says more than a name the framework would invent.
- `Status` is the status of the answer: 500; for an error page, the status
  it was rendered for (404, or a chosen one); for a stream after its first
  frame, or one that ends with `["fail"]`, 200; for a request handed on
  twice, 500, though the first run's answer stands. An error page that renders a
  redirect answers with the redirect; the failure keeps the status the
  error page was tried for.
- For a panic, the error is a new unexported type whose text is exactly
  today's (`panic: VALUE` and the stack), so the log line does not change.
  The framework's own checks see it without unwrapping, so a panic with a
  value the framework tests for (such as `render.ErrShardNesting`) keeps its
  500; the copy in `Err` unwraps to the panic value when that is an error,
  so `errors.Is(f.Err, context.DeadlineExceeded)` works. `Panic` and `Stack`
  hold the parts.
- A panic in the value expression of an `Effect` (`rx/ref/effect.go`
  `evaluate`) stays an error naming the binding and the value, without
  `Panic` and `Stack`: `rx/ref` cannot reach the panic type of `ui`, and
  moving it would change that log line. Documented as the one exception.
- A refused redirect destination is an error naming the destination; a
  failure the log describes without an error value (a middleware's misuse,
  a stream that outlived its limit) has the log's message as its error.

### 3. What is a failure: exactly what the log has at level error

| Event | Logged | Hook |
| --- | --- | --- |
| page, layout or Go page function errs or panics | yes | `page`, 500 |
| error page (or its layouts) errs or panics | yes | `error page`, its status |
| procedure panics, its result does not encode, or its emitted events are refused | yes | `procedure`, 500 |
| shard rendered again (also deferred, lazy, polled) errs or panics | yes | `shard`, 500 |
| stream panics before its first frame | yes | `stream`, 500 |
| stream panics, errs, breaks a limit, emits or refreshes, redirects or fails after its first frame | yes | `stream`, 200 |
| stream function outlives its limit and the grace, the client still there | yes | `stream`, 200 |
| stream function outlives the grace after the client left | no (debug log) | |
| redirect destination refused (page, endpoint, middleware, rule) | yes | the kind of the request, 500 |
| redirect destination refused for its length alone | no (414, unlogged) | |
| `ui.Fail` / `cx.Fail` with a status outside 400 to 599 | yes | the kind of the request, 500 (a stream after its first frame: 200) |
| middleware hands the request on twice, or with a context not derived from its own | yes | `middleware`, 500 |
| procedure or shard created by code of two chains | yes | the kind of the request, 500 |
| `ui.Redirect`, `ui.Moved`, `cx.Redirect` | no | no: an answer the application chose |
| `ui.Fail(403)`, `cx.Fail(409)`, `ui.NotFound`, a path that names no page | no | no: an answer the application chose |
| 400, 403, 404, 405, 413, 415 refusals of calls, shards and streams | debug | no: the client's fault; any visitor could flood the hook |
| a shard request whose sent value fails to decode during the render | no | no: the client's 400 |
| the client went away (also a stream whose client left) | no | no |
| a render or call that returns the context's own error once the request's context is done (generated templ code does when the client left) | debug | no; no error page is tried for it |
| a panic in a middleware or its constructor | net/http | no: not the framework's log |

One rule ("the hook hears what the log has at level error") instead of a
second list to keep in step; the table is the test.

### 4. When it runs: after the answer, in the request's goroutine

Each log site calls one function that logs and keeps the failure, so a
site cannot do one without the other. The failures are kept in a list in
the request's context, which the outermost framework entry puts there:
`Assets` (calls, shards, streams), `servePage` (pages), `behind` (a route's
middleware chain) and a path rule's redirect; an entry inside another uses
the outer one's list. The entry reports the list once its handler has
returned, so after the framework wrote the whole answer (and, for a chain,
after every middleware returned), in the order of the log, before the
entry returns. After `WriteHeader` a change of the header map has no
effect, a cookie set then panics, and the hook receives no writer, so it
cannot change the answer.

A failure whose request carries no list is reported at once, after its log
line and before its 500 is written: only a middleware that handed on a
context not derived from its own loses the list, and the internal handlers
tests call directly have none. A failure logged after the report ran (by a
handler still running inside `http.TimeoutHandler` after its timeout) is
reported at once, on the goroutine that logged it. A stream's function that
outlives its limit logs nothing itself: its outcome is dropped. When nothing
of the answer was written, `ui.SetCookie` in the hook does not panic, and the
cookie is dropped silently.

A hook that blocks holds that request's goroutine, and the client sees the
end of the answer only when the hook returns (`net/http` finishes a response
when the handler returns). Documented: keep it fast; error trackers' clients
queue and send on their own. Nothing outlives the request, so nothing needs a
bound or a shutdown rule.

Rejected: a bounded queue drained by one goroutine (open question 1). The
client would get its answer sooner and the hook would run without
concurrency, but the framework would own a capacity, a drop policy, a log
line for dropped reports and a goroutine that outlives every request, for a
cost the application can avoid with a non-blocking client. Rejected too: a
writer wrapper at the entries that records the status written; it would
hide `http.Flusher` and `http.Hijacker` from middleware.

### 5. A panicking hook

Recovered; logged once as "ui: error hook panicked" with the hook's panic
value and stack; not reported to the hook (no loop). The answer is already
written. Later failures of the same request are still reported.

### 6. Concurrency and the request

The hook is called from every request that fails, concurrently: it must be
safe for concurrent use, as an `http.Handler` is. `r` is the request at the
log site: values a middleware put in the context included. Its context may
be done by then (the client left, or a middleware cancelled the context it
handed on); work that should outlive the request uses
`context.WithoutCancel(r.Context())`.

### 7. Implementation

- `ui/failure.go`: `Failure`, `OnError`, the hook pointer, the panic error
  type and its unwrapping copy, `logFailure(r, f, message, attrs...)` (logs
  and keeps), `requestFailure(r, err)` (the kind and name by the request's
  path), `collectFailures(r)` (the list and its report, for the entries),
  the report with the recover.
- `recoverPanic` builds the panic error instead of `fmt.Errorf`; its text is
  unchanged.
- Each log site replaces its `slog.ErrorContext` with `logFailure`, nothing
  else; the stream's local `log` takes the status and the error.

### 8. `ui.After`: left out

A sketch was `ui.After(ctx, func(ctx context.Context))`: run once the
response has been written, with a context not cancelled with the request,
panics reported through the hook. Compared with `go func()` in a procedure:

| | `go func()` | `ui.After` |
| --- | --- | --- |
| order after the write | no, races the answer | yes |
| context outlives the request | `context.WithoutCancel` | built in |
| deadline | `context.WithTimeout` | a fixed or configured one |
| panic | ends the program | recovered, reported |
| bound | none: one goroutine per call, from a public endpoint | a fixed number at a time; full means wait or drop |
| shutdown | the program exits; work is lost | one more name to wait for the work (`ui.Drain(ctx)`) |

- Order after the write is rarely needed: the client does not see the end of
  the answer before the handler returns anyway, and work that must happen only
  for a successful answer is decided in the procedure, not by the timing.
- The serverless reason for `after()` (the process freezes once the answer is
  sent) does not apply to a Go server.
- The real gains (recover, bound, drain) come with policy the framework would
  have to choose for every application: how many at a time, how long, wait or
  drop when full, how long shutdown waits. Each is one more name or a fixed
  number that fits nobody.

So `docs/server.md` shows the fifteen-line helper (a buffered channel as the
bound, `context.WithoutCancel` plus `context.WithTimeout`, a deferred recover
that reports through the application's own reporter, a `sync.WaitGroup` that
`main` waits on after `srv.Shutdown`), and the framework adds nothing (open
question 4).

If the owner chooses to build it, the design is: `ui.After(ctx, fn)` queues
`fn` in the request's render context or `Cx` (panics outside one); after its
answer is written, each `fn` runs on its own goroutine with
`context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)`, at most 64
at a time program-wide, the request goroutine waiting for a slot when all are
taken (backpressure, never a silent drop); a panic is recovered and reported
to the hook as `Failure{Kind: "after"}`; `ui.Drain(ctx) error` stops new work
and waits for the running work until `ctx` ends.

## Risks / Trade-offs

- [Slow hook] A hook that sends synchronously over the network delays each
  failing answer. → Documented.
- [Secrets in reports] `Err` and `Panic` carry what the log carries: the
  panic message as written, a refused destination (which may hold `?next=`
  text). → The same rule as the log (`docs/security.md`): no secrets in panic
  messages; the hook is server-side and nothing reaches the client.
- [Status of an error page that redirects] The failure keeps the status
  the error page was tried for. → Documented; rare.

## Migration Plan

Additive. A program without `ui.OnError` behaves as today, byte for byte.

## Open Questions

All decided as recommended.

1. **Synchronous hook, or a bounded queue?** Synchronous in the request's
   goroutine after the write.
2. **One hook, or several?** One; a second registration panics.
3. **Error pages as their own kind?** Yes, `"error page"`.
4. **`ui.After`: build or document?** Documented, not built.
5. **Refused requests in a hook of their own?** Never.
