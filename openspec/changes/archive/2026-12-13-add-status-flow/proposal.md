# Proposal

## Why

An application cannot answer "forbidden", "unauthorized", "gone" or "busy".
A page can only render `ui.NotFound(c)` (404 with its own HTML) or fail
(500); a procedure can only return a value or panic; error pages
(`//templstack:error`) render only for 404 and 500. Access checks in a
layout or a page, and a procedure that refuses a request, end up as a 200
with an inline message or as a logged 500.

## What Changes

- `ui.Fail(status)` is a component that ends the render of a page, layout or
  shard with an HTTP status from 400 to 599, as `ui.Redirect` of
  `add-redirects` ends it with a redirect. A Go page function returns it.
  Nothing of the page is sent: the nearest error page renders with that
  status, falling back up the tree as today, and without any error page the
  answer is the plain one of that status.
- `cx.Fail(status)` in a procedure: the call answers with that status and no
  detail; in the browser the handler stops and `p.Failed()` is `status N`.
- A shard rendered again that fails with a status answers with it; the
  content stays and, with `add-pending-state`, `Failed()` is `status N`.
- Precedence: a redirect wins over a chosen status, a chosen status over
  `ui.NotFound`; a later `Fail` replaces an earlier one. A status outside
  400 to 599 is a programmer error: a logged 500. A chosen status is not
  logged.
- Navigation in place keeps its one rule: a rendered page with the page header
  is shown in place whatever its status; a plain answer loads as a document.
- Error pages: the `status int` parameter may now hold any status from 400 to
  599, not only 404 and 500. Signature, selection and fall-back are unchanged;
  generated routes are unchanged.

Not in this change: a message chosen by the application that travels with a
failure, response headers (`WWW-Authenticate`, `Retry-After`) set from a page,
statuses from endpoints (they write their own), a 2xx other than 200.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: `ui.Fail`, accepted statuses, precedence, logging.
- `routing`: error pages for any chosen status, fall-back with it, plain
  answer of it.
- `templ-integration`: the status from the render names `ui.Fail`.
- `procedures`: `cx.Fail` and what the browser does with it.
- `shards`: a chosen status on a render again.
- `client-navigation`: the page header on error pages of any status, and
  chosen statuses shown in place.

## Impact

- Code: `ui` (new `fail.go`; `render.go`, `cx.go`, `call.go`,
  `shardserve.go`), `internal/render/context.go` (the render's outcome record
  that `add-redirects` adds), the shared table `browser/testdata/protocol.json`
  (answers by request kind), `browser/wire.js` and `browser/runtime.js` only
  through tests, and `examples/hello` (a guarded page and a refusing
  procedure).
- Docs: `docs/routing.md`, `docs/server.md`, `docs/shards.md`,
  `docs/navigation.md`, `docs/security.md`, `docs/reference.md`.
- Compatibility: nothing changes until an application calls `Fail`. An
  existing error page written as `if status == 404 { ... } else { ... }`
  shows its `else` branch for a chosen 403; that is the only visible change,
  and only for statuses the application itself chose.
