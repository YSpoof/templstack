# Proposal

## Why

A stream's answer carries values, nothing else: it has no refresh header, no
resources header and no page-refresh header. `cx.Refresh` of a shard made the
stream end as failed with a log line, but `cx.Refresh` of a resource and
`cx.RefreshPage` were dropped silently: the call returned normally, nothing was
refreshed, and nothing said so.

## What Changes

- `cx.Refresh` of a shard, `cx.Refresh` of a resource and `cx.RefreshPage`
  inside a stream function each fail the stream the same way: the answer ends
  with `["fail"]`, no refresh header is written, the log says what was asked,
  and the error hook is told with kind `stream` and status 200.
- `docs/server.md` (Streams) lists the three with `cx.Emit` as not supported.

## Capabilities

### Modified Capabilities

- `procedures`: refreshes inside a stream.

## Impact

`ui/streamserve.go` (`streamWriter.end`), `docs/server.md`.
