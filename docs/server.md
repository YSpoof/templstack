# Calling the server

A procedure is a server function that a handler in the browser can call, without
you defining an API. Re-rendering part of a page: `docs/shards.md`; server data a
template reads: `docs/resources.md`; what to check in what arrives: `docs/security.md`.
One page to run: `examples/procedures` (a call, `Pending`, `Failed`, the wire).

## Declaring

Declare a procedure at package level, so it exists before the first request,
with a unique name. It takes `*ui.Cx` and up to three arguments
(`ui.NewProc0` to `ui.NewProc3`) and returns one value. `examples/procedures/greet.go`:

```go
var greet = ui.NewProc1("procedures.greet", func(cx *ui.Cx, name string) string {
	name = strings.TrimSpace(name)
	switch {
	case name == "":
		return "Write a name first."
	case utf8.RuneCountInString(name) > 40:
		return "That name is too long."
	}
	return "Hello, " + name + ", from the server."
})
```

A name starts with a letter or digit and holds letters, digits, `.`, `_` and
`-`. A name used twice, an invalid name or a nil function panics when the
program starts: `ui: procedure "NAME" is created twice; procedure names are
unique in a program`. `cx.Context()` and `cx.Request()` give the request of the
call.

## Types that travel

Arguments and result may be:

- the scalars `bool`, `int`, `float64`, `string`, and named types of those;
- structs of exported, untagged fields of accepted types, and slices of
  accepted types, such as `[]int` or `[]person`.

They nest at most 8 levels. Refused: other numeric types (`int32`, `int64`,
`uint`, `float32`), arrays, maps, pointers, interfaces, functions, and structs with
unexported, embedded or tagged fields. The Go compiler accepts any type here;
the mistake shows when the program starts, with a panic that names the
procedure and the type: `ui: procedure "NAME": argument 1 has type T, which
cannot travel between browser and server: ...`. An application whose ids are
`int64` passes an `int` and converts at the boundary (`int64(id)`); `int` is
64 bits on the 64-bit platforms (amd64, arm64). Unsigned types, `uint64`
among them, are refused too, and the panic names the conversion to write.

## Calling

A handler calls `p.Call(args)` and waits for the result; the statements after
it run when the result has arrived, and other handlers may run meanwhile.
They run also when the handler's part of the page rendered again meanwhile (a
refreshed or live shard, a poll), against the page as it is then
(`docs/shards.md`, Updated in place); the handler stops at the call only when
the call fails, redirects, is dropped or replaced by its policy, or the page
is left.
`examples/procedures/app.templ`:

```templ
<button class="greet" { on.Click(func() { answer.Set(greet.Call(name.Get())) })... } disabled?={ greet.Pending() }>Greet</button>
```

`Call` is allowed only in a handler (`docs/expressions.md`); on the server it
panics. If the request fails or the function panics, the handler stops at the
call and the failure goes to the browser's console, without the panic message.

