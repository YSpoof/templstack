# Proposal

## Why

An application that keeps files in object storage (S3, R2, MinIO, GCS) has
two choices today: take every byte through its own server, billed as its
bandwidth, or write about 190 lines of JavaScript that presign, upload and
retry by hand, against the framework's promise that an application writes
no JavaScript.

## What Changes

- A form's input may hold `ui.StoredFile` (one file) or `[]ui.StoredFile`
  (an input with `multiple`): fields filled by uploads that go straight from
  the browser to storage through URLs the application presigns.
- The form option `ui.Direct(ui.DirectUpload{Begin, Sign, Complete, Abort})`
  gives the four hooks; types `ui.FileInfo` (the browser's claim) and
  `ui.Parts` (the presigned upload: ref, part size, URLs, header, collected
  response header).
- The hooks are served at the form's own address with
  `_upload=begin|sign|complete|abort`, behind the form's checks, the page's
  middleware, and the checks of a procedure (custom header, JSON, 1 MiB).
- The framework seals the application's reference in tokens (HMAC under keys
  derived from `ui.Secret`): a begun token between the hooks, a stored token
  in the submission. The form's function receives only references whose
  `Complete` succeeded.
- The runtime uploads at submit: parts PUT 4 at a time, retries, a fresh URL
  on 403, a stall timeout, progress through `Progress`/`Sent`/`Total`,
  cancel and leaving the page abort, completed uploads reused after a 422.
- Without JavaScript a chosen file is the field error
  `needs JavaScript to upload`; an empty input is a zero `StoredFile`.
- `uitest.Direct` and `uitest.Stored` test such forms.
- Start-up panics for every misuse of the option and the field types.

## Capabilities

### New Capabilities
- `direct-uploads`: file fields uploaded by the browser straight to storage
  through presigned URLs, with the hooks, the sealed reference, the
  runtime's upload and the answers without JavaScript.

### Modified Capabilities
- `test-helpers`: two submission options for forms with stored files.

## Impact

- Code: new `ui/formdirect.go`, `ui/formdirecthooks.go`,
  `browser/formDirect.js`, `ui/uitest/direct.go`; `ui/formupload.go`,
  `ui/form.go`, `ui/formserve.go`, `ui/secret.go`,
  `internal/render/formvalues.go`, `internal/render/form.go`,
  `rx/ref/form.go`, `internal/templgen/forms.go`, `browser/form.js`,
  `browser/embed.go`, a new `ui/internal/link/direct.go`.
- The runtime makes cross-origin requests for the first time: PUTs to the
  URLs the application's `Begin` returned. A page under a Content Security
  Policy must allow the storage's origin in `connect-src`.
- Example `examples/directuploads`; docs `docs/directuploads.md`,
  `docs/forms.md`, `docs/testing.md`.
- No new dependency.
