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
  field, a message or an input with text that is not valid UTF-8
  (`docs/values.md`, "Strings"), or a panic is a 500, logged with the form's name, with no detail in
  the answer.
- `cx` is the procedure's `*ui.Cx`: `cx.Redirect(to)` names where to go after
  success (the destination rule of `docs/serveranswers.md`), `cx.Fail(status)`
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
  In the browser an expression or a block that calls it follows each answer
  in place ("What a refused form writes back"). A local that holds it,
  `{{ v := f.Values(in) }}`, is the server's value: an expression that reads
  `v` keeps it after an answer in place, so call `f.Values` in the
  expression itself where the page is to follow.
- `ui.Sensitive(paths...)`, an option of `ui.NewForm`, names fields never
  given back, a password: `f.Values` gives them zeroed after a failure, an
  `ui.Again` input's too, `Field` writes no value for them, and their
  controls show what their author wrote, never what was sent, on the
  server's 422 page and in place alike: the runtime gives that back to
  those that still hold what was sent (`docs/formfields.md`) after a 422 in
  place and after `cx.Stay(ui.KeepValues)`, then sends `input` and
  `change`, as an edit would; a control bound to a signal (`Bind`, lazy or
  debounced too) is emptied instead, and its signal follows. What the runtime
  gave back is not the visitor's choice: a later answer of the form's shard or
  block that marks another option or radio button moves the select or the group
  (`docs/shardstate.md`, with the exceptions). An answer in place never carries what was sent for them. A path
  that is no field (a row's field included), a file field, a path given
  twice, or none panics at start, naming the form. A field written as
  `<input type="password">` with `f.Field` is sensitive without it
  (`docs/formfields.md`); name a password written in the explicit style
  there; a template that writes `value={ v.Password }` then writes `""`.
- `f.Pending()` and `f.Failed()` work as for procedures: a submission in
  place under way; why the last one failed (`status 500`, `network`, `too
  large`, `malformed response`, `redirect refused`, `visitor changed` for a page
  of another visitor, sent or not: `docs/visitorcheck.md`), a code for the template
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
  follow the form: `@Effect(f.Pending(), func(v bool) { ... })`. It is not said
  for a page marked `csr=false`, nor for an unexported component only such pages
  show, since no form is submitted in place there.

## What a refused form writes back

After a 422 in place or on a page of its own, the page shows the submission
again (`f.Values`, `Field`). The same rule serves the no-JavaScript path,
which has no other. Member `o`, `[NAME, KEY, TEXTS, INPUT]`, is what the
browser renders it from, so that it shows what the server's 422 page shows:

- The table of a 422 page carries it where the browser may render the
  form's values again: a reactive expression or a block of the page is from
  a template file whose generated browser code calls `f.Values` or writes
  `f.Field`, or the browser renders views (`docs/pageviews.md`). The
  submission is then in the page twice, in its controls and in its table. No
  other page carries it, and a page without a failure never does.
- The 422 answer to a submission in place carries it when the runtime asks,
  with `X-Templstack-Values: 1`, once the application's code renders a form
  or its values in the browser. The header also names the form's password
  controls that the page's list of sensitive fields does not, one that was a
  password input before a show-password toggle among them, so that the answer
  leaves them out. The answer holds the texts sent and the input, both as
  JSON: it grows with the submission, and escaping, empty rows and the input
  of `ui.Again` make it larger than twice the text sent.
- They are the submitter's own values, in the answer to their own request,
  which is `no-store`.

- Written back: every field the visitor sent that is none of the next list,
  as the text sent (`Field`, member `o`) and as the input (`f.Values`). That
  includes a hidden field and a challenge token not marked `ui.Sensitive`.
- Never written back: a field named in `ui.Sensitive`; a field written as
  `<input type="password">` in the form, with `Field` or by hand with a
  constant `name` (also sensitive; a row's field in
  every row, whatever control writes it elsewhere); a file field; a
  stored file field. `f.Values` gives them zeroed (`""`, `0`, `nil`, an
  empty slice), in every row of a rows field, and member `o` and `Field`
  leave them out.
- After `ui.Again` the input is the function's, not what was sent, with the
  same fields zeroed.
- A value that did not parse is zero in `f.Values` (`nil` for a pointer) and
  the text sent in `Field`, on the server and in the browser alike.

Member `o` never holds the text of a control the page shows as a password
input, however it is written: what generation registers, what the page's
render and the runtime find, and the places only `ui.Sensitive` covers are
in `docs/formfields.md`, "A password input written by hand". A text has no
limit of its own: a submission over the form's limits is refused whole
(413), with nothing written back.

What `f.Values` gives next, in the browser and in the server's page of that
state:

| After the 422 | `f.Values(initial)` |
| --- | --- |
| the visitor edits a control, or a handler calls `f.Reset()` | the failed submission |
| another submission is under way, or fails without an answer of the form (network, timeout, 500) | the failed submission |
| another 422 | the new submission |
| a 422 with `ui.Again` | the function's input |
| `cx.Stay()`, with `ui.KeepValues` too | `initial`, as a load of the page gives; the controls: below |
| a redirect | `initial` |
| a hook of a direct upload refuses a file | `initial`: the form itself was not submitted |

With `ui.KeepValues` a control keeps what it holds, with one limit: on a 422
page, a control the visitor has not changed since holds the submitted value
in its `value` attribute only. When the stay makes a block render it again,
it shows the initial value, as a load of the page would; one they changed,
or one no block renders again, keeps its text.

A challenge token or a one-time code is a field to mark with `ui.Sensitive`
(`docs/formfields.md`).

## Where a form posts

The action is the page's own path and query with `_form=NAME` set (an existing
`_form`, `_key` and `_long` removed): `/search?q=go` posts to `/search?q=go&_form=hello.search`.
Page URLs of a route tree answer `POST` when `_form` names a form; without
`_form` they answer 405.

