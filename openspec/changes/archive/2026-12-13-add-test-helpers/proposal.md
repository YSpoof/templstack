# Proposal

## Why

An application tests its pages, procedures, streams, shards and forms
through its `http.Handler`, and today every test file rebuilds the wire
format by hand: the endpoint paths, the runtime's headers, the JSON bodies,
the shard identity copied from the page, and a regular expression that
strips the markers (`examples/counter/counter_test.go:30`). One application
has about 280 such tests to rewrite and pins this change in its batch, and
the framework's own helpers (`internal/routes/handlertest`) are not
importable.

## What Changes

- A new public package `ui/uitest`. `uitest.New(t, h)` returns a client of
  one handler that serves requests in process, as one visitor: requests
  look like a browser's on `https://localhost`, cookies are kept in a jar,
  `Header` is sent with every request, `Cookie` and `SetCookie` use the
  server's own cookie naming, and `With(t)` binds a subtest. Helpers fail
  the test on the right `t`, before any request when the test is wrong; a
  handler panic fails the test. The client works in a `testing/synctest`
  bubble.
- `Get` loads a page as a document, `Navigate` as the runtime's fetch.
  Every request returns an `*Answer` (status, headers, body); `Clean` gives
  the body without what the framework owns: its markers, its attributes,
  its script and stylesheet.
- `Call(proc, args...)` calls a procedure by its declared value, the
  arguments checked at run time as a call site checks them.
  `uitest.Value[R]` reads the result; the answer tells the redirect, the
  shards to render again (`Refreshes`) and the events (`Emitted`).
  `Stream(stream, args...)` and `uitest.Frames[V]` read a stream.
- `answer.Shard(shard, n)` finds a placement of a shard on a page;
  `Refresh(placement, args...)` renders it again.
- `Submit(page, form, values, options...)` submits a form as a document or
  in place (`InPlace()`), with files (`File`, `FileType`) and rows; the
  answer tells the field errors, the stay and the flash.
- `Do(request)` sends any other request through the same client.
- The server's own code writes every request body and reads every answer
  header, frame and marker: `ui` and `internal/render` gain encoders,
  readers and a marker parser, next to the code they mirror, handed to the
  package through `ui/internal/link`.
- All 55 example test files that are not end to end are rewritten to use
  the package, in a commit of their own, with a mechanical check that
  their assertions did not change. `docs/testing.md` is new;
  `docs/reference.md` gets its rows.
- Built after `add-form-stay-flash-reset`, `add-file-uploads`,
  `add-tree-handler` and `add-form-rows`, and covers them.

Not in this change: a headless browser, following redirects, WebSockets,
the scoped signal values of a shard request (sent empty), the build header
`X-Templstack-Page`, and a stable wire format: only the helpers' API is
promised.

## Capabilities

### New Capabilities

- `test-helpers`: testing an application through its handler as the
  browser and its runtime use it: the client, its cookies and headers,
  failures and subtests, pages, procedure calls, streams, shard renders,
  form submissions, clean answers.

### Modified Capabilities

None. The encoders, readers and parser the helpers use change no
observable behavior of the server.

## Impact

- New package `ui/uitest` and its fixture `ui/uitest/internal/fixture`.
- New internal code: `ui/testwire.go`, `ui/testread.go`, hooks and an
  updated package doc in `ui/internal/link`, `render.StreamOf`,
  `internal/render/markerparse.go`, shared constants for the runtime
  script and stylesheet link (`ui/render.go`, `ui/styles.go`).
- New tool `internal/testcompare` (never shipped) for the rewrite check.
- 55 example test files lose their private helpers; their assertions stay.
- New `docs/testing.md`; rows in `docs/reference.md`.
- No new dependency: `net/http/httptest`, `net/http/cookiejar`,
  `mime/multipart`, `go/ast`, `encoding/json/v2`.
- Public API: the package's functions and types become a compatibility
  promise; the wire format does not.
