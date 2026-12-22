# Forms

A form takes typed input through an ordinary HTML `<form>`: it works with no
JavaScript, and the browser runtime submits it in place when it is there.
Errors come back next to the fields.

## Declaring

```go
// examples/forms/signup.go
type SignUp struct {
	Name    string
	Age     int
	Terms   bool
	Address struct{ City string }
}

var signUp = ui.NewForm("forms.signUp", func(cx *ui.Cx, in SignUp) error {
	if in.Age < 13 {
		return ui.Invalid("Age", "must be from 13 to 150")
	}
	if taken(in.Name) {
		return ui.Invalid("", "This name is taken: try another.")
	}
	cx.Redirect("/?welcome=" + url.QueryEscape(in.Name))
	return nil
})
```

- `ui.NewForm(name, fn)` declares a form at package level. Names follow the
  procedure name rule and are unique among forms; a bad name, a nil `fn`, a
  name used twice, or an input type outside the field rule panics at start,
  naming the form.
- `fn` returns `nil` for success, or errors made by `ui.Invalid(field,
  message)`, alone or joined with `errors.Join`; `field` `""` is the form's own
  error, and the first message of a field wins. `ui.Again(in)` shows the form
  again with the input `in` ("Rows"). Any other error, an `Invalid` naming no
  field, or a panic is a 500, logged with the form's name, with no detail in
  the answer.
- `cx` is the procedure's `*ui.Cx`: `cx.Redirect(to)` names where to go after
  success (the destination rule of `docs/server.md`), `cx.Fail(status)`
  answers with a status, `cx.Request()` is the submission, and `cx` is a
  `context.Context` for cookies and the session (`docs/sessions.md`).
  `cx.Redirect("")` is refused (a logged 500), as for a procedure.
- `cx.Emit` reaches a submission in place: its events are dispatched on the
  window once the destination is shown in place, and dropped when it loads
  as a document, fails to load or another navigation takes over, as for a
  procedure's redirect. A document submission drops them:
  it loads a page, which nothing dispatches them on. `cx.Refresh` changes
  nothing for a success that redirects, since the destination renders anew;
  after `cx.Stay` the stay answer refreshes the shards it names (Staying on the
  page, below).
- The function runs for anyone who can load the page: it validates its input
  and checks that the visitor may do what it asks, as a procedure does.
- A form is guarded by the middleware of the package whose code created it,
  as a procedure is (`docs/middleware.md`): it is submitted only to a page whose
  request ran that middleware, so `POST /about?_form=admin.purge` for a form
  of `/admin` is 404 and its function never runs, and it renders only there:
  `Attrs` of a guarded form on a page outside its middleware fails the render
  (a 500, logged, naming the form). A form of a package without middleware
  goes on any page.

## Fields

A field's name in the form is its Go field name, `Address.City` for a
nested one. The field types, the decoding of values and what a submission
may hold are in `docs/formfields.md`, "Names and types".

## The template