`p.Pending()` is true in the browser while at least one call of `p` is under
way. `p.Failed()` is a short text for the most recent failed call (never the
panic message): `status N` (a non-2xx answer, 400 and 413 included),
`network` (no answer arrived) or `malformed response` (an answer that is not a
procedure's result); it is cleared when a call succeeds and stays visible while a
retry is under way. On the server they are `false` and empty. A template reads
them like state (`examples/procedures/app.templ`):

```templ
<button class="greet" { on.Click(func() { answer.Set(greet.Call(name.Get())) })... } disabled?={ greet.Pending() }>Greet</button>
<p class="failed">{ greet.Failed() }</p>
```

For one indicator for the whole page instead, style `data-templstack-busy`:
the runtime sets it on the `html` element once calls, streams, shard or resource
requests or form submissions have been under way without a break for 200 ms, and
removes it when none is (`docs/reference.md`).

## Calls that overlap

By default a call made while another call of the same procedure is under way
is sent at once, and each answer reaches its own handler, in whatever order
the answers arrive. A policy, the last argument where the procedure is
declared, changes that:

```go
var pay = ui.NewProc1("shop.pay", payFn, ui.Drop)           // a double click pays once
var search = ui.NewProc1("app.search", searchFn, ui.Latest) // the latest query wins
var save = ui.NewProc1("app.save", saveFn, ui.Queue)        // edits arrive in order
```

| Policy | A call while one is under way | `Pending()` | `Failed()` |
| --- | --- | --- | --- |
| `ui.Overlap` (default) | sent at once | true while any is under way | set by every call |
| `ui.Drop` | not sent | true while the first is under way | untouched by the dropped call |
| `ui.Latest` | sent at once; the earlier request is aborted | true until the latest ends | set by the latest call only |
| `ui.Queue` | sent when every earlier call has ended, in order | true while any is under way or waiting | set by every call |

A call that is dropped, or replaced by a later one, stops its handler at the
`Call` as a redirected call does: the statements after it do not run, and
nothing is reported. In a queue a failed call does not stop the calls behind
it, a redirect drops them, and a waiting call whose page is left is not
sent, nor one of an `Effect` whose part of the page is released. The policy
is kept per procedure and page, not per arguments: a delete button on each
row of a list keeps `ui.Overlap`, or a click on one row is dropped while
another row's delete is under way.

`ui.Refreshes(shards...)` beside a policy declares the shards whose new
content the answer carries when the function names them with `cx.Refresh`:
one round trip instead of two ([singleflight.md](singleflight.md)).

The policy is a browser behaviour; the server serves every call it receives.
A call that `ui.Latest` replaced may already have run, or may still run to its
end: aborting the request cancels `cx.Context()`, which only a function that
watches it notices. Its result is ignored. `ui.Drop` does not make a payment
safe against a second tab or a script: see `docs/security.md`.

## Events for the page

A procedure tells the page that something happened with `cx.Emit(name)` or
`cx.Emit(name, detail)`. The browser dispatches each event on the window when
the answer arrives, so any page shows it without state shared with the
caller:

```go
var save = ui.NewProc1("todo.save", func(cx *ui.Cx, t todo) int {
	id := store(t)
	cx.Emit("app:toast", "saved "+t.Title)
	return id
})
```

```templ
<div { on.Window(on.Event("app:toast", func(e Event) { msg.Set(e.Detail()) }))... }>{ msg.Get() }</div>
```

- Events are dispatched in the order of the `Emit` calls, after the call's
  bookkeeping (it is no longer pending, its policy turn ended, so a listener
  may call it again) and before the handler that made the call resumes;
  with `cx.Redirect`, after the destination is
  shown in place (a destination that loads as a document, or a navigation
  that does not complete, loses them; the old page never receives them). A
  failed, dropped or replaced call dispatches none.
- A name holds `-`, `:` or `.`, does not start with `templstack:` and is at
  most 64 bytes (`app:toast`, `todo:saved`, `cart-changed`): no standard
  event has those, and the framework's own events have the prefix, so an
  answer can never make the browser dispatch a `click` or a
  `templstack:navigate`. The detail is one text of at
  most 256 bytes; a call emits at most 8 events. A refused name, a second
  detail or a broken limit makes the call fail with a 500, logged without
  the detail.
- On the wire: `X-Templstack-Emit: [["app:toast","saved"]]`, JSON in printable
  ASCII (`\uXXXX` for the rest), on the 200 and the 204 redirect answer.
- A form's function emits too: the events come with a redirect, dispatched
  after the destination is shown in place (a destination that loads as a
  document loses them), or with a stay (`cx.Stay`,
  `docs/forms.md`), dispatched after the shards of `cx.Refresh` were asked
  for and the flash dispatched.

For a message to the visitor, `ui.Flash(cx, kind, text)` (`docs/sessions.md`)
needs no script per answer: a procedure's result carries it in
`X-Templstack-Flash`, and the runtime dispatches `templstack:flash` on the
document, `detail: { kind, text }`, before the procedure's own events. With
`cx.Redirect` it travels in a cookie to the destination's render instead.

`Dispatch` (package `rx`) sends one from a handler (`docs/reactivity.md`);
`ui.Emit`, from any goroutine without a call (`docs/serverevents.md`).

## Streams

A stream sends several values over one call, shown as they arrive. Declare
it like a procedure (`ui.NewStream0` to `ui.NewStream3`); its function gets
`send` and returns an error:

```go
var feed = ui.NewStream1("app.feed", func(cx *ui.Cx, q string, send func(Row) error) error {
	for row := range search(cx.Context(), q) {
		if err := send(row); err != nil {
			return err // the client went away, a limit, or the time is over
		}
	}
	return nil
})
```

```templ
<input { on.Input(func(e Event) {
	rows.Set([]Row{})
	feed.Each(e.Value(), func(r Row) { rows.Set(Append(rows.Get(), r)) })
	done.Set(true)
})... }/>
```

- `Each` calls its function with each value, in order; the statements after
  it run when the stream has ended. The function is a function literal; it
  may set state and dispatch events but not call a procedure or a stream.
  `feed.Pending()` and `feed.Failed()` work as for procedures, and so do the
  call policies, with one difference: a stream's default is `ui.Latest`, so
  a new `Each` aborts the one under way. Each running stream without
  `ui.Restart` holds one of the browser's six HTTP/1.1 connections to the
  origin, and the page's other requests wait behind them; declare
  `ui.Overlap` only for streams that must run side by side, and few of them.
- `send` returns an error when the client went away, a limit was reached,
  the time is over or the server shuts down; `cx.Context()` is cancelled
  then too. Stop and return.
  `send` is safe for concurrent use and fails once the function returned.
- The function runs in a goroutine of its own. When its context ends and it
  has not returned a second later, the answer ends with `["fail"]` (logged)
  and the request is over; only the goroutine of a function that ignores
  `cx` (blocked in I/O without the context, or looping past `send`'s error)
  runs on. So watch `cx`: pass it to the I/O the function waits on.
- A returned error, a panic or a broken limit ends the stream as failed: the
  browser sees `stream failed`, the log has the details. Before the first
  value a stream answers as a call: `cx.Redirect` redirects, a panic is a
  500. After it, `cx.Redirect` is refused and logged, and the stream fails.
  `cx.Emit` is not supported in a stream and fails it.
- Limits, set with `ui.StreamLimits{Duration, Values, ValueBytes}` among the
  options: 5 minutes, 10000 values, 1 MiB per value's frame (also the
  maximum). Zero keeps the default; `ui.NoLimit` lifts `Duration` or
  `Values` (`docs/streams.md`).
- The stream is aborted when the handler's part of the page is released, by
  navigation in place too, or when its policy replaces it.

On the wire: `POST /_templstack/stream/NAME` with every check of a call,
answered by `application/x-ndjson`, one frame per line: `["value", TYPE,
VALUE]`, `["ping"]` after 15 seconds without a frame, then `["end"]`,
`["fail"]`, or `["shutdown"]` when the server shuts down. Each frame is flushed and gets a write
deadline of 10 seconds through `http.ResponseController`, cleared once it is
written: on HTTP/2 a deadline resets the stream when it passes, written to
or not. The answer's end, which `net/http` writes after the handler returns,
gets the same deadline. The stream clears the server's `WriteTimeout` when
it starts. Two
things the application may have to set:

- A wrapper of the `http.ResponseWriter` (logging, compression middleware)
  must implement `Unwrap()`, or frames cannot be flushed and arrive at the
  end, and the server's `WriteTimeout` stays in force: then set it above the
  longest stream, or to zero.
- Compression needs both: a compressor with `Unwrap()` but no `Flush` is
  passed by (the frames are flushed underneath while they sit in the
  compressor), one with `Flush` but no `Unwrap()` loses the write deadline.
  Exclude `application/x-ndjson` from compression, or give the wrapper a
  `Flush` that flushes the compressor and an `Unwrap()`.
- A proxy that buffers responses delivers the stream at its end. The answer
  carries `X-Accel-Buffering: no`, which nginx honours; configure others.

A stream starts with a call from the page and ends with the page part that
made it; one with `ui.Restart` rides the page's live connection
(`docs/streams.md`). Server events and live shards push (`docs/serverevents.md`).

### Streams that stay open

`ui.StreamLimits{Duration: ui.NoLimit}` and `ui.Restart` make a stream that
stays open and that the page starts again: `docs/streams.md`, with what an
operator has to know (timeouts, proxies, connections).

## Live connections

A live shard (`ui.Live`) is rendered again on every visible page that shows
it when the server calls `ui.Invalidate(s)`, from any goroutine. Each such
page holds one connection, `POST /_templstack/live`, closed while the page
is hidden: the checks of a shard request, then at most 1000 connections in
the program (503 with `Retry-After: 60`, counted before the body and any
middleware), a body of at most 64 names and 64 KiB, each name's tree check
and middleware; then `application/x-ndjson` frames that carry names and
generations only (`open`, `refresh`, `ping` every 15 s, `reconnect` after
10 minutes, `shutdown`; `names` ends an update: a region swap changes the
names in place, `POST /_templstack/live/names`, through the same checks). Each frame has its own write deadline of 10 s, cleared after it, in
place of `WriteTimeout`; the connection outlives `ReadTimeout` once its body
is read; wrappers need `Unwrap`, proxies must not buffer, and a proxy's
per-client limit is the defense per visitor. Live connections end when
`http.Server.Shutdown` starts, as streams do; give `Shutdown` a context
with a timeout all the same. `docs/liveshards.md` has the details, the limits
and the recipe that quits a local tool so that every visible page learns it
(`examples/live`).

## What arrives is user input

The framework checks the request before your function runs: `POST` only, the
header `X-Templstack-Request: 1`, a JSON body, `Sec-Fetch-Site` of `same-origin` or
`none` (without it, `Origin` against `Host`), a body of at most 1 MiB, and the
arguments decoded strictly to the declared types. It cannot check what a value
means. Validate it in the function, as `greet` in `examples/procedures/greet.go`
does (an empty or too long name is refused), and check whether this visitor may
do this.

Behind a reverse proxy that rewrites `Host`, pass on the browser's `Host` or
call `ui.TrustOrigin("https://example.com")` with the origin the browser sees,
and check the error it returns for a malformed origin, which admits nothing:

```go
if err := ui.TrustOrigin("https://example.com"); err != nil {
	log.Fatal(err)
}
```

It does not admit a request the browser marks as cross-site.

State kept in memory must be bounded, since anyone who can load the page can
call. The session store of `examples/sessions` (`store.go`) keeps at most
`maxSessions`, and forgets the sessions that ended first:

```go
if len(sessions.byID) >= maxSessions {
	maps.DeleteFunc(sessions.byID, func(_ string, s signedIn) bool { return now.After(s.until) })
}
```

## The call on the wire

From a test or `curl`: `POST /_templstack/call/NAME` with the headers
`Content-Type: application/json` and `X-Templstack-Request: 1`, and a JSON array of
the arguments as body, such as `["Ana"]` for `procedures.greet`.

An `int` and a `float64` travel as JSON strings, because JSON numbers lose
64-bit integers and cannot say `NaN` or `-0`; a JSON number is refused. A struct
is an object with exactly its Go field names, a slice an array, a string and a
bool their JSON kinds. The answer is `[TYPE, value]`. Pairs from
`ui/call_test.go` (body, then answer):

```
["-21"]                     ["i","-21"]
["0.30000000000000004"]     ["f","0.30000000000000004"]
[false]                     ["b",true]
[{"Name":"Ann","Age":"30"},["1","2.5"]]
["{Greeting:t,Ids:[i]}",{"Greeting":"hi Ann (30), 3.5","Ids":["9007199254740993"]}]
```

The last pair is a procedure taking a struct and a `[]float64` and returning a
struct with a string and an `[]int`.

## Statuses

| Status | When |
| --- | --- |
| 200 | the result, as above |
| 400 | a body that does not decode: wrong count or type, an unknown, missing or repeated field, `null`; the function does not run |
| 403 | no `X-Templstack-Request: 1`, or a cross-site or cross-origin request |
| 404 | an unknown procedure name |
| 405 | not `POST` |
| 412 | the page that made the call is of another build than the server's; the page reloads once (Deploying) |
| 413 | a body over 1 MiB |
| 415 | not `application/json` |
| 500 | the function panicked; no detail is sent, the stack goes to the server's log |
| 400 to 599 | the function called `cx.Fail(status)`: that status, its text as the only body (see Failing with a status) |

## Redirects

A page, a layout, an error page, a shard or a Go page function redirects with a
component: `@ui.Redirect(to)` answers 303, `@ui.Moved(to)` 308. It records the
redirect in the render and stops the render at any depth; the page is buffered
whole, so nothing was sent, and the buffer is dropped. A redirect wins over
the status the render set (`ui.NotFound` before it), and the render's error
does not matter once a redirect is recorded, even when a parent swallowed the
error; a panic stays a 500. The home page of `examples/sessions`
(`app.templ`) guards itself:

```templ
{{ name := whoIs(ctx) }}
if name == "" {
	@ui.Redirect(signInLink(returnTo(ui.Request(ctx))))
} else {
```

`returnTo` (`examples/sessions/procs.go`) gives the request's address for GET
and HEAD, its path alone for a form's post, whose query names the form
(`docs/sessions.md`).

A Go page function returns the component (`examples/redirects/profile.go`):

```go
//templstack:page
func profile() templ.Component { return ui.Moved("/account") }
```

Go page functions run before their layout renders, so a layout's check comes
after their eager work: check in the page function too, or keep the work lazy
(inside the component).

A procedure redirects with `cx.Redirect(to)`; its result is ignored, and a
later call replaces the destination (`examples/sessions/procs.go`):

```go
var signInProc = ui.NewProc3("sessions.signIn", func(cx *ui.Cx, name, given, next string) bool {
	if !checkPassword(name, given) {
		return false
	}
	signIn(cx, name)
	if !ui.LocalPath(next) {
		next = "/"
	}
	cx.Redirect(next)
	return true
})
```

In the browser the call then rejects with an error named `redirected`: the
handler stops at the call, nothing is reported and `Failed()` stays as it was;
`Pending()` stays true until the destination is shown. The browser goes there
adding a history entry (`docs/redirects.md`).

The answers, by request:

| Request | Answer |
| --- | --- |
| page, `GET` or `HEAD` | 303 or 308, `Location`, `Vary: X-Templstack-Navigate` |
| page with `X-Templstack-Navigate: 1` (the runtime) | 204, `X-Templstack-Redirect`, `X-Templstack-Page`, `Vary` |
| page, another method | 303 or 308 with `Location`, without `X-Templstack-Page` |
| procedure call | 204, `X-Templstack-Redirect`, `Cache-Control: no-store`, no body |
| shard request | 204, `X-Templstack-Redirect`, `no-store`, no body, no token |
| resource request | 204, `X-Templstack-Redirect`, `no-store`, no body |

A destination is a path that starts with exactly one `/`, or an absolute URL of
an origin `ui.AllowRedirect` admitted (`docs/securityanswers.md`); anything else
answers 500 and the log names it. `ui.LocalPath(to)` tells whether a value is
such a path, for a value from the visitor. Endpoints keep `http.Redirect`.

## Failing with a status

A page, a layout, an error page, a shard or a Go page function ends its render
with a status from 400 to 599 with a component: `@ui.Fail(status)`. As with a
redirect, the render stops at any depth and nothing of the page is sent; the
nearest error page renders with that status, falling back up the tree as for a
failed page (`docs/routing.md`, The error page). Without one, or when none
renders, the answer is the plain one: the status text (`Forbidden`), or the
number for a status Go has no text for (499). A redirect wins over a failure,
and a failure over the status `ui.NotFound` set; among failures the last one
wins, even when a parent swallowed the error; a panic stays a 500. A chosen
status is not logged. Any other status (`ui.Fail(302)`, `ui.Fail(200)`) is a
bug: the render fails with a 500, and the log names the status.
`ui.Fail(404)` is the same as a path that names no page; `ui.NotFound(c)`
keeps its meaning, 404 with `c`'s own HTML. The staff room of `examples/statuses`
(`staff/layout.templ`) is for the lead of the team:

```templ
switch ui.Request(ctx).URL.Query().Get("as") {
	case "":
		@ui.Fail(http.StatusUnauthorized)
	case lead:
		<section class="room">
			{ children... }
		</section>
	default:
		@ui.Fail(http.StatusForbidden)
}
```

A procedure fails with `cx.Fail(status)`; its result is ignored, a later call
replaces the status, a `cx.Redirect` wins over it, and a panic is still a 500
(`examples/statuses/join.go`):

```go
var join = ui.NewProc1("statuses.join", func(cx *ui.Cx, name string) bool {
	if slices.Contains(team, name) {
		cx.Fail(http.StatusConflict)
	}
	return true
})
```

In the browser the call fails as any call answered with an error status: the
handler stops at the call, the failure is reported in the console, and
`Failed()` is `status 409`. No message travels with a failure: the body is the
status text alone, never anything the application wrote. A message meant for
the visitor is a result: return it.

One generic message for any failed request, instead of a `Failed()` next to
each control, is a hand-written script on `templstack:error`, which the
runtime fires on `document` when a procedure, stream, shard, resource or form request
fails (`docs/reference.md`, `examples/runtime_events`):

```js
document.addEventListener("templstack:error", (e) => {
  const { kind, name, status, reason } = e.detail;
  const note = document.querySelector("#trouble");
  note.textContent = reason === "network" ? "No connection. Try again." : "Something went wrong. Try again.";
  note.hidden = false;
  console.info(kind, name, status, reason);
});
```

`reason` is the text `Failed()` shows; `status` is the HTTP status, 0 only
when no answer arrived (a body cut off after the headers keeps the status and
reads `network`). A form's 422 with field errors, a dropped call and an error
of a stream's own function fire nothing.

The answers, by request:

| Request | Answer |
| --- | --- |
| page, an error page renders | the status, the error page, `X-Templstack-Page` and `Vary: X-Templstack-Navigate` for `GET` and `HEAD`; the same for `X-Templstack-Navigate: 1`, so the runtime shows it in place |
| page, no error page renders | the status, its text, no `X-Templstack-Page`; a link to it loads as a document |
| procedure call | the status, its text, `Cache-Control: no-store` |
| shard request | the status, its text, `no-store`, no token |
| resource request | the status, its text, `no-store` |

HTTP asks for a `WWW-Authenticate` header with 401; browsers accept the status
without it, and a handler around the program's can add it.

## Forms

A form (`ui.NewForm`, `docs/forms.md`) is the other way to the server: an
ordinary `<form>` that works without JavaScript, posting to its page's URL,
with typed input and errors next to the fields. Its function takes the same
`*ui.Cx`, and `cx.Redirect` and `cx.Fail` work as here. Use a form for input
a visitor types and submits; a procedure for a button that does something.

## Cookies and sessions

`*ui.Cx` is a `context.Context`, that of the call's request, so a procedure
reads and sets cookies and the session with it: `ui.Cookie(cx, "theme")`,
`ui.SetCookie(cx, "theme", "dark", 0)`, `ui.Session(cx)`,
`ui.StartSession(cx, maxAge)`, `ui.EndSession(cx)`. The cookies go out with the
call's answer, its redirect answer too, and are dropped when it answers 500
(`docs/sessions.md`).

## Middleware

A procedure created by code of a package of a route tree is served behind the
middleware of that package's directory (`//templstack:middleware`,
`docs/middleware.md`). What counts is the code
that created it, not its name: when `ui.NewProcN` runs, the framework reads the
packages of the functions on the stack, so a creation through a wrapper of
another package (`shared.Register("admin.purge", fn)`), from a function literal
or a generic function, or with a name built at run time is attributed to the
tree package whose code is on the stack. Code of two packages with different
middleware on the creating stack panics at start-up, naming the procedure and
both packages; directories with the same middleware (one below another, without
its own) count as one.

