## Why

A stream's function that ended its goroutine (`runtime.Goexit`, which
`t.FailNow` calls) neither returned nor panicked, so the stream had no
failure: an attached stream that did so after a value ended the program. A
panic of the application's code on a stream's own goroutines, outside its
function (a log handler, a wrapped writer), ended it too.

## What Changes

- A function that ends its goroutine fails its stream as a panic does: 500
  before the first frame, else `["fail"]` or `["fail", ID]`, logged in one
  line and told to the error hook without a panic value or stack. So does
  `panic(nil)` under `GODEBUG=panicnil=1`.
- A panic in the function's own deferred call after `runtime.Goexit` is the
  failure logged and told.
- An error hook that ends an attached stream's goroutine does not keep the
  last frame from the page.
- A panic outside the function on the goroutine of an attached stream or of a
  stream's ping does not end the program: the stream ends as failed and one
  line goes to standard error without the logger.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `procedures`: MODIFIED "Redirects and panics in a stream", "Stream failures
  reach the error hook"; ADDED "A panic beside a stream's function does not
  end the program".

## Impact

`ui/streamserve.go`, `ui/streamattach.go`, `ui/failure.go` (comment),
`docs/server.md`, `docs/serveranswers.md`. Built; no API change.
