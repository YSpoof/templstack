## ADDED Requirements

### Requirement: Attributes forwarded to a component
A handler of package `on` (wrapped or not), a trigger and a ref's `Attr()`
SHALL be accepted, besides a direct spread, as a direct argument of a
component call, and of a `Join` that is itself a direct argument of a
component call or a direct spread. Anywhere else they SHALL stay an error
that also names this place. The handler SHALL be translated at the caller,
with the caller's signals as captures, into the marker of a direct spread.

#### Scenario: Handler passed to a component
- **WHEN** a template writes `@Button(on.Click(func() { count.Set(count.Get() + 1) }), "Add")` and `Button` writes `<button class="btn" { attrs... }>`
- **THEN** generation succeeds, and the button's marker equals the marker of `<button { on.Click(func() { count.Set(count.Get() + 1) })... }>` written at the call

#### Scenario: Ref and trigger joined
- **WHEN** a template writes `@Dialog(Join(dlg.Attr(), on.Close(func() { open.Set(false) })))`
- **THEN** generation succeeds, and the dialog element carries the ref and the close handler

#### Scenario: Component of another package
- **WHEN** the component is declared in another package than its caller
- **THEN** generation succeeds and the page renders the caller's marker on the component's element

#### Scenario: Component passing the value on
- **WHEN** a component writes `@Inner(attrs)` with its own parameter `attrs`
- **THEN** generation succeeds and `Inner`'s element carries the caller's markers

#### Scenario: Handler kept in a variable
- **WHEN** a template writes `{{ h := on.Click(func() {}) }}` and `@Button(h)`
- **THEN** generation fails at the call of `on.Click`, saying a handler is a spread on an element or passed to a component as an argument

#### Scenario: Join outside a component call
- **WHEN** a template writes `{{ a := Join(on.Click(func() {})) }}`
- **THEN** generation fails at the call of `on.Click`

#### Scenario: Signal of another render
- **WHEN** a caller forwards a handler whose function captures a signal created by another render
- **THEN** the render fails as it does for a direct spread, and a caller and component of one page render pass

### Requirement: Forms that stay on their element
A form's attributes, `ConfirmLeave`, `Keep`, `Class` and `Style` SHALL stay
refused as arguments of a component call and of `Join`, with their existing
messages. `Bind`, `BindGroup`, `BindAt` and `BindField` SHALL be refused
there, saying their form depends on the element. A component SHALL take
forwarded attributes as a `templ.Attributer` parameter spread with
`{ attrs... }`; passing it on, `@Inner(attrs)`, needs no check.

#### Scenario: Binding passed to a component
- **WHEN** a template writes `@Field(Bind(name))` or `@Field(Join(BindGroup(name, "a")))`
- **THEN** generation fails at the binding, saying it cannot be passed to a component

#### Scenario: Class passed to a component
- **WHEN** a template writes `@Button(Class("btn", "busy", busy.Get()))`
- **THEN** generation fails with the existing message of `Class`

### Requirement: Joined attribute lists
`Join(parts ...templ.Attributer) templ.Attributer` of package `rx` SHALL
return the attributes of every part in order. A nil part SHALL add nothing.
Two element references among the parts SHALL fail the render, naming both.

#### Scenario: Order of the parts
- **WHEN** `Join(a, b)` is spread on an element
- **THEN** the attributes of `a` stand before those of `b`

#### Scenario: Nil part
- **WHEN** `Join(nil, on.Click(fn))` is rendered
- **THEN** the element carries the click marker alone

#### Scenario: Two references
- **WHEN** `Join(own.Attr(), attrs)` is rendered and `attrs` holds another ref's `Attr()`
- **THEN** the render fails, naming both refs

### Requirement: Warning for a ref beside a forwarded value
The generator SHALL warn on an element that spreads a ref's `Attr()` next to
a spread that is no marker call, saying a ref in that value would be dropped
and naming `{ Join(own.Attr(), attrs)... }`.

#### Scenario: Own ref beside attrs
- **WHEN** a component writes `<dialog { own.Attr()... } { attrs... }>`
- **THEN** generation succeeds with a warning at `own.Attr()` that names `Join`

