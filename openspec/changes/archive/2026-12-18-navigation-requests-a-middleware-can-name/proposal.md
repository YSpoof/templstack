# Proposal

## Why

A middleware of a page's chain could not tell a page data request or a view
navigation from a form submission to the same URL (all POSTs), and a guard that
changes the visitor for the rest of the request (a rotated session token)
could not have a view navigation answered with the whole page: the reads of a
view navigation run behind their resources' chains, with the request as it
arrived. And what the direct upload's abort hook answers when `Abort` fails or
redirects was written nowhere.

## What Changes

- `ui.IsDataRequest(r)` and `ui.IsViewNavigation(r)` tell a page's chain what
  the request is; false in a resource's chain.
- `ui.AnswerWithPage(ctx)`, called by a middleware of a page's chain, has the
  view navigation answered with the whole page, as its `GET` navigation is.
  It does nothing on any other request.
- The direct upload's abort hook is answered 204 whatever `Abort` does: a
  `cx.Fail` or `cx.Redirect` in it changes nothing and is not logged.

## Capabilities

### Modified Capabilities

- `routing`, `direct-uploads`

## Impact

`ui/navrequest.go`; `ui/formdirectabort_test.go` (a test only: the abort
hook's behaviour was built); `docs/directuploads.md`, the middleware docs.
