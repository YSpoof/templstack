# Testing features

For someone who has read `docs/testing.md`. The client's helpers for each
feature of the framework: procedures and streams, shards, resources and page
views, forms and the time limits of the runtime's requests.

## Procedures and streams

```go
func TestGreet(t *testing.T) {
	c := uitest.New(t, Handler())
	if got := uitest.Value[string](c.Call(greet, "Ada")); got != "Hello, Ada, from the server." {
		t.Errorf("greet: %q", got)
	}
	answer := c.Call(add, "milk")
	if !answer.Refreshes(list) {
		t.Error("the list is not rendered again")
	}
	if events := answer.Emitted(); len(events) != 1 || events[0] != (uitest.Event{Name: "app:toast", Detail: "saved: milk"}) {
		t.Errorf("events: %v", events)
	}
}
```

- `c.Call(proc, args...)` calls the procedure declared as `proc`: a renamed
  procedure is a compile error in the test.
- `uitest.Value[R](answer)` reads the result as an `R`, and fails the test
  for anything else, such as a 204 redirect (`answer.Redirect()`) or a 403,
  whose message holds the start of the body, or a result of another type
  (`ID` is not `int`). For an answer of `Do` only the wire's types are
  checked: a named type reads as its underlying type.
- `answer.Refreshes(item)` tells whether the call asks the page to render a
  shard again, or to read a resource again (`cx.Refresh`);
  `answer.RefreshesPage()`, whether it asks the browser to refresh the page
  on screen (`cx.RefreshPage`); `answer.Emitted()` returns the events of
  `cx.Emit`, in order.

The arguments are checked against the procedure's parameters before the
request, as a call site checks them: the count must match, an argument
assignable to its parameter's type is taken, and an `int`, `float64`,
`string` or `bool`, the types of untyped constants, is converted to a
parameter of that underlying type when no value is lost: `c.Call(scale, 2)`
for a `float64`, `c.Call(toggle, 1)` for `type ID int`. An `int` beyond 2^53
for a `float64`, a fraction for an `int`, a value of another named type, an
`int` for a `string` or a rune fail the test, naming the argument's
position and both types.

```go
func TestTicks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := uitest.New(t, Handler())
		values, failed := uitest.Frames[int](c.Stream(ticks, 3))
		if !slices.Equal(values, []int{1, 2, 3}) || failed {
			t.Errorf("ticks: %v, failed %v", values, failed)
		}
	})
}
```

`c.Stream(stream, args...)` returns once the stream's handler returned;
`uitest.Frames[V]` returns its values and whether it failed (`["fail"]`,
or `["shutdown"]`, which a page reads as a failure unless the stream
restarts), skipping the
`["ping"]` frames a stream gets after 15 seconds without one (in a bubble
too, so compare `Body` only for streams that are never idle that long). A
stream that never ends blocks the test, also one that stays open
(`ui.NoLimit`): read its first values with `c.StreamFirst(n, stream,
args...)`, which cancels its request after the nth as a page that goes away
does (Frames then expects no last frame), give it an end or a limit (`ui.StreamLimits`), or
run the test in a `testing/synctest` bubble, where a stream that waits a
second between values takes no real time. A client starts no goroutine of
its own, so it works in a bubble.

Live shards work in a bubble too. `ui.Invalidate` needs no connection, so
code under test calls it in a bubble or not, and its 100 ms rule runs on the
caller's clock: in a bubble the first frame goes out at once and the
trailing one after 100 ms of fake time (`time.Sleep`, then
`synctest.Wait`). A test that ends with a trailing frame pending leaves the
shard working for the other tests of the binary. A live connection opened
in a bubble must end before the test function returns: cancel its request's
context and wait for the handler, or the bubble reports it blocked. While it
is open, nothing outside the bubble may call `ui.Invalidate` for its shards
(a parallel test, a goroutine started earlier): Go stops the test binary with
`send on synctest channel from outside bubble`. The same happens when an
earlier test of the binary, outside a bubble, left a trailing frame armed on
the real clock (two `Invalidate` calls within the 100 ms interval): it fires
into the connection a later test opens in a bubble. Let 100 ms of real time
pass, or end the earlier test after its trailing frame ran, before opening a
connection in a bubble; the repository's own tests wait for it
(`drainRealTrailing` in `ui/livebubble_test.go`).