```templ
// examples/forms/app.templ
templ Page() {
	{{ v := signUp.Values(SignUp{}) }}
	<form { signUp.Attrs()... }>
		<p role="alert">{ signUp.Error("") }</p>
		<input { signUp.Field("Name")... }/>
		<span { signUp.ErrorFor("Name")... }>{ signUp.Error("Name") }</span>
		<input name="Address.City" value={ v.Address.City }/>
		<input type="password" { signUp.Field("Password")... }/>
		<input type="checkbox" { signUp.Field("Terms")... }/>
		<button disabled?={ signUp.Pending() }>Sign up</button>
		<span>{ failedText(signUp.Failed()) }</span>
	</form>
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

- `{ f.Attrs()... }` writes `method="post"`, the action and the marker, and
  `enctype="multipart/form-data"` for a form with a file field; it stands
  directly on a `<form>`, without `method`, `action` or `enctype` of its own,
  once per element. `templstack generate` refuses anything else.
- `{ f.Field(path)... }` on an `<input>`, `<select>` or `<textarea>` writes
  its `name`, the value a failed submission gives back, and, while the field
  has an error, `aria-invalid="true"` and `aria-describedby` naming the
  element of `{ f.ErrorFor(path)... }`, which follow the errors in place;
  `f.Field(path, ui.DescribedBy("hintID"))` names a hint shown always
  before it. A `<select multiple>` over a slice field comes back with the
  options whose value (or text, without one) was sent selected, none when
  none was, on the server and in the browser alike; the `selected` its
  options write holds until the page shows an outcome of the form, and on a
  disabled option or select, which sends nothing; over a sensitive field it
  marks nothing and keeps yours. Values compare as texts:
  after `ui.Again` a number shows in its shortest form, so over `[]float64`
  an option `value="1.0"` does not match `1`.
  The explicit style, `name="Address.City" value={ v.Address.City }`, works
  as well. See `docs/formfields.md`, "Writing a control".
- `f.Error(field)` is the message of the field for the submission the page
  shows, `""` otherwise; in the browser it follows each submission in place.
  A constant field must be `""` or a field path of the input type: `Signup has
  no field "Emial"` at generation. A row's field is named with its index,
  `Items.0.Price`, or with `f.Name` ("Rows").
- `f.Values(initial)` is the input of a failed submission of `f` that the page
  shows, else `initial`: an edit form passes the stored record. A view the
  browser renders runs it too (`docs/pageviews.md`), with the input's file
  and stored file fields left out, since they never reach the browser: it
  may read every other field, and a read of one of those stops at
  generation (`reads Doc of f.Values(...), a stored file field, which does
  not reach the browser: show it from a resource`).
- `ui.Sensitive(paths...)`, an option of `ui.NewForm`, names fields never
  given back, a password: `f.Values` gives them zeroed after a failure, an
  `ui.Again` input's too, `Field` writes no value for them, and their
  controls show what their author wrote, never what was sent, on the
  server's 422 page and in place alike: the runtime gives that back to
  those that still hold what was sent (`docs/formfields.md`) after a 422 in
  place and after `cx.Stay(ui.KeepValues)`, then sends `input` and
  `change`, as an edit would; a control bound to a signal (`Bind`, lazy or
  debounced too) is emptied instead, and its signal follows. An answer in place never carries values. A path
  that is no field (a row's field included), a file field, a path given
  twice, or none panics at start, naming the form. A field written as
  `<input type="password">` with `f.Field` is sensitive without it
  (`docs/formfields.md`); name a password written in the explicit style
  there; a template that writes `value={ v.Password }` then writes `""`.
- `f.Pending()` and `f.Failed()` work as for procedures: a submission in
  place under way; why the last one failed (`status 500`, `network`, `too
  large`, `malformed response`, `redirect refused`), a code for the template
  to map, as `failedText` above does, not a sentence for the visitor. The
  field errors the framework writes, and the 413 of a submission over the
  form's limits (`ui.FormTooLarge`), are worded by `ui.ProblemText`
  (`docs/formfields.md`, "The application's words").
- `f.Reset()`, a statement of an event handler only, clears the page's
  errors of the form and its `Failed()`: the button that opens a dialog
  calls it, so the dialog does not show the errors of its last use. The
  values of the controls stay, and a submission under way goes on: its
  answer sets the state as usual. Anywhere else `templstack generate` refuses
  it: `Reset belongs in a handler`. On the server it does nothing.
- `templstack generate` rewrites `Attrs`, `Error`, `Values` and `Field` in a
  template to `ref.FormRef(ctx, f)`, `ref.FormError(ctx, f, field)`,
  `ref.FormValues(ctx, f, initial)` and `ref.FormField(ctx, f, path, kind,
  own)`, which need the render's context. Go code outside a template calls
  those itself; the methods themselves panic.
- One component can render every field: pass it the form, the field's name
  and the value or a signal as parameters (plain options may share one
  struct, as in `examples/field_component`), and let it read
  `f.Error(name)`. See "Shared field components" in
  `docs/bindings.md` and `examples/field_component`. An error passed to a
  component as text, `@Field("Name", f.Error("Name"))`, is rendered once on
  the server and never shows a later error of a form submitted in place: pass
  the form to a generic `templ Field[T any](f ui.Form[T], name string)`.
  `templstack generate` warns for `Error`, `Pending` and `Failed` read in an
  argument of a component call, but not in one of `@Text` or `@Effect`, which
  follow the form: `@Effect(f.Pending(), func(v bool) { ... })`.

## What a refused form writes back

After a 422 in place or on a page of its own, the page shows the submission
again (`f.Values`, `Field`, and member `o` of the table while the browser
renders views). The same rule serves the no-JavaScript path, which has no
other.

- Written back: every field the visitor sent that is none of the next list,
  as the text sent (`Field`, member `o`) and as the input (`f.Values`). That
  includes a hidden field and a challenge token not marked `ui.Sensitive`.
- Never written back: a field named in `ui.Sensitive`; a field written as
  `<input type="password">` with `Field` (also sensitive; a row's field in
  every row, whatever control writes it elsewhere); a file field; a
  stored file field. `f.Values` gives them zeroed (`""`, `0`, `nil`, an
  empty slice), in every row of a rows field, and member `o` and `Field`
  leave them out.
- After `ui.Again` the input is the function's, not what was sent, with the
  same fields zeroed.

A challenge token or a one-time code is a field to mark with `ui.Sensitive`
(`docs/formfields.md`).

## Where a form posts

The action is the page's own path and query with `_form=NAME` set (an
existing `_form` replaced): `/search?q=go` posts to
`/search?q=go&_form=hello.search`. Page URLs of a route tree answer `POST`
when `_form` names a form; without `_form` they answer 405. A form in a
layout posts to the page it is on, so on the error page of a path that names
no page it answers 404; a layout's form that must work there, a dialog shown
on every page say, is declared with `ui.Action` (below), and a control that
needs no form, a sign-out say, may be a procedure (`docs/server.md`), which
posts to its own endpoint. A page
address longer than 4096 bytes, `_form` left out, is answered 414 before the
form's function runs. In a shard rendered again the action is
`?_form=NAME`, in its own answer and in a procedure's or form's answer it
rides in alike: a shard's render is the same bytes whichever answer carries
it, so a ridden render's digest gets the shard's own 204. The runtime posts
to the document's URL. A form declared with `ui.Action` is the exception to
all of this: its action is the same on every render.

A redirect rule of `ui.Rules` over a page with a form answers a submission
to the old path with its own status, `_form` kept in the query: with 307 or
308 the browser posts the same body to the destination, where the form is
served; with 301, 302 or 303 it asks for the destination with GET, which
shows the page.

The checks, in order: the cross-site check (403), the
build of a submission in place (412), a malformed `_key` (400), a body neither
URL-encoded nor multipart (415), all for any name; 404 for an unknown form,
or for one whose directory's middleware the page's does not include, or for
one declared with `ui.Action` at another path than its action's, as for an
unknown one;
they run before the page's middleware, also at a path that names no page, so
they tell no page; then the middleware (405 without `_form`); then the page
function (the 404 page for a path that names no page), the form's own body type (415:
multipart for a form with a file field, URL-encoded for another), the body
(413, 400), decoding, the function. A directory's middleware runs before the
form's own checks, so it may see a body the form will refuse; it is bounded
at `FormBodyBytes`; a middleware that parses the body handles its error as
for any request. From the checks on, the body is bounded by the form's limit
(1 MiB, or the upload limit of a form with a file field for a multipart
body; 1 MiB for a body of a type the form does not take), also for a
middleware that reads it (`r.FormValue`, `r.ParseMultipartForm`); a
multipart body a middleware parsed is decoded from its parse, and the files
that parse stored are removed with the answer
(`TestFormWrongBodyTypeAfterTheChain`).

### One address on every page: `ui.Action`

```go
var save = ui.NewForm("persist.save", saveFn, ui.Action("/"))
```

A form declared with `ui.Action(path)` posts to `path` from every page: its
action is `path` with `_form=NAME` (and `_key=KEY` for an instance,
`f.At`) appended, on the server's page, in a shard rendered again, on an
error page and in a page's view in the browser alike, and the runtime posts
there in place, its direct upload hooks too. It is for a form of the root
layout, such as a dialog, shown on every page, the not-found page included,
whose function calls `cx.Stay()`: in place the visitor stays where they are,
a 422's errors show in the form on screen, and the flash, the events, the
shards of `ui.Refreshes`, the time limit and `f.Pending()` are as for any
form.

- One address: a submission or an upload hook of the form is served at
  `path`'s path alone, compared as the escaped path the request holds (a
  route tree redirects any other spelling first, and `ui.Action` takes the
  canonical spelling only). At any other path, the missing path of the
  not-found page included, it gets the 404 of a form name nothing declares,
  before the form's function and its middleware's check. The query of
  `path` is kept and not compared.
- The page at `path` serves the form: it is behind the form's middleware,
  as any page that shows the form. In development, a submission that
  reaches an action that names no page is logged, once per form.
- Without `cx.Stay` or `cx.Redirect` the visitor goes to `path` without
  `_form` and `_key`; without JavaScript a submission always does (303), and
  one that fails renders the page at `path` with status 422.
  `ui.Action("/?save")` posts to `/?save&_form=NAME` and returns to `/?save`.
- `path` is a local path in its canonical spelling, of printable ASCII
  without a space, a backslash, a fragment, `{` or `}`, no `.` or `..`
  segment, at most 4096 bytes, not below `/_templstack/`, whose query sets
  none of `_form`, `_key` and `_upload`. Another one, or `ui.Action` given
  twice, panics, naming the form. Its path is the page's address exactly as
  the tree spells it, with its final slash in a tree whose addresses end in
  one: another spelling answers 404 (the tree redirects the post to its
  spelling, which a submission in place does not follow: it fails with
  `network`), and development mode logs it, once per form, naming the
  address to write.
- A shard of `ui.Refreshes` behind middleware that did not run for the
  action's page, a shard of a subdirectory for a root layout's form posted
  to `/` say, is not rendered in the stay answer: its new content comes in
  a second request, and the server logs it once.

## Answers

| Request | Success | Failure | Otherwise |
| --- | --- | --- | --- |
| document (no JavaScript) | 303 to `cx.Redirect`'s destination, else to the page without `_form` | 422, the page rendered again with the errors and the input | plain 400, 403, 404, 405, 413, 414, 415, the status of `cx.Fail`, 500 |
| runtime (`X-Templstack-Request: 1`) | 204 with `X-Templstack-Redirect`, or with `X-Templstack-Stay` after `cx.Stay` | 422, `{"errors":{"Email":"is taken","":"..."}}` | the same statuses |

Without `cx.Redirect`, the destination is the page's own URL without `_form`,
its query kept as written but for what the destination rule refuses (a
backslash, a space, a non-ASCII byte, `#`), percent-encoded, as the redirect
rules escape a query: `/search?q=a\b` goes back to `/search?q=a%5Cb`. It is
worked out before the function runs; a page URL longer than 4096 bytes without
`_form` is answered 414, not logged, and the function does not run.

