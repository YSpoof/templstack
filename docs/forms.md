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
		<span>{ signUp.Failed() }</span>
	</form>
}
```

- `{ f.Attrs()... }` writes `method="post"`, the action and the marker, and
  `enctype="multipart/form-data"` for a form with a file field; it stands
  directly on a `<form>`, without `method`, `action` or `enctype` of its own,
  once per element. `templstack generate` refuses anything else.
- `{ f.Field(path)... }` on an `<input>`, `<select>` or `<textarea>` writes
  its `name`, the value a failed submission gives back, and, while the field
  has an error, `aria-invalid="true"` and `aria-describedby` naming the
  element of `{ f.ErrorFor(path)... }`, which follow the errors in place.
  The explicit style, `name="Address.City" value={ v.Address.City }`, works
  as well. See `docs/formfields.md`, "Writing a control".
- `f.Error(field)` is the message of the field for the submission the page
  shows, `""` otherwise; in the browser it follows each submission in place.
  A constant field must be `""` or a field path of the input type: `Signup has
  no field "Emial"` at generation. A row's field is named with its index,
  `Items.0.Price`, or with `f.Name` ("Rows").
- `f.Values(initial)` is the input of a failed submission of `f` that the page
  shows, else `initial`: an edit form passes the stored record. It runs on
  the server only.
- `ui.Sensitive(paths...)`, an option of `ui.NewForm`, names fields never
  given back, a password: `f.Values` gives them zeroed after a failure, an
  `ui.Again` input's too, `Field` writes no value for them, and the runtime
  empties their controls that still hold what was sent
  (`docs/formfields.md`) after a 422 in place and after
  `cx.Stay(ui.KeepValues)`, then sends `input` and `change`, as an edit
  would, so a signal bound to them (`Bind`, lazy or debounced) is emptied
  too. An answer in place never carries values. A path
  that is no field (a row's field included), a file field, a path given
  twice, or none panics at start, naming the form. Name every password
  there; a template that writes `value={ v.Password }` then writes `""`.
- `f.Pending()` and `f.Failed()` work as for procedures: a submission in
  place under way; why the last one failed (`status 500`, `network`, `too
  large`, `malformed response`, `redirect refused`).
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
  and the value or a signal, as parameters or in one options struct, and let
  it read `f.Error(name)`. See "Shared field components" in
  `docs/templates.md` and `examples/field_component`. An error passed to a
  component as text, `@Field("Name", f.Error("Name"))`, is rendered once on
  the server and never shows a later error of a form submitted in place: pass
  the form to a generic `templ Field[T any](f ui.Form[T], name string)`.
  `templstack generate` warns for `Error`, `Pending` and `Failed` read in an
  argument of a component call, but not in one of `@Text` or `@Effect`, which
  follow the form: `@Effect(f.Pending(), func(v bool) { ... })`.

## Where a form posts

The action is the page's own path and query with `_form=NAME` set (an
existing `_form` replaced): `/search?q=go` posts to
`/search?q=go&_form=hello.search`. Page URLs of a route tree answer `POST`
when `_form` names a form; without `_form` they answer 405. A form in a
layout posts to the page it is on, so on the error page of a path that names
no page it answers 404; the action cannot be set (`{ f.Attrs()... }` stands
without one), so a layout's control that must work there, a sign-out say, is
a procedure (`docs/server.md`), which posts to its own endpoint. A page
address longer than 4096 bytes, `_form` left out, is answered 414 before the
form's function runs. In a shard rendered again the action is
`?_form=NAME`; the runtime posts to the document's URL.

A redirect rule of `ui.Rules` over a page with a form answers a submission
to the old path with its own status, `_form` kept in the query: with 307 or
308 the browser posts the same body to the destination, where the form is
served; with 301, 302 or 303 it asks for the destination with GET, which
shows the page.

The checks, in order: 405 without `_form`, the cross-site check (403), 404
for an unknown form, the content type (415); they run before the page's
middleware; then the middleware; then the page function (404 for a path that
names no page), the body (413, 400), decoding, the function. From the
checks on, the body is bounded by the form's limit (1 MiB, or the upload
limit of a form with a file field), also for a middleware that reads it
(`r.FormValue`, `r.ParseMultipartForm`); a multipart body a middleware
parsed is decoded from its parse, and the files that parse stored are
removed with the answer.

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
  `multipart/form-data` for it (415 otherwise). Which encoding a form takes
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
  the form's limit (413). Of it, `mime/multipart` keeps 1 MiB of file content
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
  fields are emptied. Without it the controls return to the values the page
  loaded with. A document submission ignores the option.
- The last of `cx.Stay` and `cx.Redirect` decides, a later `cx.Stay` an
  earlier one's option too: a function may set a default early and change
  it on a branch. An error returned is a failure as without `cx.Stay`.
- `cx.Refresh` reaches the stay answer of the runtime only
  (`X-Templstack-Refresh`, as after a procedure call): a redirect's
  destination and the page a document submission loads render anew. With
  `ui.Refreshes(itemList)` the submission carries the list's request (the
  pair `_shards`) and the stay answer its new content, 200 with
  `{"shards": [...]}`: one round trip ([singleflight.md](singleflight.md)).
- The events of `cx.Emit` and the flash (`ui.Flash`, `docs/sessions.md`)
  come with the stay answer. Set the flash after the last point where the
  function can fail: one set before `cx.Fail` reaches the next page.
- `cx.Stay` in a procedure or a stream panics (a logged 500), as does an
  option other than `ui.KeepValues`.

The runtime's reaction to the stay answer, in order:

1. the form's errors and `Failed()` are cleared;
2. the controls are reset (the browser's `form.reset()`), unless `keep`;
3. the shards `cx.Refresh` named are asked for again, or take the content
   the answer carries (`ui.Refreshes`): their `Pending()` stays or becomes
   true, their new content is shown later;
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
- One level: a row holds `string`, `int`, `float64` and `bool` fields and
  named types of them. A struct, a slice (rows in a row), a file field, or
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
  1}}})`). A field of one row given twice is a 400; a number that does not
  parse is a field error under its full name, `Items.1.Quantity`.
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