A tree's `Handler()` serves only the procedures, streams, shards, resources and forms of
its own tree (`docs/trees.md`, "What a handler serves"); any other name gets
the 404 of a name that does not exist, at the same step and with the same bytes
(`TestOtherTreesNamesAnswerAsUnknown` in `ui/internal/treetest`). A procedure
belongs to a tree only when it is created during package initialization, by
code of the tree's packages or of a package the tree attaches:

- Feature code outside the tree, such as `features/ban`, joins it with
  `//templstack:attach example.com/app/features/ban` above the package clause
  of the directory whose middleware should guard it, the root for none; its
  declarations, and those of the packages below it, are then served behind that
  middleware (`TestAttachedPackages`). Without the directive they answer 404,
  and the first request logs their names (`TestDeclarationsOfNoTreeReported`).
- Create procedures and shards at package level (`var purge = ui.NewProc0(...)`),
  in the package whose middleware should guard them. Only the creating code
  counts: `var Ban = ui.NewProc1("admin.ban", admin.Ban)` declared in a shared
  package that no tree attaches belongs to no tree, though its function is
  admin's.
- One created in `main.main`, while a request is served or in a test body
  belongs to no tree, on every run, and answers 404
  (`TestDeclaredOutsideInitialization`).
- A test fixture goes at package level in a test file of the package itself
  (`package web` in `web/fixture_test.go`), which belongs to the tree; one of an
  external test package (`package web_test`) belongs to no tree
  (`TestFixtureInThePackagesOwnTestFile`, `TestFixtureInAnExternalTestPackage`).

