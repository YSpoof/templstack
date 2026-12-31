## Why

On a request whose context ended with the client still there (a deadline
passed, or a middleware of the chain cancelled its own context) the client is
answered 503, but the error hook was told 500 for the page's or resource's
own failure, and nothing at all of a direct stream's own error before its
first frame.

## What Changes

- A page's or resource's own failure on such a request is told with the 503
  the client is answered, and with 500 when the client went away.
- A read of a view navigation that failed before the page's render ended with
  its context is told with that 503.
- A direct stream's own error before its first frame is told with the 503;
  not when the client left.
- A read that rides in a mutation's answer and fails so is told with 500: it
  is left out of an answer that is sent.
- A chosen status (`ui.Fail(403)`) is answered 503 and not told.
- Whether the client went away is read once, for the status told and for the
  answer.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `page-rendering`: MODIFIED "What a failure holds", "A page render that
  fails with its context ended".
- `resources`: MODIFIED "The resource endpoint's answer".
- `single-flight`: MODIFIED "Each read runs as its endpoint would".
- `procedures`: MODIFIED "Stream failures reach the error hook", "A stream
  whose context ended before its first frame".
- `page-views`: MODIFIED "A failed read of a view navigation is told once".

## Impact

`ui/fail.go`, `ui/failure.go`, `ui/render.go`, `ui/resourceserve.go`,
`ui/viewnav.go`, `ui/streamserve.go`, `docs/serveranswers.md`.
