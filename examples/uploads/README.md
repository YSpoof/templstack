# Uploads

A form that takes files, with JavaScript and without: a file input with
`multiple`, the upload's progress in a bar and in KiB, a button that cancels
it, a rule per file returned as an error next to the input, and an upload
limit of 32 MiB instead of the default 8. The page lists what arrived: each
file's name, size and SHA-256, kept in memory; nothing is written to disk.
The example has no accounts: the list is one for every visitor, the last 20
files.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/uploads
```

Try: upload a photo with a title: the page lists it. Choose a file above
10 MiB: `... is larger than 10 MiB` next to the input, the title kept and the
file still chosen. Choose files of more than 32 MiB together: `too large`,
and nothing is sent. Throttle the network in the browser's developer tools
and upload a few MiB: the bar and the bytes follow the upload; `Cancel` stops
it, and the function does not run. Then turn JavaScript off and upload: the
browser posts the form itself; after a failure the file input is empty, as
HTML requires. Post it by hand:

```sh
curl -i -F Title=Holiday -F Files=@photo.jpg 'http://127.0.0.1:8080/?_form=uploads.upload'
```

- `uploads.go`: the input type, whose `Files []*multipart.FileHeader` takes
  the files of the input, and the form, `ui.NewForm` with
  `ui.UploadLimit(32<<20)`; the function checks each file's `Size`, reads it
  with `Open` and keeps its SHA-256; `received`, a resource that returns the
  list (the size is ready text).
- `app.templ`: `{ upload.Attrs()... }`, which also writes
  `enctype="multipart/form-data"`; `{ upload.Field("Title")... }` and
  `{ upload.ErrorFor("Title")... }` for the text field and its error (a form
  with a file field has no `Values`: the browser renders the page as the
  server does), the list read with `received.Get(ctx)`; `upload.Progress()` on a `<progress>`,
  `upload.Sent()` and `upload.Total()` in KiB, and a button whose handler
  calls `upload.Cancel()`.
- `main.go`: the server, with `ReadHeaderTimeout` and no `ReadTimeout`, which
  would cut a slow upload.
- `uploads_test.go`: the answers on the wire: 303, 422 with the field error,
  413 over the limit, 415 for a URL-encoded body, 403 from another site.
- `uploadsname_test.go`: a file's name over 255 bytes is refused before the
  form's function runs, and a name is written escaped wherever it shows.
- `differ_e2e_test.go`: the page looks the same rendered by the server and by
  the browser.

Read `docs/formuploads.md` ("File uploads"). After editing, regenerate:
`go run ./cmd/templstack generate examples/uploads`.
