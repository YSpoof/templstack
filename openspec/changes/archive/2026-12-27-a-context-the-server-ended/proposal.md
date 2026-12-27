## Why

A page, a resource read or a stream whose context ended wrote nothing, as for
a client that went away, also when the client was still there because a
middleware of the chain had cancelled its own context. net/http then sent an
empty 200 past the framework's writer, so the request's cookies were lost, a
token the chain had rotated among them.

## What Changes

- With the client still there (a deadline passed, or a middleware of the
  chain cancelled its own context), a page whose render fails, a resource
  read (endpoint, page data request, view navigation) and a direct stream
  before its first frame answer 503 through the framework's writer, with the
  cookies a 5xx answer keeps.
- That 503 carries `Cache-Control: no-store`, whatever the chain set. A
  middleware's cancel is logged once per answer at `WARN` with the path, and
  is not told to the error hook; a deadline is neither.
- What a chain writes after the 503 does not change its status.
- A read that rides in a mutation's answer whose context ends is left out,
  with no such `WARN`.
- A client that went away is answered nothing: the context the request
  arrived with was cancelled.
- Limits: the 503 carries only the cookies set inside `OncePerRequest` and a
  deletion of the session's cookie; a handler around the framework's that
  cancels its own context counts as the client, and so does a
  `http.Server.BaseContext` the application cancels.
- Unchanged: a shard's failed render (500), a mutation's answer.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: ADDED "A page render that fails with its context ended".
- `resources`: MODIFIED "A wrapper around the handler reaches every read",
  "The resource endpoint's answer", "A resource's middleware writes nothing
  after its read answered".
- `single-flight`: MODIFIED "Each read runs as its endpoint would".
- `procedures`: ADDED "A stream whose context ended before its first frame";
  MODIFIED "Redirects and panics in a stream".

## Impact

`ui/fail.go`, `ui/cookie.go`, `ui/render.go`, `ui/resourceserve.go`,
`ui/streamserve.go`, `ui/resourceride.go`,
`docs/serveranswers.md`.
