# Direct uploads

A form whose files go straight from the browser to object storage: the
application presigns the upload, the runtime sends the bytes to the store,
and the form's function receives a reference per file, never its bytes. A
cover image and any files, the progress in a bar and in KiB, a button that
cancels. A fake store in memory, with S3's multipart semantics and CORS,
stands in for the bucket, on a listener of its own, so the uploads are
cross-origin as with a real one.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/direct_uploads
```

Try: save a post with a photo of a few MiB: it goes to the store in parts
of 1 MiB, the page lists it with the size the store measured. Choose a cover
that is no image: `must be an image`, before any byte is sent. Leave the
title empty: `is required`; save again with the title: the file is not
uploaded twice. Throttle the network in the browser's developer tools:
`Cancel` stops the upload and the store drops it. Turn JavaScript off: a
chosen file is refused with `needs JavaScript to upload`.

- `direct_uploads.go`: `Post`, whose `Cover ui.StoredFile` and
  `Files []ui.StoredFile` are filled by uploads to the store, and the form
  with `ui.Direct`: `Begin` checks the declared type and size, records the
  asset as pending, starts the upload and presigns the first two parts;
  `Sign` presigns the rest as the browser needs them; `Complete` joins the
  parts at the store and checks the real size; `Abort` drops an upload the
  browser gave up. The function attaches each reference once.
- `store.go`: the fake store, which an application replaces with its
  storage's SDK.
- `app.templ`: an ordinary form, its fields written with `post.Field(...)` and
  `post.ErrorFor(...)` (a form with a file field has no `Values`: the browser
  renders the page as the server does), the posts read with
  `savedPosts.Get(ctx)`, a resource whose sizes are ready text;
  `post.Progress()`, `post.Sent()`,
  `post.Total()` and `post.Cancel()` as for any upload.
- `main.go`: the application and the store on two listeners.
- `direct_uploads_test.go`: `uitest.Direct` uploads to a store of the test,
  `uitest.Stored` reaches the function alone; the answers without
  JavaScript.
- `differ_e2e_test.go`: the page looks the same rendered by the server and by
  the browser.
- `direct_uploads_e2e_test.go`: headless Chrome with the store on another
  origin: the application receives none of the files' bytes, a part that
  fails once is tried again, one that always fails is the field's error,
  `Cancel` sends one abort, a failed submission reuses its uploads.

## What the application does itself

Of the duties below this example does these in its code: CORS (the fake
store's), the real size, attaching once, nothing on an abort after complete
and a bound on `Size` in `Begin`. It leaves out the owner, authentication or a
rate limit, and the sweep, as a demonstration without accounts, and an
application must not (it has no CSP and one replica): it records no owner at
`Begin`, so `save` attaches any stored reference, whoever began it; it has no
authentication and no rate limit; and it sweeps nothing: an asset begun, not
aborted, and never saved, and every object of the fake store, stays in memory
until the program ends. The cover's check of
`FileInfo.Type` reads what the browser declares, as `Size` and `Name` are:
it saves an upload, it does not prove an image. The list of saved posts is
one for every visitor.

- **The bucket's CORS**: allow the page's origin and `PUT`, the headers
  `Parts.Header` names, and expose the collected header (`ETag`). Without
  it the browser cannot read the tag: the field shows
  `could not be uploaded` and the console names the fix.
- **Content Security Policy**: a page under a CSP adds the bucket's origin
  to `connect-src`; `'self'` alone blocks the uploads.
- **The real size**: `FileInfo.Size` is what the browser declares. Check
  the stored object's size in `Complete` (S3: `ListParts` or `HeadObject`)
  and return `ui.Invalid` above the limit.
- **Owner and attaching once**: a stored token is a bearer value for 24
  hours: whoever holds it can submit it to this form, repeatedly. Record the
  visitor at `Begin`; in the function accept only their references, each
  attached once (`save` accepts and attaches in one step).
- **Abort after complete**: `Abort` can arrive for an upload already
  completed (a cancel that crosses complete, a visitor replaying the
  request): do nothing unless the upload is still pending. A replayed
  `Sign` or `Complete` answers `cx.Fail(http.StatusConflict)`, not a
  logged 500.
- **Authentication or a rate limit**: anyone who can load the page can
  create uploads at the store; bound `Size` in `Begin`.
- **Unfinished uploads**: give the bucket a lifecycle rule that aborts
  incomplete multipart uploads (S3: `AbortIncompleteMultipartUpload`), and
  sweep assets completed but never saved by a form after some hours.
- **Several replicas**: call `ui.Secret` with one key in every replica: a
  token sealed by one opens in the others.

Read `docs/directuploads.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/direct_uploads`.