In a program without route trees, every procedure is served as before, public
unless created by code of a package with a chain.

`examples/middleware/admin/middleware.go`:

```go
//templstack:middleware
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := ui.Cookie(r.Context(), "user")
		if user == "" {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

var purge = ui.NewProc0("middleware.purge", func(cx *ui.Cx) string {
	return "purged by " + User(cx.Context())
})
```

Order: the name (404), the method (405), `X-Templstack-Request`, the
cross-origin checks (403) and the content type (415) come first, so the
middleware never sees a forged request; then the middleware; then the body
(413, 400) and the function, so a refusal decodes nothing. `cx.Context()` and
`cx.Request()` are those the middleware handed on, with the values it put there
with `context.WithValue`. The middleware of a chain is built once, on its
first request, and shared by every page, endpoint, unknown path, procedure
and shard behind that chain: state it builds when constructed (a rate
limiter, a metric) is one per chain, not per route or request.

A redirect the middleware answers (`http.Redirect`, any 3xx with `Location`)
becomes the procedure's redirect answer above: 204 with
`X-Templstack-Redirect`, and the browser follows it as it follows
`cx.Redirect`, `Pending()` held until the destination shows. The destination
rule applies; a refused destination answers 500 and is logged, one refused for
its length alone 414, unlogged. Cookies the
middleware set, with `ui.SetCookie` or `http.SetCookie`, go out with that
answer (`docs/sessions.md`). Another refusal,
such as 401 or 403, is a failed call (`Failed()`). A page fetched for navigation
in place gets the same treatment, with the page header; a document load gets
the middleware's answer as written.

