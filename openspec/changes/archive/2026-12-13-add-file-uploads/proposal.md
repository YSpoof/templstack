# Proposal

## Why

A form cannot take a file today: `multipart/form-data` is answered 415, and a
file input sends only its file's name. Profile pictures, attachments and
imports need the plain HTML file input, working without JavaScript like every
other form, and a large upload needs a progress bar and a way to stop it.

## What Changes

- A field of the input struct may be a file: `*multipart.FileHeader` for one
  file (`nil` when none was chosen), `[]*multipart.FileHeader` for
  `<input type="file" multiple>`. The form function reads it with `Open()`;
  the file is gone when the function returns.
- A form with a file field is a multipart form: `f.Attrs()` also writes
  `enctype="multipart/form-data"`, and the server takes only that content
  type for it. A form without a file field is unchanged, and still answers
  415 to multipart.
- The body of a multipart form is at most 8 MiB by default;
  `ui.NewForm(name, fn, ui.UploadLimit(bytes))` sets another limit. Text
  fields keep the limits of today (1 MiB together, 1000 parts, 256-byte
  names). Over the limit is 413.
- Without JavaScript the browser submits the form itself, as today: 303 on
  success, the page again with 422 on failure (file inputs come back empty,
  as HTML requires).
- With JavaScript the runtime sends a multipart form through
  `XMLHttpRequest`, because `fetch` reports no upload progress in any
  browser. Everything else is as for other forms: errors in place, focus,
  redirect, `Pending()`, `Failed()`, the build check.
- New form state for expressions: `f.Progress()` (0 to 1), `f.Sent()` and
  `f.Total()` (bytes of the request body). They follow the upload of a
  multipart form and are 0 otherwise and on the server.
- `f.Cancel()` in a handler stops the submission under way, of any form.
  Leaving the page stops it too.
- The runtime refuses, before it sends, files that are together larger than
  the form's limit (`Failed()` is `too large`).
- A new example `examples/uploads`, and documentation in `docs/forms.md`,
  `docs/security.md`, `docs/server.md`, `docs/reference.md`.

Not in this change: streaming a file to the function while it arrives,
resumable or chunked uploads, uploads straight to object storage, drag and
drop, image previews, a per-file size or type rule (the function checks
`Size` and the content itself), progress for forms without a file field.

## Capabilities

### New Capabilities

- `form-uploads`: file fields of a form's input, multipart decoding and its
  limits, the lifetime of an uploaded file, multipart submission in place,
  upload progress and cancelling.

### Modified Capabilities

- `forms`: the field types, the content type check, the limits, and the
  enhanced submission now depend on whether the form has a file field.
- `expression-translation`: `Progress`, `Sent` and `Total` of a form in
  expressions, `Cancel` in handlers.

## Impact

- Code: `ui` (`form.go`, `formserve.go`, new `formupload.go`),
  `internal/render` (`formvalues.go`, new `formmultipart.go`), `rx/ref`
  (`form.go`: `enctype`, the marker's limit), `internal/templgen`
  (`forms.go`: a file field is a leaf), `internal/transpile` (`form.go`),
  `browser` (new `upload.js`; `form.js`, `runtime.js`), the shared table
  `browser/testdata/forms.json`, new `examples/uploads`.
- Docs: `forms.md` (new section, "Not there" updated), `security.md`,
  `server.md`, `reference.md`, `examples/README.md`.
- API: additive. `ui.NewForm` gains a variadic options parameter; existing
  calls compile unchanged. Templates must be generated again for a form that
  gains a file field.
- Dependencies: none new (`mime/multipart` of the standard library;
  `XMLHttpRequest` in the browser).
- Operations: a multipart body above 1 MiB of file content is kept in
  temporary files (`os.TempDir()`) while the function runs. A reverse proxy
  in front of the application has its own body limit and timeouts.
