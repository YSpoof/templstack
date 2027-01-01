# Calling the server: redirects, statuses and failures

How a page or a call redirects or fails with a status, and what the error hook is told.
The rest of the page on procedures is `docs/server.md`.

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
later call replaces the destination; one over 4096 bytes answers 414, so a
destination from a visitor is checked with `ui.LocalPath` first
(`docs/securityforms.md`, "Cookies and sessions"; `examples/sessions/procs.go`):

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
`Pending()` stays true until the destination is shown, or until the navigation
that took its place ends. The browser goes there adding a history entry
(`docs/redirects.md`, with the limit for a link the browser follows itself).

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
failed page (`docs/errorpage.md`). Without one, or when none
renders, the answer is the plain one: the status text (`Forbidden`), or the
number for a status Go has no text for (499); a 404 is `404 page not found`,
the answer of a path or name nothing declares. A redirect wins over a failure,
and a failure over the status `ui.NotFound` set; among failures the last one
wins, even when a parent swallowed the error; a panic stays a 500. A chosen
status is not logged. Any other status (`ui.Fail(302)`, `ui.Fail(200)`) is a
bug: the render fails with a 500, and the log names the status. A middleware
answers the same way, without running the page, with
`ui.ErrorPage(w, r, status)` (`docs/middleware.md`).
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
status text alone (for a 404, `404 page not found`, an unknown name's), never
anything the application wrote. A message meant for
the visitor is a result: return it.

One generic message for any failed request, instead of a `Failed()` next to
each control, is a hand-written script on `templstack:error`, which the
runtime fires on `document` when a procedure, stream, shard, resource or form request
fails (`docs/runtimeevents.md`, `examples/runtime_events`):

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

Every failure answer the framework writes, the error page included, is
`Cache-Control: no-store`, whatever a middleware set, and carries no CDN cache
field; to cache a not-found page, answer it from an endpoint of your own
(`docs/middleware.md`, What a guard answers a navigation in place;
`ui/failurecache_test.go`, `ui/failuremarks_test.go`,
`ui/filefailure_test.go`). One answer is not the framework's: the bare 400 of
`net/http`'s `ServeMux` to the request target `*` (`GET * HTTP/1.1`), which
keeps what was set.

HTTP asks for a `WWW-Authenticate` header with 401; browsers accept the status
without it, and a handler around the program's can add it.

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
`Name` (the procedure's, shard's, stream's, resource's, form's or event's
name, `""` otherwise), `Status`
(of the answer), `Err` (as logged), and for a panic `Panic` (the value; `Err`
unwraps to it when it is an error) and `Stack` (function and file:line, no
argument values). One exception: a panic in the value expression of an
`Effect` fails the render with the error `rx: binding REF: the value
panicked: VALUE`, without `Panic` or `Stack`.

| Told, with `Kind` | Status |
| --- | --- |
| `page`: a page, layout or Go page function errs or panics | 500; 503 when that is the answer because the request's context ended (below) |
| `error page`: an error page or its layouts err or panic | the status it was rendered for |
| `procedure`: a panic, a result that does not encode, refused events | 500 |
| `shard`: a shard rendered again (deferred, lazy, polled) errs or panics | 500 |
| `resource`: a resource's function errs or panics at its endpoint (the request answers 200 with `[500]` for that set); one read in a render fails the page, kind `page` | 500; 503 as for a page |
| `stream`: a panic, or `runtime.Goexit`, before the first frame | 500 |
| `stream`: its function returns an error of its own, or calls `cx.Fail` outside 400 to 599, before the first frame of its own answer, once a deadline passed or a middleware cancelled its own context, the client still there | 503 |
| `stream`: any failure after the first frame, a broken limit, a function that outlives its limit while the client is there | 200, the answer ends with `["fail"]` |
| `form`: a form's function panics, returns an error that is not a field error (or an `Invalid` naming no field), calls `cx.Fail` outside 400 to 599, redirects to a refused destination (`cx.Redirect("")` included) or emits refused events; `Name` is the form's name as given to `ui.NewForm`; a 422 is not told | 500 |
| `form`: a handler before the page read the URL-encoded body, so the submission is refused before the function (`docs/forms.md`, "Where a form posts") | 400 |
| `middleware`: a middleware hands the request on twice, or with a context not derived from its own | 500 (handed on twice: the first run's answer stands) |
| the request's kind: a refused redirect destination (also a middleware's or a path rule's), `ui.Fail` or `cx.Fail` outside 400 to 599 | 500; for the `Fail` of a page or a resource, 503 as for a page on a request whose context ended |
| `event`: a server event's middleware panics, or its audience's function fails, at a live connection's checks; `Name` is the event's name (a live shard's or resource's is told with kind `shard` or `resource`) | 500 |
| `live`: a misuse of `ui.Invalidate`, `ui.InvalidateFor`, `ui.Emit` or `ui.EmitFor` (a shard or resource that is not live, an event not declared, a refused audience or detail), outside development mode and tests, once per mistake; `Name` is the shard's, resource's or event's name, `r` is nil (`docs/liveshards.md`, `docs/serverevents.md`) | 0 |

Not told: a redirect, a chosen status (`ui.Fail(403)`, `cx.Fail(409)`),
`ui.NotFound`, a path that names no page, a refused request (400 but for the
form's above, 403, 404, 405, 413, 414, 415: a redirect destination refused for its length alone is a
414), a client that went away (a render that returns the context's
error once the request's context is done is logged at debug level, and no
error page is tried for it: nothing is answered, or 503 when a deadline
passed or a middleware of the chain cancelled its own context while the client
is still there, as for a resource and a stream before its first frame: the 503
goes through the framework's writer, with the cookies a 5xx keeps, and a middleware's cancel is
logged as a warning with the path (what the chain writes after it does not
change the status); a stream's function that outlives its limit after
the client left is logged at debug level too), a stream the server's
shutdown ended (`["shutdown"]`, logged at debug level, also when its function
outlives the grace), a panic in a middleware (net/http logs it).

A page or a resource's endpoint whose function panics, or returns an error
other than the context's, after a deadline passed or a middleware cancelled its
own context is told, with the 503 the client is answered as `Status`; with 500
when the client went away, which is answered nothing, and for a read that rides
in a mutation's answer, which is sent without it. A read of a view navigation
that failed before the page's render ended so is told with the 503 too. A
stream's own error before its first frame is told with 503 only while the
client is there; an attached stream (`X-Templstack-Attach`) that stopped with
its request before it began answers 409 `stale` and is not told. A chosen status
(`ui.Fail(403)`) on such a request is answered 503 and not told
(`ui/endedfailure_test.go`).

A navigation the browser renders (`docs/pageviews.md`) whose read fails tells
the hook once, what the page's GET tells (kind `page`), not once per failed
read: the failures of its reads are dropped and the page renders again.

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
