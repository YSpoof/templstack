# Direct uploads to storage

A form's files can go straight from the browser to object storage (S3, R2,
MinIO, GCS, Azure Blob) through URLs the application presigns: the bytes
never pass through the application, and the application writes no
JavaScript. The form's function receives a reference per file, which the
framework vouches for. `examples/direct_uploads` runs it against a fake store
on another origin.

## The form

A field of type `ui.StoredFile` takes one file, `[]ui.StoredFile` the files
of an input with `multiple`; the form gets the option `ui.Direct` with its
hooks. In the template it is an ordinary form with file inputs; `Progress`,
`Sent`, `Total` and `Cancel` follow the uploads as for any upload
(`docs/formuploads.md`, "File uploads").

```go
// examples/direct_uploads/direct_uploads.go (shortened)
type Post struct {
	Title string
	Cover ui.StoredFile
	Files []ui.StoredFile
}

var post = ui.NewForm("directuploads.post", save, ui.Direct(ui.DirectUpload{
	Begin: func(cx *ui.Cx, f ui.FileInfo) (ui.Parts, error) {
		if f.Size > maxFile {
			return ui.Parts{}, ui.Invalid(f.Field, f.Name+" is larger than 50 MiB")
		}
		ref, upload := recordPending(cx, f) // the asset, owned by the visitor; the store's upload
		return ui.Parts{Ref: ref, Size: 8 << 20, URLs: presign(upload, 1, 2), Collect: "ETag"}, nil
	},
	Sign:     func(cx *ui.Cx, ref string, parts []int) ([]string, error) { return presignRef(ref, parts) },
	Complete: func(cx *ui.Cx, ref string, tags []string) error { return completeAndCheckSize(cx, ref, tags) },
	Abort:    func(cx *ui.Cx, ref string) { abortUpload(ref) },
}))

func save(cx *ui.Cx, in Post) error { /* attach in.Cover.Ref, once */ }
```

- `StoredFile{Ref, Name, Type, Size}`: `Ref` is a value `Begin` returned
  whose `Complete` returned nil. `Name`, `Type` and `Size` are what the
  browser declared. The zero value is no file chosen; a slice with none is
  empty, not nil.
- `Begin(cx, FileInfo{Field, Name, Type, Size})` runs once per chosen file,
  before any byte is sent: authorize, create the upload at the store,
  presign. It returns `Parts`:
  - `Ref`: the application's reference, 1 to 1024 bytes of UTF-8 without
    control characters, given back to the hooks;
  - `Size`: the bytes of each part, the last taking the rest; 0 makes one
    part of the whole file; at most 10000 parts;
  - `URLs`: the presigned URLs of parts 1, 2, ... in order, all of them, or
    the first ones when `Sign` is set; https, or http for a loopback host or
    a plain HTTP page (development mode, or a request without TLS through
    `ui.PlainHTTP`, as for cookies); at most 8 KiB; no user information or
    fragment;
  - `Header`: sent with every PUT, one value per name, at most 32 names,
    none a browser forbids (`Cookie`, `Host`, `Sec-*`, ...) nor the
    framework's (`X-Templstack-*`), such as the
    `Content-Type` a single presigned PUT signs;
  - `Collect`: the response header kept of each part (`ETag` for S3
    multipart), given to `Complete` in part order; `""` keeps none.
- `Sign(cx, ref, parts)`, optional, returns the URLs of the parts asked, in
  that order: for the parts `Begin` gave none, and once more for a part
  whose URL answered 403 (expired).
- `Complete(cx, ref, tags)` runs once every part answered 2xx. Check the
  real size at the store here (S3: `ListParts` or `HeadObject`).
- `HookLimit`, optional, is how long the browser waits for the answer of
  each `begin`, `sign` and `complete`: 0 for the default 30 s, `ui.NoLimit`
  for none, else from 1 ms to 2^31-1 ms in whole milliseconds, as
  `ui.TimeLimit` takes it (`docs/timelimits.md`); another value panics at
  start, naming the form. `ui.TimeLimit` on the form sets the wait for the
  form's own answer only. The `abort` hook has no limit.