The middleware sees the call's request: its path is `/_templstack/call/NAME`,
`r.PathValue` is empty, and the body holds the arguments, which a middleware
must not read. Decide by the visitor (cookie, header), not by the path, and
redirect a call to a page of its own (`examples/middleware` sends it to `/`).
Keep the sign-in page outside the guarded directory.

For what concerns every request of the site (logging, compression, security
headers, request IDs, recovery, or a sign-in for the whole site), wrap the
handler instead: `Handler: logging(Handler())` in the `http.Server` covers pages,
endpoints, procedures, shards, the browser files and the clean-path redirect;
a site-wide sign-in must then let the browser files and the sign-in page pass.
The browser files (runtime modules, `exprs.js`, `pages.js`, the stylesheet)
arrive already gzip-compressed, with `Content-Encoding: gzip`, when the browser
accepts it: a compression middleware must pass on an answer that carries
`Content-Encoding`, or it compresses the file twice. Page answers are not
compressed by the framework: compress them in such a wrapper or at the proxy,
adding `Accept-Encoding` to the page's `Vary`, not replacing it.

## When something fails

The framework logs a failure at level error and answers without detail (500,
or the error page). `ui.OnError` registers the program's one error hook,
told of each failure the log has, for an error tracker, a metric or an alert:

```go
ui.OnError(func(r *http.Request, f ui.Failure) {
	// WithoutCancel: once the client has left, r.Context() is done.
	tracker.Report(context.WithoutCancel(r.Context()), f.Err, "kind", f.Kind, "name", f.Name, "status", f.Status)
})
```