Every answer is `Cache-Control: no-store`. A redirect the page renders for the
422 (`ui.Redirect`) is the answer instead. The page rendered for a failure of
a document submission is the answer to a POST: a reload there makes the
browser ask to send the form again, and then posts it again, so the function
runs again. A function must be safe to repeat when it failed: a counter of
failed sign-ins counts the repeat, and a cookie it set before returning
`ui.Invalid` is set again. After success the browser is on another URL,
reached by a GET: a reload never posts again. A page's middleware covers its submissions,
and its redirect reaches the runtime as the 204 answer, with its cookies.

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

## Staying on the page

`cx.Stay()` makes a success keep the visitor where they are: a dialog that
stays open, a list that takes several entries in a row.

```go
var addItem = ui.NewForm("items.add", func(cx *ui.Cx, in Item) error {
	store(in)
	cx.Refresh(itemList) // the list under the form
	cx.Emit("app:added", in.Name)
	ui.Flash(cx, "success", "Added "+in.Name)
	cx.Stay()
	return nil
})
```

- With the runtime the answer is 204 with `X-Templstack-Stay: 1`, no
  destination; without JavaScript it is the 303 to the page itself, as
  without `cx.Stay`, and the page renders afresh.
- `cx.Stay(ui.KeepValues)` keeps what the visitor typed (`X-Templstack-Stay:
  keep`): a dialog that stays open and shows what was just saved; sensitive
  fields show what their author wrote (a checkbox written with `Field` its
  `checked` too), a bound one is emptied (`docs/formfields.md`). Without it
  the controls return to the values the page loaded with. A document submission ignores the option.
