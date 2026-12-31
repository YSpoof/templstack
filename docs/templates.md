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
`Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader`, `StoredHandle`, `NewMemoryState`, `NewBroadcastState`, `NewLocalState`, `NewSessionState`, `QueryHandle`, `SnapshotHandle`, `NewQueryState`, `NewQueryFlagState`, `NewSnapshotState`, `Effect`, `If`, `Format`, `Text`, `Attr`,
`Attrs`, `Join`, `Bind`, `BindGroup`, `BindAt`, `BindField`, `BindOption`, `OptionValue`,
`Lazy`, `Debounce`, `Class`, `Style`, `Append`, `With`, `Without`, `Event`,
`Ref`, `ElementRef`, `ElementByID`, `ScrollOption`, `AlignNearest`,
`AlignCenter`, `AlignStart`, `AlignEnd`, `Smooth`, `Keep`, `ConfirmLeave`,
`DetailOf`, `Dispatch`, `ParseInt`, `ParseDecimal`, `ParsedInt`; a test (`rx/exported_test.go`) keeps
the list. If your package declares one of them, as a type, function, variable
or constant, in a Go file or a template, `templstack generate` reports it once,
at the declaration (`internal/templgen/testdata/errors/collisionfiles`,
`collisionnames`); rename it, or use
the prefix instead: `import
"github.com/yspoof/templstack/rx"`, `rx.State(ctx, 0)`. Names only generated code uses live in
`github.com/yspoof/templstack/rx/ref`; Go helpers that need a referenced form import it
(`ref.BindRef(ctx, s)`).

Write the arguments of a marker of `rx` or `on`, and of `State`, `LiveState`,
`Query`, `QueryFlag`, `Snapshot` and the storage signals, in the call, where
`templstack generate` reads them: one call that returns them all
(`Derived(pair(ctx))`, `State(seeded(ctx))`, `Query(args(ctx))`) is refused:
`State` and `LiveState` in a template's body, the others anywhere in a `.templ`
file, its Go functions included. A `.go` file is not checked (`docs/reference.md`, "What stops").

## Shared field components

A component that renders every field of a form, with its error, and the
options struct it may take are in `docs/bindings.md`, "Shared field
components". The two sections below apply to any shared component.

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
default action (`docs/expressionhandlers.md`). The event is a snapshot taken when it fires, of the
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

Binding a field to a signal (`Bind`, `BindGroup`, `BindAt`, `BindField`), the
bound select and textarea, and the field of a row or of a struct are in
`docs/bindings.md`.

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
page (a route page gives the error page with 500: `docs/errorpage.md`).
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
