# Design

## Context

See `proposal.md` for the motivation. The facts this design rests on:

- All 55 example test files that are not end to end serve the handler
  through a private helper (`get`, `serve`, `send`, `call`, `post`): 48
  with `httptest.NewServer` and `http.Get` or `http.DefaultClient`, which
  follow redirects, 11 with `httptest.NewRecorder` (some use both).
- The marker grammar is written in `internal/render/token.go` (`Marker`,
  `CommentStart`, `CommentEnd`, `ShardComments`, `TokenAttribute`) and in
  generated `data-ts-` attributes. Go has no parser for it; the browser
  runtime is the only one. `browser/testdata/shards.json`, `markers.json`
  and `protocol.json` hold its forms, the header names and the
  `data-templstack-` attribute names.
- The runtime's script element is written in `ui/render.go:256`, the
  stylesheet link in `ui/styles.go:83`.
- Values: `render.EncodeValue`, `TypedValue`, `DecodeValue`, `Descriptor`.
  The decoders of request bodies are unexported in `ui`: `decodeArgs`
  (`ui/call.go`), `(*shard).decodeRequest` (`ui/shardserve.go`), the
  stream's in `ui/streamserve.go`; forms use `render.DecodeForm` and,
  after `add-file-uploads`, `render.DecodeMultipart`. The answer headers
  and stream frames are written in `ui` (`writeEmits`, the refresh and
  redirect answers, `frameValue`/`frameEnd`/`frameFail`).
- `render.ProcOf`, `ShardOf` and `FormOf` name a declared value; there is
  no `StreamOf` yet. `ui/internal/link` is where `ui` hands functions to
  other packages of the module; its package doc (`link.go:1-5`) says only
  `ui/gen` may use them.
- Cookies: `wireName` adds `__Host-` outside development mode,
  `url.QueryEscape` encodes and `decodeCookie` decodes
  (`ui/cookie.go:148-196`); the session's cookie `session` holds a
  base64url token, which the same codec leaves as it is.
- Development mode serves only an IP address, `localhost` or a
  `.localhost` name (`ui/dev.go`); `X-Templstack-Page` may be absent
  (`ui/stale.go`).
- Built before this change, and covered by it: `add-form-stay-flash-reset`
  (`cx.Stay`, `cx.Stay(ui.KeepValues)`, a flash by cookie after a
  redirect or by a header on an answer that does not navigate),
  `add-file-uploads`, `add-tree-handler` (every tree isolated by default),
  `add-form-rows` (`Items.0.Description`; `{"errors":{}}` possible).

## Goals / Non-Goals

**Goals:**

- One small, stable API that replaces the private helpers of the examples.
- No wire knowledge in `ui/uitest`: every body, header, frame and marker is
  written or read by the code of `ui` or `internal/render` that serves or
  writes it.
- A mistake in a test fails it with a message that says what is wrong,
  before any request is sent, on the right `t`.

**Non-Goals:**

- Running JavaScript or checking what the runtime does with an answer.
- Following redirects, WebSockets, the scoped signal values of a shard
  request, the build header.
- Replacing `internal/routes/handlertest`, which sends unclean paths to
  generated golden trees.

## Decisions

### 1. The public surface