With the runtime, a submit of a form with the marker is taken after the
element's own submit handlers: the runtime sends the fields of
`FormData(form, submitter)`, encoded as the browser encodes a form it sends
itself (line breaks as CRLF, a file input as its file's name), with `fetch`
to the document's URL with `_form` set, without following an HTTP redirect, and forgets the pages it fetched
ahead (as for a procedure call). It leaves the submit to the browser when its
default was prevented, when the submitter has `formaction`, `formmethod`,
`formenctype` or `formtarget`, when the form's method is not post, or when
the form has a `target` other than `_self`. A submit while one of the same
form is under way is ignored. Over the limits nothing is sent and `Failed()`
says `too large`.

- 204: the errors are cleared and the destination shown in place, a new
  history entry (the page itself replaces its entry); `Pending()` stays true
  until it shows, or, when the destination loads as a document, until the
  page is hidden (`pagehide`, so a page restored from the back-forward cache
  is usable) or 30 seconds passed without it, so a second click is ignored.
- A leave guard (`docs/navigation.md`) never asks for a submission: the
  redirect of a success is a redirect, and a 422 leaves the page as it is.
- 204 with `X-Templstack-Stay`: see "Staying on the page".
- 422: the form's errors are replaced; the fields keep what was typed, but
  for the sensitive ones (`ui.Sensitive`), which are emptied when they
  still hold what was submitted; focus
  moves to the first control of the form, in document order, whose name has
  an error, when focus was in the form or on nothing; then, when the
  function set a flash, `templstack:flash`.
- Anything else: `Failed()`, the errors shown stay.

`f.Cancel()`, a statement of an event handler only, stops the submission
under way, of any form: `Pending()` becomes false, `Failed()` stays empty
(the visitor asked for it) and the errors shown stay. Once the answer was
read, the redirect's destination loading included, it does nothing; leaving
the page stops the submission too. Cancelling does not undo: a body that
reached the server whole may have run the function. Anywhere else
`templstack generate` refuses it: `Cancel belongs in a handler`. On the
server it does nothing.

A multipart form is sent as `multipart/form-data` built from
`FormData(form, submitter)`, files included, with `XMLHttpRequest`:
`fetch` reports no upload progress in any browser. Everything else is as
for other forms (the build check, the answers, focus, events), and an
answer that an HTTP redirect led to is `network`. The form's state follows
the upload:

```templ
// examples/uploads/app.templ
<progress max="1" value={ upload.Progress() } hidden?={ !upload.Pending() }></progress>
<span class="bytes" hidden?={ !upload.Pending() }>{ Format(upload.Sent() / 1024) } of { Format(upload.Total() / 1024) } KiB</span>
<button class="cancel" type="button" disabled?={ !upload.Pending() } { on.Click(func() { upload.Cancel() })... }>Cancel</button>
```

- `f.Sent()` and `f.Total()` are the bytes of the request body sent so far
  and in all (the files, the text values and a few hundred bytes of
  framing); `f.Progress()` their ratio from 0 to 1, 0 while the total is
  unknown. They start at 0, keep their last values until `Pending()` is
  false (a bar stays full while the destination loads), then are 0. They are
  0 for a form without a file field and on the server.
- The page knows the form's limit: when its estimate of the body (the files,
  the text values, and about 200 bytes of framing per entry with its name
  and file name) is above it, or the text, the parts or a name are over the
  limits of the server, nothing is sent and `Failed()` says `too large`. The
  server stays the authority: a body the estimate puts just under the limit
  can still get its 413.