On a page that stays on screen the action follows the address shown, so a submit
the browser makes itself (a button with `formtarget`) posts there: the runtime
writes it, as the server would for that address, after every navigation in place
and every change of URL state (`docs/layouts.md`, "The rule"), also in an
element kept with `Keep()`, in a `<template>` and in an open shadow tree. A
closed shadow tree cannot be reached: its form keeps the address it was rendered
with. The runtime writes only over what the server or it wrote itself: an action
a script of yours set stays until a render writes the form again. It judges the
action once the page is bound: one a script set before that in the server's own
shape (the page's path, then a query that ends with the form's own `_form`)
cannot be told apart and is written over. The actions follow every change of the
address the runtime makes or sees; after the application's own
`history.pushState` or `replaceState` they are written at the next navigation.
Behind `http.StripPrefix` the server writes the path without the prefix, and the
runtime writes the address shown over it; an action the server wrote for a path
it rewrote in another way is not told from a script's, and stays.

A form in a layout posts to the page it is on, so on the error page of a path
that names no page it answers 404; a layout's form that must work there, a
dialog shown on every page say, is declared with `ui.Action` (below), and a
control that needs no form, a sign-out say, may be a procedure
(`docs/server.md`), which posts to its own endpoint. A page address longer than
4096 bytes, `_form`, `_key` and `_long` left out and each backslash, space, `#`
and non-ASCII byte of its query counted as the three of `%XX`, is answered 414
before the form's function runs. On such a page the action is `?_long=1&_form=NAME` (and
`&_key=KEY`), which is answered 414 too, so no form repeats the address. `_long`
is a reserved query name, as `_form` and `_key` are: a submission whose address
has it gets the 414, whatever its length.
In a shard rendered again the action is `?_form=NAME`, in its own answer and in
a procedure's or form's answer it rides in alike: a shard's render is the same
bytes whichever answer carries it, so a ridden render's digest gets the shard's
own 204. The runtime posts to the document's URL. A form declared with
`ui.Action` is the exception to all of this: its action is the same on every
render.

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

Who may read a URL-encoded body before the form does:

- A middleware of the route tree, from `r.Body` as it got it, all or part
  (`r.FormValue`, `r.ParseForm`, the bytes): the form decodes the whole body, as
  sent. One that puts a reader of its own in the body's place reads that to the
  end, and the form still gets the body as sent, or not at all: of one partly
  read, the form decodes what is left, so fields may be missing with no 400 and
  nothing logged. One whose reader gives other bytes (it decompresses) leaves it
  unread (`TestFormBodyReadByMiddleware`).
- A handler before the page, a wrapper around the route handler or around a page
  mounted by hand, must not read it. A body it read to the end is answered 400
  before the function, with an error logged that says so (`ui.OnError` hears it,
  `docs/serveranswers.md`), but for one of unknown length (chunked) read without
  a parse, which is taken for an empty submission. One it read in part is not
  noticed: the form decodes what is left (`TestFormBodyReadBeforeThePage`).

A multipart body such a wrapper parsed (`r.FormValue`, `r.ParseMultipartForm`) is
decoded from its parse, as a middleware's is (`TestUploadBodyReadBeforeThePage`).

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
  none of `_form`, `_key`, `_upload` and `_long`. Another one, or `ui.Action` given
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
| runtime (`X-Templstack-Request: 1`) | 204 with `X-Templstack-Redirect`, or with `X-Templstack-Stay` after `cx.Stay` | 422, `{"errors":{"Email":"is taken","":"..."}}`, with member `o` when asked (`X-Templstack-Values`) | the same statuses |

Without `cx.Redirect`, the destination is the page's own URL without `_form`,
`_key` and `_long`, its query kept as written but for what the destination rule refuses (a
backslash, a space, a non-ASCII byte, `#`), percent-encoded, as the redirect
rules escape a query: `/search?q=a\b` goes back to `/search?q=a%5Cb`. It is
worked out before the function runs; a page URL longer than 4096 bytes without
them is answered 414, not logged, and the function does not run. A 400 in the
same way is the answer to a page URL that names another origin, which only a page
served without a mux, or behind a handler that rewrites the path, gets: a path
that starts with two slashes or is an absolute `http` or `https` URL, or a
request line in absolute form without a path (`POST http://host?_form=NAME`)
(`TestFormPageURLOfAnotherOrigin`, `TestFormAbsoluteFormWithoutAPath`).

A page whose path does not start with `/` (empty behind
`http.StripPrefix("/edit", page)`, or `12:30` behind `"/items/"`) has no address
to go back to: the function runs, and a success that names no destination is a
logged 500. On such a mount call `cx.Redirect`; `cx.Stay` is enough for a
submission in place only, and one without JavaScript still gets the 500
(`TestFormPageWithoutAPath`).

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

`*multipart.FileHeader` fields, their limits and what to check: `docs/formuploads.md`.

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

A slice of structs in the input, and `ui.Again`: `docs/formrows.md`.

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
