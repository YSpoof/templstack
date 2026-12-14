# Proposal

## Why

An application that moves to templstack has forms in dialogs and pages that
take several entries in a row. Today every success navigates, so a dialog
cannot stay open and each entry reloads the page. A message for the visitor
has no single call: after a redirect it has no carrier, and `cx.Emit`
reaches only a destination shown in place, with a detail of at most 256
bytes, and needs a script for each kind of answer. And errors, once shown, stay
until the next answer: a dialog opened again shows the old errors, and a
field keeps its error while the visitor corrects it.

## What Changes

- `cx.Stay()` in a form's function: a success that does not navigate. The
  runtime gets `204` with `X-Templstack-Stay: 1` and no destination, clears
  the form's errors and `Failed()`, resets the form's controls, asks for the
  shards of `cx.Refresh` again (`X-Templstack-Refresh`, as after a procedure
  call), and dispatches the flash and the events of `cx.Emit`.
  `cx.Stay(ui.KeepValues)` keeps what was typed (`X-Templstack-Stay: keep`). A redirect and a document submission keep ignoring
  `cx.Refresh`. A document submission still gets the 303 to the page itself. The
  last of `cx.Stay` and `cx.Redirect` decides. Outside a form's function
  `cx.Stay` panics.
- A 204 with neither `X-Templstack-Redirect` nor `X-Templstack-Stay`, with
  the marker and any `X-Templstack-Redirect`, the empty one included, or with
  a marker other than `1` and `keep`, is `malformed response`.
- Flash messages: `ui.Flash(ctx, kind, text)` sets one message for the
  visitor, delivered by whatever answer the request gets: a redirect carries
  it in a reserved cookie `flash` that lives 60 seconds, read once by
  `ui.Flashed(ctx)` in the next render; a procedure's result and a form's
  stay or 422 in place carry it in `X-Templstack-Flash`, and the runtime
  dispatches `templstack:flash` on the document; a render in the same
  request (a form's 422 page) shows it through `ui.Flashed`; any other answer
  carries the cookie for the next render. A page that shows a flash is not
  stored (`private, no-store`). A cookie or header whose kind or text breaks
  the rules reads as none. Refused in a stream and in a shard rendered on
  request. Outside development mode over plain HTTP no flash cookie arrives
  (it is `Secure`); the event does.
- `f.Reset()` as a statement of a handler: clears the form's errors and
  `Failed()` on the page. On the server it does nothing.
- An error goes away when the visitor edits its field: `input` or `change`
  on a control of the form whose `name` has an error removes that error
  only.
- **BREAKING** (small): `flash` becomes a reserved cookie name;
  `ui.SetCookie` and `ui.Cookie` panic for it, as for `session`.

Not in this change: a `form:"name"` struct tag for field names, a custom
`action`, slices of structs (repeated rows), file uploads
(`add-file-uploads`), more than one flash per request.

## Capabilities

### New Capabilities

- `flash-messages`: setting a message for the visitor, how each kind of
  answer delivers it (cookie, header and event, same render), reading it
  once, where it does not reach, and how such a page is cached.

### Modified Capabilities

- `forms`: success answers gain the stay answer and its keep option; the
  runtime's reaction to it and shards refreshed after it; a 422 or a stay in
  place carries a flash in a header, not a cookie; `f.Reset()`; an error
  cleared when its field is edited.
- `expression-translation`: `f.Reset()` translated as a statement of a
  handler, refused elsewhere.
- `sessions`: `flash` joins `session` as a reserved cookie name; a new
  flash is the one cookie not sent with every answer.

## Impact

- Code: `ui` (`cx.go`, `formserve.go`, `form.go`, `cookie.go`, `call.go`,
  `shardserve.go`, `streamserve.go`, new `flash.go`), `internal/render`
  (`request.go`), `internal/transpile` (`form.go`), `browser` (`form.js`,
  `procedure.js`, `appEvents.js`), shared tables
  `browser/testdata/forms.json`, new `browser/testdata/flash.json`,
  `browser/testdata/protocol.json`, `examples/forms`.
- Docs: `forms.md`, `server.md`, `sessions.md`, `reference.md`,
  `expressions.md`.
- Order: built before `add-file-uploads`; both edit `browser/form.js`,
  `ui/form.go`, `internal/transpile/form.go` and
  `browser/testdata/forms.json` (`design.md`, decision 10).
- Compatibility: additive but for the reserved name `flash`. Templates that
  call `f.Reset()` need `templstack generate` again.