```go
package uitest

func New(t testing.TB, h http.Handler) *Client

type Client struct {
	Header http.Header // sent with every request, under the helper's headers
	// unexported: t, h, jar
}

func (c *Client) With(t testing.TB) *Client
func (c *Client) Get(path string) *Answer
func (c *Client) Navigate(path string) *Answer
func (c *Client) Call(proc any, args ...any) *Answer
func (c *Client) Stream(stream any, args ...any) *Answer
func (c *Client) Refresh(p Placement, args ...any) *Answer
func (c *Client) Submit(page string, form any, values url.Values, options ...SubmitOption) *Answer
func (c *Client) Do(r *http.Request) *Answer
func (c *Client) Cookie(name string) string
func (c *Client) SetCookie(name, value string)

type Answer struct {
	Status int
	Header http.Header
	Body   string
	// unexported: the t of the client that made it
}

func (a *Answer) Clean() string
func (a *Answer) Redirect() string
func (a *Answer) Refreshes(shard any) bool
func (a *Answer) Emitted() []Event
func (a *Answer) Shard(shard any, n int) Placement
func (a *Answer) FormErrors() map[string]string
func (a *Answer) Stayed() (stayed, keepValues bool)
func (a *Answer) Flash() (kind, text string)

func Value[R any](a *Answer) R
func Frames[V any](a *Answer) (values []V, failed bool)

type Event struct{ Name, Detail string }
type Placement struct{ /* name, instance, placed arguments */ }
type SubmitOption struct{ /* unexported */ }

func InPlace() SubmitOption
func File(field, filename string, content []byte) SubmitOption
func FileType(field, filename, contentType string, content []byte) SubmitOption
```

A client holds `t`, the handler, the jar and `Header`, so a call reads
`c.Call(greet, "Ada")`. One `Answer` type serves every request; a page is
an answer too (404, 303, 422). The type of a found shard is `Placement`,
not `Shard`, so it is not mistaken for `ui.Shard1` and the like.
`Answer.Shard` fails the test when the placement is missing, in place of
`(Placement, bool)`: every use needs the shard. `Get` takes a `string`; a
typed link (`templ.SafeURL`) is passed as `string(link)`, documented, since
a method cannot be generic over `~string`.

Refused: stateless functions `Get(t, h, path)`: every call repeats `t` and
`h`, and cookies are carried by hand. Refused: a `Page` type apart from
`Answer`: a page can be a 303 or a 404, and a shard answer holds shards.

Each function and the example test files whose code it replaces today:

| Function | Files | Which |
| --- | --- | --- |
| `New` | 55 | every example test file that is not end to end |
| `Get` | 33 | the files that define `func get(` |
| `Clean` | 21 | attributes, components, cookies, counter, effects, events, expressions, fields, handleroptions, lists, middleware, refresh, refs, sessions, shards, shardstate, singlepage, statuses, toggles, triggers, windowevents |
| `Header` | 7 | the files whose helper takes extra headers: cookies, errorhook, middleware, redirects, refresh, sessions, statuses |
| `With` | 0 | none use subtests with the helpers today; the review's finding, for `t.Run` and `t.Parallel` in applications |
| `Navigate` | 5 | middleware, redirects, rules, sessions, statuses |
| `Call` | 12 | appevents, cookies, effects, errorhook, middleware, optimistic, procedures, procpolicy, redirects, refresh, sessions, statuses |
| `Value` | 11 | appevents, cookies, effects, middleware, optimistic, procedures, procpolicy, refresh, sessions, shardstate, statuses |
| `Redirect` | 5 | forms, middleware, redirects, rules, sessions |
| `Refreshes` | 2 | optimistic, refresh |
| `Emitted` | 1 | appevents |
| `Stream`, `Frames` | 1 | streams |
| `Shard` | 11 | csp, deferred, keep, middleware, morph, optimistic, refresh, shardoptions, shards, shardstate, transitions (they copy the instance and signal identities from the page by hand; keep, shardoptions, shards, transitions parse the comment or the token) |
| `Refresh` | 11 | the same 11 files |
| `Do` | 8 | errorhook, forms, middleware, procedures, refresh, shards, shardstate, statuses (refused or forged requests) |
| `Cookie`, `SetCookie`, jar | 3 | cookies, middleware, sessions |
| `Submit`, `InPlace`, `FormErrors` | 1 | forms |
| `Stayed`, `Flash`, `File`, `FileType` | 0 | `examples/forms` after `add-form-stay-flash-reset`, `examples/uploads` after `add-file-uploads` |