A second `ui.OnError`, or a nil hook, panics. `ui.Failure` holds `Kind`,
`Name` (the procedure's, shard's or stream's name, `""` otherwise), `Status`
(of the answer), `Err` (as logged), and for a panic `Panic` (the value; `Err`
unwraps to it when it is an error) and `Stack` (function and file:line, no
argument values). One exception: a panic in the value expression of an
`Effect` fails the render with the error `rx: binding REF: the value
panicked: VALUE`, without `Panic` or `Stack`.

| Told, with `Kind` | Status |
| --- | --- |
| `page`: a page, layout or Go page function errs or panics | 500 |
| `error page`: an error page or its layouts err or panic | the status it was rendered for |
| `procedure`: a panic, a result that does not encode, refused events | 500 |
| `shard`: a shard rendered again (deferred, lazy, polled) errs or panics | 500 |
| `stream`: a panic before the first frame | 500 |
| `stream`: any failure after the first frame, a broken limit, a function that outlives its limit while the client is there | 200, the answer ends with `["fail"]` |
| `form`: a form's function panics, returns an error that is not a field error (or an `Invalid` naming no field), calls `cx.Fail` outside 400 to 599, redirects to a refused destination (`cx.Redirect("")` included) or emits refused events; `Name` is the form's name as given to `ui.NewForm`; a 422 is not told | 500 |
| `middleware`: a middleware hands the request on twice, or with a context not derived from its own | 500 (handed on twice: the first run's answer stands) |
| the request's kind: a refused redirect destination (also a middleware's or a path rule's), `ui.Fail` or `cx.Fail` outside 400 to 599 | 500 |
| `live`: `ui.Invalidate` of a shard that is not live, outside development mode and tests, once per shard; `r` is nil (`docs/liveshards.md`) | 0 |

Not told: a redirect, a chosen status (`ui.Fail(403)`, `cx.Fail(409)`),
`ui.NotFound`, a path that names no page, a refused request (400, 403, 404,
405, 413, 414, 415: a redirect destination refused for its length alone is a
414), a client that went away (a render that returns the context's
error once the request's context is done is logged at debug level, and no
error page is tried for it; a stream's function that outlives its limit after
the client left is logged at debug level too), a stream the server's
shutdown ended (`["shutdown"]`, logged at debug level, also when its function
outlives the grace), a panic in a middleware (net/http logs it).

The hook runs after the whole answer is written, in the request's goroutine,
before the handler returns, once per failure in the order of the log. It
gets no writer and cannot change the answer: `ui.SetCookie` panics in it. The
client sees the end of the answer only when the hook returns, so keep it
fast; error trackers' clients queue and send on their own. Several requests
call it at once. `r` is the request where the failure happened, with the
values middleware put in its context; that context may be done already, so
work that outlives the hook uses `context.WithoutCancel(r.Context())`. A
panic in the hook is logged as `ui: error hook panicked` and not reported to
it.

Three exceptions to "after the answer, in the request's goroutine": a
middleware that handed on a context not derived from its own lost the list
the failures wait in, so that failure is reported before its 500 is written;
a failure logged after the report ran (by a handler still running inside
`http.TimeoutHandler` after its timeout) is reported at once, on the
goroutine that logged it; and when nothing of the
answer was written, `ui.SetCookie` in the hook does not panic, and the
cookie is dropped silently. [`ui/failure.go`; `ui/failure_test.go`,
`ui/failurepage_test.go`, `ui/failureendpoint_test.go`]

## Work after the answer

A Go server does not freeze after an answer, so work that may finish after
it (a mail, an audit line) is a goroutine. Fifteen lines give it a bound, a
deadline, a recover and a wait at shutdown, with the application's own
numbers:

```go
var (
	afterSlots = make(chan struct{}, 16) // at most 16 at a time
	afterWork  sync.WaitGroup
)

// after runs work with ctx's values, its own deadline and a recover; the
// caller waits for a slot when all are taken.
func after(ctx context.Context, work func(ctx context.Context)) {
	afterSlots <- struct{}{}
	afterWork.Go(func() {
		defer func() { <-afterSlots }()
		defer func() {
			if v := recover(); v != nil {
				slog.Error("work after the answer panicked", "panic", v)
			}
		}()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		work(ctx)
	})
}
```

In a procedure, `after(cx, func(ctx context.Context) { mail.Send(ctx, to) })`;
in `main`, after `srv.Shutdown(ctx)`, `afterWork.Wait()`. [`ui/failure_example_test.go`]

## Deploying

A page remembers the build that rendered it, and every request its runtime
makes carries that build: a server of another build answers 412, and the page
reloads once (`docs/shards.md`, `docs/security.md`). The build is a hash of
the browser's files and of the executable, so:

- Every server behind one address runs the byte-identical executable. Two
  binaries built separately from the same source differ (paths without
  `-trimpath`, VCS stamps, another Go version): pages of one server would be
  refused by the other. Build once, copy the binary.
- Give every server the same `ui.Secret`, or a flash set before a redirect
  is lost when the destination lands on another server (`docs/sessions.md`,
  "Several instances"), and no other program the same secret.
- During a rollout, use session affinity, or cut over at once. With servers of
  two builds taking turns, a page meets the other build on its next request;
  a tab reloads at most twice within a minute, then its requests fail as
  `stale page` until the visitor reloads.
- A server that cannot read its executable logs a warning once; its build then
  covers the browser's files only.

Serve with an `http.Server` that has timeouts, as every example's `main.go`
does: `http.ListenAndServe` has none, so a client that sends its header a byte
at a time, or keeps idle connections open, holds a connection and a goroutine
as long as it likes.

```go
server := &http.Server{Addr: *addr, Handler: ui.Hosts(Handler(), *addr), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
log.Fatal(server.ListenAndServe())
```

`ui.Hosts` is needed when the server speaks plain HTTP, on any address, a
loopback one included: it answers 403 to a `Host` it does not list, so a page
of another site under a name that resolves to the listener's address (DNS
rebinding) reaches nothing. List the host name browsers use, with the port as
they send it. Behind a proxy that passes `Host` on, list the public name.
Behind a proxy that rewrites `Host` (to `localhost`, to an internal name),
`ui.Hosts` sees only the rewritten value: check the host on the proxy instead
(`docs/listeners.md`, Plain HTTP listeners and host names). A server that
terminates TLS itself needs no `ui.Hosts`. A handler served over plain HTTP in
production on purpose, as a LAN console, takes `ui.PlainHTTP` instead, so
its cookies work there (`docs/listeners.md`, `docs/security.md`).

`ReadHeaderTimeout` bounds the wait for a request's header; `IdleTimeout` how
long a kept-alive connection waits for its next request. Leave `ReadTimeout`
and `WriteTimeout` unset: they cover the whole body and the whole answer, so
they would cut a slow upload, and a handler that reads a body bounds it with
`http.MaxBytesReader` or a deadline of its own (`http.ResponseController`).
A stream has its own limits. Its body is read before its function runs, so
`ReadTimeout` does not cut it, however long it stays open
(`ui/streamtimeout_test.go`); a stream clears `WriteTimeout` when it starts
and bounds each frame's write instead, over HTTP/1.1 and HTTP/2
(`ui/streamh2_test.go`), so `WriteTimeout` cuts a stream only behind a
writer that hides deadlines (Streams, above; `docs/streams.md`).

A form with a file field (`docs/forms.md`) reads a body of up to its
`ui.UploadLimit`, 8 MiB by default, and stores what is above 1 MiB of file
content in temporary files while its function runs. A reverse proxy in front
has its own body limit (nginx: `client_max_body_size`, 1 MiB by default) and
timeouts: raise them for the forms that take files, or the proxy answers
413 or cuts a slow upload before the application sees it. The answers the
server writes before it reads a body (403, 404, 412, 415) reach the browser
during an upload: Go closes the connection about half a second after such an
answer, which on a link with a round trip above that can reach the browser
before the answer, so the runtime shows `network` instead of reloading a
stale page or showing `status 413`.