#### Scenario: Joined or alone
- **WHEN** a component writes `<dialog { Join(own.Attr(), attrs)... }>`, or an element spreads only one of the two, or the ref beside a handler
- **THEN** generation succeeds without that warning

### Requirement: Forwarded markers on the component's element
A forwarded marker SHALL behave as the same marker spread directly on that
element. When the caller and the component handle one event on one element,
both handlers SHALL run, in the order their spreads stand on the element. A
ref whose methods the element lacks SHALL do nothing, logged once in
development mode, as for a direct spread. A component that never spreads its
parameter SHALL render, and the forwarded handler SHALL not exist in the page.

#### Scenario: Caller and component handle one event
- **WHEN** a component writes `<button { attrs... } { on.Click(fn)... }>` and the caller forwards `on.Click(g)`
- **THEN** a click runs `g`, then `fn`

#### Scenario: Parameter never spread
- **WHEN** a component ignores its `templ.Attributer` parameter
- **THEN** the page renders and has no marker of the forwarded handler

#### Scenario: Caller's ref opens the component's dialog
- **WHEN** a caller forwards `dlg.Attr()` and `on.Close(func() { open.Set(false) })` to a `Dialog` component and a handler of the caller calls `dlg.ShowModal()`
- **THEN** the component's dialog opens, and closing it sets `open` to false

### Requirement: Forwarded marker built at the spread
A forwarded handler or trigger SHALL encode its captures, and record them in
the page's signal table, only when its spread is rendered; the check of its
captures, a signal of another render among them, SHALL stay where the caller
writes it. A signal that only markers never spread capture SHALL not reach
the page.

#### Scenario: Signals of a handler never spread
- **WHEN** a caller forwards `on.Click(func() { note.Set("read") })` to a component that writes `if show { <button { attrs... }> }`, no other marker captures `note`, and the page renders with `show` false
- **THEN** the page's signal table has no entry for `note`; with `show` true it has one

## MODIFIED Requirements

### Requirement: Event handler
An event SHALL be bound in one way, a function of package
`github.com/yspoof/templstack/on`, imported by name, spread on the element:
`{ on.Click(fn)... }`, directly or forwarded through a component. `fn` SHALL be a function literal or shared function
of type `func()` or `func(Event)`, run in the browser each time the event
fires on the element.
It SHALL never run on the server and SHALL still be type-checked when the
application is built. It MAY call a procedure of any package.

#### Scenario: Click handler
- **WHEN** `<button { on.Click(func() { count.Set(count.Get() + 1) })... }>` is clicked twice with `count` holding `0`
- **THEN** `count` holds `2` and the handler never ran during the server render

#### Scenario: Handler taking the event
- **WHEN** `<input { on.KeyDown(func(e Event) { last.Set(e.Key()) })... }/>` receives the key `Enter`
- **THEN** `last` holds `Enter`

#### Scenario: Procedure of another package
- **WHEN** a handler calls `store.Save.Call(name.Get())` where `Save` is a procedure declared in package `store`
- **THEN** the handler calls that procedure in the browser

#### Scenario: Shared function as the handler
- **WHEN** a template declares `{{ reset := func() { count.Set(0) } }}` and writes `<button { on.Click(reset)... }>`
- **THEN** the handler's generated entry equals the entry of `on.Click(func() { count.Set(0) })`

### Requirement: One handler form
A function of `on` outside a direct spread on an element and outside the
forwarding places (Requirement: Attributes forwarded to a component) SHALL be
an error at generation, and a dot import of `on` SHALL be refused. `rx.On`, `Do`,
`OnEvent`, `OnClick`, `OnInput`, `OnChange` and the attribute form with a
wrapper (`onclick={ ... }`) SHALL NOT exist. The generated form `OnRef`
SHALL stay for Go helpers.

#### Scenario: Handler outside a spread
- **WHEN** a template writes `{{ h := on.Click(func() {}) }}`
- **THEN** generation fails at the call, saying a handler is a spread on an element or passed to a component as an argument

#### Scenario: Dot import of on
- **WHEN** a template file has `import . "github.com/yspoof/templstack/on"`
- **THEN** generation fails at the import, saying `on` is imported by name