`c.Live(page)` opens the live connection a page answered to the client holds
while shown, with its cookies: `Shards()` lists the live shards it kept for
this visitor, `Next()` returns its next frame but a ping, waiting for it, and
`Close()` ends it (the test's end does too); `Events()` lists the server
events it kept (`ui.NewEvent`, `docs/serverevents.md`), whose frames `Next()`
returns with their detail. `live.Attach(stream, args...)` reads a stream
declared with `ui.Restart` on the connection, as the page does, and returns
the attach request's answer and the stream's id: its frames come from
`Next()` (`attach`, `value`, `end`, `fail`, with `Stream`), and
`uitest.LiveValue[V](live, f)` reads a value frame. The client does not
change a connection's names in place (`POST /_templstack/live/names`,
`docs/liveshards.md`): open `c.Live` on the next page, whose names pass the
same checks. It serves the
connection in a goroutine of its own, in the bubble when there is one:

```go
func TestListPushed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := uitest.New(t, Handler())
		live := c.Live(c.Get("/"))
		ui.Invalidate(list) // what the code under test does
		if f := live.Next(); f.Kind != "refresh" || f.Name != "fixture.list" {
			t.Errorf("frame %+v", f)
		}
	})
}
```

`c.Live(page, uitest.Listening(res)...)` lists live resources
(`docs/resources.md`, "Live"), after the shards, as the page's runtime does:
`Listening(res)` with the generation the page's table carries for `res`
(it fails the test for a page that carries none: a page shows a live
resource where a reactive read follows it), `ListeningAt(res, gen)` with
the generation stated, `0` or an old one to be told at once. `Resources()`
lists the resources the connection kept, a resource the visitor's
middleware refuses left out. `ui.Invalidate(res)` and `ui.InvalidateFor(res,
audience)` reach it as a `resource` frame, with `Name` and no data; a
stale generation at connect answers one frame:

```go
func TestVisitsPushed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := uitest.New(t, Handler())
		live := c.Live(c.Get("/live"), uitest.Listening(visits))
		ui.Invalidate(visits) // what the code under test does
		if f := live.Next(); f.Kind != "resource" || f.Name != "fixture.visits" {
			t.Errorf("frame %+v", f)
		}
	})
}
```

`uitest.RecordEmits(t)` records each server event that `ui.Emit` and
`ui.EmitFor` accept until the test ends, with no connection: `Taken()`
returns them in order, as `uitest.ServerEvent{Name, Audience, Detail}`. The
record is the program's: a parallel test that emits shows in it too.

```go
func TestSaveTellsPages(t *testing.T) {
	c := uitest.New(t, Handler())
	emits := uitest.RecordEmits(t)
	uitest.Value[bool](c.Call(save, "draft"))
	if got := emits.Taken(); len(got) != 1 || got[0].Name != "fixture:saved" || got[0].Detail != "draft" {
		t.Errorf("emitted %+v", got)
	}
}
```

## Shards

```go
func TestResults(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/")
	first := page.Shard(results, 1)
	if answer := c.Refresh(first, "gol", 5); answer.Clean() != `<ul class="results"><li>golang</li></ul>` {
		t.Errorf("results: %d %s", answer.Status, answer.Clean())
	}
}
```

`answer.Shard(shard, n)` finds the nth placement of a shard, from 1 in
document order, nested ones included, in a page or in a shard's answer; with
no such placement the test fails, naming the shard, `n` and the count found.
A page without one agreed token has none (`docs/testing.md`, "Clean bodies").
A signal argument the page placed as `[0]` takes its type and value from the
answer's signal table; one the table lacks fails `Refresh`, naming the shard
and the identity. `c.Refresh(placement)` renders it again with the placed arguments, or with
new ones, checked as `Call` checks them; a signal argument takes the value
and keeps its identity. It sends the signals of the shard's scope, its own
and those of shards nested in it, with the values the answer's signal table
holds, as a browser does on its first refresh; that includes the shard's
`State` no marker captures, which reaches the browser all the same. A test cannot set a state
value directly: reach it as the page does, through the arguments or a
preceding call, and refresh a placement of the answer that shows it.