The functions below three files are kept by decision: forms, streams,
refreshes and events are what the requesting application tests, and the
review asked that no test have to read the wire for them.

### 2. Procedures by their declared value; arguments checked at run time

`Call`, `Stream`, `Answer.Shard`, `Answer.Refreshes` and `Submit` take the
declared value as `any` and name it with `render.ProcOf`, `StreamOf` (new,
installed by `ui/stream.go` as the others are), `ShardOf` or `FormOf`. A
renamed procedure is a compile error in the test; no name string appears.

The arguments are `any`, checked by `ui` against the registered parameter
types before the request (the user's decision, one function to learn).
The rule makes an untyped constant behave as at a real call site, as far
as a run-time value can tell:

1. The count must match.
2. An argument assignable to the parameter's type (`reflect.AssignableTo`:
   the same type, or an unnamed slice or struct for a named one) is taken.
3. An argument of the predeclared `int`, `float64`, `string` or `bool` (the
   default types of untyped constants) is converted to a parameter whose
   underlying type is in the vocabulary when nothing is lost:
   - `int` to an `int` type; to a `float64` type when |v| ≤ 2^53;
   - `float64` to a `float64` type; to an `int` type when finite, whole
     and within the range of `int`;
   - `string` to a `string` type, `bool` to a `bool` type.
4. Everything else is refused, naming the position, the argument's type
   and the parameter's type: a value of another named type (`Count` for
   `ID`, `ID` for `int`), a fraction, NaN or an infinity for an `int`, an
   `int` beyond 2^53 for a `float64`, `int` for `string` (never a rune
   conversion), a rune constant (`int32`, outside the vocabulary).

A typed `float64` variable holding `2` is taken for an `int` parameter
where the compiler would refuse it; the value is the same, so the request
is the one the browser would send.

Refused: typed calls (`Call0` to `Call3`, `Refresh0` to `Refresh3`,
`Stream0` to `Stream3`), which the review recommended. Go has no variadic
type parameters, so typing needs one function per argument count. The user
chose one function to learn, with the run-time rule above.

Refused: names (`c.Call("procedures.greet", "Ada")`). A typo compiles and
fails as a 404.

### 3. The wire stays in the code that serves it

`ui/uitest` spells no framework path, header, body or marker:

- `ui/testwire.go` (new) holds the encoders: `encodeCall`,
  `encodeStream`, `encodeShard` (argument rule of decision 2, path and
  body), `formTarget(page, name)` (the URL a form posts to from `page`,
  by the code that writes its action), and `requestHeaders(kind)` (the
  headers of each request kind of the spec). Installed as
  `link.EncodeCall`, `link.EncodeStream`, `link.EncodeShard`,
  `link.FormTarget`, `link.RequestHeaders`.
- `ui/testread.go` (new) holds the readers of answers: redirect, refresh
  names, emitted events, stay, flash (cookie or header, by the decoders of
  `add-form-stay-flash-reset`), form errors (empty map for
  `{"errors":{}}`), stream frames; and the cookie codec (`wireName`,
  encode, `decodeCookie`). Installed under `link`.
- `internal/render/markerparse.go` (new): `PageToken(html)` (the token
  of the announcement), `StripFramework(html, token)` (decision 6) and
  `ShardStarts(html, token)` (name, instance, words, payload). A placed
  payload is JSON as written: `CommentEscaper` writes JSON escapes inside
  strings.
- The runtime script's opening and the stylesheet link's prefix become
  constants of `internal/render`, used by `ui/render.go` and
  `ui/styles.go`, so the stripper and the writers share them.

Tests: each encoder's output is decoded by the server's own decoder
(`decodeArgs`, `decodeRequest`, the stream's, `render.DecodeForm`,
`render.DecodeMultipart`); each reader reads what the server's writer
wrote; `ui`'s header constants are compared with `protocol.json`; the
parser reads back `Marker`, `CommentStart`, `CommentEnd`, `ShardComments`
and the head marker output, and the rows of `shards.json` and
`markers.json`.

