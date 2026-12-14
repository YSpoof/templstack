# Design

## Context

See `proposal.md` for the motivation. What shapes the approach:

- Forms decode a fully read URL-encoded body into a struct by reflection
  (`internal/render/formvalues.go`): `FormFields` builds the field table at
  start, `DecodeForm` fills the struct. Any struct-kinded field is walked as
  a nested struct; any other unknown kind panics at start.
- The content type is checked in `checkForm` (`ui/formserve.go:80`) before
  the page's middleware and before the body is read; the body is capped by
  `http.MaxBytesReader` at `render.FormBodyBytes`.
- The runtime sends a form through `ctx.fetch` (`browser/form.js:172`),
  which is `forget` around `staleFetch(globalThis.fetch, …)`
  (`browser/runtime.js:511`): the build header, the 412 reload decision.
  The answer is read as a `Response` (`answerOf`, `emittedEvents`).
- `fetch` has no upload progress in any shipping browser (December 2026).
  The proposal for it (whatwg/fetch#1843) is still a draft. Request streams
  are Chromium-only, need HTTP/2 and count bytes handed over, not sent.
  `XMLHttpRequest.upload` reports bytes sent, everywhere.
- The service worker returns at once for a request that is not a `GET`
  (`browser/workerCache.js:111`), so it does not stand between an upload and
  the network.

## Goals / Non-Goals

**Goals:**

- One encoding per form, decided by its input type, so there is nothing to
  configure and nothing to get wrong in a template.
- One decoder for text values, whichever encoding carried them.
- The `XMLHttpRequest` path is one small module with the shape of `fetch`,
  so everything above it (build check, answers, events, tests) is shared and
  the module can be replaced when `fetch` reports progress.

**Non-Goals:**

- A file type of our own, a storage layer, or image handling.
- Progress for URL-encoded forms.
- Any change to procedures, shards or streams.

## Decisions

### 1. A file field is `*multipart.FileHeader`

The standard library's type: `Filename` (already reduced to its base name by
`mime/multipart`), `Size`, `Header` (the browser's claimed content type) and
`Open()`. `nil` says no file. A slice takes `multiple`.

- Why: no new type to learn or to document, nothing for `internal/render` to
  import from `ui`, and it is what a Go developer expects.
- Alternative: `ui.File{Name, Size, ContentType}` with `Open()`. Nicer to
  read, but a second name for the same thing, and `render` would need a
  constructor passed in from `ui` to build it.
- Alternative: `[]byte`. Refused: every file in memory, no name.

`render.FormFields` treats the two types as leaves, before the struct and
pointer cases. `FormField` gains a kind for them (one file, slice of files).
`render.HasFiles(fields)` answers whether a form is multipart. `fieldPaths`
of `internal/templgen/forms.go` already takes a pointer or a slice as a leaf
(`:136-140`); it needs tests, not code.

### 2. The input type decides the encoding

A form with a file field: `ref.FormRef` adds `enctype="multipart/form-data"`,
`checkForm` requires `multipart/form-data` with a boundary. Any other form:
as today. Neither accepts the other's content type (415).

- Why: a form that took both would need both decoders reachable for one
  name, and a multipart body sent to a text form would be buffered for
  nothing.
- `formAttrs` in `templgen` keeps refusing a hand-written `enctype` next to
  `Attrs`.

### 3. Limits: one number per form, `ui.UploadLimit`

`ui.NewForm(name, fn, opts ...FormOption)`; `ui.UploadLimit(bytes int64)` is
the one option. It caps the whole body with `http.MaxBytesReader`. Default
`render.FormUploadBytes = 8 << 20`. Not positive, given twice, or on a form
without a file field: panic at start.

- Why the whole body: it is the one number the server can enforce while
  reading, and the one the browser can compare before sending. A rule per
  file ("an avatar of at most 2 MB") is validation: the function returns
  `ui.Invalid("Avatar", …)`.
- Why 8 MiB: enough for photos and documents, small enough that a forgotten
  option is not an open door. The standard library's 32 MiB is its memory
  threshold, not a body limit.
- Alternative: a struct tag (`upload:"64MB"`). Refused: fields are untagged
  by rule, and a number in a string is not checked by the compiler.
- Alternative: a global setting. Refused: one large-upload form would raise
  the limit of every form.
- Text values keep 1 MiB together, parts 1000, names 256 bytes, counted
  after parsing; `multipart.ErrMessageTooLarge` and `*http.MaxBytesError`
  are 413, any other parse error 400.

The registry entry of a form (`ui/form.go`) holds the limit.

### 4. Parsing and storage: `multipart.Reader.ReadForm`

`r.MultipartReader()` then `ReadForm(1 << 20)`: up to 1 MiB of file content
stays in memory, the rest goes to files in `os.TempDir()`. `Form.RemoveAll()`
runs in a `defer` around everything after the read: the 400s of decoding,
the function, a panic.

- Why not `r.ParseMultipartForm`: it also parses the query into `r.Form`,
  which forms never read, and keeps the form on the request.
- Why not stream parts to the function: the function then runs before the
  text fields after the file are known, cannot return field errors for
  them, and no longer has the shape `func(cx, in T) error`. It can come
  later as another kind of form.
- New file `internal/render/formmultipart.go`: `DecodeMultipart(reader,
  boundary, typ, fields) (FormValues, cleanup func(), error)`. The text
  pairs go through the same code as `DecodeForm`: its body after
  `url.ParseQuery` becomes `decodePairs(pairs, typ, fields)`, used by both.
  File headers are set by reflection on their fields.
- `FormValues.Input` of a failed submission is given to `f.Values` with its
  file fields cleared, since the files are removed before the page renders.
- An empty file input arrives as a part with `filename=""`, which `ReadForm`
  files under the text values as `""`. So for a file field an empty text
  value means no file, and any other text value is a 400.
- What `ReadForm` holds in memory: up to 1 MiB of file content, and text
  values up to its own ceiling of that plus 10 MiB before our 1 MiB check
  runs after parsing. The body limit caps both; with a large `UploadLimit`
  a request can hold about 11 MiB. Its count of parts is the standard
  library's (1000 by default, `GODEBUG=multipartmaxparts`); ours is checked
  after it. Both are documented in `docs/security.md`.
  - Alternative: our own loop over `NextPart` with our own counters and
    temporary files. Refused for now: it rebuilds what `ReadForm` does, to
    save memory that the body limit already bounds.
- The 414 for a page address too long to return to (`ui/formserve.go:143`)
  does not depend on the body. It moves before the decoding, so an upload is
  not read for it.

### 5. Early answers during an upload

The 403, 412, 404 and 415 are written before the body is read, as today.
For a large body Go's server then closes the connection after a delay that
lets the client read the answer. The 412 of a stale page matters most: the
runtime must see it to reload.

- Decision: no draining of the body.
- Measured (branch `orch/spike/early-answer`, `e25714b7`; Go 1.27.5, Chrome
  159, HTTP/1.1 on loopback, with and without slowed server reads): in 386
  runs from 64 KiB to 64 MiB, an early 412 and the 413 of `MaxBytesReader`
  reached `XMLHttpRequest` with status and headers every time, no network
  error. The server reads nothing of a body above 256 KiB it did not ask
  for, answers with `Connection: close`, and waits 500 ms before closing
  (`rstAvoidanceDelay`); Chrome hands the answer over when its sending
  stops, so such an answer takes about half a second.
- Draining instead costs the whole upload (4.7 s for 16 MiB on the slowed
  link against 0.5 s), which is why it is refused.
- Not measured: a real network. With a round trip above 500 ms the reset
  could arrive before the answer, and the runtime would then show
  `network` instead of reloading or `status 413`. Documented as a limit; the
  check before sending (decision 8) covers the common 413.
- The end-to-end test of this change keeps one case: 16 MiB from a page of
  another build reloads the page.

### 6. Transport: `browser/upload.js`, `fetch`-shaped

```js
// uploadFetch(url, init) -> Promise<Response>
// init: { method, headers, body: FormData, signal, onProgress(sent, total) }
```

- It opens an `XMLHttpRequest`, sets the headers, `responseType =
  "arraybuffer"`, listens to `upload.progress`, and settles with
  `new Response(body, { status, headers })` built from the answer (no body
  for 204), so `staleFetch`, `answerOf` and `emittedEvents` work unchanged.
- It rejects as `fetch` does: a `TypeError` on a network error, the signal's
  reason on abort (`xhr.abort()` when the signal fires).
- `XMLHttpRequest` follows redirects and cannot be told not to. The module
  compares `xhr.responseURL` with the URL it sent to and rejects when they
  differ, which the form shows as `network`, as `redirect: "error"` does
  for `fetch`. The server never redirects a runtime submission (204 with
  `X-Templstack-Redirect`; a middleware's 3xx is translated), so only a
  proxy in front could cause one.
- `runtime.js` picks the transport inside the stale wrapper:
  `(url, init) => (init.onProgress ? uploadFetch : globalThis.fetch)(url, init)`.
  The test seam stays `options.fetch`: a node test receives `init.onProgress`
  and calls it; `upload.js` has its own test with a fake `XMLHttpRequest`.
- Why not `XMLHttpRequest` for every form: `fetch` refuses redirects before
  the body is sent again, and nothing is gained without files.
- No `Content-Type` header is set for a multipart submission: the browser
  writes it with the boundary.

### 7. State: `sent` and `total` next to `sending`

`formState` gains signals `sent` and `total` and a controller for the
request under way. The capture object gains `progress()`, `sent()`,
`total()` and `cancel()`.

- A submission starts with both at 0; each progress event sets them in one
  batch; when `sending` returns to 0 they are reset to 0. `pending` stays
  true through the redirect, so a bar stays full until the destination is
  shown.
- `progress()` is `total > 0 ? sent / total : 0`.
- Go side (`ui/form.go`): `Progress() float64`, `Sent() int`, `Total() int`
  return 0; `Cancel()` does nothing. `internal/transpile/form.go` translates
  the three reads as `Error` is translated, and `Cancel` as a statement of a
  handler.

### 8. The marker carries the limit

The marker value of a multipart form is `["NAME", LIMIT]`; of any other
form it stays `["NAME"]`. Two elements is how `bindForm` knows to send
`FormData` with `onProgress`, and what it compares the files with.

`ref.FormRef` knows a form only by name (`rx/ref/form.go:33`, through
`render.FormOf`). `internal/render` gains a hook of the same kind,
`render.FormUpload(name) (limit int64, multipart bool)`, set by `ui` where
`FormOf` is set, so `rx/ref` still does not import `ui`.

- Check before sending: the sizes of the `File` entries together, plus the
  UTF-8 length of the text values, above `LIMIT` is `too large`; text values
  above 1 MiB together, more than 1000 entries or a name above 256 bytes
  likewise. The body is a little
  larger than this sum (boundaries), so a submission within a few hundred
  bytes of the limit can pass the check and get the server's 413.
- Why not the capture `[NAME, ERRORS]`: a form may be on a page without any
  expression that captures it; the marker is always there.

### 9. Cancel and release

One `AbortController` per submission, for both transports. `cancel()` aborts
it; so does the release of the page (`ctx.owner.onDispose`). An aborted
submission ends without setting `failed`.

- The controller is dropped as soon as the answer has been read, body
  included. From then on `cancel()` and the page's release do nothing: the
  redirect itself releases the page (`follow` navigates in place), and the
  success events must still be dispatched after it (`browser/form.js:201`).
- Why not `Failed()` `cancelled`: pages show `Failed()` as an error, and the
  visitor asked for this.
- Release now also aborts a URL-encoded submission under way. Before, its
  answer arrived on a page that was gone and could still navigate; this
  closes that.
- Cancelling does not undo: a body that arrived whole may have run the
  function. The documentation says so.

### 10. Shared table and tests

- `browser/testdata/forms.json`: `limits.uploadBytes`, and a `multipart`
  list of cases (parts, the status the server answers), read by
  `ui/formshared_test.go` and `browser/form.test.mjs`.
- Go tests that count temporary files set `TMPDIR` to a directory of their
  own (`t.Setenv`).
- End to end (`browser/upload_e2e_test.go`, `browser/uploadE2e.js`, on the
  pattern of `stale_e2e_test.go`): the page script puts a `File` into the
  input through `DataTransfer`; the test server wraps the body of the
  upload route in a reader that sleeps between chunks, so that progress has
  several steps and a cancel lands mid-body.
- `internal/integration/forms_e2e_test.go` gains the document submission of
  a multipart form with the runtime off.

## Risks / Trade-offs

- [A proxy redirects the POST (307/308)] → the browser sends the body again
  before the runtime can refuse the answer. Same origin only; a cross-origin
  target needs a CORS preflight that the custom header forces. Documented.
- [Temporary files left after a crash of the process] → they are in
  `os.TempDir()` under the standard library's `multipart-` prefix; the
  documentation names it. Nothing is left on any path that returns.
- [Disk filled by parallel uploads] → each is capped by the form's limit;
  the count of connections is the server's concern (`docs/server.md`).
- [Slow uploads held open] → `ReadTimeout` would cut them; the docs keep
  recommending `ReadHeaderTimeout` and a proxy's body timeout.
- [A file's name and content type are the visitor's claim] →
  `docs/security.md`: never build a path from `Filename`, sniff the content,
  serve uploads as attachments or from another origin.
- [`Total()` is the body, not the files] → documented; a few hundred bytes
  above the sum of the sizes.
- [Only Chrome is tested end to end] → `XMLHttpRequest.upload` and
  `DataTransfer` are old and common to all engines; the unit test of
  `upload.js` covers the module's logic.
- [`fetch` gains progress later] → replace the inside of `upload.js`; its
  callers and tests do not change.

## Migration Plan

Additive. Generate templates again after adding a file field to a form's
input (the `enctype` and the marker come from `Attrs`). Rollback: remove the
field.