### Requirement: Window and document handlers
`on.Window(h)` and `on.Document(h)` SHALL bind the handler `h`, a call of a
handler function of package `on` written inside the wrapper, to the window or
the document of the page, when the wrapper is spread directly on an element
or forwarded to a component.
`on.Window(on.Event(name, fn))` and `on.Document(on.Event(name, fn))` SHALL
bind a custom event by its name. A wrapper whose argument is not such a call
SHALL be an error that shows the form to write.

#### Scenario: Key on the window
- **WHEN** a template writes `<div { on.Window(on.KeyDown(func(e Event) { last.Set(e.Key()) }))... }></div>` and the visitor presses `Escape` with the focus anywhere on the page
- **THEN** `last` holds `Escape`

#### Scenario: Document event
- **WHEN** a template writes `<p { on.Document(on.VisibilityChange(func() { hidden.Set(hidden.Get() + 1) }))... }></p>` and the page is hidden
- **THEN** the handler runs once

#### Scenario: Custom event on the window
- **WHEN** a template writes `{ on.Window(on.Event("app:refresh", func() { ... }))... }` and a script dispatches `app:refresh` on the window
- **THEN** the handler runs

#### Scenario: Wrapper around a variable
- **WHEN** a template writes `{ on.Window(h)... }` where `h` holds a handler
- **THEN** generation fails at the argument, showing `on.Window(on.KeyDown(func(e Event) { ... }))`

### Requirement: Triggers
Package `on` SHALL have seven triggers spread like handlers:
`on.Visible(func(), options...)`, `on.SizeChange(func(w, h int), options...)`,
`on.Interval(d, func())`, `on.Leave(func(), options...)`,
`on.Mount(func(), options...)`,
`on.Flash(func(on.FlashMessage), options...)` and
`on.Failure(func(on.RequestFailure), options...)`. A trigger SHALL
be spread directly on an element or forwarded to a component, and SHALL be
refused inside `on.Window` and `on.Document`.

#### Scenario: Visible
- **WHEN** a template writes `<div { on.Visible(func() { more.Call() }, on.Once)... }></div>`
- **THEN** generation succeeds and the marker reads `t visible/once`

#### Scenario: Leave
- **WHEN** a template writes `<form { on.Leave(func() { save.Call(draft.Get()) })... }>`
- **THEN** generation succeeds and the marker reads `t leave`

#### Scenario: Mount
- **WHEN** a template writes `<h2 { heading.Attr()... } { on.Mount(func() { heading.Focus() })... }>`
- **THEN** generation succeeds and the marker reads `t mount`

#### Scenario: Flash and failure
- **WHEN** a template writes `<ol { on.Flash(func(f on.FlashMessage) { last.Set(f.Text) })... } { on.Failure(func(f on.RequestFailure) { code.Set(f.Status) })... }>`
- **THEN** generation succeeds and the markers read `t flash` and `t failure`

#### Scenario: Trigger inside a wrapper
- **WHEN** a template writes `{ on.Window(on.Visible(func() { ... }))... }` or `{ on.Document(on.Mount(func() { ... }))... }`
- **THEN** generation fails, saying a trigger is spread on its element

#### Scenario: Flash inside the document wrapper
- **WHEN** a template writes `{ on.Document(on.Flash(func(f on.FlashMessage) { ... }))... }`
- **THEN** generation fails, saying `on.Flash` needs no wrapper and showing `{ on.Flash(...)... }` on the element

### Requirement: Ref checks at generation
The generator SHALL refuse two `Attr()` spreads of one ref in a template
(also in the two branches of an `if`, and also when one of them is forwarded
to a component), an `Attr()` of a ref that is neither spread directly on an
element nor forwarded to a component, and an `Attr()` inside a loop that does
not declare the ref.

#### Scenario: Two elements
- **WHEN** a template writes `<input { r.Attr()... }/>` and `<p { r.Attr()... }></p>` with one ref `r`
- **THEN** generation fails at the second, saying a ref names one element

#### Scenario: Ref declared outside a loop
- **WHEN** a template writes `{{ row := Ref(ctx) }}` and spreads `row.Attr()` inside `for _, it := range items`
- **THEN** generation fails at the spread, saying to declare the ref inside the loop

#### Scenario: Ref declared inside a loop
- **WHEN** the ref is declared inside the loop and the page is rendered with two items
- **THEN** each item's element has a ref of its own