An error goes away when the visitor edits its field: an `input` or `change`
event from a control of the form whose `name` has an error removes that
error only; the other errors and the form's own (`""`) stay. A control
inside the form element that belongs to another form (`form="other"`)
clears nothing here. A control outside the form element that names it
(`form="id"`) keeps its error until the next answer: its events bubble
through its own ancestors, never through the form element.

Keys of rows are keys as any other: `Items.1.Quantity` is replaced, focused
and cleared on edit by the control's name. To add and remove rows in place,
separate the rows' structure from their values. Render the rows in a shard
whose argument is only the structure, a signal of the rows' keys in order
(`keys := State(ctx, keysOf(v.Items))`, each row `<tr
data-templstack-key={ Format(key) }>`), and give the same buttons a click
handler with `on.Prevent`, so that without the runtime they still post:

```templ
// examples/form_rows/app.templ
templ Rows(keys Signal[[]int]) {
	{{ v := order.Values(fresh()) }}
	{{ amounts := State(ctx, amountsOf(v.Items)) }} // the shard's own state
	...
	{{ amounts.Set(amountsFor(keys.Get(), amounts.Get())) }}
	<input type="number" step="0.01" name={ order.Name("Items", i, "Price") } { BindAt(amounts, key, "Price")... }/>
	<td class="line">{ money(lineCents(amountOf(amounts.Get(), key))) }</td>
	<button type="submit" name="Remove" value={ Format(key) } formnovalidate disabled?={ order.Pending() || orderRows.Pending() } { on.Click(func() {
		keys.Set(without(keys.Get(), key))
		order.Reset()
	}, on.Prevent)... }>Remove</button>
	...
	<output class="total">{ totalText(keys.Get(), amounts.Get()) }</output>
}
```

- A change of a signal argument renders the shard again, a request after
  each pause in typing (`docs/shardoptions.md`). Values that must follow typing (a
  row's total, the order's) therefore live outside the argument: in state
  made inside the shard, which the inputs are bound to by key
  (`BindAt(amounts, key, "Price")`, "A field of a row, by key" in
  `docs/templates.md`) and reactive text reads, with package functions the
  browser runs too (`docs/functions.md`). Typing then writes the row of that
  key in the state, sends no request and leaves nothing pending: Enter and
  Save work at once. A shard sees only its arguments and its own state, not
  the page's signals; keep what reads that state (the total) inside the
  shard. The bound input is written in the shard: a field component takes no
  binding.