### 4. Cookies, headers and the request a browser sends

Requests are built with `httptest.NewRequest` for `https://localhost/...`
(TLS set) and served with `h.ServeHTTP` on a recorder. Cookies live in a
`net/http/cookiejar` for that URL, which returns `Secure` and `__Host-`
cookies, and `localhost` passes the development host check, so one test
runs in both modes. `Cookie` and `SetCookie` go through the server's
codec, so a test never spells `__Host-`; `SetCookie` accepts `session`
so a test can plant one. A `Cookie` header given to `Do` replaces the
jar's. `Client.Header` is added first; the helper's own headers, and the
request's own in `Do`, replace it.

What each helper sends is in the spec ("What each request carries"). A
browser's runtime always sends `X-Templstack-Page`; the helpers do not
(decision 8).

Known gaps, documented in `docs/testing.md`: the development host refusal
cannot be tested through `Do`, which replaces the host; `cookiejar`
checks neither the `__Host-` rules nor `SameSite`, so a cookie a browser
would reject can pass.

Refused: a real server: a port and goroutines per test, a handler panic
hidden behind a closed connection, redirects followed. Refused: turning
on development mode for tests: `render.Dev` is global.

### 5. `t`, subtests, panics and fake time

The client and each answer hold the `t` of the client that made the
request; `c.With(t)` binds another `t` and shares the handler and the jar
(the jar is safe for concurrent use), copying `Header`. Every helper calls
`t.Helper()` and fails with `t.Fatalf`. The client recovers a handler
panic and fails with the value and `debug.Stack()`; `http.ErrAbortHandler`
is raised again. The client starts no goroutine, so it works in a
`testing/synctest` bubble; a stream's goroutine runs in the bubble too.

The package's own tests use a fake `testing.TB` (a struct embedding
`testing.TB` whose `Fatalf` records the message and calls
`runtime.Goexit`, run in its own goroutine) and a handler spy that counts
requests, so "the test fails and no request is sent" is observable.

### 6. What `Clean` removes, and what is promised

`Clean` removes what the framework owns, so an application's assertion on
exact markup depends on nothing of the framework:

- marker comments (`ts$`, `ts!`, `ts#`, `ts^`, opening and closing) and
  `data-ts-` attributes that carry the render's token (every one when the
  body has none); a marker without the token is data and stays;
- every attribute in `protocol.json`'s `attributes` (`data-templstack-`),
  author-written ones such as `data-templstack-reload` included;
- the runtime's script element and the framework's stylesheet link.

Stable from this change on: the package path, the signatures of decision 1
and `specs/test-helpers`. Not promised, and said so in `docs/testing.md`:
the wire format (paths, bodies, header values, marker forms) and `Body`
beyond what the application renders. `Do` and `Body` are the escape hatch
and depend on the wire.

### 7. Trees

A client serves one handler. With `add-tree-handler` every tree is
isolated, so a client of one tree reaches only that tree's names; another
tree's are answered 404 by the server, not by the helpers. A test of two
trees makes two clients. The argument check reads the program-wide
registry, which holds every tree's declarations.

### 8. No build header

In one process the build is always the current one, so sending
`X-Templstack-Page` would test nothing. A test of the 412 sends it through
`Do`. Refused: remembering the build from the last page: state with no
check.

### 9. Submissions and files

`Submit` takes `url.Values`, so a test can send what the input struct
cannot hold (`"abc"` for an `int`, an unknown field); row fields are
named as the form names them. A form with a file field is multipart, one
without is URL-encoded, as the browser sends them. `File` derives the
content type with `mime.TypeByExtension` (else
`application/octet-stream`); `FileType` states it. A file field without a
`File` gets the empty part with `filename=""`. `Stayed` and `Flash` read
the answers of `add-form-stay-flash-reset` through `ui`'s readers.