- The last of `cx.Stay` and `cx.Redirect` decides, a later `cx.Stay` an
  earlier one's option too: a function may set a default early and change
  it on a branch. An error returned is a failure as without `cx.Stay`.
- `cx.Refresh` reaches the stay answer of the runtime only
  (`X-Templstack-Refresh`, as after a procedure call): a redirect's
  destination and the page a document submission loads render anew. With
  `ui.Refreshes(itemList)` the submission carries the list's request (the
  pair `_shards`, `_resources` for a resource's sets) and the stay answer
  its new content, 200 with `{"shards": [...]}` (`"resources"` for the
  sets): one round trip ([singleflight.md](singleflight.md)).
- The events of `cx.Emit` and the flash (`ui.Flash`, `docs/sessions.md`)
  come with the stay answer. Set the flash after the last point where the
  function can fail: one set before `cx.Fail` reaches the next page.
- `cx.Stay` in a procedure or a stream panics (a logged 500), as does an
  option other than `ui.KeepValues`.

The runtime's reaction to the stay answer, in order:

1. the form's errors and `Failed()` are cleared;
2. the controls are reset (the browser's `form.reset()`), unless `keep`;
3. the resources `cx.Refresh` named take the results the answer carries
   (`ui.Refreshes`), the sets that did not ride are asked for again; the
   shards are asked for again, or take the content the answer carries:
   their `Pending()` stays or becomes true, their new content is shown
   later;
4. `Pending()` of the form ends;
5. `templstack:flash` is dispatched when the answer carries a flash;
6. the events of `cx.Emit` are dispatched on the window.

So a handler of the event sees the form cleared and reset and no longer
pending (it may submit again or close the dialog), and the shards it shows
pending; a handler that needs their new content reacts to the shard's own
state. Focus stays where it is; the URL and the history do not change.
A control bound to a signal (`Bind`) follows the reset: the browser sends
no `input` event, so its signal takes the control's reset value a task
later, as after a reset button or a script's `form.reset()`. A handler of
the stay's events, which run before that, still reads the typed value; a
radio group with no button checked by default keeps its signal. A 204 with a stay marker other than `1` or `keep`, or beside
any `X-Templstack-Redirect`, is `malformed response`.

## Rows

For rows that each submit alone, see "One form, many instances".

A slice of structs holds rows: the items of an order, each with a
description, a quantity and a price, posted as one form. It works without
JavaScript, and each field of a row takes its own error.

```go
// examples/form_rows/order.go
type Item struct {
	Key         int // hidden: keys the row, and makes it send a pair
	Description string
	Quantity    int
	Price       float64
}

type Order struct {
	Customer string
	Items    []Item
	Add      bool // the button "Add a row"
	Remove   int  // the button "Remove" of a row sends its Key; 0 is none
}
```

- A row's field is named with the row's index between the names:
  `Items.0.Description`, `Order.Items.12.Price` for rows in a nested struct.
  An index runs from 0 to 999, in decimal, without leading zeros; any other
  name of a row field is a 400 before the function runs: `Items.01.Price`,
  `Items.1000.Price`, `Items.Price`, `Items` alone, an index after a field
  that holds no rows (`Customer.0.Name`).
- Write the names with `f.Name(rows, i, field)`: `order.Name("Items", i,
  "Price")` is `Items.2.Price` for `i` 2, in the page the server renders and
  in reactive expressions and handlers, where it is the same text built in
  the browser. `templstack generate` checks constant parts: `Order: the row
  of "Items" has no field "Prize"`. On the server an index outside 0 to 999,
  or a path that is no row's field, panics, naming the form (a render
  failure: a logged 500).