- The state holds a row per key, or typing in a row is dropped (a write to a
  key no row has changes nothing). The page's "Add a row" reaches the keys
  only, so the shard completes the amounts to its keys each time it renders
  (`amountsFor`: the amount held, an empty one for a new key): the value the
  server renders for the shard's own state wins over the one the browser
  sent, unless the visitor typed meanwhile, and then the shard asks once
  more, which completes it again. A row's inputs exist only in new content,
  so they find their key. "Remove" needs no `drop`: the totals walk the keys,
  and the answer's completion leaves the amount out, so "Add a row" may give
  the next row that key again, which starts at nothing.
- The live total reads the text the inputs hold with `rx.ParseDecimal(price,
  2)`, the form decoding's grammar at two places (`12`, `.5`, `-0.25`, and the
  exponent form `1e3`, which counts); a text it refuses counts 0. The
  function computes the saved total with the same package functions, from
  the decoded order, and refuses a price with more decimals: one arithmetic
  on both sides.
- The shard's state goes with each of its requests, so a render after "Add"
  shows the totals as typed. The inputs keep their `name`s, which carry the
  values on submission; the binding is the live value only, and the signal
  wins for `value`: write none of your own. The page seeds the signal from the
  form's values (`State(ctx, amountsOf(v.Items))`, `v` being `order.Values`,
  the input of `ui.Again` without JavaScript), so a page shown again after a
  failed save shows what was submitted in each bound input. With the runtime a
  422 changes no field and no signal.
- Typing into the argument itself (a whole `[]Item` as the argument, each
  keystroke written into it) costs a request per pause and keeps `Pending()`
  true meanwhile, so the disabled buttons block Save and Enter after each
  key; `ui.Debounce` on the shard only spaces the requests.
- Remove by key, so a second click before the shard's answer removes the
  right row; "Add a row" appends a key one above the highest (`nextKey`).
- `order.Reset()` on a removal: the errors' keys name the old indexes. An
  addition appends at the end and moves nothing.
- Disable every submit button, the default one included, while the form or
  the rows' shard is pending: `disabled?={ order.Pending() ||
  orderRows.Pending() }`. The shard is pending only while the structure is
  rendered again (after "Add" or "Remove"), and the form while it is sent. A
  422 under way brings errors keyed by the indexes it was sent with, so no
  row may move meanwhile; and until the shard answers, a removed row is
  still in the form, so Save or Enter would post it. A disabled default
  button also stops Enter (implicit submission). A shard whose own buttons
  read its `Pending()` refers to itself: assign it in `init`
  (`docs/shards.md`).
- The morph keeps every kept row's element and what was typed, and the
  server writes the names again, so a removal renumbers the indexes. Give
  the row's controls ids made from the key (`item-3-description`), not from
  the index or the name: the morph matches an element without a
  `data-templstack-key` by its `id`, so an id that changes with the index
  makes the control new, and what was typed in it is lost. A crafted body
  may repeat a key: `rowIDs` in `examples/form_rows` adds the index to a key
  seen before, so no id repeats.
- A page that does not handle the buttons in place gives them
  `formmethod="post"`: the runtime then leaves the submit to the browser,
  which posts the document and gets the page with the row added. Without
  either, the runtime gets `{"errors":{}}`, clears the errors and shows no
  new row; the server logs a warning, once per form, naming it for an `Again` alone
  answered to the runtime, the first time for each form, so the mistake
  shows.
- `cx.Stay()` resets the controls, but the shard keeps its rows and its
  state: set them in a handler of an event the function emits, inside the
  shard, where the state is reachable (`on.Window(on.Event("formrows:saved",
  func() { amounts.Set([]Amount{}); keys.Set([]int{nextKey(keys.Get())})
  }))`). A new key gives a new, empty row.

The state of a form (errors, pending, failed, the upload's bytes) is the page's, per form name:
every expression that reads it updates from one answer, and the page starts
from the errors the server rendered. A shard's new content shows that state.
So a shard that renders the same form for another item shows the previous
item's errors and `Failed()` at once: call `f.Reset()` in the handler that
changes the item, or give each item a form of its own.

## Without JavaScript

Nothing above needs the runtime: the browser posts the form, follows the 303,
and a failure is the page again with status 422. Without JavaScript two
quick submissions can both arrive: a function that must not run twice keeps
its own key (an order number in a hidden field).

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
