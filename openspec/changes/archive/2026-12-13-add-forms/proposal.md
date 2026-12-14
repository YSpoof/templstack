# Proposal

## Why

An application that takes input today writes a procedure and a handler per
button: nothing works without JavaScript, every field needs a signal, and
validation errors have no place to go. Sign-in, sign-up and edit pages need
the plain HTML form: it posts without JavaScript, comes back with the errors
next to the fields, and is enhanced in place when the runtime is there.

## What Changes

- `ui.NewForm(name, fn)` declares a form whose handler takes `*ui.Cx` and a
  struct `T` of the input; `fn` returns `nil` or the errors made with
  `ui.Invalid(field, message)`. A template writes an ordinary `<form>` with
  `{ f.Attrs()... }` and ordinary `<input name="Field">` elements.
- Fields map to `T` by exported Go field name, `Address.City` for a nested
  struct, a repeated name for a slice of scalars, a checkbox for a `bool`.
  Only `application/x-www-form-urlencoded`; at most 1 MiB and 1000 fields.
  Malformed requests are 400 before the handler runs; a number the visitor
  typed that does not parse is a field error.
- The form posts to the URL of the page it is on, with `?_form=NAME`: page
  URLs answer `POST` for registered forms (generated handler change), behind
  the same cross-origin protection as protected endpoints and behind the
  page's middleware.
- Without JavaScript: success answers 303 to the destination of
  `cx.Redirect` (`add-redirects`), or to the page itself; failure renders the
  same page again in the same request, with status 422, where
  `f.Error("Email")` and `f.Values(initial)` give the errors and the
  submitted input. No session or cookie is involved.
- With JavaScript: the runtime takes the submit, posts the same body with
  `X-Templstack-Request: 1`, and gets 204 with `X-Templstack-Redirect` on
  success or 422 with a JSON object of field errors on failure. Errors
  update in place, typed values stay, focus moves to the first field in
  error, `f.Pending()` and `f.Failed()` work as for procedures, a second
  submit while one is under way is ignored.
- `f.Error`, `f.Pending` and `f.Failed` are reactive reads; the generator
  checks `Attrs` placement and constant field names.

Not in this change: file uploads and `multipart/form-data`, slices of
structs, clearing an error as the visitor types, flash messages, a one-time
token against double submit without JavaScript.

## Capabilities

### New Capabilities

- `forms`: declaring forms, field mapping and decoding, limits, where the
  form posts, request checks, the answers with and without JavaScript,
  reading errors and values, enhanced submission in the browser, generator
  checks.

### Modified Capabilities

- `routing`: the generated handler answers `POST` on a page URL for a
  registered form.
- `expression-translation`: form state (`Error`, `Pending`, `Failed`) in
  expressions; `Values` refused there.

## Impact

- Code: `ui` (new `form.go`, `formserve.go`; `render.go`, `route.go`),
  `internal/render` (new `formvalues.go`; `context.go`, `payload.go`),
  `rx/ref` (new `form.go`), `internal/transpile` (form methods),
  `internal/templgen` (`check.go`, `rewrite.go`), `internal/routes`
  (`emit.go`, golden trees), `browser` (new `form.js`; `wire.js`, `bind.js`,
  `runtime.js`), shared tables `browser/testdata/forms.json` and
  `browser/testdata/protocol.json`, `examples/forms` (a sign-up form; with sessions and the policy in `internal/integration`).
- Docs: new `docs/forms.md`; `routing.md`, `server.md`, `security.md`,
  `reference.md`.
- Depends on `add-redirects` (`cx.Redirect`, the destination rule, the 204
  answer and `go`); fits `add-middleware` (the page's chain covers its POST).
- Compatibility: additive, but route trees must be generated again so page
  URLs answer `POST`; until then a submission gets 405.
