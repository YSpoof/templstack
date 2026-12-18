# Testing

Package `github.com/yspoof/templstack/ui/uitest` tests an application through
its `http.Handler` as the browser and the runtime use it: pages, procedures,
streams, shards, resources and forms, without a browser and without writing paths,
headers, bodies or markers by hand. The snippets below are tests of
`ui/uitest/example_test.go`, which run.

## Setup

```go
func TestHome(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/")
	if page.Status != http.StatusOK || !strings.Contains(page.Clean(), `<p class="name">Ada</p>`) {
		t.Errorf("GET /: %d\n%s", page.Status, page.Clean())
	}
}
```

- `uitest.New(t, h)` returns a `*Client`, one visitor of one handler. Each
  request is served in the test's process as an HTTPS request to `localhost`,
  which development mode (`TEMPLSTACK_DEV=1`) serves too, so one test runs in
  both modes. Requests reach the handler as a server hands them over: the
  request line in origin form (`r.RequestURI` is `/path?query`, `r.URL` has
  no scheme or host), the client's host in `r.Host`. Redirects are not
  followed: a 303 is an answer.
- Every request returns an `*Answer`: `Status`, `Header` and `Body` as the
  handler wrote them. `Clean()` returns `Body` without the framework's
  markup, every `data-templstack-*` attribute included (below): assert on
  those attributes in `Body`.
- `Get(path)` loads a page as a document; `Navigate(path)` as the runtime's
  navigation in place, where a page that redirects answers 204 and
  `Redirect()` reads the destination. A typed link is passed as
  `string(link)`.
- A helper fails the test with `t.Fatalf` on the `t` of the client, before
  any request when the test is wrong (a shard given to `Call`, a path without
  a leading `/`). A panic of the handler fails it with the value and the
  stack.
- With more than one route tree, a client of one tree's `Handler()` reaches
  only what that handler serves; a test of two trees makes two clients.

## Clean bodies

`Clean()` returns the body without what the framework owns: the marker
comments, the signal table (`<!--ts= TOKEN ...-->`, which `Body` keeps) and the
`data-ts-` attributes that carry the render's token, every
attribute named `data-templstack` or starting with `data-templstack-`
(author-written ones such as `data-templstack-reload` too, `data-templstack-key`
of a keyed row, which a test reads from `Body`, and any the framework adds
later), the runtime's script element (`ui.Scripts()`'s or one
written by hand at `/_templstack/runtime.js`), the `modulepreload` links of
`ui.Scripts()`, whose URLs change with every framework version, and the
stylesheet's link element. Nothing else changes, so a test can compare exact
markup, also after a framework upgrade. A marker without the token, such as one in visitor data, stays, as
the browser ignores it. A test that checks a framework attribute reads `Body`.

## Cookies and a second visitor

```go
func TestSignIn(t *testing.T) {
	c := uitest.New(t, Handler())
	if !uitest.Value[bool](c.Call(signIn, "ana", "secret")) {
		t.Fatal("sign-in refused")
	}
	if page := c.Get("/members"); page.Status != http.StatusOK {
		t.Errorf("signed in: %d", page.Status)
	}
	stranger := uitest.New(t, Handler())
	if page := stranger.Get("/members"); page.Status != http.StatusSeeOther || page.Redirect() != "/signin" {
		t.Errorf("a stranger: %d %q", page.Status, page.Redirect())
	}
	if answer := stranger.Navigate("/members"); answer.Status != http.StatusNoContent || answer.Redirect() != "/signin" {
		t.Errorf("a stranger in place: %d %q", answer.Status, answer.Redirect())
	}
}
```

A client keeps the cookies its answers set, the session's `__Host-` cookie
included, sends them with its later requests and drops deleted ones. Two
clients share none. `c.Cookie(name)` reads a cookie as `ui.Cookie` does,
`c.SetCookie(name, value)` plants one as `ui.SetCookie` writes it; the name
has no prefix in either mode, and the session's may be read or planted. The
client's requests are HTTPS, so a handler behind `ui.PlainHTTP` gives it the
cookies of the secure form, as `ui.Hosts` does (`TestPlainHTTPHandler`); for
the plain form, see "Plain HTTP" below.