A placement is not bound to its client: to test what a visitor who is
signed out gets, take it from a signed-in client's page and refresh it from
a client without the session, then read `Status` (`TestRecipeShardSignedOut`).

For a procedure or form declared with `ui.Refreshes`
([singleflight.md](singleflight.md)), `c.Showing(placements...)` returns a
client, the same visitor, whose next calls and submissions in place carry
the placements' requests as the runtime sends them; `answer.Rendered(p)`
returns the render the answer carries for `p` as the answer of the
placement's own request (status 200, its headers, the content as `Body`,
so `Clean` and `Shard` work on it), or nil when there is none: the function
did not refresh the shard, or the shard is behind other middleware.
`Value`, `Stayed`, `Refreshes` and `Emitted` read such answers as any.
A placement of a shard the procedure or form does not declare, more than
16, or `Showing` with a submission without `InPlace` fails the test.

```go
func TestAddInOneTrip(t *testing.T) {
	c := uitest.New(t, Handler())
	shown := c.Get("/").Shard(list, 1)
	answer := c.Showing(shown).Call(add, "milk")
	if r := answer.Rendered(shown); r == nil || !strings.Contains(r.Clean(), "<li>milk</li>") {
		t.Errorf("added: %d %q", answer.Status, answer.Body)
	}
}
```

## Resources