- One level: a row holds `string`, `int`, `float64` and `bool` fields,
  named types of them, and `*bool`, `*int` and `*float64` fields
  (`docs/formfields.md`, "A choice that must be made"). A struct, a slice (rows in a row), a file field, or
  no field in a row, and a row whose longest name with the index 999 is over
  256 bytes, panics at start, naming the form and the field. A row field may
  stand in a nested struct, its row's struct counting as one of the 8
  levels.
- The indexes of a row field run from 0 without a gap, else the
  submission is a 400 before the function runs: `Items.0` and `Items.2`
  without `Items.1` is refused, and so is `Items.999` alone. The slice holds
  one row per index sent, in index order, so every row the function gets
  was named in the body. An absent row slice is empty, not nil: a page that
  shows one row at least adds it (`order.Values(Order{Items: []Item{{Key:
  1}}})`). A field of one row given twice is a 400; a value that does not
  parse (a number, a bool) is a field error under its full name,
  `Items.1.Quantity`.
- Every row must send at least one field: give each a hidden key field. An
  unchecked checkbox, a disabled control or an empty select sends nothing,
  so a row of only those, without a key, is a gap when another row follows
  it (a 400), and is dropped when it is the last. A page without
  JavaScript renders every name again from the input it shows, so a row
  removed in the middle leaves no gap. The rows are bounded by the names a
  body holds: at most 1000 pairs, so a key and three fields per row make
  about 249 rows, fewer with other fields.