- `Abort(cx, ref)` is best effort: a cancel, a part that failed for good, the
  page left. It can arrive for an upload already completed (a cancel that
  crosses complete, a visitor replaying the request): do nothing unless the
  upload is still pending. It also runs once when the framework refuses
  `Begin`'s answer (too many parts, a bad URL or header) and its `Ref` is
  valid: the upload may exist at the store. The browser's abort request is
  answered `204` whatever `Abort` does, once it ran for each token: a
  `cx.Fail` or `cx.Redirect` in it is ignored, not logged; a panic is
  logged and the next token's `Abort` still runs. Only the checks of the
  request answer otherwise, as for every hook, and `400` for no token or
  too many. The runtime reads no answer of it: it may be sent as the page
  leaves.
- An error of `Begin`, `Sign` or `Complete` made of `ui.Invalid` fails the
  file, its message shown at once; any other is a 500, logged.
  `cx.Fail(status)` answers its status; a panic, or `cx.Redirect`,
  `cx.Stay`, `cx.Emit` or `cx.Refresh` in one of those hooks is a 500,
  logged (`Abort`: above).
  `ui.Flash` in a hook panics.
- Panics at start, naming the form: `Direct` without a `StoredFile` field, a
  `StoredFile` field without `Direct`, `Direct` given twice, beside
  `UploadLimit` or a `*multipart.FileHeader` field, a nil `Begin`,
  `Complete` or `Abort`, a `StoredFile` in a row.

A widget shared by the forms of several input types is a component
generic over the input: one copy serves every form, its progress, bytes and
Cancel follow the form it is given, and Cancel stops that form's upload
only (`docs/formfields.md`).

```templ
templ Upload[T any](f ui.Form[T], class string) {
	<p class={ class }>
		<progress max="1" value={ f.Progress() } hidden?={ !f.Pending() }></progress>
		if f.Total() > 0 {
			<span>{ Format(f.Sent() / 1024) } of { Format(f.Total() / 1024) } KiB</span>
		}
		<button type="button" disabled?={ !f.Pending() } { on.Click(func() { f.Cancel() })... }>Cancel</button>
		<i>{ failedText(f.Failed()) }</i>
	</p>
}

// failedText words the code of Failed() for the visitor.
func failedText(code string) string {
	switch code {
	case "":
		return ""
	case "network":
		return "No connection: try again."
	}
	return "Something went wrong: try again."
}
```

Called as `@kit.Upload(post, "post")` inside `<form { post.Attrs()... }>`.

A `Complete` that may pass 30 s, such as one that completes a multipart
upload of hundreds of parts at a slow store and then checks its size, gets
a longer `HookLimit`:

```go
var archive = ui.NewForm("backups.archive", saveArchive, ui.Direct(ui.DirectUpload{
	Begin:     beginArchive,
	Sign:      signArchive,
	Complete:  completeAndCheckSize, // up to a minute at the store
	Abort:     abortArchive,
	HookLimit: 3 * time.Minute,
}))
```

`Abort` can arrive while `Complete` still runs for the same ref: a
`complete` whose limit passed in the browser is followed at once by
`abort`, and the server's `Complete` goes on. Make the two safe against
each other per ref: serialize them, or let `Abort` do nothing once
`Complete` has begun.

## What the runtime does

At submit, not when a file is chosen:

1. `begin`, file by file in form order. A 422 shows its errors and ends the
   submission; the uploads begun are aborted. A file name the server does
   not take, with a control character (a tab or a line break: possible on
   Linux), over 255 bytes or with a lone surrogate, is `begin`'s 422 with
   the field error `could not be uploaded` (`ui.UploadFailed`), before
   `Begin` runs. The runtime itself refuses a name over 255 bytes before
   `begin`: `Failed()` is `too large`.
