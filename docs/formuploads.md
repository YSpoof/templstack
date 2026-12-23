# Forms: file uploads

A form that takes files: the input's file fields, their limits and what to check.
The form itself, its answers and the runtime are in `docs/forms.md`.

## File uploads

A field of the input may be a file: `*multipart.FileHeader` takes one file
(`nil` when none was chosen), `[]*multipart.FileHeader` every file of an
input with `multiple`, in order (empty when none was chosen).

```go
// examples/uploads/uploads.go
type Upload struct {
	Title string
	Files []*multipart.FileHeader
}

var upload = ui.NewForm("uploads.upload", func(cx *ui.Cx, in Upload) error {
	for _, f := range in.Files {
		if f.Size > maxFile {
			return ui.Invalid("Files", f.Filename+" is larger than 10 MiB")
		}
	}
	for _, f := range in.Files {
		r, err := f.Open()
		if err != nil {
			return err
		}
		// read r ...
		r.Close()
	}
	cx.Redirect("/")
	return nil
}, ui.UploadLimit(32<<20))
```

- A form with a file field is a multipart form: `Attrs` writes
  `enctype="multipart/form-data"`, and the server takes only
  `multipart/form-data` for it (415 otherwise, after the page's middleware). Which encoding a form takes
  depends on its input type alone; generate the templates again after adding
  a file field.
- `Size` is the bytes the server received; `Filename` and the part's
  `Content-Type` (`Header`) are the visitor's claim ("Uploads and
  security"). `Open()` reads the content.
- A file is readable while the function runs. Whatever the server stored for
  a submission (up to 1 MiB of file content in memory, the rest in temporary
  files of `os.TempDir()`) is removed once it is answered: after success, a
  failure, an error, a panic, or a refusal after the body was read. Keep a
  file by copying it while the function runs.
- The body, files and text together, is at most 8 MiB, or what
  `ui.UploadLimit(bytes)` says as an option of `ui.NewForm`; a larger one is
  413 and the function does not run. `UploadLimit` not positive, given
  twice, or on a form without a file field panics at start, naming the form.
  A rule per file (a size, a type) is the function's: return `ui.Invalid`.
- The text values keep the limits of a URL-encoded body: 1 MiB together and
  1000 parts, files included (413), a name at most 256 bytes (400). A part
  with a file name is a file; a file for a field that is no file field, a
  text value other than the empty one for a file field, a second file for a
  one-file field, a file name over 255 bytes, a name that is no field, or a
  malformed body is 400.
- Files that go straight from the browser to object storage, never through
  the application, are `ui.StoredFile` fields with the option `ui.Direct`:
  `docs/directuploads.md`. `_upload` is a reserved query name of a form's
  address: a form POST with it is a request of those hooks.
- A file field takes errors as any field: `ui.Invalid("Avatar", ...)`,
  `f.Error("Avatar")`. After a failed document submission `f.Values(...)`
  gives the text values sent and no files (`nil`, an empty slice): the files
  are gone, and a file input always comes back empty, as HTML requires. With
  the runtime the file input keeps its file after a 422.

### Uploads and security

- `Filename` is the visitor's: the standard library keeps what follows the
  last `/` and nothing else, so it may be `..`, hold a backslash
  (`..\..\boot.ini`), NUL or invalid UTF-8, also through `filename*`. Never
  use it as a path or a part of one. Store a file under a name the server
  chooses and keep the original name only as text, written escaped:

  ```go
  id := rand.Text() // crypto/rand: the stored name
  dst, err := os.Create(filepath.Join(uploads, id))
  // ... copy f.Open() into dst, then record id -> f.Filename as text
  ```

- A file name over 255 bytes is refused with 400 before the function runs.
  The part's `Header` is still as long as the body allows, megabytes: the
  1 MiB check of text values does not count it, so do not store, log or write
  it into a page unchecked.
- The part's `Content-Type` is the visitor's too: sniff the content
  (`http.DetectContentType`, or a decoder of the format), and serve what
  visitors uploaded as an attachment (`Content-Disposition: attachment`) or
  from another origin, so an uploaded HTML or SVG file never runs as a page
  of this site.
- The body is bounded from the checks on, before the page's middleware, by
  the form's limit (413), or by 1 MiB when it is not multipart. Of it, `mime/multipart` keeps 1 MiB of file content
  in memory and writes the rest to temporary files `multipart-*` in
  `os.TempDir()`, removed on every path that answers, a middleware's own
  refusal after it parsed the body included, not after a crash of the
  process: clean that directory at start when it is the program's own.
  Text values stay in memory, up to the standard library's ceiling of 11 MiB
  before the framework's 1 MiB check, so a large `UploadLimit` lets one
  request hold about 11 MiB; its own 1000 parts
  (`GODEBUG=multipartmaxparts`) are checked before the framework's.
- Parallel uploads each hold up to the form's limit; the number of
  connections is the server's and its proxy's concern (`docs/server.md`).
- `XMLHttpRequest` follows redirects before the runtime can refuse the
  answer: a proxy that redirects a POST with 307 or 308 makes the browser
  send the body again, to the same origin only (another needs a CORS
  preflight that the runtime's header forces). Cancelling stops the request
  and undoes nothing: a body that arrived whole may have run the function.
