# Forms in the browser

What the runtime does with a form declared with `ui.NewForm`
(`docs/forms.md`); without JavaScript the browser posts it.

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
- A leave guard (`docs/leaving.md`) never asks for a submission: the
  redirect of a success is a redirect, and a 422 leaves the page as it is.
- 204 with `X-Templstack-Stay`: see `docs/forms.md`, "Staying on the page".
- 422: the form's errors are replaced; the fields keep what was typed, but
  for the sensitive ones (`ui.Sensitive`) and the password inputs, which
  show what their author wrote, as the server's 422 page does, when they
  still hold what was submitted; a control bound to a signal and a hidden
  input are emptied (`docs/formfields.md`); focus
  moves to the first control of the form, in document order, whose name has
  an error, when focus was in the form or on nothing; then, when the
  function set a flash, `templstack:flash`.
- Anything else: `Failed()`, the errors shown stay.
- No answer read whole within 30 s (the form's `ui.TimeLimit`), or for a
  form with files 60 s without upload progress while the body is sent:
  `Failed()` is `timeout`, as for `network`, and the visitor can submit
  again; the submission may have run (`docs/timelimits.md`).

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
  can still get its 413, which `Failed()` reports as `status 413`, its body
  unread: the template words that code, as it words `too large`; the text
  of `ui.ProblemText` for `ui.FormTooLarge` is for the visitor without
  JavaScript, whose browser shows the 413's body as the page.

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
  `docs/bindings.md`) and reactive text reads, with package functions the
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
  either, the runtime gets no error, clears the errors, and shows the new
  input only where the browser renders it, in a block or an expression that
  reads `f.Values` or `f.Field`: rows the server alone writes stay as they
  were. In development the server logs a warning, once per form, for an
  `Again` alone answered to the runtime, so the mistake shows.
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

Forms in templates the browser renders (page views, experimental): their
descriptors, 422 pages and `f.Values` there are in `docs/pageviews.md`,
"Forms, raw HTML and NotFound in a view".

## Forms in a view or a block

A page's view and a block write a form's attributes as the server does:
`{ f.Attrs()... }`, `{ f.Field(path)... }` and `{ f.ErrorFor(path)... }`, also
of an instance (`{{ rf := f.At(key) }}`) and of a form passed to a component.
On a page that shows a failed submission (422) the controls show what the
server shows. A checkbox or radio is checked by its value: write it as the
field's type writes it, `value="true"` for a bool (a browser sends a checkbox
without a value as `on`, which the server reads as true but a render in the
browser cannot compare after `ui.Again`), `value="1"` not `"01"` for an int;
a float64 field takes no checkbox in a view. Anything else stops the view or
the block with a message saying what to write.
