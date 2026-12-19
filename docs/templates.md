# Templates

## What you write

Templates are [templ](https://templ.guide) files: `name.templ`, with
`templ Name(params) { ... }` components, `@Component()`, `{ expr }`, `if` and
`for`. This document covers only what the framework adds. For the syntax read
[templ's guide](https://templ.guide/syntax-and-usage/basic-syntax), including
[composition](https://templ.guide/syntax-and-usage/template-composition).
One page to run: `examples/counter` (state, handlers, a bound field). A
template may import `github.com/a-h/templ` itself, with no alias or as `templ`;
the generated file imports it anyway, so the import is allowed and not needed.

Template code imports the vocabulary, package `rx`, with a dot, so its names
have no prefix: `State`, `If`, `Format`, `Event`. Handlers come from package
`on`, imported by name. A plain templ expression is reactive when it reads
state (`examples/components/app.templ`):

```templ
// Counter shows a number that buttons change in the browser. Each call
// creates its own signal, so two counters on one page are independent.
templ Counter(id string, start int) {
	{{ count := State(ctx, start) }}
	<div class="counter" id={ id }>
		<p>Counter from { start }: <strong class="count">{ count.Get() }</strong></p>
		<button class="minus" { on.Click(func() { count.Set(count.Get() - 1) })... }>-1</button>
		<button class="plus" { on.Click(func() { count.Set(count.Get() + 1) })... }>+1</button>
		<button class="reset" { on.Click(func() { count.Set(start) })... } disabled?={ count.Get() == start }>Reset</button>
	</div>
}
```

`{ start }` reads no state: ordinary templ, rendered once. `{ count.Get() }`
reads a signal: the server renders it and the browser keeps it up to date
(`docs/expressions.md`).

`If(cond, a, b)` is a function, so Go evaluates both `a` and `b`:
`If(len(list) == 0, "none", list[0].Title)` panics on an empty list. Where one
side is not safe on its own, write an `if` in a function literal called in
place, `func() string { if len(list) == 0 { return "none" }; return list[0].Title }()`,
alone or inside a `Derived` (`docs/expressions.md`, "`If` evaluates both values").

## State and the render context

`State(ctx, initial)` creates a signal. `ctx` is templ's implicit
`context.Context`. `ui.Page` puts the render's context in it, so components need
no framework parameter. A signal belongs to one render: two requests never
share one, and one made elsewhere (a package variable, a cached component) is
refused when a binding uses it. `State` panics when `ctx` carries no render
context: render through `ui.Page`, or use `ui.NewContext(ctx)` in a test.
`Get()` reads and `Set(v)` writes; copies of a `Signal[T]` share one value.
`LiveState(ctx, initial)` is `State` for a value something on the page keeps
current (a restarting stream, a server event, a timer): in a layout that
stays on screen the browser's value is newer than a new render's, so the
value does not decide whether the layout stays (`docs/layouts.md`, Layouts
fed by live data). In a page, and inside any shard (a layout's too), it is
`State`.
`ui.Request(ctx)` is the `*http.Request` being rendered, or nil outside HTTP;
a page that reads it is not universal and carries `//templstack:server`
(`docs/structure.md`, "The universal rule"): layouts, error pages and shards
may read it.
The dot import brings these names: `State`, `LiveState`, `Signal`, `Derived`, `Computed`,
`Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage`, `Memory`, `StoredHandle`, `NewMemoryState`, `NewLocalState`, `NewSessionState`, `Effect`, `If`, `Format`, `Text`, `Attr`,
`Attrs`, `Join`, `Bind`, `BindGroup`, `BindAt`, `BindField`, `BindOption`,
`Lazy`, `Debounce`, `Class`, `Style`, `Append`, `With`, `Without`, `Event`,
`Ref`, `ElementRef`, `ElementByID`, `ScrollOption`, `AlignNearest`,
`AlignCenter`, `AlignStart`, `AlignEnd`, `Smooth`, `Keep`, `ConfirmLeave`,
`Dispatch`, `ParseInt`, `ParseDecimal`, `ParsedInt`; a test (`rx/exported_test.go`) keeps
the list. If your package declares one of them, as a type, function, variable
or constant, in a Go file or a template, `templstack generate` reports it once,
at the declaration (`internal/templgen/testdata/errors/collisionfiles`,
`collisionnames`); rename it, or use
the prefix instead: `import
"github.com/yspoof/templstack/rx"`, `rx.State(ctx, 0)`. Names only generated code uses live in
`github.com/yspoof/templstack/rx/ref`; Go helpers that need a referenced form import it
(`ref.BindRef(ctx, s)`).

## Shared field components

A component that renders every field of a form takes the form, an id, the
field's name and the value, and reads the error itself
(`examples/field_component/field.templ`):

```templ
templ Field(f ui.Form[SignUp], id, name, label, value string) {
	{{ eid := fieldID(id, name) }}
	<p class="field">
		<label for={ eid }>{ label }</label>
		<input id={ eid } name={ name } value={ value } { Class("input", "input-error", f.Error(name) != "")... } aria-invalid={ If(f.Error(name) != "", "true", "false") } aria-describedby={ eid + "-error" }/>
		<span id={ eid + "-error" } class="error" hidden?={ f.Error(name) == "" }>{ f.Error(name) }</span>
	</p>
}
```

`fieldID` is a Go function of the package that returns the id, or the name
for an empty id. The component declares a local, `eid`, instead of writing
its parameter (`{{ id = ... }}` stops a view: `writes parameter id: declare a
local`), and calls a function of the package, since `cmp.Or` does not
translate (`docs/expressions.md`).

Called as `@Field(signUp, "", "Email", "Email", v.Email)`, with `v` from
`signUp.Values(...)`; a nested field is named by its path,
`@Field(signUp, "signup-city", "Address.City", "City", v.Address.City)`. Each
expression that reads `f.Error(name)` captures the form and the name, so the
error text, the class and `aria-invalid` follow each submission in place, and
the server renders them for a failure without JavaScript. A generic
component, `templ Field[T any](f ui.Form[T], name string)`, works too.

In a row loop the component takes the row's field name from `f.Name`
(`examples/form_rows/app.templ`, `docs/forms.md` "Rows"); its `f.Error(name)`
then follows the error of that row's field, on the server and in place. Its
id comes from the row's key, which stays when rows are renumbered:

```templ
for i, key := range keys.Get() {
	{{ item := itemAt(v.Items, i, key) }}
	@Field(order, "item-"+Format(key)+"-description", order.Name("Items", i, "Description"), "Description", item.Description)
}
```

- Write `aria-invalid` with its value, `"true"` or `"false"`, so a screen
  reader hears the error ("ARIA states take a value" below).
- `aria-describedby` names the error element, which is always there, hidden
  while it is empty.
- The id defaults to the field's name. A page that renders one name twice,
  in two forms or a list, passes ids of its own: element ids, and with them
  the label's `for` and the `aria-describedby` link, must be unique.
- `{ f.Field(name)... }` on the input and `{ f.ErrorFor(name)... }` on the
  error element write the name, the value a failure gives back and the two
  aria attributes, set only while there is an error, with an id unique to
  the form, its instance and the field (`docs/formfields.md`). The input
  then takes no `name`, `aria-invalid` or `aria-describedby` of its own,
  and the error element no `id`. A component that takes the value as a
  parameter, as an edit form's, keeps `value={ value }`, which `Field`
  leaves alone.

The other controls take the same shape; only the element and how the value
comes back after a failure differ (`invalid` stands for
`If(f.Error(name) != "", "true", "false")`):

```templ
// A textarea: its content is the value. Bound, the generator writes the
// marker alone (BindContentRef), and the content must agree with the signal.
<textarea id={ eid } name={ name } { Bind(value)... } { Class("input", "input-error", f.Error(name) != "")... } aria-invalid={ invalid } aria-describedby={ eid + "-error" }>{ initial }</textarea>
// A select: the option equal to the value is selected.
<select id={ eid } name={ name } { Class(...)... } aria-invalid={ invalid } aria-describedby={ eid + "-error" }>
	for _, c := range choices {
		<option value={ c } selected?={ c == value }>{ c }</option>
	}
</select>
// A checkbox: checked from a bool.
<input type="checkbox" id={ eid } name={ name } checked?={ checked } { Class(...)... } aria-invalid={ invalid } aria-describedby={ eid + "-error" }/>
```

A bound select (`Signal[string]`, `selected` written by you from the initial
value; `Bind` writes no `value` on it) and a bound checkbox (`Signal[bool]`,
`checked` written by `Bind`, unless the checkbox writes its own) bind as in
"Form fields" below.

The plain options may also come in one struct, as `OptionsField` in the
same file; the form and the bound signal stay parameters of their own, as
in `examples/field_component`, whose page the browser renders.

```templ
type FieldOptions struct {
	ID    string // "" for the name
	Name  string
	Label string
}

templ OptionsField(f ui.Form[SignUp], o FieldOptions, value Signal[string]) {
	{{ eid := fieldID(o.ID, o.Name) }}
	<input id={ eid } name={ o.Name } { Bind(value)... } { Class("input", "input-error", f.Error(o.Name) != "")... } aria-invalid={ If(f.Error(o.Name) != "", "true", "false") } aria-describedby={ eid + "-error" }/>
	<span id={ eid + "-error" } class="error" hidden?={ f.Error(o.Name) == "" }>{ f.Error(o.Name) }</span>
}
```

Called as `@OptionsField(signUp, FieldOptions{Name: "Email", Label:
"Email"}, email)`. Each expression captures the field paths it reads,
`o.Name`, `o.Label` ("Field paths" in `docs/expressions.md`). A struct that
holds a form or a signal is no value the browser can build: in a page the
browser renders, the call that builds it stops the view.

- Still refused: a path through a pointer (`o *FieldOptions`: pass the struct
  by value), a field of a function result, and a field of a variable of
  another package.
- A name that is a parameter or a field is not checked at generation, as a
  constant `f.Error("Emial")` is: a name the form does not have shows no
  error.
- A handler is not a value to keep: pass it to the component as an argument
  (next section), or write it in the component on the signal or form it
  received, `<button { on.Click(func() { value.Set("") })... }>`.
- `Class` and `Style` stay a direct spread on the component's own element.

### Optional handles: a pending state a caller may not have

A shared component may read the state of a handle that some callers do not
have, such as a submit button disabled while its form or a list of rows is
busy. Two shapes work.

A handle left at its zero value. The field, or the parameter, is a handle;
a caller without one leaves it unset:

```templ
type SaveOptions struct {
	Form ui.Form[Contact]
	Rows ui.Shard1[rx.Signal[[]int]] // optional
}

templ SaveButton(o SaveOptions) {
	<button disabled?={ o.Form.Pending() || o.Rows.Pending() }>Save</button>
}
```

`@SaveButton(SaveOptions{Form: contacts})` leaves `Rows` at its zero value.
Reading the state of a zero handle is defined, and the same on the server
and in the browser: `Pending()` false, `Failed()` and a form's `Error(field)`
empty, a form's `Progress()`, `Sent()` and `Total()` zero. The server writes
the zero handle `null` in the marker's payload; the browser reads it at
rest, with no error, and the binding follows the handles that are set
(`browser/test/wire.zeroHandles.test.mjs`,
`internal/coherence/blocks/view/cases_zerohandles.templ`). Acting on a zero
handle is a mistake on both sides: a procedure's `Call`, a stream's `Each`,
a shard's or a resource's `Refresh` and a resource's `Get` panic on the
server and throw in the browser, naming it (`templstack: Refresh of a zero
ui.Shard: an options field or a variable left unset; …`); placing
`@o.Rows.Component(…)` and a zero form's `Attrs`, `Field` and `ErrorFor`
fail on the server. A form's `Reset` and `Cancel` do nothing on a zero form,
as on the server; the generator does not warn, since it cannot see which
handle a handler gets. Cost: a struct that holds handles is no value the
browser can build, so a page whose view would build `SaveOptions` is
rendered by the server, its bindings by the browser; handles as parameters
of their own work in views and blocks too, but a view holds only handles
that were created (`docs/pageviews.md`).

The pending state as a value. The component takes an `rx.Computed[bool]`
parameter, and each caller says what it is:

```templ
templ SaveButton(f ui.Form[Contact], busy Computed[bool]) {
	<button disabled?={ f.Pending() || busy.Get() }>Save</button>
}

@SaveButton(contacts, Derived(ctx, ContactRows.Pending()))
@SaveButton(contacts, Derived(ctx, false))
```

It works in views and blocks, and the component knows nothing of shards. It
costs a derived value per call, and `Derived(ctx, false)`, a deliberate
constant, draws the generator's warning `this derived value reads no state,
so it never changes; it stays a constant` (`docs/reactivity.md`): expected
here, the value is meant to stay false.

### Handlers and refs passed to a component

A component takes handlers, triggers and an element reference from its caller
in a parameter of type `templ.Attributer`, and spreads it on its own element
(`examples/components`, package `kit`):

```templ
templ Button(attrs templ.Attributer, label string, busy Signal[bool]) {
	<button type="button" { Class("btn", "btn-busy", busy.Get())... } { attrs... }>{ label }</button>
}

// caller, in any package:
@kit.Button(on.Click(func() { count.Set(count.Get() + 1) }), "Add", saving)
@kit.Dialog(Join(dlg.Attr(), on.Close(func() { open.Set(false) }))) { ... }
```

- A function of `on` (also inside `on.Window` and `on.Document`), a trigger
  and a ref's `Attr()` stand as a direct argument of the component call, or of
  `Join` when that `Join` is itself a direct argument or a direct spread.
  Anywhere else (a variable, a field, a slice, a return value, another
  function) they stay refused, as before.
- `Join(parts...)` gives the attributes of every part in order; a nil part
  adds nothing, and `Join()` forwards nothing. A nil `templ.Attributer` fails
  the render in templ's runtime, so pass `Join()`, not `nil`.
- The handler is translated where the caller writes it: it captures the
  caller's signals and writes the same marker as a direct spread. A component
  may pass its parameter on, `@Inner(attrs)`; one that never spreads it
  renders, and neither the handler nor the signals it captures are in the
  page: the marker and its signal table entries are written where templ
  renders the spread. Spread it on one element: on two, both carry the same
  markers.
- Caller and component may handle one event on one element: both run, in the
  order their spreads stand on the element.
- A ref names one element, and HTML keeps the first of two `data-ts-ref`
  attributes. A component with a ref of its own joins it with what it is
  given, `<dialog { Join(own.Attr(), attrs)... }>`: two refs then fail the
  render. Two separate spreads that each carry a ref are not caught at run
  time: the generator warns on an element that spreads its own ref's `Attr()`
  next to a value that may carry one: a parameter or variable, a call of the
  application that returns attributes, or another ref's `Attr()`. A form's
  `Attrs()`, the framework's own attribute calls (`Attr`, `Attrs`, `Bind` and
  its forms, `Keep`, `ConfirmLeave`, the handlers and triggers of `on`) and a
  `templ.Attributes{...}` literal carry none, so they do not warn.
- A ref whose methods the element lacks (`ShowModal` on a `<div>`) does
  nothing, logged once in development mode (`docs/refs.md`).
- The element may have `Class` or `Style`, as the `Button` above. They write
  the whole `class` or `style`, and HTML keeps the first of two, so the
  forwarded value must carry neither: when it holds `class` beside `Class`
  (or `style` beside `Style`, names in any case), the render fails, naming
  the element and the attribute. Pass classes as a component parameter and
  give them to `Class`, or set them on an element around it. A
  `templ.Attributes{...}` literal written there is checked at generation.
- Refused as arguments: `Bind`, `BindGroup`, `BindAt` and `BindField`, whose
  form depends on the element they are spread on; a form's `Attrs()`, which
  needs its `<form>`; `ConfirmLeave` and `Keep`; `Class` and `Style`, which
  depend on the static classes or declarations of the element they are spread
  on. Pass the signal and spread them in the component, beside the forwarded
  value.

## Reactive text and attributes

A `{ expr }` that reads state is reactive: when a signal it reads changes, the
browser runs the expression again and replaces the text. The result is a
`bool`, `int`, `float64` or `string`, shown in its text form (see
`docs/expressions.md`). A reactive `{ f }` of a float prints the shared text
form; a static one prints templ's formatting. `Format(f)` gives the shared form,
also in a reactive expression: `Format(pct.Get()) + "%"`
(`internal/transpile/testdata/api/state.go`).

White space around a reactive `{ expr }` is templ's: the page has a space
wherever templ writes one for a plain expression (`<p>Total: { n.Get() }</p>`,
`{ a.Get() } { b.Get() }`, also last in an `if`, `for` or `switch` body), and
the browser replaces only the text between the markers, so it stays. Write
`{ " " }` only where templ itself writes no space, such as between text and a
component call on the next line.

An attribute expression that reads state follows it as well:
`<input value={ name.Get() }/>`, `<p hidden?={ !open.Get() }>Details</p>`.

For a boolean attribute write `name?={ expr }`: the attribute is present when
the value is true. A plain `name={ boolExpr }` is templ's and writes the text
`true` or `false`; the generator warns when it reads state. Any other value is
written as its text form, escaped. For `value`, `checked` and `selected` the
browser also sets the live state, keeping the cursor of an input.

ARIA states take a value. An `aria-*` attribute is no boolean HTML attribute:
WAI-ARIA reads an empty value as the default, false or undefined, so
`aria-disabled?={ true }` announces a usable control and
`aria-busy?={ x.Pending() }` never tells that work is under way. Write the
value: `aria-busy={ strconv.FormatBool(x.Pending()) }` for `"true"` or
`"false"`, `aria-current={ If(n == current, "page", "false") }` for a token.
Both follow state in the browser as on the server; the generator warns about
`aria-NAME?={ ... }`, about `aria-NAME` written bare (`<span aria-hidden>`:
write `aria-hidden="true"`) and, in a `templ.Attributes` literal written in
the template (spread, or passed to a component), about an `aria-*` key whose
value is `true`, `false` or an expression that is a `bool` by its operator
(`!`, a comparison, `&&`, `||`): write the string too, `"aria-modal": "true"`
or `"aria-busy": strconv.FormatBool(x.Pending())`, since templ writes the bare
name for a `bool` true and nothing for false. A `templ.Attributes` built in Go
(a variable, a function's result) is not read.

templ escapes `&`, `<`, `>`, `'` and `"` in text and attribute values but
writes a carriage return as it is, and an HTML parser reads it, alone or in a
CRLF pair, as a line feed: a value holding one shows changed in the server's
HTML, while the same value in a signal stays exact in the browser.

In URL attributes (`href`, `src`, `action` and the others listed in
`docs/security.md`) a reactive value that
is not relative and not `http`, `https`, `mailto` or `tel` is written as `#` by
the server, which templ then checks by its own rules (it writes what it refuses
as `about:invalid#TemplFailedSanitizationURL`). The browser applies the same
two passes on an update and keeps the server's value on the first run. A `srcset` cannot be
reactive: write it statically or bind `src`. The generator rewrites
these forms to explicit calls you may write: `@Text(expr)`, `{ Attr("name",
expr)... }`, `{ Attrs(...)... }`. A reactive `src` on `script`, `iframe` and
`embed`, `href` on `link` and `base`, `data` on `object`, and `href` or
`xlink:href` on a `script` are refused where the element is known: the address
of code or of a document the page embeds must be constant.

Refused as reactive attribute names: `srcdoc`, `to`, `from`, `values` and `by`
(they load a document or set an animation target), names starting with `on`
(write a handler), `class` and `style` (write `Class` and `Style`, a direct
spread on an element) and `data-ts-*`, reserved for the framework, also as a
plain attribute. An expression outside the vocabulary, or of a type with no
text form, is an error at its position.

`if`, `for` and `switch` whose header reads state are rendered again in the
browser when it changes (`docs/structure.md`); one whose body the browser
cannot render stays rendered once, and `templstack generate` warns "reads
state but is rendered once on the server" with the construct that stops it,
and names shards (`docs/shards.md`). Outside such a block it warns for
`class={ ... }` and `style={ ... }` that read state. See `docs/reactivity.md`,
and `docs/security.md` for safety.

## Event handlers

There is one way to bind an event: spread a function of package `on`, one per
standard element event, on the element: `on.Click`, `on.DblClick`,
`on.Input`, `on.Change`, `on.Submit`, `on.KeyDown`, `on.KeyUp`, `on.Focus`,
`on.Blur`, `on.PointerDown`, and so on: the editor completes after `on.`, and a
misspelled event is a compile error. The handler is a function literal or a
shared function of the component, of type `func()` or `func(Event)`, which
the constraint `on.Handler` checks: `{{ choose := func() { ... } }}` once, then
`on.Click(choose)` on one element and `on.KeyDown(choose, on.Keys("enter"))` on
another ("Shared handler functions" in `docs/handlers.md`). It runs in the browser
each time the event fires, never on the server (`go build` still checks it).
Its body follows the vocabulary of `docs/expressions.md`. An `Event` has
`e.Value()`, the element's value (`string`), `e.Checked()`, its checked state
(`bool`), `e.Key()`, the key of a keyboard event (`string`), and `e.Detail()`,
the detail of an event of the application (`string`); each is empty or false
if there is none. `e.PreventDefault()` is a statement that cancels the event's
default action (`docs/expressions.md`). The event is a snapshot taken when it fires, of the
element the handler is on. Import `on` by name, not with a dot; it works only
as a direct spread on an element. Two handlers of one event on one element
both run, in spread order. With both `Bind` and a handler for `input` or `change` on an element, the
handler always sees the signal already updated, whatever the order. So does a
`click` handler on a bound checkbox or radio button. If other code cancels the
click (`preventDefault`), a handler that read the signal during the click saw the
clicked value, which is put back afterwards: signal and box agree.
An event of the window or the document, such as `popstate` or `visibilitychange`,
is bound with `on.Window` or `on.Document`: see
[Window and document events](handlers.md#window-and-document-events) in
`docs/handlers.md`.

A custom event is `on.Event("my-event", handler)`. Its name is used as written;
one with an upper-case letter or `-`, `:` or `.` is always bound. A lower-case
name with none of those is checked: if it is within two edits of a standard
event, the generator refuses it as a typo; any other is bound as written, with the warning
`event "x" is not a known event; if it is a standard event of elements, report it; binding it as written`,
because it may be a standard event the generator does not know yet.
The generator also refuses a standard event, one that fires on the window or
the document, and a name with a space or one of ``" ' ` < > / = &``
(`testdata/errors/events`, `ondot`, `oldhandlers`):

```
event "keyDown" is a standard event: use on.KeyDown
unknown event "clcik"; did you mean on.Click?
event "popstate" fires on the window, not on an element: write { on.Window(on.PopState(func() { ... }))... }
import github.com/yspoof/templstack/on by its name, not with a dot: as bare names its functions Click, Input, Change, ... would meet the names of this package; write import "github.com/yspoof/templstack/on" and on.Click(...)
undefined: On
	a handler is now a function of package github.com/yspoof/templstack/on, spread on the element: { on.Click(func() { ... })... }, or { on.Event("my-event", func() { ... })... } for a custom event
```

`python3 -I internal/templgen/migrate/on_form.py FILES` converts older forms
(`onclick={ On(f) }`, `{ On("click", f)... }`, `OnClick`, `OnEvent`) and adds the
import; any other `on...` attribute is templ's own script and stays. It writes
nothing, and reports, when it cannot place the import, the file imports
`github.com/yspoof/templstack/on` under another name, or the file uses `on` as a name.

Options follow the function: `on.Submit(f, on.Prevent)`,
`on.KeyDown(f, on.Keys("ctrl", "s"), on.Prevent)`, `on.Click(close, on.Outside)`,
`on.Input(f, on.Debounce(300*time.Millisecond))`. See
`docs/handleroptions.md`.

Triggers run a handler for what is not an event: `on.Visible(f)` when the
element enters the viewport, `on.SizeChange(func(w, h int) { ... })` when its
size changes, `on.Interval(5*time.Second, f)` while it is in the page,
`on.Leave(f)` when the visitor leaves the page, `on.Mount(f)` once when the
element is first bound (`docs/triggers.md`).

A handler acts on an element through a ref: `{{ field := Ref(ctx) }}`,
`<input { field.Attr()... }/>`, `on.Click(func() { field.Focus() })`
(`docs/refs.md`), or on an element of another shard through
`ElementByID("loadButton").Focus()`.

## Form fields

`{ Bind(signal)... }`, spread into a field, binds it to a signal in both
directions. The browser picks the binding by the element and the signal's type:
a text input, textarea or select with a `Signal[string]`, a checkbox with a
`Signal[bool]`, a number or range input with a `Signal[int]` or
`Signal[float64]`, a `<details>` with a `Signal[bool]` (its open state). Number
text that does not parse leaves the signal unchanged.
A number or range input also binds a `Signal[string]`, which holds the text the
browser reports, `""` while it is not a number: what the form will submit, for
`rx.ParseDecimal` to read (`docs/functions.md`). When the control corrects what
is written to it (a range input moves a value into `min`, `max` and `step`, and
the empty text becomes its default), the signal follows what it shows, unless
it shows an optimistic value. The server writes `value` (the text form) or `checked`; on a textarea, a select
or an input that writes its own `value`, no `value` attribute, and on a checkbox
that writes its own `checked`, no second one. A `value` or `checked` inside a
conditional attribute, or written `checked?={ ... }`, is not the field's own.
A Go helper cannot see the element: on those it returns `ref.BindContentRef`
instead of `ref.BindRef`, and on a `<details>` it wraps the binding in
`ref.OpenRef`. `BindGroup(signal, value)` binds a radio button to a
`Signal[string]`; it writes the button's `value` and `checked`, and
generation refuses a `value` or `checked` attribute written on the element
beside it, also a conditional or `?=` one; a spread (`{ attrs... }`, and a
reactive attribute, which becomes one) is not checked. From `examples/fields/app.templ`:

```templ
{{ name := State(ctx, "Ada") }}
{{ note := State(ctx, initialNote) }}
<input type="text" class="name" { Bind(name)... }/>
<textarea class="note" { Bind(note)... }>{ initialNote }</textarea>
<input type="checkbox" class="news" { Bind(news)... }/>
<input type="number" class="age" { Bind(age)... }/>
<input type="range" class="volume" min="0" max="1" step="0.25" { Bind(volume)... }/>
<select class="color" { Bind(color)... }>
	for _, c := range []string{"red", "green", "blue"} {
		<option value={ c } selected?={ c == initialColor }>{ c }</option>
	}
</select>
```

A number control corrects a value to fit it, and the signal follows what it
shows: an `<input type="range">` clamps the signal bound to it to its `min`
and `max` and rounds it to its `step` (`browser/model.js`), also a value
another control set and the value the page renders with. A second control
bound to the same signal, a number field, say, cannot hold a value outside
the range: bind it to a signal of its own when the server is to refuse such
a value.

On a `<details>` the server writes `open` while the signal is true, and the
signal follows every toggle, whoever made it: the visitor, the browser closing
the others of a `name` group, a script, a handler's `Set` (`examples/toggles`).
Give each `<details>` of a `name` group its own signal: with one shared signal
the browser's closing of the others writes false back, and the group ends
closed. `BindField` and `BindAt` bind it to a `bool` field the same way. The
generator refuses another type there, and `Lazy` and `Debounce`. Prefer it to
`open?={ more.Get() }`: a one-way attribute is written again at every render
and closes a panel the visitor opened, while a bound one keeps what the visitor
chose, and still lets code close it (`more.Set(false)`) or open it when a field
inside shows an error (`more.Set(true)`). Do not also set the signal in a click
handler on the `<summary>`: the click already toggles the element.

```templ
<details { Bind(more)... }>
	<summary>Advanced</summary>
	<button type="button" { on.Click(func() { more.Set(false) })... }>close</button>
</details>
```

A script of your own that writes a bound field (an input mask, a custom select
over a hidden `<select>`) sets the property and dispatches the event the
binding listens for: `input` or `change` after setting `value` on a text input,
textarea or select; `input` on a number or range input; `change` after setting
`checked` on a checkbox or radio button; nothing after setting `open` on a
`<details>`, whose `toggle` the browser fires. With `Lazy` the signal waits for
`change`; with `Debounce`, `input` writes after the delay and `change` at once.
A write from the signal into the field sets the property and dispatches no
event, and there is no hook for a script to observe it (the runtime events
`templstack:shard` and `templstack:error`, `docs/reference.md`, do not report
it): a script that must
reformat after a signal change sees only the changes it is told about, such
as an application event a handler dispatches with `Dispatch` beside its `Set`
(`docs/handlers.md`). `browser/test/runtime.model.script.test.mjs` checks each
case.

`Bind(q, Debounce(300*time.Millisecond))` and `Bind(q, Lazy)` make the write
to the signal wait while the field shows the typing
(`docs/handleroptions.md`).

### A bound select or textarea

A binding on a `<select>` or a `<textarea>` writes only the binding, for
`Bind`, `BindAt`, `BindField` and `f.Field` alike: the first paint, and a page
without script, show what the markup says, so a select without `selected`
shows its first option whatever the signal or the row holds. Write
`selected?={ ... }` on each option, and the textarea's content between its
tags, yourself, from the value the binding starts with; when the page starts,
the browser writes the signal's value into the field, and the two agree. On an
input the binding writes `value`, and on a checkbox `checked`, itself. A
`<select multiple>` cannot be bound. Reactive text is not allowed between a
textarea's tags, so do not read the signal there. In a keyed row:

```templ
for _, row := range rows.Get() {
	<select { BindAt(rows, row.Key, "Kind")... }>
		<option value="book" selected?={ row.Kind == "book" }>book</option>
		<option value="film" selected?={ row.Kind == "film" }>film</option>
	</select>
}
```

### A field of a row, by key

A list of rows is a signal of a slice of structs. `BindAt(rows, key, "Field")`
binds a field to one field of the row whose `Key` field equals `key`:

```templ
for _, row := range rows.Get() {
	<input type="number" step="0.01" { BindAt(rows, row.Key, "Price")... }/>
	<input type="checkbox" { BindAt(rows, row.Key, "Done")... }/>
}
```

- The row is found by its `Key`, never by its position, so the binding stays
  on its row when rows are added, removed or renumbered. The first row with
  the key counts. `Key` is an `int` or a `string` (or a named type of one) and
  `key` has the same type: `BindAt(rows, ID(1), "Price")` for `Key ID`.
- The field is a field of the row of type `string`, `bool`, `int` or `float64`,
  or a named type of one, other than `Key`; an embedded field, and a field
  promoted from one, is not bound. The elements, the options (`Lazy`,
  `Debounce`) and the parse rules are those of `Bind` for a signal of the
  field's type, with the pairs above (`string` on a number or range input
  too).
- A write replaces that one row in a new slice and sets the signal, so every
  reader of the signal runs as after any `Set`. A key that no row has shows the
  field's zero value, and what is written to it is dropped: the browser's
  console says so once in development mode. Keep a row per key in the signal.
- The server writes `value` (or `checked`) from the row in the signal; on a
  select or a textarea nothing but the binding ("A bound select or textarea"
  above). The
  marker `data-ts-model` holds the signal, the key and the field's name:
  `[SIGNAL, KEY, FIELD]`. Write no `value` of your own on an input bound this
  way: the generator would write the marker alone and two sources would
  disagree.
- `templstack generate` checks the call: the first argument is a signal of a
  slice of structs, the row has a `Key` of the key's type, and a constant field
  name is a field of the row, not `Key`, of a type `Bind` takes. A field named
  by a variable is checked when the template renders, as `f.Name` is. A Go
  helper calls `ref.BindAtRef(ctx, rows, key, field)`, or
  `ref.BindAtContentRef` for a textarea, a select, an input that writes its own
  `value` and a checkbox that writes its own `checked`.

`examples/form_rows` binds the quantity and the price of each row this way
(`docs/forms.md`, "Rows").

### A field of a struct

A dialog of several values keeps them in one signal of a struct.
`BindField(s, "Field")` binds a field to one field of the struct `s` holds,
with no handler per field:

```templ
{{ car := State(ctx, Car{Model: "Golf", Year: 2020}) }}
<input type="text" { BindField(car, "Model")... }/>
<input type="number" { BindField(car, "Year", Lazy)... }/>
<p>{ car.Get().Model } { car.Get().Year }</p>
```

- The field is one the struct declares itself, of type `string`, `bool`, `int`
  or `float64` or a named type of one, as for `BindAt`. The elements, the
  options and the parse rules are those of `Bind` for a signal of the field's
  type.
- A write sets the signal to a copy of the struct with that one field
  changed: the other fields keep their values and every reader of the signal
  runs once. The form field shows the signal's value when anything else sets
  it.
- The server writes `value` (or `checked`) from the struct; the marker holds
  the signal and the field's name in a list: `[SIGNAL, [FIELD]]`.
- `templstack generate` checks that the signal holds a struct and that a
  constant field name is a field it binds, with `BindAt`'s messages, naming
  `BindField`. A Go
  helper calls `ref.BindFieldRef(ctx, s, field)`, or `ref.BindFieldContentRef`
  where `Bind`'s helper is `ref.BindContentRef`.

`examples/fields` binds two fields of a `Car` signal this way.

## Calling the server from a handler

A handler calls a procedure, a server function, with `p.Call(args)`: declaring
them (`ui.NewProc0` to `NewProc3`), the types that travel (scalars, structs,
slices), `Pending()` and `Failed()`, the request checks and the call on the
wire are in `docs/server.md`. In a template it reads like any handler
(`examples/procedures/app.templ`):

```templ
<input type="text" class="name" placeholder="Your name" { Bind(name)... }/>
<button class="greet" { on.Click(func() { answer.Set(greet.Call(name.Get())) })... } disabled?={ greet.Pending() }>Greet</button>
<p class="answer">{ answer.Get() }</p>
```

## Where reactive text is not allowed

The browser's HTML parser moves or shows reactive text's comment markers in
some places. The generator refuses a reactive `{ expr }` inside `textarea`,
`title`, `xmp`, `plaintext`, `iframe`, `noembed`, `noframes`, `noscript`,
`script` and `style`, and directly inside `table`, `thead`, `tbody`, `tfoot`,
`tr`, `colgroup` and `select`. Use `<td>{ n.Get() }</td>`. A component called
inside one of the first eight renders its reactive text as plain text; content
there that calls no component is generated as templ generates it.

## Generating

`templstack generate [directory...]` replaces `templ generate`. It writes
`name_templ.go` beside each `name.templ`, with the JavaScript of the reactive
expressions inside. A template's file name may use letters, digits, `-`, `_`,
`.` and `~`; any other character is an error, in route trees and outside them.
Commit the generated files; building then needs only
`go build`. Plain `templ generate` skips the translation, and its pages fail at
run time. Errors carry the `.templ` position (`docs/dev.md`). templ's editor
plugins and `templ fmt` work unchanged.

## Serving a page

With routing (`docs/routing.md`) the generated `Handler()` does all of this.
For a single page, mount the files and the page, as `ui/render_test.go` and
`browser/e2e/navigate_e2e_test.go` do (call `ui.RegisterPages` for in-place links):

```go
mux := http.NewServeMux()
mux.Handle(ui.AssetsPath, ui.Assets())
mux.Handle("GET /{$}", ui.Page(func(r *http.Request) templ.Component {
	return Home()
}))
```

Keep the page's template out of a file named `app.templ`: that name marks the
root of a route tree, and `templstack generate` then fails with "the root
package declares Handler, which the generated routes_templstack.go declares or
imports: rename it", since your own `Handler()` is in the same package
(`examples/single_page/` uses `page.templ`).

The document component loads the runtime with `@ui.Scripts()` in its `<head>`,
as the layout in `examples/routing/app.templ` does. The examples' layouts also carry
`<link rel="icon" href="data:,"/>` there: without an icon link Chrome requests `/favicon.ico` and
logs the 404 as a console error. `ui.Page` renders into memory and
sends only on success: a failed or panicking render gives 500 and none of the
page (a route page gives the error page with 500: `docs/routing.md`).
`ui.NotFound(c)` gives status 404.
`ui.Assets()` serves the runtime and every reactive expression's JavaScript.

## Title and description

`@ui.Head()` sets the document's title and descriptive metadata from any page,
layout or error page (`ui/pagehead.go`, `examples/page_head/about.templ`):

```templ
@ui.Head() {
	<title>About · Page head</title>
	<meta name="description" content="A page with a title and a description of its own."/>
}
```

In a page render it writes nothing where it stands. Its children render with
the render's context, values escaped as anywhere else, and once the whole page
has rendered they go into the head region: at the end of the document's head,
between `<!--ts^ TOKEN-->` and `<!--/ts^ TOKEN-->`. The head's own `title` and
descriptive `meta` elements move there too, so a page with `@ui.Scripts()` has
its title at the end of the head. The text and the head digest stay as they
were. A Go page function, which has no template to give `ui.Head` children,
writes `ui.Wrap(ui.Head(), c)`:

```go
func about() templ.Component {
	head := templ.Raw(`<title>About</title><meta name="description" content="About us"/>`)
	return templ.Join(ui.Wrap(ui.Head(), head), aboutBody())
}
```

The first argument of `ui.Wrap` is the component that renders with the second
as its children, the way a layout renders a page, so `ui.Head()` is the outer
and `head` is the content it puts in the document's head. `aboutBody` is your
component for the rest of the page. `templ.Raw` writes its text unescaped: use
it only for text you wrote, and for a value from a request write the head in a
`.templ` file as above.

Each `ui.Head` is one block, in render order. A block replaces every earlier
element with a key it holds and keeps its own repeats (two `og:image`); the
document keeps one `title`, the last one rendered. Keys: `title`; a `meta`'s
`name`, else its `property`, else its `itemprop`; a `link`'s `rel` tokens; in
ASCII lower case, without surrounding white space. The head's own `title` and
descriptive `meta` are the earliest block. A `link` written directly in the
head stays where it is. So a layout's `ui.Head` in its head, before
`{ children... }`, holds defaults the page overrides
(`examples/page_head/app.templ`); one after `{ children... }` overrides the page
(`TestPageHeadPrecedence`, `ui/pageheadregion_test.go`).

An element that replaces another does not take its place: the replaced one is
removed and the new one is written after every element that stays. A layout
with `title` then `description`, and a page with only a `title`, give:

```html
<meta name="description" content="Layout's description"/><title>Page title</title>
```

An error page's `title` likewise lands after the layout's description. The
page `/team` of `examples/page_head/` shows it.

`ui.Head` may hold only `title`, `meta` elements the head digest leaves out
and `link` elements that load no stylesheet (`canonical`, `alternate`), with
white space and comments between them, which are dropped. Anything else fails
the render, which gives 500 and the error page, with a message that names it:
a stylesheet, a script, a `base` or a behavior `meta` (`http-equiv`,
`viewport`) counts toward the head digest and belongs in the layout's head;
a data block (`<script type="application/ld+json">` or `application/json`,
structured data) belongs in the page's body, since a head that differs from
page to page makes every navigation a document load
(`docs/migrationrecipes.md`, 3.21 "Structured data (JSON-LD)"); another
element, text, or an unclosed tag or comment is not allowed; a reactive value
is refused, since the head does not update it. `ui.Head` inside
a shard, inside another `ui.Head`, or in a document without a head element, or
with a head the server cannot read (an unclosed comment, text in the head),
fails the render too (`ui/pagehead_test.go`). Outside a page render, as in a
component's unit test, it writes nothing. Attribute values are read as the
browser reads them, character references decoded: `rel="&#115;tylesheet"` is
a stylesheet and refused. A `<template>` in the head is left whole: a `title`
or `meta` inside it stays there and is not moved to the region.

## Limits of this version

- An `if`, `for` or `switch` whose header reads state is rendered again in
  the browser (`docs/structure.md`). One whose body holds a construct the
  browser cannot render runs once, on the server, with a warning: to change
  what it shows, re-render that part from the server with a shard
  (`docs/shards.md`).
- templ is version 0.x, pinned in `go.mod`.
