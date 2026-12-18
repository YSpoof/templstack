# Proposal

## Why

A page whose inline read ended with the request's context answered 500, while
the resource endpoint, a page data request and a view navigation answered
nothing to a client that went away and 503 to a deadline a wrapper set. A
deadline is a server-side timeout: the page answers as the other paths do.

## What Changes

- A page render that fails with the request's context done answers nothing
  (client gone) or 503 (deadline passed), with no error page tried; neither
  is told to the error hook, as before. A failure of the render's own is
  still logged and told.

## Capabilities

### Modified Capabilities

- `resources`.

## Impact

`ui/render.go` (`answerPage`), `ui/fail.go` (`answerContextDone`, shared with
`ui/resourceserve.go`); `docs/server.md`.
