# Proposal

## Why

A directory whose guard answers `ui.ErrorPage(w, r, 404)` hides its pages, but
its declarations could still be told apart from names nothing declares. A
refused name's 404 differed from an unknown one's body and headers, and at
every endpoint that addresses a declaration by name the name was looked up
before the request was checked: a declared name answered 405, 403, 412, 415 or
400 to a malformed or cross-site request where an unknown one answered 404.
Anyone, from any origin, without credentials, could list a guarded directory's
procedures, resources, shards, streams, forms and upload hooks. A middleware
also had no way to tell the runtime's navigation in place from a document load.

## What Changes

- Every plain 404 is `http.NotFound`'s: a guard's `ui.ErrorPage(w, r, 404)`
  where no page is read, a `cx.Fail(404)` and `@ui.Fail(404)` at an endpoint,
  and a page data request or form post refused on a path that names no page
  answer with the status, body and headers of a name nothing declares.
- Every endpoint that addresses a declaration by name checks in four steps:
  what reads no declaration (method, `X-Templstack-Request`, site and origin,
  build, body type, a form's `_key`, an upload hook's `_upload`), for any name;
  the name, the one plain 404; the declaration's chain; what depends on the
  declaration (body size, arguments, an upload hook's tokens). A name whose
  guard answers 404 answers every request as an unknown one.
- A form's own body type, multipart for a form with a file field and
  URL-encoded for another, stays before the page's middleware, which never
  sees a body of the wrong type: the one malformed request that still tells a
  declared form from an unknown one, documented.
- `ui.IsNavigation(r)`: the runtime's navigation in place, a `GET` or `HEAD`
  with `X-Templstack-Navigate: 1`.

## Impact

`ui/fail.go`, `ui/call.go`, `ui/endpointcall.go`, `ui/resourceserve.go`,
`ui/shardserve.go`, `ui/streamserve.go`, `ui/formserve.go`,
`ui/formdirecthooks.go`, `ui/navrequest.go`, `docs/security.md`,
`docs/server.md`, `docs/forms.md`, `docs/middleware.md`, `docs/trees.md`,
`docs/securityanswers.md`, `docs/shards.md`.
