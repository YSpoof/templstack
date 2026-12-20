# Form fields

The fields of a form's input and how a template writes their controls. The
form itself, its answers and the runtime are in `docs/forms.md`.

## Names and types

A field's name in the form is its Go field name; a field of a nested struct
is `Outer.Inner` (`Address.City`). Field types: `string`, `int`, `float64`,
`bool`, named types of these, slices of `string`, `int` or `float64` (every
value of a repeated name, in order), the file fields of "File uploads"
(`docs/forms.md`), the stored files of `docs/directuploads.md`,
slices of structs (the rows of "Rows", `Items.0.Description`), and structs of
these, at most 8 levels.
Fields are exported, named in ASCII and untagged; embedded fields, slices of
bools and other types are refused at start, `int64` among them: an
application whose ids are `int64` declares an `int` field and converts at the
boundary (`int64(f.ID)`); `int` is 64 bits on the 64-bit platforms (amd64,
arm64). Unsigned types, `uint64` among them, are refused too, and the start-up
message names the conversion to write.

Only the body gives values, never the query (the query belongs to the page).

| Input | Result |
| --- | --- |
| absent | the zero value; an empty slice |
| `string` | the text as sent |
| `int` | empty is 0; spaces trimmed, `-?[0-9]+` within 64 bits, `042` allowed |
| `float64` | empty is 0; spaces trimmed, an HTML valid floating-point number, finite |
| `bool` | `on` or `true`: true; `false` or absent: false |

A number that does not parse is a field error, `is not a whole number` or
`is not a number`, and the function does not run. Anything only a crafted
request makes is 400 before it runs: a name that is no field, a single field
given twice, a bool value other than the three, invalid UTF-8, a malformed
body. A body is at most 1 MiB and 1000 fields (413), a name at most 256 bytes
(400). Only `application/x-www-form-urlencoded`, UTF-8; `multipart/form-data`
is 415, unless the form has a file field ("File uploads").

## Writing a control: `Field` and `ErrorFor`

```templ
// examples/forms/app.templ
<label>Name <input { signUp.Field("Name")... } autocomplete="name"/></label>
<span class="name-error" { signUp.ErrorFor("Name")... }>{ signUp.Error("Name") }</span>
<label>Password <input type="password" { signUp.Field("Password")... }/></label>
<label><input type="checkbox" { signUp.Field("Terms")... }/> I accept the terms</label>
<label>City <input name="Address.City" value={ v.Address.City }/></label> // the explicit style
```

`{ f.Field(path)... }`, spread on an `<input>`, `<select>` or `<textarea>`,
writes the control's `name` and, after a failed submission of that form
instance that the page shows, what the visitor sent there:

| Element | Writes |
| --- | --- |
| `<input>` of a text-like type (`text`, `email`, `number`, `hidden`, none...) | `value`: the text sent, as typed (`0`, `042`, and `abc` beside `is not a whole number`); nothing for a sensitive field |
| `<input type="checkbox">`, `type="radio"` | `checked` when the field's name was sent with its own `value` (`on` without one); in a checkbox group over a slice, each box sent |
| `<input type="password">`, `type="file"` | no value: a password is never written back, sensitive or not (below), and a file input always comes back empty |
| `<select>` | `selected` on the first option whose value is the text sent, as sent, whatever the field's type (a `bool` field's `false`, `true` or `on`, an `int` field's text as typed), none when no option holds it. The `selected` your options write (`selected?={ c == initial.Plan }`: an edit form's initial value, or a disabled placeholder) holds while nothing was sent for the field, also after a failure that did not send it, and gives way to the option sent, or to none when the text sent matches no option (the browser then shows the first enabled one); options a block inside the select renders (an `if` or a `for` over state) keep the author's after a failure too: put the whole select inside the block, or keep the options outside one ("A bound select or textarea", `docs/bindings.md`) |
| `<textarea>` | the text sent as its content, when the template leaves it empty; content you write (`{ v.Notes }` from `f.Values`) stays |

After `ui.Again` the input is the function's, not what was sent, and the
controls show its values: a text-like input the field's value (a number in
its shortest form), a select the option of the field's value as the same
form writes it (a `bool` field's `true` or `false`), a checkbox or radio
checked when its own value decodes to the field's value. The zero value
shows only for a field the submission sent (`0`, `false`: the visitor's
"No" stays chosen); a field it did not send shows nothing for the zero
value, and a select keeps the `selected` your options write.

A field written with `<input type="password">` and `Field` is sensitive
without `ui.Sensitive`, in every form of its input type: `templstack
generate` registers its path, also through a generic helper whose call
passes a constant path, or a row's field through `f.Name`, so the server
treats it as sensitive from start-up, also on a page that does not render
that input. The rule goes by input type: two forms of one input type share
it, so a field one form writes as a password input is never given back by
the other either; give a form whose field is no secret an input type of
its own. A type declared inside a function is another type than the
package's of the same name. A path the generator cannot follow (no
constant, no parameter), or an unexported input type of another package,
stops the block or view that holds it; the server still keeps a password
it renders out of the page's table. Such a field written, in one render,
both as a password input and as another control that shows what was sent
(a text-like or hidden input, a checkbox or radio, a select, a textarea;
a row's field in any row), in either order, panics on a page that shows a
failed submission (`ui: form "…": Field: "Pin" is written as a password
input and as a control that shows what was sent, …`): the other control
would show the password.

After a 422 in place or a stay that keeps the values, the runtime empties a
control of a sensitive field (`ui.Sensitive`, `docs/forms.md`), and every
password input (also one a show-password toggle made a text input: it goes
by the type the control had when it was bound), that still holds what was
submitted. One written again while the request was in
flight, by the visitor or by a script (a challenge widget renewing its
token), is left, and so is one added since. Mark a field a script fills that the
server should not echo, such as a challenge token (a CAPTCHA or Turnstile
response) or a one-time code, with `ui.Sensitive`. Unmarked, the field is
given back like any other: `Field` writes the text sent as its `value`, and
while the browser renders views the 422 page's table holds it, in the texts
and in the input, in member `o` (`docs/pageviews.md`), so it sits in the
page's markup, in a cached or logged copy of the response, and in the form's
own retry. The visitor who sent it gets it back, and a provider takes a
token once. Marked, the field is zeroed in the outcome, in `f.Values` and in
`Field`, and the runtime empties its control: the visitor solves the
challenge again, as a single-use token requires anyway. The list of what a
refused form writes back is in `docs/forms.md`, "What a refused form writes
back".

While the field has an error, it also writes `aria-invalid="true"` and
`aria-describedby` naming the id of `{ f.ErrorFor(path)... }`; while it has
none, neither: absent `aria-invalid` is false. `Field` names that id
whether or not the page has the element, so give every field that `Field`
writes its `ErrorFor` element. In the browser both attributes follow the
form's errors in place: set by a 422, removed when the error goes (an edit
of the control, a stay, `f.Reset()`, the next answer), also on a page
rendered for a failed document submission. A hidden input gets neither.
Each radio of a group gets them; a `role="radiogroup"` wrapper, which ARIA
prefers to carry `aria-invalid`, is the author's.