### 10. The rewrite of the example tests, mechanically checked

All 55 files are rewritten in one commit of their own. What changes under
them: the client does not follow redirects (a test that relied on it gets
the destination itself), `Clean` removes more than the old regular
expression (framework attributes and elements) and less (markers of
another token, comments of the application), requests go to
`https://localhost`, a handler panic fails the test. Each assertion is
kept with its wanted value; a check that read the wire becomes the
helper's reading of the same fact, and a check whose point is the wire (a
JSON number refused for an `int`) goes through `Do`.

`internal/testcompare` (a `main` package under `internal/`, never
imported, run with `scripts/capped.sh go run`) parses the test files of a
commit and of the working tree with `go/ast` and compares, per test
function, the literals used in comparisons (`==`, `!=`, `strings.Contains`
and similar calls, the fields of case tables), and the test and subtest
names that `go test -v` prints before and after. A difference fails it
with the function and the literal.

`examples/links` follows links one after another with a real server; its
`get` becomes a client and the server goes.

### 11. Files and the fixture

`ui/uitest`: `doc.go`, `client.go` (`New`, `With`, `Get`, `Navigate`,
`Do`, cookies, panics), `answer.go` (`Answer`, `Clean`, `Redirect`,
`Value`, `Refreshes`, `Emitted`), `call.go` (`Call`, `Stream`, `Frames`),
`shard.go` (`Shard`, `Placement`, `Refresh`), `submit.go`, `fake_test.go`
(the fake `testing.TB` and the spy); each well under 800 lines.

The fixture `ui/uitest/internal/fixture` (a route tree with committed
generated code, as in `examples/`) and the scenarios it serves:

| Fixture item | Scenarios |
| --- | --- |
| page `/` with a text signal, a spread with a forged `data-ts-` attribute, a link with `data-templstack-reload` | Clean bodies |
| shard `results` (signal `string`, plain `int`) placed twice | Finding a shard, Rendering a shard again |
| shard `outer` placing `inner` | Nested placement |
| shard `card` with a counter in its own scope | Own state |
| procedures `greet` (string), `scale` (float64), `toggle` (`ID int`), `count` (`Count int`) | Calling, Arguments, Reading a result |
| procedure `add`: refreshes `results`, emits `app:toast` | What a call asks of the page |
| procedures `signIn`, `signOut` (session), page `/members` behind a guard, page `/theme` reading a cookie | Cookies, Loading pages, Subtests |
| page `/panic`, page `/abort` (`http.ErrAbortHandler`) | Failures of a helper |
| streams `ticks` (one value a second, ten), `broken` (fails after one) | Streams, Fake time |
| form `signUp` (age rule, name taken, rows `Items`, flash before redirect) | Submitting, Answers to a submission, Flash |
| form `dialog` (`cx.Stay`, `cx.Stay(ui.KeepValues)`, flash in place) | Answers to a submission, Flash |
| form `avatar` (file field, `[]` of files) | Files |
| second tree `other` with procedure `ping` | A client is one visitor of one handler |

## Risks / Trade-offs

- [The run-time rule misses what the compiler would catch] → It runs
  before every request and names the argument; the only acceptance the
  compiler would refuse is a typed variable whose value converts without
  loss, which sends the same request.
- [`Clean` removes author-written `data-templstack-` attributes] → A test
  that checks one reads `Body`; documented.
- [The rewrite changes a check by mistake] → `internal/testcompare` and a
  review of its output.
- [`cookiejar` differs from a browser on `__Host-` and `SameSite`] →
  Documented gap; a test of a `__Host-` session cookie set, sent and
  deleted in both modes.
- [A stream that never ends blocks the test] → Documented: give the
  stream an end, a limit, or run it in a `synctest` bubble.

## Migration Plan

Additive. Applications move test by test; the old helpers keep working
because the wire does not change here. Rollback is removing the package and
reverting the commit of the example rewrite.