The flash's cookie is planted as the server writes a flash:
`c.SetCookie("flash", "success:Saved")` seals `success:Saved` with the key
of the current secret (`ui.Secret`, else the process's random one), and
`c.Cookie("flash")` reads `""` for a value that does not open with it. A
test of a flash sealed under another secret, or of a forged one, sends the
raw header instead:
`c.Header.Set("Cookie", "__Host-flash="+value)` (`flash=` in development
mode and the plain form).

A cookie the application names itself, such as a legacy `sid`, goes in the
client's header: after `c.Header.Set("Cookie", "sid=legacy")` every request,
`Do` included, carries it beside the jar's cookies; a `Cookie` header of the
request given to `Do` replaces them (`TestRecipeOwnCookie`).

## Headers

```go
func TestTheme(t *testing.T) {
	c := uitest.New(t, Handler())
	c.SetCookie("theme", "dark")
	c.Header.Set("Accept-Language", "pt-BR")
	if page := c.Get("/theme"); !strings.Contains(page.Clean(), `<p class="theme">dark</p>`) {
		t.Errorf("theme:\n%s", page.Clean())
	}
}
```

`c.Header` is sent with every request, under the helper's own headers. What
each request carries, besides it and the cookies (`From` changes `Origin`
and `Sec-Fetch-Site`: see Forged requests):

| Helper | Request |
| --- | --- |
| `Get` | `GET`, `Sec-Fetch-Site: none` |
| `Navigate` | `GET`, `Sec-Fetch-Site: same-origin`, `X-Templstack-Navigate: 1` |
| `Call`, `Stream`, `Refresh` | `POST`, `Sec-Fetch-Site: same-origin`, `Origin: https://localhost`, `X-Templstack-Request: 1`, a JSON body |
| `Submit` | `POST`, `Sec-Fetch-Site: same-origin`, `Origin: https://localhost`, the form's body |
| `Submit` with `InPlace()` | the same and `X-Templstack-Request: 1` |

A browser's runtime also sends `X-Templstack-Page`, the build of its page.
The helpers but `ViewNavigate` never do: in one process the build is always
the current one, so no request of theirs is answered 412. `ViewNavigate`
sends the build its page on screen announces (see Resources).

## Subtests

```go
func TestMembers(t *testing.T) {
	c := uitest.New(t, Handler())
	uitest.Value[bool](c.Call(signIn, "ana", "secret"))
	for _, path := range []string{"/members", "/theme"} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			if page := c.With(t).Get(path); page.Status != http.StatusOK {
				t.Errorf("%s: %d", path, page.Status)
			}
		})
	}
}
```

`c.With(t)` returns a client that reports to the subtest's `t`, shares the
handler and the cookies of `c` and starts with a copy of its `Header`. Its
answers report to that `t` too, so a parallel subtest never fails its parent
from its own goroutine. The clients share one cookie jar, safe for
concurrent use; set `c.Header` before parallel subtests start, and change
only a subtest's own client's `Header` after.

## Plain HTTP

`uitest.NewPlain(t, h, "192.168.1.5:8080")` is a browser on the plain HTTP
page `http://192.168.1.5:8080`, for a handler served with `ui.PlainHTTP`, or
with `ui.Hosts` over plain HTTP by mistake.

```go
func TestPlainSignIn(t *testing.T) {
	c := uitest.NewPlain(t, ui.PlainHTTP(Handler(), "192.168.1.5:8080"), "192.168.1.5:8080")
	uitest.Value[bool](c.Call(signIn, "ana", "secret"))
	if c.Cookie("session") == "" {
		t.Error("the sign-in left no session")
	}
}
```

It sends no TLS and no `Sec-Fetch-*`, so the cross-origin check compares
`Origin` with `Host`. Its jar keeps what that browser keeps: behind
`ui.Hosts` outside development mode nothing, so a sign-in does not last.
Development mode answers 403 to a name other than an IP address,
`localhost`, `.localhost` or `TEMPLSTACK_DEV_HOSTS`
(`ui/uitest/plain_test.go`).

A local host (`localhost`, a name under `.localhost`, a loopback address)
is different: a browser treats it as a secure context although there is no
TLS, so its client sends the `Sec-Fetch-*` headers of `New`'s requests and
keeps `Secure` and `__Host-` cookies, and `Cookie`, `SetCookie` and
`Flash` work behind `ui.Hosts` and `ui.PlainHTTP` alike. For a local tool
behind its own host guard: `uitest.NewPlain(t, guard(Handler()),
"127.0.0.1:47600")` (`ui/uitest/plainlocal_test.go`).

## Any other request

```go
func TestStaleBuild(t *testing.T) {
	c := uitest.New(t, Handler())
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/fixture.greet", strings.NewReader(`["Ada"]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("X-Templstack-Page", "another build")
	if answer := c.Do(r); answer.Status != http.StatusPreconditionFailed {
		t.Errorf("a page of another build: %d", answer.Status)
	}
}
```

`c.Do(r)` sends a request no helper sends, such as a refused or forged one,
or one with `X-Templstack-Page`. It keeps `r`'s method, path, headers and
body, makes it a request to the client's origin (HTTPS to `localhost` for
`New`), puts `c.Header` under `r`'s headers and adds the client's cookies
unless `r` has a `Cookie` header. It adds no other header. `Do` and `Body`
depend on the wire format.

## Forged requests

```go
func TestForgedSave(t *testing.T) {
	c := uitest.New(t, Handler())
	emits := uitest.RecordEmits(t)
	evil := c.From("https://evil.example")
	if answer := evil.Call(save, "forged"); answer.Status != http.StatusForbidden || len(emits.Taken()) != 0 {
		t.Errorf("a call from another site: %d", answer.Status)
	}
	if page := evil.Get("/"); page.Status != http.StatusOK {
		t.Errorf("a link from another site: %d", page.Status)
	}
}
```

`c.From(origin)` returns the same visitor, sharing the cookie jar, whose
helpers send their requests from a page of `origin`: `Origin: origin` where
a browser sends one (not on a document load), and the `Sec-Fetch-Site` a
browser computes: `same-origin` for the client's own origin, `same-site`
for its host on another port, `cross-site` for another host or scheme and
for `"null"`, the opaque origin of a sandboxed frame. A client of
`NewPlain` outside the local machine sends `Origin` alone. Every other
header stays the one of the client's own page, and `Do` is unchanged. A
refusal seen this way comes from the endpoint's origin check alone: the
forged request carries the visitor's cookies, `SameSite` ones included,
which a browser would leave out, and the runtime's `X-Templstack-Request`,
which a browser sends to another origin only after a CORS preflight. A host
under `.localhost` that is a subdomain of the client's, or the reverse,
fails the test: whether it is the same site depends on the browser's list
of public suffixes.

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
as the runtime reads them. `a.Viewed()` reports the frame document, the page
with its region empty, whose `a.Item(i)` reads read i as `PageData`'s does.
Otherwise the answer is what the runtime gets instead: the page's answer to
`Navigate`, whole, when the frame or the visitor on screen differ, a read
failed, a flash waits or the page fails or redirects (the answer does not
say which); a redirect answer (`a.Redirect()`); a refusal, such as a guard's
403, as the page's navigation gets it, or 412 for a `from` of another build.
It sends the request whether or not the runtime would make it
(`RendersInBrowser`; the runtime answers the other form of a slash tree's
address itself, with the redirect); with the default `ServerNavigation`, the
page answers it as a POST without the header.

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

### Every resource refuses an anonymous visitor

`c.Resources()` lists the resources the client's handler serves (those its
route tree owns), sorted by name, each a `uitest.ResourceInfo`: `Name`, `Args`
(the Go type of each argument, as text), `Live` and `ZeroArgs()`.
`c.ResourceByName(name, args...)` reads one as `c.Resource` does. Procedures,
shards, forms and streams are other endpoints and are not listed.

```go
func TestResourcesRefuseAnonymous(t *testing.T) {
	c := uitest.New(t, Handler()) // no cookie: an anonymous visitor
	// the resources meant for everyone:
	open := map[string]bool{"data.where": true, "fixture.mine": true, "fixture.visits": true}
	for _, r := range c.Resources() {
		a := c.ResourceByName(r.Name, r.ZeroArgs()...)
		if !open[r.Name] && a.Status == http.StatusOK {
			t.Errorf("%s (%v) answers an anonymous visitor", r.Name, r.Args)
		}
	}
}
```

It proves that a guard in the package's middleware refuses the visitor: the
middleware runs before the arguments are read, so zero values are as good as
any. It does not prove the check inside the function: that runs after
decoding, on zero values, and an answer other than 200 may come from the
function failing for them (`cx.Fail(404)` for page 0) rather than from the rule.
Test those resources with arguments of a real record, by handle, past the
guards (Testing the check inside the function).
`ResourceByName` fails the test for a name the handler does not serve.
`Resources()`, and `ResourceByName` through it, finds the route tree with a
probe request sent through the client's handler without the client's cookies
or headers: a wrapper around `Handler()` that answers that request itself,
such as one that refuses anonymous requests with 401, hides the tree, and the
test fails with `uitest.Resources: the client's handler reaches no route tree
at /`; list and read by name on a client of the bare `Handler()`, and send the
requests through the full handler by handle (`c.Resource(handle, args...)`).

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
  `form` posts from `page`, as a browser without JavaScript does: a success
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
  sends a sealed token instead, to test the function alone. A stored field
  without either is sent empty.
  `c.DirectHook("/page", form, "begin", body)` sends one hook request,
  `"begin"`, `"sign"`, `"complete"` or `"abort"` with its JSON body, and
  returns its answer whatever the status: the guard's 401 for the plain
  client, the hook's refusal (404) for a viewer who is not the owner
  (`PastGuards`), 200 and the fields for the owner, 204 for abort. `Direct`
  fails the test on a refusal, so a test of the refusal uses this.
- Bodies are written as a browser writes them: line breaks in names and
  values as CRLF, and in a part's name or file name a quote, CR and LF
  percent-encoded.

## Testing the check inside the function

A declaration behind a guarded directory checks twice: the directory's
middleware, and the check inside its function, on the visitor's arguments.
With the plain client the guard answers first for every visitor the
function's check would refuse. `c.PastGuards(stand)` returns a copy of `c`
whose requests run behind `stand` wherever they would run behind a directory's
middleware: a stand-in the test writes, which puts in the context what the
real guard puts there for the viewer under test, and refuses nobody. Every
helper then reaches the function, and the answer is the function's own.

```go
func TestOwnerOnly(t *testing.T) {
	as := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r.WithContext(owned.WithViewer(r.Context(), name)))
			})
		}
	}
	c := uitest.New(t, owned.Handler())
	if a := c.PastGuards(as("bob")).Call(owned.Rename, "new"); a.Status != http.StatusNotFound {
		t.Errorf("bob renames: %d", a.Status) // the function's cx.Fail(404)
	}
	if a := c.PastGuards(as("ann")).Resource(owned.Note); a.Status != http.StatusOK {
		t.Errorf("ann, the owner: %d", a.Status)
	}
}
```

The stand-in counts as the chain that ran, so a page past the guards places
the shards and reads the resources of its directory. Everything else stays
real: the origin and token checks (`From` of the copy is still refused 403),
decoding, bounds, the endpoint's request. A client `With` or `From` makes of
the copy is past the guards too; `c` is not. The stand-in travels in the
context of the client's requests: no request from the network can carry it.

A passing test proves that the function's own check refuses that viewer, or
answers for it. It does not prove that the real guard and the function agree
on who the viewer is: what `stand` puts in the context is the test's claim.
Test the guard with the plain client.

## Testing one middleware

`c.PastGuards(mw)` runs one directory's middleware alone, in place of every
chain, on a real request of each kind to a page of its directory, where the
`ui` helpers of a served request work. A closure around `next` records what it
handed on; here `membership` (example_test.go) refuses an anonymous visitor
with `ui.ErrorPage(w, r, 404)` and answers a view navigation with the page.

```go
func TestMembership(t *testing.T) {
	ui.ServerNavigation(false) // view navigations are off by default
	t.Cleanup(func() { ui.ServerNavigation(true) })
	var handed *http.Request // the request membership handed on
	c := uitest.New(t, owned.Handler()).PastGuards(func(next http.Handler) http.Handler {
		return membership(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { handed = r; next.ServeHTTP(w, r) }))
	})
	if a := c.Get("/note"); a.Status != http.StatusNotFound || handed != nil {
		t.Errorf("anonymous: %d", a.Status)
	}
	c.SetCookie("user", "ann")
	if a := c.Get("/"); a.Status != http.StatusOK || handed == nil || owned.Viewer(handed.Context()) != "ann" {
		t.Errorf("a document load: %d", a.Status)
	}
	if a := c.ViewNavigate(c.Get("/"), "/note", uitest.Read(owned.Note)); a.Viewed() {
		t.Error("a view navigation got the frame document, not the whole page")
	}
}
```

This proves what the middleware answers and hands on; its `ui.ErrorPage` is
the innermost guarded directory's page. It does not prove its place in the real
chain, which it replaces whole: stand `first(mw(next))` for an outer one's
context values. A client none of whose requests runs behind a chain fails.

## The differential test of page views

`internal/differ` runs, for each page of an example tree whose view navigates
(`templstack generate -explain` says `SSR+CSR`), a navigation the server renders
(`ui.ServerNavigation(true)`, the default) and one the browser renders from the
page's view (`ui.ServerNavigation(false)`), in headless Chrome, with one
interaction on the page region after each (a click on the first element with a
click handler, else a typed value). Each tree has a `differ_e2e_test.go` that
lists its pages; the trees beyond three small ones run with `TEMPLSTACK_DIFF=1`
(`scripts/e2e.sh -run Differ`), and the report is `.templstack/differ-report.txt`.

It compares, before and after the interaction, the page region's markup (render
tokens replaced, attributes in name order), its framework comments and marker
attributes, the state identities of its blocks, the keys of the kept nodes
(`data-templstack-keep`), the title and the address; and that the first run was
rendered by the server and the second by the browser.

It does not compare element properties (`value`, `checked`, `selected`), what
is outside the page region (layouts, the head but the title), focus, scroll,
cookies, or the requests made (recorded in the report, not compared). The state
identities of the page's own signals are held by the coherence suites
(`internal/coherence`). A page that differs today has an entry in
`internal/differ/known.go`, which excuses only what it names: the text that its
`reads` replace in the markup of the regions (a time, a count of renders), or,
with `render`, that the browser run was rendered by the server. The page fails
when it differs in anything else, and fails once it is equal: the fix removes
its entry.

## Known gaps

- The refusal of another host in development mode cannot be tested through
  `Do` of a client of `New`, which replaces the host with `localhost`; a
  client of `NewPlain` reaches it.
- The jar of a client of `New` checks neither the `__Host-` rules nor
  `SameSite`, and that of `NewPlain` no `SameSite`: a cookie a browser would
  reject can pass, and a client of `From` sends every cookie a browser would
  leave out of a cross-site request.
- A client of `NewPlain` on a local host keeps the `Secure` and `__Host-`
  cookies a plain HTTP answer sets, as Chrome and Firefox do on localhost;
  Safari does not, so a sign-in that lasts in the test may not last there.
- `uitest.Direct` puts each part without a CORS preflight and reads the
  store's `collect` header whether or not the store lists it in
  `Access-Control-Expose-Headers`, so it can pass against a store that a
  browser's upload fails on.
- A browser sends `Origin: null` on a form posted from a page with
  `Referrer-Policy: no-referrer`, which the framework's check refuses over
  plain HTTP (no `Sec-Fetch-Site` there); `NewPlain` sends
  `Origin: http://host`, so a test passes where such a page fails, unless it
  sends the form through `From("null")`.
- `NewPlain` fails the test for a host with `:80`: a browser sends no port
  for http's default one, so write `"lan.example"`, or a test passes where
  the browser, sending `Host: lan.example`, gets 403.
- A shard's scoped signals are sent with the values the page rendered,
  never with ones a visitor changed in the browser (see Shards), and no
  JavaScript runs: what the runtime does with an answer is the browser tests' work, and so
  is what a content security policy refuses: both the nonce policy of
  `examples/csp` and `script-src 'self'` run in headless Chrome
  (`docs/security.md`).

## What is promised

The package path, its functions and types, and the behavior described here
are a compatibility promise. The wire format is not: paths, bodies, header
values and marker forms may change, and so may `Body` beyond what the
application renders. `Do` and `Body` are the escape hatch, and depend on it.