`c.Resource(res, args...)` reads one set through the resource's endpoint
(`Value` reads the result, `Status` a failed set's status), and
`uitest.Embedded[T](page, res, args...)` the result a page or a shard's
answer carries, false for a read the browser does not follow:
`docs/resources.md`, "Testing".

`c.ShowingResources(uitest.Shown(res, args...)...)` returns the same visitor
sending, with its next calls and submissions in place, the argument sets a
page shows of the resources a procedure or form declares with
`ui.Refreshes` (`docs/singleflight.md`, "Resources"; it shows the
`Showing` placements too). `answer.Carried(res, args...)` returns the item
the answer carries for a set, as the answer of the resource's own request:
`Value` reads its result as the caller's type, `Status` is the status the
resource chose. It returns nil when nothing rides for the set: the function
did not refresh the resource, redirected, failed or refreshed the page, or
the resource's middleware answered itself (the browser then asks). A set of
a resource the call does not declare, one that does not fit its
parameters, a set twice, more than 32 sets, a submission without `InPlace`,
and `Carried` for a set the request did not carry fail the test.

```go
func TestRefreshedPostsRide(t *testing.T) {
	c := uitest.New(t, Handler())
	a := c.ShowingResources(uitest.Shown(posts, 2)).Call(ride, "posts")
	if rows := uitest.Value[[]PostRow](a.Carried(posts, 2)); len(rows) != 2 {
		t.Errorf("rows %v", rows)
	}
}
```

`c.PageData(path, uitest.Read(res, args...)...)` sends the page data request
of the page at path (`docs/pageviews.md`): a POST to the page's URL with
`X-Templstack-Data: 1` and the reads as `[NAME, ARGS]` tuples. It is off by
default: the test calls `ui.ServerNavigation(false)` first and restores it
with `t.Cleanup(func() { ui.ServerNavigation(true) })`, never in parallel
tests; off, the page answers as to a POST without the header. Only a route
tree's page with a view answers it (404 otherwise). The page's middleware
runs, then each resource's own, as for its endpoint; the page's function
and render do not. `a.Item(i)` is read i's item: `Status` is the status the
resource chose (`cx.Fail`), else 200 with the result `uitest.Value` reads.
A redirect reads as `a.Redirect()`; a read the page may not make (unknown,
of another tree, behind middleware the page's chain does not start with)
answers 400, and one its resource's middleware refuses answers as that
middleware does.

```go
func TestDataOfThePage(t *testing.T) {
	ui.ServerNavigation(false) // the page data request is off by default
	t.Cleanup(func() { ui.ServerNavigation(true) })
	c := uitest.New(t, Handler())
	if !c.HasView("/data") {
		t.Fatal("/data has no view: templstack generate -explain says why")
	}
	rows := uitest.Value[[]data.Row](c.PageData("/data", uitest.Read(data.Posts, 1)).Item(0))
	embedded, _ := uitest.Embedded[[]data.Row](c.Get("/data"), data.Posts, 1)
	if !reflect.DeepEqual(rows, embedded) {
		t.Errorf("data %v, embedded %v", rows, embedded)
	}
}
```

`c.HasView("/posts/{id}")` reports whether the page of that route pattern
passed the page check (`templstack generate -explain` says why not), in the
route tree the client's handler hands an address of that page to: with two
trees that both have `/`, each tree's client answers for its own. A pattern
that tree does not have fails the test. Both find the tree with one request
the tree's handler ends at once with a 400, before any middleware or page
runs and without a panic, so an application's recovering middleware never
sees it. `c.RendersInBrowser(pattern)` reports
whether a navigation to that page may be rendered in the browser: the tree's
`pages.js` names the page's view, which it does only after
`ui.ServerNavigation(false)`, for a page with a view.

`c.ViewNavigate(from, path, uitest.Read(res, args...)...)` sends the view
navigation the runtime sends for such a navigation from the page `from` on
screen: the page data request with `X-Templstack-Navigate: 1` and the frame
digest, visitor's tag and build `from`'s runtime script element announces,
as the runtime reads them, and its head digest in `X-Templstack-Head`.
`a.Viewed()` reports the frame document, the page
with its region empty, whose `a.Item(i)` reads read i as `PageData`'s does.
Otherwise the answer is what the runtime gets instead: the page's answer to
its navigation, whole, when the frame or the visitor on screen differ, a read
failed, a flash waits or the page fails or redirects (the answer does not
say which), but the short answer (`a.LoadsDocument()`) when its head differs
from the `from`'s; a redirect answer (`a.Redirect()`); a refusal, such as a guard's
403, as the page's navigation gets it, or 412 for a `from` of another build.
It sends the request whether or not the runtime would make it
(`RendersInBrowser`; the runtime answers the other form of a slash tree's
address itself, with the redirect); with the default `ServerNavigation`, the
page answers it as a POST without the header.

`c.PrefetchView(from, path, uitest.Read(res, args...)...)` sends the same
request marked `X-Templstack-Prefetch: 1`, as the runtime sends it ahead of
the click, and answers what `ViewNavigate` answers (the frame document, with
`a.Item(i)`), a prefetch consuming nothing. A page that would show a flash is
not fetched ahead: `a.NotFetchedAhead()` reports that `204` without a build,
a redirect or a body (`LoadsDocument()` is false for it), the runtime drops
it and the click fetches the page, so the flash waits.

```go
func TestViewOfThePage(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	c := uitest.New(t, Handler())
	a := c.ViewNavigate(c.Get("/data"), "/data", uitest.Read(data.Posts, 1))
	if !a.Viewed() || len(uitest.Value[[]data.Row](a.Item(0))) != 2 {
		t.Errorf("%d %v", a.Status, a.Header)
	}
	if a := c.ViewNavigate(c.Get("/signin"), "/data", uitest.Read(data.Posts, 1)); a.Viewed() {
		t.Error("another frame on screen gets the frame document")
	}
}
```

`c.NavigateFrom(from, path)` is `Navigate` as the runtime sends it from the
page `from` on screen: the same request plus the head digest of `from`. A
destination that renders with another head answers `204` with the build and
no redirect, which `a.LoadsDocument()` reports (`Redirect()` and `Viewed()`
stay false): the runtime then loads the address as a document, as `c.Get`
does, and the short answer consumed nothing, so a flash waits for that load.
It is also the request after a write of a render key (`docs/urlstatewrites.md`,
"Writing a render key"): what typing `x` into a box bound to `q` shows is
`c.NavigateFrom(c.Get("/list"), "/list?q=x")`, or `c.ViewNavigate` for a page
the browser renders.
`LoadsDocument` also needs the body empty: a real connection drops a 204's
body, but the test client's recorder keeps it, so page content written into
the short answer is no "load as a document" answer, it shows.
Every navigation in place the runtime makes sends the head, a redirect's next
destination too: follow a redirect with `NavigateFrom(from, a.Redirect())`.

```go
func TestNavigateFromThePage(t *testing.T) {
	c := uitest.New(t, Handler())
	a := c.NavigateFrom(c.Get("/signin"), "/data")
	if a.LoadsDocument() { // another head on screen: the runtime loads a document
		a = c.Get("/data")
	}
	if a.Status != http.StatusOK {
		t.Errorf("%d %v", a.Status, a.Header)
	}
}
```

## Forms

```go
func TestSignUp(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Submit("/signup", signUp, url.Values{"Name": {"linus"}, "Age": {"42"}})
	if answer.Status != http.StatusSeeOther || answer.Redirect() != "/welcome" {
		t.Errorf("success: %d %q", answer.Status, answer.Redirect())
	}
	if kind, text := answer.Flash(); kind != "success" || text != "Saved" {
		t.Errorf("flash: %q %q", kind, text)
	}
	if page := c.Get("/welcome"); !strings.Contains(page.Clean(), "Saved") {
		t.Errorf("welcome:\n%s", page.Clean())
	}
	if page := c.Submit("/signup", signUp, url.Values{"Name": {"linus"}, "Age": {"12"}}); page.Status != http.StatusUnprocessableEntity {
		t.Errorf("too young: %d", page.Status)
	}
	taken := c.Submit("/signup", signUp, url.Values{"Name": {"ada"}, "Age": {"42"}}, uitest.InPlace())
	if errs := taken.FormErrors(); errs[""] != "This name is taken: try another." {
		t.Errorf("name taken: %d %v", taken.Status, errs)
	}
	noted := c.Submit("/signup", dialog, url.Values{"Note": {"call ana"}, "Keep": {"on"}}, uitest.InPlace())
	if stayed, keep := noted.Stayed(); !stayed || !keep {
		t.Errorf("stay: %d %v %v", noted.Status, stayed, keep)
	}
}
```

- `c.Submit(page, form, values)` posts `values` where the form declared as
  `form` posts from `page` (to its action from every page for a form
  declared with `ui.Action`; the upload hooks too), as a browser without
  JavaScript does: a success
  is a 303, a failure the page again with 422, which `Clean()` shows.
  `values` may hold what the input cannot, such as `"abc"` for an `int`;
  field names are the form's, rows included (`Items.0.Description`).
- With `uitest.InPlace()` the runtime's submission: a success is a 204
  redirect or a stay, a failure a 422 whose `FormErrors()` maps field paths
  to messages, `""` for the form's own error; empty when there are none, nil
  for any other answer. `Stayed()` reports a stay (`cx.Stay`) and whether it
  keeps the values (`cx.Stay(ui.KeepValues)`).
- `Flash()` returns the flash an answer delivers: by the cookie of a
  redirect, which the client keeps for the destination's render, or by the
  header of an answer in place.
- A form with a file field is sent as `multipart/form-data`.
  `uitest.File("Avatar", "a.png", data)` adds a file, its content type from
  the extension; `uitest.FileType` states it. A file field without a file
  gets the empty part a browser sends, and arrives as `nil`.
- A form with `ui.Direct` (`docs/directuploads.md`):
  `uitest.Direct("Cover", "a.png", data)` uploads the file as the runtime
  does, the begin hook, a PUT of each part to its URL over a plain HTTP
  client, sign for the parts without a URL, the complete hook, then sends
  its stored token with the form; serve the URLs from the test
  (`httptest.Server`). A begin or complete refused with field errors is the
  answer `Submit` returns. `uitest.Stored("Cover", ref, name, typ, size)`
  sends a sealed token instead, to test the function alone;
  `uitest.StoredExpired` with the same arguments sends one whose life has
  ended, the field error `ui.UploadExpired`; `uitest.StoredAsText("Cover",
  "photo.jpg")` sends the text a browser without JavaScript sends, the field
  error `ui.UploadNeedsScript`. Both are worded by `ui.ProblemText`, and the
  function does not run. A stored field without any of them is not sent.
  `c.DirectHook("/page", form, "begin", body)` sends one hook request,
  `"begin"`, `"sign"`, `"complete"` or `"abort"` with its JSON body, and
  returns its answer whatever the status: the guard's 401 for the plain
  client, the hook's refusal (404) for a viewer who is not the owner
  (`PastGuards`), 200 and the fields for the owner, 204 for abort. `Direct`
  fails the test on a refusal, so a test of the refusal uses this.
- Bodies are written as a browser writes them: line breaks in names and
  values as CRLF, and in a part's name or file name a quote, CR and LF
  percent-encoded.

## Time limits in tests

Every request the runtime sends has a time limit, 30 s unless the declaration
says otherwise (`docs/timelimits.md`). `uitest.CapTimeLimits(t, d)` shortens
it for the rest of the test: every page the process serves tells its runtime
to wait at most `d`, so a request without an answer fails with the reason
`timeout` after `d`, through the path of the real one:

```go
func TestExportTimesOutInABrowser(t *testing.T) {
	uitest.CapTimeLimits(t, 300*time.Millisecond)
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	// open srv.URL in a browser and click "Export": Failed() reads
	// "timeout" after 300 ms, not after the declared 3 minutes
}
```

The cap covers the requests whose lapse the page sees as a `timeout`:
procedure calls, shard requests, resource reads, submissions in place (the
upload stall and the answer's wait), direct-upload hooks, and a shard answer's wait for its code modules; a
direct upload's part that makes no progress is given up after `d` too, and
tried again as always. A declaration without
`ui.TimeLimit` is capped at `d` as its 30 s are; a limit shorter than `d`
stays; `ui.TimeLimit(ui.NoLimit)` stays unlimited. Never capped: a
navigation's own wait, the page refresh (both load the document when late),
start-up's code modules, streams, the live connection, prefetch and the rest
of "No limit, deliberately" in `docs/timelimits.md`.

`d` is in whole milliseconds, rounded down, from 1 ms to 2^31-1 ms; outside
that the test fails. A second call replaces the first; the test's end
restores the cap it found. Call it before the browser loads the test's first
page: the page announces the cap on its script element, which the head digest
covers, so a navigation in place between pages served under different caps
(or one and none) loads the document. The cap is one value for the whole
process, read once per document: do not use it with `t.Parallel`, nor beside
tests that serve pages in parallel (as `ui.ServerNavigation`). A `Client` has no timer to cap.

A check that drives the application as a program of its own (a browser
against a built image) has no test to pass: `uitest.CapTimeLimitsForProcess(d)`
sets the same cap for the life of the process, 0 lifts it. Call it from a
main built for that check behind a build tag of its own, before the server
starts; the production build never calls it, and nothing else sets a cap, no
header, cookie, query or environment variable: a file with `//go:build
timeouts` whose `init` calls `uitest.CapTimeLimitsForProcess(300 *
time.Millisecond)` is the whole of it. Package `uitest` imports Go's
`testing`, which is why the call stays behind the tag: `ui`, `rx` and the
other packages a program imports link none of it.

In a check that drives a real browser, hold the request (never answer it)
and wait for the cap to pass: the page then sees `timeout`, and for a call a
handler makes without handling its failure the console shows `templstack:
handler … failed` with `no answer within N ms`. That line is the expected
result of a capped call: a check that fails on console errors must allow it.

`uitest.DeclaredTimeLimits()` lists the declarations that name a limit, to
pin them or to find the long ones: each is a `uitest.TimeLimit` of the kind
(`"procedure"`, `"form"`, `"resource"` or `"shard"`, and `"upload"` for a
form's `ui.DirectUpload` `HookLimit`), the name and the limit
(`ui.NoLimit` for `ui.TimeLimit(ui.NoLimit)`), in whole milliseconds; sorted by kind, then name. A declaration without it, or a stream,
is not listed.

```go
func TestNoLongLimits(t *testing.T) {
	for _, l := range uitest.DeclaredTimeLimits() {
		if l.Limit > 5*time.Minute { // ui.NoLimit is negative: not here
			t.Errorf("%s %s waits %v", l.Kind, l.Name, l.Limit)
		}
	}
}
```
