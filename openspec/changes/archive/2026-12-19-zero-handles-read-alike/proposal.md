# Proposal

## Why

A shared component took an optional shard only to read its pending state,
`disabled?={ o.Form.Pending() || o.Rows.Pending() }`, and a caller without
rows left the field at its zero value. The server rendered it (a zero
shard's `Pending()` is false), but it wrote the zero shard as `""`, and the
browser skipped the binding with `shard name expected, got ""`: the button
stayed enabled by accident, and no longer followed the form. A zero
procedure or stream did the same; a zero form's capture broke the page's
signal table; a zero resource failed the server's render although its
`Pending()` is defined there.

## What Changes

- The server writes a procedure, stream, shard, resource or form of no name,
  a handle left at its zero value, `null` in a payload, and records no form
  entry for it in the signal table (`internal/render` `Payload`).
- The browser decodes `null` of those kinds as the zero handle: its state
  reads as the server reads it (`Pending()` false, `Failed()` and a form's
  `Error(field)` empty, a form's `Progress()`, `Sent()`, `Total()` zero),
  with no error; `Call`, `Each`, `Refresh` and a resource's `Get` throw,
  naming the zero handle, as they panic on the server; a form's `Reset` and
  `Cancel` do nothing, as on the server (`browser/wire.js`).
- `docs/templates.md` describes the two shapes of an optional pending state:
  a zero handle, and an `rx.Computed[bool]` parameter.

## Impact

`internal/render/payload.go`, `browser/wire.js`, `docs/templates.md`; tests
in `ui`, `internal/render`, `browser/test` and `internal/coherence/blocks`.
A payload entry `""` stays refused; `null` was refused before and is now the
zero handle.