- `f.ErrorFor(path)` writes the `id`, `ts:` + the form's name + `:` + the
  path (`ts:forms.signUp:Address.City`), with the instance's key,
  query-escaped, before the path for `f.At(key)`: the same in every render
  and unique to the form, the instance and the path. It writes
  `aria-live="polite"` too, so an error that appears or changes in place is
  read out, also when focus stays in its field (Enter in the only field in
  error). On an element with a `role` or `aria-live` of its own
  (`role="alert"`), the author's wins: `ErrorFor` then writes the id alone.
  The generator sees only the element where `ErrorFor` is written: passed
  to a component whose element has `role="alert"`, it still writes
  `aria-live="polite"`.
- The path is named as for `f.Error`: `Address.City`, a row's field with its
  index (`f.Name("Items", i, "Qty")`), and `f.At(key)` for an instance. A
  constant path that names no field fails generation, as for `Error`; on
  the server `Field` and `ErrorFor` panic for one, naming the form. In a
  view or a block, on a form with a concrete input type, every `Field` kind
  and `ErrorFor` need a constant path, or `f.Name` with constant rows and
  field; anything else stops it (`spreads f.Field(path) with a path the
  generator cannot follow: write a constant path, or f.Name with constant
  parts`). A generic helper `Field[T]` takes the path as a parameter, or a
  field of one (`o.Name`); each call of it, also through other helpers and
  packages, passes a constant, `f.Name` with constant parts or a struct
  literal's constant field: one the form's input lacks fails generation at
  the call, anything else stops the view or the block that makes it.
- A generic helper, `templ Upload[T any](f ui.Form[T], ...)`, has one
  form in the browser for every input type, so it may use of `f` only what
  never yields a `T`: it reads `f.Error(path)`, `f.Pending()`,
  `f.Failed()`, `f.Progress()`, `f.Sent()` and `f.Total()`, spreads
  `f.Attrs()`, `f.ErrorFor(path)` and `f.Field(path)` of a kind that needs
  no field type, calls `f.Reset()` and `f.Cancel()` in an event handler,
  and passes `f` on to a component; each follows the form the call gives,
  as in a component of the form's own type, and renders on the server as
  there (`Progress`, `Sent` and `Total` 0). Anything else, `f.Values`,
  `f.At` or `f.Name` in the helper's body included, stops the view or the
  block, naming what is allowed.
- An element's own `value` (a text-like input) or `checked` wins: `Field`
  writes none then. So do a binding spread on it (`Bind`, `BindAt`,
  `BindField`, with or without `Lazy` or `Debounce`, and `BindGroup`) and a
  reactive `Attr("value", ...)` or `Attr("checked", ...)`: `Field` writes the
  name and the aria attributes only. An edit form writes `value={ v.Name }`
  from `f.Values(record)`, which holds the failed submission's input too:
  `Field` gives no initial value of its own. A signal bound to a password
  writes its value as `Bind` does: start it empty, `State(ctx, "")`, or
  from `v.Password`, which `ui.Sensitive` zeroes.
- `templstack generate` refuses `Field` that is not spread directly on a
  form control, given twice on one element, beside a `name`, `aria-invalid`
  or `aria-describedby` of the element's own, or on an `<input>` whose
  `type` is not a constant, is written inside a condition or is a reactive
  attribute (`Attr("type", ...)`), and the same for the `value` of a
  checkbox or radio; on an `<input>` whose binding or reactive `value` or
  `checked` is written inside a condition (`if edit { { Bind(s)... } }`);
  and `ErrorFor` beside an `id`. A show-password toggle
  is written in the explicit style, its `name` and `value` by hand. An input
  that gets its `type` from attributes passed in (`{ attrs... }`) cannot be
  seen at generation: only `ui.Sensitive` keeps its password out of the
  page. It rewrites
  `Field` to `ref.FormField(ctx, f, path, kind, own)`, with what the element
  tells; called outside a template, `Field` panics.
- A hint of the author's (`aria-describedby="password-hint"`) cannot stand
  beside `Field`: HTML keeps the first of two `aria-describedby`, so the
  error's id would be lost. Put the hint in the label, or write the field in
  the explicit style.
- The explicit style keeps working: `name="Address.City"`, `value={
  v.Address.City }`, an error element and aria attributes of the author's
  own (`docs/bindings.md`, "Shared field components").
