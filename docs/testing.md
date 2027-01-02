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
  followed: a 303 is an answer, and `Follow` sends the next request ("Following
  a redirect").
- Every request returns an `*Answer`: `Status`, `Header` and `Body` as the
  handler wrote them. `Clean()` returns `Body` without the framework's
  markup, every `data-templstack-*` attribute included (below): assert on
  those attributes in `Body`.
- `Get(path)` loads a page as a document, with `Accept: text/html` as a
  browser sends it, or the `Accept` the test set in the client's `Header`;
  `Navigate(path)` as the runtime's navigation in place, with `Accept:
  text/html` as the runtime sends it, where a page that redirects answers 204 and
  `Redirect()` reads the destination. `Navigate` names no page on screen, so
  the page always comes back whole; `NavigateFrom(from, path)` is the
  runtime's request from the page `from` on screen (`docs/testingfeatures.md`, "Resources"), with the same
  `Accept`. A typed link is
  passed as `string(link)`.
- The `Accept` each helper sends decides an error answer: the error page for
  one that names `text/html`, the plain answer for none (`docs/errorpage.md`).

  | Helper | `Accept` |
  | --- | --- |
  | `Get` | `text/html`, or the client's `Header` |
  | `Navigate`, `NavigateFrom` | `text/html`, over an `Accept` of the client's `Header` |
  | `Follow`, `FollowFrom` | those of the helper they send: `Get`'s for a document redirect, `Navigate`'s or `NavigateFrom`'s for the runtime's |
  | `Do` | only what the request and the client's `Header` carry: a program's |
  | `ViewNavigate`, `PrefetchView`, `PageData` | none: a page data request |
  | `Call`, `Stream`, `StreamFirst`, `Resource`, `ResourceByName`, `Refresh`, `Live`, `Submit`, `DirectHook` | none: the client's `Header` only |

  A request built with `httptest.NewRequest` and served to the handler
  directly has no `Accept`: its error answer is the plain one. Use the
  client, or set `Accept: text/html` for the error page.
- A helper fails the test with `t.Fatalf` on the `t` of the client, before
  any request when the test is wrong (a shard given to `Call`, a path without
  a leading `/`). A panic of the handler fails it with the value and the
  stack.
- With more than one route tree, a client of one tree's `Handler()` reaches
  only what that handler serves; a test of two trees makes two clients.

## Following a redirect

```go
func TestSignUpLands(t *testing.T) {
	c := uitest.New(t, Handler())
	posted := c.Submit("/signup", signUp, url.Values{"Name": {"linus"}, "Age": {"42"}}, uitest.InPlace())
	page := c.Follow(posted)
	if page.Status != http.StatusOK || !strings.Contains(page.Clean(), "Saved") {
		t.Errorf("landing: %d\n%s", page.Status, page.Clean())
	}
}
```

`c.Follow(a)` sends the one request that comes next for the redirecting
answer `a`, with the client's cookies (the ones `a` set included), and returns
its answer, which may redirect again: call `Follow` again, there is no hop
limit.

| The answer `a` | What follows | Sent as |
| --- | --- | --- |
| 301, 302, 303 with `Location` | `GET` of the address, as a document | `Get` |
| 307, 308 of a `GET` | the same | `Get` |
| 204 with the destination (`Redirect()`): `Navigate`, `Submit` with `InPlace()`, `Call`, `ViewNavigate` | a navigation in place | `Navigate` |

A relative `Location` is resolved against the request's URL, its fragment is
dropped, the path goes as written and the query percent-encoded where a browser
encodes it (a space, the quotes, `<`, `>`, a byte outside ASCII). It is read as
a browser reads it: white space around it and tabs and line breaks inside it
dropped, a backslash before the query a slash, a run of slashes where the host
starts two. So `/\host` and `///host` name another host, as `//host` does, and
fail the test as the open redirects they are. `FollowFrom(from, a)` is the
runtime's redirect as `NavigateFrom(from, …)` sends it, with the head digest of
the page `from` on screen. It fails the test for a document redirect, which
loads a new document and leaves no page on screen: use `Follow`.

`Follow` fails the test for a nil answer, one that is no redirect, an address
of another origin or whose host is empty (`///`), a destination the runtime
refuses (relative, `//`, a backslash, a byte outside printable ASCII), and
a 307 or 308 of a request that was not a `GET`, which a browser repeats with
its body: send that with `Do`.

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
the browser ignores it. The token is the one the page's runtime script elements
announce: every `<script>`, however written, whose `src` is the URL of a runtime
that a `type="module"` element of the page loads, so a planted one counts too.
When they disagree, or one announces none, the page has no token, as the browser
binds nothing: `Shard` finds no placement, and `Clean()` drops every marker. A test that checks a framework attribute reads `Body`,
and so does one that checks that a value does not leak: the signal table, which
holds the values the page's expressions capture, is gone from `Clean()`.

## Comparing two answers

`Stable()` returns the whole answer as one text, for `==` or a map key: the
status, a `Name: value` line per header value (sorted by name, each name's
values in the order sent; `\`, CR and LF written `\\`, `\r` and `\n`, a name's
colon `\x3a`), a blank line and the body. What the framework makes anew for
every answer reads as a placeholder wherever it stands: the render's token
(`⟦TOKEN⟧`, or `⟦TOKEN1⟧`, `⟦TOKEN2⟧` for a call's answer with several shard
renders), the nonce (`⟦NONCE⟧`: of the script element of `ui.Scripts()`, and
of every `'nonce-…'` source of the answer's `Content-Security-Policy` and
`Content-Security-Policy-Report-Only` headers, so of a plain error, a
redirect or a JSON answer too), the session cookie's token
(`⟦SESSION⟧`), the flash cookie's expiry and tag (`⟦FLASHSEAL⟧`), and a direct
upload hook's sealed token (`⟦UPLOAD⟧`) and `expires` number (`⟦EXPIRES⟧`).
Each is read from where the framework wrote it, the nonce also from the
application's policy header, and replaced only when it has the exact shape the
framework writes; a nonce, which the application makes, only when it has 16
characters or more of base64 or hex. Anything else stays as sent: a
token-shaped string in visitor data, an application's own cookie named
`session` whose value is no session token, a short nonce. A difference in the
nonce's own value never shows, as `Stable()` cannot tell a constant from a
random one: make the nonce random per answer, not a constant per route. A
shard's render (`Rendered`) carries no policy header, so a nonce written
inside it stays as sent. A `⟦` of the answer
is written `⟦⟦`, so two texts are equal only when the answers are equal but for
replaced values: a
byte of a marker, a `data-ts-` value, a header or its values' order that
differs differs in the texts. A body sent with `Content-Encoding: gzip` is
compared decoded, its `Content-Length` the decoded length; `Item` and
`Carried` leave out the `Content-Length` of the answer they come from.

`Stable()` also takes an answer built by hand from `Status`, `Header` and
`Body` alone, for a request answered outside a client: take them from the
`Result()` of an `httptest.ResponseRecorder` (its `StatusCode` and `Header`,
which are what was sent; the recorder's `Header()` is the handler's live map,
which a middleware may still change after the answer is written) and from
`Body.String()`. It is read as a whole answer, as a client's: a gzip body is
decoded, its `Content-Length` the decoded length (one that does not decode
panics, as there is no test to fail). It names no
request, so a direct upload hook's token and `expires` stay as sent. The
other methods of `Answer` need an answer of a client.

Use it to prove two answers alike, as a refused name and an unknown one:

```go
func TestRefusedAnswersAsUnknown(t *testing.T) {
	c := uitest.New(t, hidden.Handler())
	refused, unknown := c.Get("/admin/posts/123"), c.Get("/admin/posts/123/x")
	if refused.Stable() != unknown.Stable() {
		t.Errorf("the refused page tells itself apart:\n%s\n----\n%s", refused.Stable(), unknown.Stable())
	}
}
```

Use `Clean()` to check markup of your own: it drops the framework's markers
and attributes, so a difference in them, the leak an alike test looks for,
would not show.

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
| `NavigateFrom` | the same and `X-Templstack-Head`, the head digest of the page on screen |
| `Call`, `Stream`, `Refresh` | `POST`, `Sec-Fetch-Site: same-origin`, `Origin: https://localhost`, `X-Templstack-Request: 1`, a JSON body |
| `Submit` | `POST`, `Sec-Fetch-Site: same-origin`, `Origin: https://localhost`, the form's body |
| `Submit` with `InPlace()` | the same and `X-Templstack-Request: 1` |
| `Submit` with `InPlaceValues()` | the same and `X-Templstack-Values: 1` |

`Submit` with `InPlaceValues()` is `InPlace()` from a page that renders forms
in the browser: it also sends `X-Templstack-Values: 1`, and `SentBack()`
returns the texts the 422 gives back, so a test can assert that a secret is
not among them (it fails the test for an answer that carries none). Name in
`InPlaceValues("Pin")` a password input that only the browser knows, such as
one in raw HTML.

A browser's runtime also sends `X-Templstack-Page`, the build of its page.
The helpers but `ViewNavigate` never do: in one process the build is always
the current one, so no request of theirs is answered 412. Nor do they send
`X-Templstack-Visitor`, the visitor's tag of a page, so none is checked against
it (`docs/visitorcheck.md`). `ViewNavigate`
sends the build its page on screen announces (`docs/testingfeatures.md`, "Resources"), and with
`NavigateFrom` its head digest in `X-Templstack-Head`, none for a page that
announces none (`csr=false`), as the runtime does.

A `from` that announces no build (an error answer without the runtime, such as
a middleware's 503) fails `ViewNavigate` and `PrefetchView`: the runtime never
navigates in place from such a page. To test "the page was loaded, then its
dependency went down", take `from` with `Get` before turning the dependency
down, with the same client (its cookies decide the visitor's tag), then call
`ViewNavigate(from, path)`. A request from no page at all is a forged one:
send it with `Do`.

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

`c.With(t)` returns a client that is `c` but for the `t` it reports to, the
subtest's: it shares the handler, the origin and the cookies of `c`, stays the
page of `From` and past the guards of `PastGuards`, and starts with copies of
its `Header` and of the lists of `Showing` and `ShowingResources`. Its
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

To test that an old page of another visitor is refused, take the tag from the
page's `Body` (`data-templstack-visitor="TAG"`), sign in as another visitor with
the same client, and send the call with `X-Templstack-Visitor: TAG`: 412, with
`X-Templstack-Session: changed` (`TestPageOfAnotherVisitor`,
`examples/own_session/own_session_test.go`).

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
under `.localhost` that shares its last two labels with the client's (a
subdomain, the reverse, or a sibling: `a.app.localhost` and `b.app.localhost`)
fails the test when the scheme is the same: whether it is the same site depends
on the browser's list of public suffixes. Another scheme is `cross-site`,
whatever the names.

## Procedures, streams, shards, resources, forms and time limits

The helpers of each feature are in `docs/testingfeatures.md`:

- Procedures and streams: `Call`, `Stream`, `Live`, `RecordEmits`.
- Shards: `Shard`, `Refresh`, `Showing`.
- Resources and page views: `Resource`, `ShowingResources`, `PageData`,
  `ViewNavigate`, `PrefetchView`, `NavigateFrom`.
- Forms: `Submit`, `uitest.File`, `uitest.Direct`.
- Time limits in tests: `CapTimeLimits`, `DeclaredTimeLimits`.

## Guards

Testing a directory's middleware, and the check inside a function that the
middleware answers before: `docs/testingguards.md`.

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

## The repository's own tests on a slow machine

This section is about the framework's tests, not an application's. They bound
what they wait for outside themselves (Chrome, Node, a child process, a build,
a page becoming ready) by fixed wall-clock limits. `TEMPLSTACK_TEST_SCALE`, an
integer factor from 1 to 1000, 1 when unset, multiplies those limits, for a
saturated machine:

```sh
CAP_TIMEOUT=14400 TEMPLSTACK_TEST_SCALE=4 scripts/gate.sh
```

It lengthens limits only, so a passing run takes no longer; any other value
panics. The factor is for the tests' own limits. The time of a whole command
follows `CAP_TIMEOUT` (default 3600 s in `scripts/gate.sh`), and the limit of
each package is a part of it in that script and in `scripts/test.sh`, so a
slow machine raises both. `scripts/e2e.sh` run by itself needs its own
`-timeout`. Not multiplied:

- the waits inside the pages' JavaScript drivers, but for the two navigation
  waits of `browser/e2e/freshload`, and those of the Node suite
  (`browser/test`);
- the waits of the examples' own tests under `examples/`, and their Chrome's
  limit; only their differential tests (`internal/differ`) are multiplied;
- a wait that a passing run may sit out, such as the differential test's wait
  for the development check (`checkWait`), and one that asserts that something
  does not happen in time.

A test that has to tell a release from the runtime's own limit, such as the
5 seconds a held shard update waits at most, raises that limit in the page it
serves, or reads from the page how long the answer waited.

## Event handlers

What a handler names, the ref it passes to `ui.CopyTextOf` or the procedure
it calls, is checked by `templstack generate`: types and captures (a wrong
ref does not compile; a ref used in two places is caught at render). What it
does is behaviour: test it in a browser. The marks in `Answer.Body` are the
wire form, a token per render and indices into generated code: never assert
on them; assert on `Clean()`.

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
  never with ones a visitor changed in the browser (`docs/testingfeatures.md`, "Shards"), and no
  JavaScript runs: what the runtime does with an answer is the browser tests' work, and so
  is what a content security policy refuses: both the nonce policy of
  `examples/csp` and `script-src 'self'` run in headless Chrome
  (`docs/security.md`).

## What is promised

The package path, its functions and types, and the behavior described here
are a compatibility promise. The wire format is not: paths, bodies, header
values and marker forms may change, and so may `Body` beyond what the
application renders. `Do` and `Body` are the escape hatch, and depend on it.