2. The parts are PUT to their URLs, 4 at a time across the files, with
   `Header`, without cookies; an answer reached by a redirect fails the
   part at once.
   `Sign` is asked for 32 URLs at a time when fewer than 4 are left.
3. A part is tried again up to 3 times, 1, 2 and 4 seconds apart, after a
   network error, a 5xx, 408 or 429, or 60 seconds without progress. A 403
   gets one fresh URL from `Sign` and one more try. Any other status fails
   the part for good.
4. When every part of a file answered, `complete`; its answer is a stored
   token, sealed by the framework. `begin`, `sign` and `complete` each wait
   `HookLimit`, 30 s by default, for their answer read whole; one without
   an answer by then, or whose request or answer's body fails at the
   network, fails its file as a part that failed for good does (below). A
   hook whose limit passed is never sent again. A `sign` asked ahead, while
   the parts before still upload, that is lost at the network is asked
   again: one `sign` per file is under way at a time, and each try of a
   part asks again, at most once, when it starts with fewer than 4 URLs
   left or waits for its own; a lost `sign` that a part waits for fails the
   file. A redirect is an answer: it fails the submission (below).
5. The form is sent URL-encoded, each file replaced by its stored token; the
   answers are handled as for any form. `Progress()` is 1 while it loads.

A part failed for good, a missing collected header, a 400 of `sign` or
`complete`, or one of them without an answer, aborts the uploads begun and
shows on the field the text `begin` answered for that file, `could not be
uploaded` by default; a 400 of `begin` itself, which only a request no
browser sends for a real file gets (below), or a `begin` without an
answer, shows the text the page's table carried for that field: where
`ui.ProblemText` words `ui.UploadFailed` otherwise than the default for
the page's request, a page that places the form (`ref.FormRef`), or whose
view renders it in the browser, writes those words in its table (member
`u`, `[FORM, FIELD, TEXT]`), shown as text, never HTML; a page whose words
are the default writes nothing. The submission then ends as one with field errors: `Failed()` is
`""` and no `templstack:error` is sent. Any other answer of a hook (a 500,
a 403, a 404, another build's 412) fails the submission with `Failed()`
`status N` (`stale page` for that 412, `visitor changed` for the one of another
visitor's page, which sends no hook but `abort` once it got the other's content:
`docs/visitorcheck.md`) and `templstack:error`, the field
empty; a redirect (a 3xx, such as a proxy's to a sign-in page) with
`redirect refused` and status 0; the uploads begun are aborted. A missing collected header also
logs a console error naming the CORS fix. That text, `needs JavaScript to
upload` and `expired: choose the file again` below are the English
defaults: `ui.ProblemText` words them on the server (`docs/formfields.md`,
"The application's words"). `f.Cancel()`, the page's release or
the page hidden stop everything and send one `abort` (with `keepalive` when
it fits 64 KiB) for the files whose complete was not answered. After a 422 of
the submission the completed uploads are reused by the next submit while
their token has more than 10 minutes left; after a success they are
dropped, so the next submission uploads again.

Without JavaScript the browser sends a file input as its file name: a
chosen file is the field error `needs JavaScript to upload` (422, the
function does not run); an empty input is a zero `StoredFile`. The same
error answers a reference that comes twice in one submission: `Begin` must
return a `Ref` of its own for each file.

After a 422, `f.Values(...)` gives back every field the visitor sent but the
stored file fields, on the server and in a view alike; a view cannot read
a stored file field through it, so show the current file from a resource.

## The hooks on the wire

`POST <the page's URL>?_form=NAME(&_key=K)&_upload=begin|sign|complete|abort`
with a JSON body: the form's own address. The checks that read no
declaration come first, for any name (cross-site and cross-origin 403,
another build 412, a malformed `_key` or an `_upload` that is not one of the
four hooks 400, `X-Templstack-Request: 1` 403, `application/json` 415);
then the name (404 for an unknown form, a form without `Direct`, or one the
page's middleware does not cover, as for a submission), so a malformed hook
request tells no form's name; then the page's middleware and its page
function (404), then the page's visitor (412, but for `abort`, which only frees
what the page began: `docs/visitorcheck.md`), then the body, bounded at 1 MiB from the checks on (413),
decoded strictly (400 for an unknown member).
`begin` answers 400, before `Begin`, for a field that is no stored file
field, an empty name or one with `/` or NUL, a type over 255 bytes or not
printable ASCII, and a size outside 0 to 2⁵³−1: no browser sends those for
a real file. A name a real file can have and the server does not take is
the worded 422 of "What the runtime does" instead.

## Sealed references

The framework seals each reference with its field, the declared file and a
24-hour expiry in a token tagged with HMAC-SHA256 under a key derived from
`ui.Secret` and bound to the form and its instance (`Form.At`): one key for
an upload begun, another for a stored file, so neither opens as the other,
nor for another form, instance or field. A reference given twice in one
submission is refused. A stored token that expired is the field error
`expired: choose the file again`. Several replicas must call `ui.Secret`
with one key: with each process's random secret, an upload begun on one
replica cannot be completed or submitted on another.

## What the application does itself

- **The bucket's CORS**: allow the page's origin and `PUT`, the headers of
  `Header`, and expose the collected header (`ETag`).
- **Content Security Policy**: add the bucket's origin to `connect-src`.
- **The real size**: check it in `Complete` and return `ui.Invalid` above the
  limit; `FileInfo.Size` is the visitor's claim. So are `Name` and `Type`:
  sniff the content after the upload, or serve files as attachments or from
  another origin (`docs/formuploads.md`, "Uploads and security").
- **Owner, once**: a stored token is a bearer value for 24 hours: whoever
  holds it can submit it to this form, repeatedly. Record the visitor at
  `Begin`; in the function accept only their references, each attached
  once.
- **Authentication or a rate limit**: put a form with `Direct` behind
  authentication or a rate limit: anyone who can load the page can create
  uploads at the store. Refuse a size that is too large in `Begin`, before
  creating the upload: a declared size over 10000 parts of the part size is
  answered as the field error `is too large` (`ui.UploadTooLarge`), after `Abort`, and each such
  request cost the store a create and an abort.
- **Unfinished uploads**: a lifecycle rule at the store
  (`AbortIncompleteMultipartUpload`), and a sweep of assets completed but
  never saved after some hours. A `begin` that got no answer in the
  browser may still have created the upload at the store: the browser
  never learnt its ref, so nothing aborts it but that rule. Saving after a validation failure must be
  safe to repeat: the next submit sends the same references.

## Enforced, and left to the application

Enforced by the framework:

- the token's integrity, kind, form, instance, field and 24-hour life;
- every check on `Begin`'s answer;
- the count and alphabet of tags;
- the range and cap of `Sign`'s parts;
- the transport checks of the hooks (header, JSON, 1 MiB, the form's
  checks and the page's middleware);
- the form's function never runs with a bad token.

Left to the application:

- the owner, and attaching a reference once;
- any order or repetition of hooks: complete twice mints two stored tokens;
  sign or abort after complete reach the hooks;
- the real size, type and name;
- rate and authentication;
- unfinished and never-submitted uploads;
- escaping tags in the store's XML: tags are printable ASCII and may hold
  `"`, `<`, `>`, `&`.

## Testing

`uitest.Direct(field, filename, content)` uploads through the hooks and real
PUTs to URLs the test serves (`httptest.Server`), then submits;
`uitest.Stored(field, ref, name, typ, size)` sends a sealed token to test the
form's function alone; `uitest.StoredExpired` (same arguments) sends an
expired one and `uitest.StoredAsText(field, text)` the text a browser
without JavaScript sends, for the field errors `expired: choose the file
again` and `needs JavaScript to upload` (`docs/testingfeatures.md`).

## Not there

Presigned POST with form fields, GCS resumable sessions and tus; a
`Content-MD5` per part; `StoredFile` beside `*multipart.FileHeader` in one
form; translated messages of the runtime's field errors.
