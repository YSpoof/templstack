# Proposal

## Why

An audit of add-server-events found five bounds the build missed: an empty
connection held one of the 1000 places for its maximum age; a held attach
request lost its answer to the server's `WriteTimeout`; a stream whose
start ends its own connection restarted at network speed; an attached
stream's `cx.Request()` context ended when the attach answered; and an
abort after the start left the page's stream waiting.

## What Changes

- A connection that keeps no name and holds no attached stream ends with
  `["reconnect"]` at its next ping tick.
- The held attach request clears the server's `WriteTimeout`.
- A planned end restarts at once only after an attempt that stayed open
  30 s; else after the growing wait.
- An attached stream's request has the stream's context.
- An abort (`http.ErrAbortHandler`) after the start writes `["fail", ID]`.

## Capabilities

### Modified Capabilities

- `live-shards`, `procedures`, `browser-runtime`.

## Impact

`ui/liveserve.go`, `ui/livehub.go`, `ui/streamattach.go`,
`browser/streamRestart.js`; docs.