- A page or shard answer writes the form's errors once, in its signal table,
  whatever the number of rows; each control's markers name the form.
- Errors name a row's field by its path: `ui.Invalid("Items.1.Quantity",
  "must be positive")`, `order.Error(order.Name("Items", i, "Quantity"))`.
  `Invalid` of the row field (`Items`), a row (`Items.1`) or a row's field
  without its index (`Items.Quantity`) is a logged 500. The check is by type
  only: an error for a row that was not sent shows nowhere, so name rows
  that exist. The runtime's 422 carries the key as it is, focus moves to the
  control of that name, and an edit of it clears that error, as for any
  field.
- Rows are not files: rows of text beside a file field at the top level are
  a multipart form like any other.
- `ui.FormRows` is the row limit, 1000: `Name` panics for the index 1000,
  which fails the render (a logged 500). The rows argument of a shard and
  its state come from the visitor, up to 100000 elements each, so bound them
  before every use, rendering and totals alike: `examples/form_rows` refuses
  more than its 50 rows, in the keys or in the amounts, and an amount's
  text over 64 bytes, with `ui.Fail(http.StatusBadRequest)` before anything
  else. Each signal's value is written once per answer, in its signal
  table, so the answer grows with the rows: its shard answers 50 rows in
  136 KB, and 1000 rows (`ui.FormRows`) in 2.7 MB and some 0.15 s.

### Adding and removing rows: `ui.Again`

`ui.Again(in)` returned by the function shows the form again with the input
`in`: a failure, 422, the page rendered with `f.Values` giving `in` (its file
fields cleared) and the errors of the `ui.Invalid` joined to it, none when
alone. The buttons "Add a row" and "Remove" post the form, and the function
changes the rows:

```go
// examples/form_rows/order.go
var order = ui.NewForm("formrows.order", func(cx *ui.Cx, in Order) error {
	switch {
	case in.Add:
		if len(in.Items) >= maxRows {
			return errors.Join(ui.Again(in), ui.Invalid("", "An order holds at most 50 rows."))
		}
		in.Items = append(in.Items, Item{Key: nextKey(in.Items)})
		return ui.Again(in)
	case in.Remove > 0:
		in.Items = slices.DeleteFunc(in.Items, func(it Item) bool { return it.Key == in.Remove })
		return ui.Again(in)
	}
	// check and save, as any form
})
```

```templ
// examples/form_rows/app.templ
{{ v := order.Values(fresh()) }}
{{ ids := rowIDs(keys.Get()) }} // "item-" and the key, unique
for i, key := range keys.Get() {
	{{ id := ids[i] }}
	{{ item := itemAt(v.Items, i, key) }} // the row shown again, or an empty one
	<tr data-templstack-key={ Format(key) }>
		<td>
			<input type="hidden" name={ order.Name("Items", i, "Key") } value={ Format(key) }/>
			@Field(order, id+"-description", order.Name("Items", i, "Description"), "Description", item.Description)
		</td>
		...
		<td><button type="submit" name="Remove" value={ Format(key) } formnovalidate>Remove</button></td>
	</tr>
}
```

- The server writes every name again, so the indexes run from 0 to N-1
  whatever was removed. Remove by key, not by index: the index of a row
  changes when another one goes.
- Give the buttons `formnovalidate`: a `required` field left empty in a new
  row would stop the browser from posting them. Cap "Add" in the function.
- Of several `Again` the first wins; one of another type than the form's
  input is a logged 500. `cx.Redirect` wins over it, as over any error.
  `cx.Stay()` and `cx.Stay(ui.KeepValues)` do not change it: the answer is
  the failure.
- It is a 422, the status of every render that shows an outcome: monitoring
  counts it as a client error. A reload asks to post again; `Again` saves
  nothing, so the repeat is harmless.
- A number that does not parse stops the function, so "Add" and "Remove"
  come back with that field's error and change nothing. Use `<input
  type="number">` for numbers in rows: a browser sends it empty when its
  text is no number, which decodes to 0, so only a crafted body or a text
  input meets the case.
- Enter in a text field submits through the form's default button, the
  first submit button in tree order. Put one without a name first, moved
  off-screen (not `display:none` or `hidden`, which engines may skip), out
  of the Tab order and away from screen readers, so Enter saves and never
  adds a row; "Save" has no name either:

  ```html
  <button type="submit" class="visually-hidden" tabindex="-1" aria-hidden="true"></button>
  ```

  This relies on implicit submission as Chrome, Firefox and Safari implement
  it; `examples/form_rows` checks it in Chrome.

## One form, many instances

Use "Rows" when one submit saves every row together, such as the items of
an order. Use an instance per row when each row submits alone, such as a
"Rename" button per row: `f.At(key)` is `f` for that row, with its own
errors, values, pending state and failure, so one row is busy or shows its
error while another submits.

```templ
// examples/forms/app.templ
for _, row := range shelved() {
	{{ rf := renameRow.At(row.ID) }}
	{{ v := rf.Values(Rename{Title: row.Title}) }}
	<form { rf.Attrs()... }>
		<input name="Title" value={ v.Title }/>
		<button disabled?={ rf.Pending() }>Rename</button>
		<span>{ rf.Error("Title") }</span>
	</form>
}
```

- Bind the instance to a variable, `{{ rf := f.At(k) }}`, and use `rf` as
  any form: `Attrs`, `Error`, `Values`, `Pending`, `Failed`, `Reset`, the
  progress reads, a component's argument, a shard. `f` itself is the
  instance without a key, as before. `f.At(k)` inside a reactive
  expression is refused at generation.
- A key is 1 to 128 bytes of UTF-8 without control characters, such as a
  row's id; `At` panics, naming the form, for a key outside that rule and
  on an instance that already has a key.
- A key that comes from the visitor (a path parameter, a shard argument) is
  checked before `At`: look the row up and use the key of the row found;
  `At` panics on a key outside the rule.
- The submission carries the key, `?_form=NAME&_key=KEY`, with JavaScript
  and without; a `_key` that breaks the rule is a 400. Without JavaScript
  the page rendered again shows the errors and values on that instance
  only.
- The key comes back from the visitor: the server uses it only to pick the
  instance that shows the outcome. The form's function reads it with
  `cx.FormKey()` and checks it as any input: that the row exists and that
  the visitor may change it.

## After a deploy

A page loaded before a deploy may submit to the new server. With the
runtime, the submission carries the page's build: another build is answered
412 before anything is read or run, and the runtime reloads the page once,
so the visitor fills the form in again on the new page (a leave guard asks
first; if the visitor stays, `Failed()` reads `stale page`). Without
JavaScript the browser posts the old page's form as it is, and the new
server decodes it against its current input type: when the fields still
match, it is served; a field the type no longer has is a plain 400, and a
field the type gained is absent, its zero value.

## In the browser

What the runtime does with a submit (pending, progress, `Failed()`, 422
answers in place, the leave guard) and how a page's view or a block writes
a form: `docs/formsbrowser.md`.

## Without JavaScript

Nothing above needs the runtime: the browser posts the form, follows the 303,
and a failure is the page again with status 422. Without JavaScript two
quick submissions can both arrive: a function that must not run twice keeps
its own key (an order number in a hidden field).

A page that should never load the runtime, such as a sign-in page a gate
lets through, is marked `//templstack:page csr=false`: `f.Attrs`, `f.Field`,
`f.Error` and `f.Values` work there as above (`docs/middlewarecode.md`, "A
page a gate lets through").

## Not there

Rows inside rows, structs, slices or files in a row, a `form:"name"` struct
tag, an error on a whole row or on the row slice (a form-level error or one
on a row's field covers them), a list rendered in the browser by the
framework (rows in place are a shard); a one-time token against a second
submission without JavaScript. For uploads: streaming a file to the function while it arrives,
resumable or chunked uploads through the application, drag and drop, image previews, a rule per file of the framework's, progress for a form
without a file field. Flash messages are
`ui.Flash` (`docs/sessions.md`). A `<form method="get">` is a page request, not
one of these.
