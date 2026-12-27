# Form fields

The fields of a form's input and how a template writes their controls. The
form itself, its answers and the runtime are in `docs/forms.md`.

## Names and types

A field's name in the form is its Go field name; a field of a nested struct
is `Outer.Inner` (`Address.City`). Field types: `string`, `int`, `float64`,
`bool`, named types of these, `*bool`, `*int` and `*float64` (a choice that
may be not made: "A choice that must be made"), slices of `string`, `int` or `float64` (every
value of a repeated name, in order), the file fields of "File uploads"
(`docs/formuploads.md`), the stored files of `docs/directuploads.md`,
slices of structs (the rows of "Rows" in `docs/formrows.md`, `Items.0.Description`), and structs of
these, at most 8 levels.
Fields are exported, named in ASCII and untagged; embedded fields, slices of
bools, `*string` and other pointers (to a struct, a slice, a pointer), and
other types are refused at start, `int64` among them: an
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
| `bool` | `on` or `true`: true; `false` or absent: false; any other text, the empty one too, does not parse |
| `*bool`, `*int`, `*float64` | absent or empty (spaces trimmed for a number): nil; any other text by the rule of the type it points to, a bad one that type's field error |

A value that does not parse is a field error, `is not a whole number`,
`is not a number` or `is not yes or no` (the English defaults: "The
application's words"), and the function does not run: the
answer is 422, the form shown again with the error at the field and the
text sent (a text-like input shows it as typed; a select whose options hold
none of it keeps your `selected`), never coerced. Anything only a crafted
request makes is 400 before it runs: a name that is no field, a single field
given twice, a row index that breaks the rule of "Rows" (`docs/formrows.md`),
text sent for a file field, invalid UTF-8, a malformed body. No control
`Field` writes sends those; one idiom of hand-written forms does and is
refused: a hidden input before a checkbox of the same name
(`<input type="hidden" name="Terms" value="false"><input type="checkbox"
name="Terms">`) sends the field twice, a 400. Write the checkbox alone over a
`bool`: unchecked, it sends nothing, which is `false`. A body is at most 1 MiB and 1000 fields (413), a name at most 256 bytes
(400). Only `application/x-www-form-urlencoded`, UTF-8; `multipart/form-data`
is 415, unless the form has a file field ("File uploads").

## The application's words

The field errors the framework writes are English by default.
`ui.ProblemText`, called once at start-up as `ui.Lang` is, sets the
function that words them:

```go
ui.ProblemText(func(cx *ui.Cx, field string, p ui.Problem) string {
	if c, err := cx.Request().Cookie("lang"); err != nil || c.Value != "pt" {
		return "" // English: p.String()
	}
	switch p {
	case ui.NotWholeNumber:
		return "não é um número inteiro"
	case ui.NotNumber:
		return "não é um número"
	case ui.NotYesNo:
		return "não é sim ou não"
	}
	return ""
})
```

- `p` is `ui.NotWholeNumber`, `ui.NotNumber` or `ui.NotYesNo` (a value that
  does not parse), or `ui.UploadNeedsScript`, `ui.UploadExpired`,
  `ui.UploadFailed` or `ui.UploadTooLarge` (stored file fields,
  `docs/directuploads.md`), or `ui.FormTooLarge` (the submission's body or
  field count over its form's limits);
  `p.String()` is its English text.
- `field` is the path, `Items.0.Qty` for a row's field; `""` for
  `ui.FormTooLarge`, a problem of the whole form. `cx` is the
  submission's, the one the form's function would get: its request's
  cookies and headers, its viewer, and `ui.FormName(cx.Request())`, the form.
- It runs on the server, once per field in error, before the 422 is
  written: the answer in place, the page rendered again (`f.Error`) and
  `uitest`'s `FormErrors()` carry its text. `UploadFailed` is worded by
  `begin`: in its answer for a file it accepts, which the browser shows if
  the upload fails after that, and in its 422 for a file name the server
  does not take (a control character, a lone surrogate). Only a request no
  browser sends for a real file gets `begin`'s plain 400, which the browser
  shows as its English `could not be uploaded`. For `UploadFailed` the
  function also runs while a page that places a direct form renders, with
  the page's request (a GET, or another form's post) whose
  `ui.FormName(cx.Request())` is the form worded and `cx.FormKey()` `""`:
  word from the request's language, not from posted values; its words
  travel in the page's table, for a file whose `begin` gets no answer. A
  panic there is logged (`ui.OnError`) as the worded form's failure, of
  status 0. `UploadTooLarge` is the
  field error of `begin`'s 422 for a file over the part limit, which the
  browser shows at the field. `FormTooLarge` is the body of the form's
  413, written as plain text (never HTML), for a document submission and
  one in place alike; without a text it is `413 request body too large`, as
  before. The page in place does not show it: its `Failed()` is `status
  413` (`docs/formsbrowser.md`).
- `""` leaves that field's English text, as a text that is not valid UTF-8
  does, logged as the form's failure; `ui.ProblemText(nil)` restores
  every default. An error the application writes (`ui.Invalid`) never
  reaches the function.
- Not covered: `Failed()`, a code such as `network` that the template maps
  (`docs/forms.md`, "The template"); the plain-text bodies of 400 and 415,
  and the 413 of procedures, resources, shards and the direct-upload hooks
  (programs read those); log lines, panics and generation errors.

## A choice that must be made

An absent `bool` is `false` and an absent number `0`: a select whose
disabled placeholder is still chosen sends nothing, so a plain `bool` cannot
tell "No" from "not chosen". A field that decides something (a yes/no that
changes what is saved, a quantity) and must be chosen is a pointer, nil when
nothing was chosen:

```go
type Offer struct{ PurchaseOnly *bool }

var offer = ui.NewForm("shop.offer", func(cx *ui.Cx, in Offer) error {
	if in.PurchaseOnly == nil {
		return ui.Invalid("PurchaseOnly", "choose one")
	}
	save(*in.PurchaseOnly)
	return nil
})
```

```templ
<select { offer.Field("PurchaseOnly")... }>
	<option value="" disabled selected>Choose…</option>
	<option value="true">Yes</option>
	<option value="false">No</option>
</select>
<span { offer.ErrorFor("PurchaseOnly")... }>{ offer.Error("PurchaseOnly") }</span>
```

- After the failure the placeholder shows again, and so it does for a text
  no option holds (`maybe` is `is not yes or no`).
- `examples/forms` has one: its sign-up's `Newsletter` select, tested on the
  server (`TestNewsletter`) and in Chrome (`TestNewsletterInTheBrowser`).
- A checkbox wants `bool`: an unchecked box sends nothing, which a `*bool`
  reads as nil, never `false`. A select or a radio group that must be chosen
  wants `*bool` (or `*int`, `*float64`).
- After `ui.Again` a nil field shows nothing, as a field not sent: your
  `selected`, `checked` or content stays; a pointer to a value shows that
  value as its type writes it (`false`, `0`).
- `*string` is refused: an empty text field sends `""`, which a `string`
  already holds.
- A universal page reads such a form's input (`f.Values`) as any other:
  after a failed submission the browser's render shows what the server's
  does, nil for a choice not made, the value of one made
  (`docs/values.md`, "Optional values"):

  ```templ
  {{ v := offer.Values(Offer{}) }}
  <option value="true" selected?={ v.PurchaseOnly != nil && *v.PurchaseOnly }>Yes</option>
  ```

  Comparing two pointers (`v.A == v.B`, or `==` on structs that hold one)
  fails `templstack generate`: Go compares the pointers, the browser holds
  values; compare each with nil, then the values.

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
| `<input>` of a text-like type (`text`, `email`, `number`, `hidden`, none...) | `value`: the text sent, as typed (`0`, `042`, `abc` beside `is not a whole number`, `maybe` beside `is not yes or no`); nothing for a sensitive field (one with `Bind` shows its signal's state: `0` for a number field whose signal starts from `f.Values`, which zeroes the field) |
| `<input type="checkbox">`, `type="radio"` | `checked` when the field's name was sent with its own `value` (`on` without one; a character reference in a constant one is read as the browser reads it); in a checkbox group over a slice, each box sent. The `checked` your radio writes, the group's initial value, stays while nothing was sent for the field; once a text was sent only the radio that holds it is checked, none for a text no radio holds, so a second save sends nothing the visitor did not choose (over a `*bool`, nil). The `checked` your checkbox writes (a stored value, a default) stays while the page shows no outcome of its form (a first render, another form's failure); once it shows one the box shows what was sent: checked when it was, unchecked when it was not, so a box the visitor unchecked stays unchecked and the next save does not send it. A box written `disabled` (or `disabled?={ cond }` true in that render) sends nothing the visitor chose and keeps your `checked`. Generation reads a literal `disabled` and `disabled?={ cond }` whose `cond` calls nothing, which it evaluates again (`!s.Editable`, `a \|\| b`, `n == 0`, `*p`, an index, a conversion to a basic type); a call there (`can(ctx, "edit")`, `s.Locked()`) is an error: write `{{ ro := can(ctx, "edit") }}` before the element and `disabled?={ ro }`. A `disabled` inside an `if`, also the one that writes `checked`, is an error too, and a `disabled` from a spread is not seen: the box counts as enabled |
| `<input type="password">`, `type="file"` | no value: a password is never written back, sensitive or not (below), and a file input always comes back empty |
| `<select>` | `selected` on the first option whose value is the text sent, as sent, whatever the field's type (a `bool` field's `false`, `true` or `on`, an `int` field's text as typed), none when no option holds it. The `selected` your options write (`selected?={ c == initial.Plan }`: an edit form's initial value, or a disabled placeholder) stays unless an earlier option holds the text sent: while nothing was sent for the field, after a failure that did not send it, and after one that sent a text no option holds (a record deleted since the page loaded, a forged id: the placeholder shows again, never the first enabled option, so a second save cannot move the record silently). An option after it that holds the text sent is selected too, and the browser shows the last selected option of a select (HTML's selectedness rule, also after `form.reset()`). All this outside a block: options a block inside the select renders (an `if` or a `for` over state) are the block's, never marked, and the `selected` their author writes is written as it is, after a failure too: put the whole select inside the block, or keep the options outside one ("A bound select or textarea", `docs/bindings.md`). An option a component makes is the component's: one spreading `rx.OptionValue` is marked, and the `selected` another writes is written as it is, after a failure too, so the browser may show it rather than the option sent: leave `selected` off such options |
| `<select multiple>` over a slice field | `selected` on each option whose value (or text, without one, collapsed as HTML does) is among the texts sent, as sent, a duplicate value on each option, none when none was sent (`Tags=`, an empty text, selects the option of the empty value). The `selected` your options write stays while the page shows no outcome of its form; once it shows one only what was sent is selected, also over yours, so the next save sends what the visitor chose. An option written `disabled` (or `disabled?={ cond }` true) never sends its value and keeps your `selected`; so does every option of a select written `disabled` (or `disabled?={ cond }` true in that render), which sends nothing the visitor chose, beside the options sent (after `ui.Again`, the function's values). Generation reads `disabled`, the select's and the option's, as for a checkbox above, and only where an option writes `selected` of its own: a condition that calls something, or a `disabled` inside an `if`, is an error there and nothing elsewhere. The options follow the rules of a single select's (a `value` of a string or an int, or one text or one `{ expr }`; an error at generation otherwise), and its block and component limits. A sensitive field marks nothing and keeps your `selected`. A `selected` that comes from a spread is not seen: it stays written beside the marks, and the select's `disabled` is not read for it. A select whose `multiple` a condition writes (`multiple?={ c }`, `if c { multiple }`) is not marked: its options keep the `selected` they write |
| `<textarea>` | the text sent as its content, when the template leaves it empty; content you write (`{ v.Notes }` from `f.Values`) stays, whole: the generator writes one line feed before it, which HTML drops after `<textarea>`, so content that starts with a line break keeps it |

After `ui.Again` the input is the function's, not what was sent, and the
controls show its values: a text-like input the field's value (a number in
its shortest form, a `bool` as `true` or `false`), a select the option of the field's value as the same
form writes it (a `bool` field's `true` or `false`), a checkbox or radio
checked when its own value decodes to the field's value. The zero value
shows only for a field the submission sent (`0`, `false`: the visitor's
"No" stays chosen); a field it did not send shows nothing for the zero
value, and a select keeps the `selected` your options write. A slice is
the function's whether or not the submission sent it: a checkbox group and
a `<select multiple>` show each of its values, as `Format` writes it (a
number in its shortest form: `value="1.0"` does not match `1`), and an
empty slice shows none, a multiple select's `selected` included but on a
disabled option or select.

A field written with `<input type="password">` and `Field`, or by hand with a
constant `name` inside the form, is sensitive
without `ui.Sensitive`, in every form of its input type: `templstack
generate` registers its path, also through a generic helper whose call
passes a constant path, or a row's field through `f.Name`, so the server
treats it as sensitive from start-up, also on a page that does not render
that input; a row's field is so in every row, whatever control another
template writes it with (a select marks nothing and keeps your `selected`,
on the server's 422 page and in place alike). The rule goes by input type:
two forms of one input type share
it, so a field one form writes as a password input is never given back by
the other either; give a form whose field is no secret an input type of
its own. A type declared inside a function is another type than the
package's of the same name. A path the generator cannot follow (no
constant, no parameter), or an input type the generated code cannot name
(generic, declared in a function, unexported in another package),
stops the block or view that holds the `Field`; the server still keeps a password
it renders out of the page's table. Such a field written, in one render,
both as a password input and as another control that shows what was sent
(a text-like or hidden input, a checkbox or radio, a select, a textarea;
a row's field in any row), in either order, panics on a page that shows a
failed submission (`ui: form "…": Field: "Pin" is written as a password
input and as a control that shows what was sent, …`): the other control
would show the password. A password input written by hand beside such a
`Field` does not panic: registered, it makes the field sensitive, so the
other control shows nothing of it; one generation did not register is found
after the page rendered, so the other control's own `value` on the 422 page
does show the text: name such a field in `ui.Sensitive`.

A password input's path that depends on the build target (a constant of a
`_linux.go` file, `runtime.GOOS`) is registered as the generating machine has
it; no form of its input type then sends its values with a 422 page, and a note
at the constant says so. `f.Values` on the server may still give the password on
another target: name the field in `ui.Sensitive`, with a constant that is the
same on every target.

### A password input written by hand

`templstack generate` registers the constant names (or `f.Name` with constant
parts) of the password inputs written by hand inside the element that
spreads `f.Attrs()`, in components of the package called there and in the
children given to a component there too. The field is then sensitive as with
`Field`, on the server and in the browser alike.

When you upgrade: a field with such an input is now sensitive, so `f.Values`
gives `""` for it in every form of the type. A multi-step form that carried a
password on in a hidden input from `f.Values` or `ui.Again` must keep it on
the server (a session) instead.

- An input there whose name or type generation cannot read may be a
  password's: a note names it, and no form of that input type sends its
  values with a 422 page (member `o`). What a visitor sees: after a failed
  submission sent as a document, as before the runtime started, the HTML of
  the page shows what was typed, but what the browser then renders itself
  from `f.Values` or `f.Field` shows the form's initial values. In place the
  answer still carries the values, without that field: the runtime sees the
  control itself and names it with the submission.
- Generation reads a type written as a constant, by `if` attributes in the
  tag, by an expression (`type={ kind() }`) and by the attributes spread
  there, `{ templ.Attributes{"type": kind()}... }`, and follows each to every
  value it may have: a function or method of the same package whose every
  `return` it can read; a local variable, through all its assignments in the
  template or the function; a parameter of a component called in the form,
  to the argument; and for the attributes also a local variable that holds
  them, with the keys added to it (`attrs["type"] = "date"`), and a function
  of the package that returns such a literal. If no value is `password`, the
  input is an ordinary one: no note, and its form's values travel. If one is,
  the input is a password input, and its constant name is registered.
  Character references in a constant attribute (`type="&#112;assword"`) are
  read as the browser reads them.
  Attributes read so that hold no `type` leave the tag's own in force; an
  input without one is a text input.
- Generation cannot read a type that comes from another package's function,
  a parameter of a Go function, a package variable, a field, a function that
  calls itself or names its result, a value computed at run time (`s + "x"`,
  a signal's), a variable whose address is taken or that a `range` sets,
  attributes passed to a component, `templ.OrderedAttributes`, or a map that
  another variable or function also holds (`maps.Clone(attrs)`,
  `fill(attrs)`). A name is read as a constant, as `f.Name` with constant
  parts, or through a component's parameter.
- Nor can it read a type, or a name, that another build or the browser may
  change, and it withholds then too: a value of a string type of your own
  (`type Kind string`), whose `String` method templ prints; attributes of
  another map type than `templ.Attributes`, which lists its own; a function
  or a constant of a file that only some builds compile (`//go:build`,
  `kind_linux.go`), and a constant of another package declared from other
  constants; a `type` bound to a signal (`{ Attr("type", s.Get())... }`),
  also after a constant one, unless that is `password`, which registers the
  name as before; and a parameter of a component that renders itself,
  directly, as a value or through other functions of the package. Where it
  still sees `password` in such a place, it registers each name it sees for
  the input too, and the values stay withheld. For a component that renders
  itself it looks at the call in the form and at the calls by which the
  component reaches itself: `@row("text", 1)` registers the name when `row`
  itself calls `@row("password", n-1)`.
- Of a type declared per build (`type look = lookA` in one constrained file,
  `lookB` in another) generation reads the methods of the machine it runs on:
  another build may give another `type`. Write such an input's `type` as a
  constant, or name the field in `ui.Sensitive`.
- The first `name` and the first `type` of a tag count, as in the browser:
  attributes in the order written, those of a `templ.Attributes` sorted by
  key, `f.Field`'s `name` where you spread it. Attributes that generation
  cannot read may carry a `name` or a `type`: write them after the input's
  own `type`, and after its own `name` or `f.Field`.
- The registration is generated code: after you edit a function, a constant
  or a component that generation follows, run `templstack generate` again. A
  plain `go build` keeps what the last run registered.
- Generation cannot read a password input in raw HTML (`templ.Raw`), in a
  component of another package (generation does not walk one the form
  places) or a method component, in a component the form
  renders as a value (`@c`, a variable or a parameter), in what another build
  compiles in place of a component's file, in children passed to a
  component that writes the `<form>` itself, or in a shard placed inside the
  form; and it cannot register one of a form whose input type the generated
  code cannot name, which a note tells. For those the server looks for
  password inputs in the page it rendered, and the runtime names every
  control of the form it has seen as one, by name: a text input a block
  writes in its place counts too. Both keep the text out of what the browser
  gets. What neither sees, such as an input in a block that is closed on the
  422 page, is a field to name in `ui.Sensitive`.
- A password only the rendered page or the runtime told of is blank in the
  browser's `f.Values`, but real in the server's, which ran before: the two
  then differ for that field, and your template must never write it back.
  Write the input with `f.Field` or with a constant name in the form, or name
  the field in `ui.Sensitive`: both sides then give `""`.

The page is searched form by form: a password input withholds its field
from the form it stands in, not from another form of the page with a text
control of that name; one outside every form counts for all. Where a browser
may read the page's forms otherwise than the search does, every password
input of the page counts for every form: a `<form>` never closed or inside
another, a form's tag or a `<template>` in an `<svg>`, a `<math>` or a
`<select>`, HTML or a CDATA section in an `<svg>` or a `<math>`, a `<script>`
tag after a `<!--` in a script's text, a tag cut short, by the end of the
page or of the element around it, a form's or a formatting element's end tag
that closes across other open elements (`<form><div></form>`, `<b><p>x</b>`),
each with the content of a `<noscript>` or without it. Inside a form, a
formatting element (`<a>`, `<b>`, `<i>`, `<code>`, ...), an `<svg>` or a
`<math>` the search wants every element closed in order, so these count as
well: an end tag left out or without its start tag (but a `</p>`, `</li>`,
`</dt>`, `</dd>` or `</option>` may be left out where HTML allows it, in no
formatting element), a form in a formatting element, a formatting element in
another of its name (`<b><b>`), and more than 512 open elements. Anywhere in
the page an `<object>`, `<applet>` or `<marquee>` counts, and so does a table's
cell or caption in a `<template>`: a browser may open a formatting element
before one again later, around another form. A text field of the same name in
another form is then blank after a 422 where the browser renders it.

A page with more than eight elements such as `<style>`, `<title>` or
`<textarea>` each inside the one before, where a browser reads their text as
markup (in an `<svg>`, or in a page as above), is not searched to its end: it
then carries no submitted values for the browser at all, and `f.Values` is
empty there. The controls the server wrote still show what was sent.

In development the server logs, once per form, the fields whose text a 422
page carries for the browser though the page renders no control for them
(`the submitted value of Pin travels to the browser though the page renders
no control for it: if it is a secret, name it in ui.Sensitive`). On a page
where every password input counts for every form, so does every control: a
field that another form of the page names is then not logged.

After a 422, a control of a sensitive field (`ui.Sensitive`,
`docs/forms.md`) and every password input shows what its author wrote,
never what was sent. The server's page shows a text-like input its own
`value` (nothing for a password input, or without one), a textarea its
text, a radio and a select's options your `checked` and `selected`, and a
checkbox written with `Field` unchecked, as it writes one on a page that
shows an outcome. In place, after a 422 or a stay that keeps the values,
the runtime gives the same back to each such control (a password input
also when a show-password toggle made it a text input: it goes by the type
the control had when it was bound) that still holds what was submitted,
the radios of one name as one control, with three differences. A hidden
input is emptied: the browser keeps no value of it but its live one, where
the server's page shows a value its author wrote. After a stay, which shows
no outcome, a checkbox written with `Field` gets your `checked` back, as the
server's page of that state writes it. A control bound to a signal (`Bind`,
`BindAt`, `BindField`, `BindGroup`), whose attributes a render writes from
the signal, is emptied, unchecked, or shows its option of `""` (without
one, what the server's page shows for a value no option holds: its first
enabled option, `docs/bindings.md`), and its signal follows, so the next
render writes it empty;
a number input bound to a number, which cannot hold no number, shows `0`
and its signal gets that zero, as `f.Values` holds it for the field; a
range input shows the nearest value its `min` allows, which its signal
follows. A checkbox with `Bind` and `Field` is unchecked where the server's
page shows its signal's state.
One written again while the request was in flight, by the visitor or by a
script (a challenge widget renewing its token), is left, a radio group
whose pick changed whole, and so is one added since. Mark a field a script fills that the
server should not echo, such as a challenge token (a CAPTCHA or Turnstile
response) or a one-time code, with `ui.Sensitive`. Unmarked, the field is
given back like any other: `Field` writes the text sent as its `value`, and
the 422 answer in place and the 422 page's table may hold it, in the texts
and in the input, in member `o` (`docs/forms.md`, "What a refused form writes
back"), so it sits in the page's markup, in a logged copy of the response (a
`no-store` one), and in the form's own retry. The visitor who sent it gets it back, and a provider takes a
token once. Marked, the field is zeroed in the outcome, in `f.Values` and in
`Field`, and its control shows nothing of it: the visitor solves the
challenge again, as a single-use token requires anyway. The list of what a
refused form writes back is in `docs/forms.md`, "What a refused form writes
back".

While the field has an error, it also writes `aria-invalid="true"` and
`aria-describedby` naming the id of `{ f.ErrorFor(path)... }`; while it has
none, neither: absent `aria-invalid` is false. With
`ui.DescribedBy(ids...)`, `aria-describedby` names those ids always and the
error's id after them while one shows (`aria-describedby="newPwHint
ts:forms.signUp:Password"`). `Field` names that id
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
- An element's own `value` (a text-like input) wins: `Field` writes none
  then; a checkbox's or radio's own `checked` is the field's initial value
  (the table above). So do a binding spread on it (`Bind`, `BindAt`,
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
  and `ErrorFor` beside an `id`; and a hidden `<input>` over a `bool`
  without a `value` of its own written outside a condition, or with an
  empty one (a bare `value`, `value=""`; one inside an `if`, also one in
  each branch of an `if`/`else`, or `value?={ … }`, may write none or an
  empty one), which would send `""`, no bool, on every submission: write
  `value="true"` or `value="false"`, the value the form carries, or a
  computed one as `value={ strconv.FormatBool(x) }`, which a failure
  leaves as it is (a hidden input over a `*bool` may go without one: `""`
  is nil). A hidden input over a `bool` whose value is bound
  (`{ Bind(s)... }` of a string signal) or reactive (`Attr("value", …)`) is
  accepted: the value is the signal's, so keep it `true` or `false` (an empty
  text is a field error, `is not yes or no`, on a control the visitor cannot
  see). A show-password toggle
  is written in the explicit style, by hand: `<input type="password"
  name="Password" { Attr("type", …)... }/>`, with `type="password"` first.
  Inside the form's element, a component of the package it calls included,
  its constant `name` (or `f.Name` with constant parts) makes the field
  sensitive as `Field` does. With a computed name, or a `type` from
  attributes passed in (`{ attrs... }`), generation cannot tell: it prints a
  note, the 422 page carries none of the form's values for the browser, and
  only `ui.Sensitive` keeps `f.Values` from giving the password to your
  template. It rewrites
  `Field` to `ref.FormField(ctx, f, path, kind, own, hints...)`, with what the element
  tells; called outside a template, `Field` panics.
- A hint that stays on screen is named by `ui.DescribedBy`, an option of
  `Field`: `aria-describedby` names its ids first, the error's id last while
  one shows, so a screen reader reads both:

  ```templ
  <input type="password" { f.Field("Password", ui.DescribedBy("newPwHint"))... }/>
  <p id="newPwHint">At least 12 characters.</p>
  <p { f.ErrorFor("Password")... }>{ f.Error("Password") }</p>
  ```

  Several ids, `ui.DescribedBy("a", "b")`, keep their order. An id may be
  any expression (`"qtyHint-" + strconv.Itoa(i)` in a loop, a parameter); a
  constant one that is empty or holds whitespace is refused at generation,
  another panics when the page renders. Write the option inside the call of
  `Field`: `templstack generate` refuses one held in a variable, a slice
  passed as `options...` or `ids...`, and the option on a hidden input,
  which nothing describes. An `aria-describedby` written on the element
  beside `Field` stays refused (HTML keeps the first of two), with a message
  that names `ui.DescribedBy`.
- The explicit style keeps working: `name="Address.City"`, `value={
  v.Address.City }`, an error element and aria attributes of the author's
  own (`docs/bindings.md`, "Shared field components").
