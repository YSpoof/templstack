# Spec Delta

## Purpose

Gives server-rendered pages the browser-side reactivity of Svelte and Solid:
derived values, effects, class and style toggles, bindings for every kind of
form field, and the pending and failure state of server calls.

## ADDED Requirements

### Requirement: Derived values
`Derived(ctx, expr)` SHALL return a read-only value whose `Get()` gives the
value of `expr`. On the server `expr` SHALL be evaluated once, as written,
and the first render SHALL show that value. In the browser, readers of the
derived value SHALL see the new value after a signal that `expr` read
changed.

#### Scenario: First render
- **WHEN** `total := Derived(ctx, price.Get() * float64(qty.Get()))` is rendered with `@Text(total.Get())`, `price` holding `2.5` and `qty` holding `4`
- **THEN** the page shows `10`

#### Scenario: Update
- **WHEN** a handler sets `qty` to `5` on that page
- **THEN** the page shows `12.5`

#### Scenario: Derived from a derived value
- **WHEN** `double := Derived(ctx, total.Get() * 2)` is shown and `qty` changes from `4` to `5`
- **THEN** the page shows `25`

### Requirement: Derived value computed once per change
In the browser a derived value SHALL be computed at most once per change of
what it read, however many expressions read it, and SHALL NOT be computed
while nothing reads it.

#### Scenario: Three readers
- **WHEN** three reactive texts read the same derived value and one signal it reads changes once
- **THEN** the derived expression runs once and all three texts show the new value

#### Scenario: No reader
- **WHEN** no expression on the page reads a derived value and a signal it reads changes
- **THEN** the derived expression does not run

### Requirement: Derived value without a change does not notify
When a derived value is computed again and its value is equal to the
previous one, the expressions that read it SHALL NOT run again because of
it.

#### Scenario: Same parity
- **WHEN** `even := Derived(ctx, n.Get()%2 == 0)` is read by a reactive text and `n` changes from `2` to `4`
- **THEN** the text's expression does not run again

### Requirement: Effects do not run at start
`@Effect(expr, fn)` SHALL render nothing visible. The function `fn` SHALL NOT
run when the page starts in the browser, because the server rendered the
page from the same state, and SHALL never run on the server.

#### Scenario: Page load
- **WHEN** a page with `@Effect(query.Get(), func(q string) { hits.Set(search.Call(q)) })` loads
- **THEN** `fn` has not run on the server or in the browser and no request was sent

### Requirement: Effects run after a change
When the value of an effect's expression changed, the browser SHALL call the
effect's function once with the new value. Several changes made together
SHALL lead to one call with the latest value. A recomputed value equal to
the previous one SHALL NOT cause a call.

#### Scenario: One change
- **WHEN** a handler sets `query` from `""` to `go`
- **THEN** `fn` runs once with `go`

#### Scenario: Changes made together
- **WHEN** one handler sets `query` to `g` and then to `go`
- **THEN** `fn` runs once, with `go`

#### Scenario: Same value again
- **WHEN** the expression is `len(query.Get()) > 2` and `query` changes from `golang` to `gopher`
- **THEN** `fn` does not run

### Requirement: Only the expression is tracked
Signals read inside the effect's function SHALL NOT make the effect run
again; only the signals read by its expression SHALL. A signal the function
writes SHALL cause a call only when the expression reads it.

#### Scenario: Read inside the function
- **WHEN** `fn` reads `other.Get()` and `other` changes later
- **THEN** `fn` does not run because of that change

### Requirement: Effect calls do not overlap
While a call of an effect's function waits for the server, the same effect
SHALL NOT be called again. Changes during the wait SHALL collapse into one
more call with the latest value after the running call ends.

#### Scenario: Typing during a slow search
- **WHEN** `fn` waits for a procedure and `query` changes to `a`, `ab` and `abc` meanwhile
- **THEN** after the first call ends, `fn` runs once more, with `abc`, and never twice at the same time

### Requirement: Class toggles
`{ Class(static, name, cond, ...)... }` SHALL render the element's whole
`class` attribute: the static classes followed by each name whose condition
is true. In the browser each condition SHALL add or remove only its own
class name; other classes on the element, including ones added by other
code, SHALL stay.

#### Scenario: First render
- **WHEN** `<div { Class("card", "active", open.Get(), "wide", wide.Get())... }>` is rendered with `open` true and `wide` false
- **THEN** the element has `class="card active"`

#### Scenario: Toggle keeps other classes
- **WHEN** a script adds the class `seen` to that element and `open` becomes false
- **THEN** the element's classes are `card` and `seen`

### Requirement: Style toggles
`{ Style(static, property, value, ...)... }` SHALL render the element's whole
`style` attribute: the static declarations followed by each property with
its value, passed through templ's style sanitizing. In the browser a change
SHALL set only its own property; other properties SHALL stay.

#### Scenario: Width follows a signal
- **WHEN** `<div { Style("color: red", "width", Format(pct.Get()) + "%")... }>` is rendered with `pct` holding `30` and `pct` becomes `40`
- **THEN** the element is first `30%` and then `40%` wide and stays red

#### Scenario: Unsafe value on the server
- **WHEN** the value of a style property is `expression(alert(1))` at render time
- **THEN** the server does not write that value into the `style` attribute

### Requirement: Reactive style values are simple values
A reactive style value SHALL be applied only when it is empty or consists of
letters, digits, space and the characters `. % # + _ -`, with at most 200
characters. Any other value SHALL NOT be written: the server SHALL leave the
property out, the browser SHALL leave the style as it was, and both SHALL
report the refusal without the value.

#### Scenario: Simple value
- **WHEN** a reactive style value becomes `40%`
- **THEN** the property is set to `40%`

#### Scenario: Function on the server
- **WHEN** the value of a reactive `background` property is `url(x.png)` at render time
- **THEN** the rendered `style` attribute holds no `background` property and the report does not contain `url(x.png)`

#### Scenario: Function in the browser
- **WHEN** a reactive `color` property changes from `red` to `rgb(1,2,3)`
- **THEN** the element stays red and the console report does not contain `rgb(1,2,3)`

#### Scenario: Too long
- **WHEN** a reactive style value has 201 characters
- **THEN** it is not written

### Requirement: Style property names
A property name given to `Style` SHALL consist of lower-case letters, digits
and hyphens, starting with a letter or with two hyphens followed by a letter.
Any other name SHALL be refused and the render SHALL fail.

#### Scenario: Custom property
- **WHEN** a template uses `Style("", "--accent", c.Get())`
- **THEN** the page renders and the property follows the signal

#### Scenario: Digit in a custom property
- **WHEN** a template uses `Style("", "--accent-2", c.Get())`
- **THEN** the page renders and the property follows the signal

#### Scenario: Camel case
- **WHEN** a template uses `Style("", "backgroundColor", c.Get())`
- **THEN** the render fails

### Requirement: Static parts are constant template text
The static part of `Class` and of `Style` SHALL be a constant; a value
computed at run time SHALL be rejected at generation. The static part of
`Style` MAY contain `(`, `)` and `,`, but SHALL be rejected when it contains
`url(` or a backslash.

#### Scenario: Static part from a variable
- **WHEN** a template writes `Style(base, "width", w.Get())` with `base` a variable
- **THEN** generation fails with an error at the call

#### Scenario: Function in the static part
- **WHEN** a template writes `Style("color: rgb(0, 0, 0)", "width", w.Get())`
- **THEN** generation succeeds

#### Scenario: URL in the static part
- **WHEN** a template writes `Style("background: url(x.png)", "width", w.Get())`
- **THEN** generation fails with an error at the call

### Requirement: Class names
A class name in `Class`, static or toggled, SHALL consist of ASCII letters,
digits and the characters `_ - : / . [ ] %`, and SHALL NOT start with a
digit. A toggled name that also appears in the static part SHALL be an
error.

#### Scenario: Utility class
- **WHEN** a template writes `Class("card", "md:w-1/2", wide.Get())`
- **THEN** the page renders and the class follows the signal

#### Scenario: Name starting with a digit
- **WHEN** a template toggles the class `9lives`
- **THEN** the toggle is refused with an error

#### Scenario: Toggle repeats a static class
- **WHEN** a template writes `Class("card active", "active", on.Get())`
- **THEN** the toggle is refused with an error

### Requirement: No reactive style attribute
A reactive attribute named `style` SHALL be refused, at generation for a
constant name and at render otherwise. Reactive styles SHALL go through
`Style` only.

#### Scenario: Style through Attr
- **WHEN** a template writes `<div { Attr("style", s.Get())... }>`
- **THEN** generation fails with an error at the marker

### Requirement: Bind takes scalar signals
`Bind` SHALL accept a signal holding a `string`, `bool`, `int` or `float64`
only. A signal of any other type SHALL be refused, at generation where the
type is known and at render at the latest.

#### Scenario: Signal of a slice
- **WHEN** a template writes `<input { Bind(tags)... }/>` with `tags` a `Signal[[]string]`
- **THEN** the page is never served with that binding: generation or the render fails

### Requirement: Derived value written once per payload
A derived value that the captures of one binding reach several times SHALL
be written in full once in that binding's payload and referred to by its
identity afterwards. The browser SHALL create one computation for it.

#### Scenario: Derived value captured twice
- **WHEN** a reactive text reads `total.Get()` and `double.Get()`, where `double` is derived from `total`
- **THEN** the binding's payload defines `total` once and refers to it the second time, and the browser computes `total` once per change

### Requirement: Text field binding
`{ Bind(signal)... }` on an `input` of a text type or a `textarea`, with a
`Signal[string]`, SHALL write what the user types to the signal and show
later changes of the signal in the field. On an `input` the server SHALL
write the signal's value as the field's value.

#### Scenario: Typing
- **WHEN** a bound text input and `@Text(name.Get())` are on a page and the user types `Ana`
- **THEN** the text shows `Ana`

#### Scenario: Signal set by a handler
- **WHEN** a handler sets the signal of a bound `textarea` to `hello`
- **THEN** the `textarea` shows `hello`

#### Scenario: Signal updates a text input
- **WHEN** a handler sets the signal of a bound text input to `Bo`
- **THEN** the input shows `Bo`

### Requirement: Checkbox binding
`{ Bind(signal)... }` on a checkbox, with a `Signal[bool]`, SHALL check the
box when the signal is true, write the box's state to the signal when the
user toggles it, and follow later changes of the signal.

#### Scenario: User toggles
- **WHEN** a bound checkbox is unchecked and the user clicks it
- **THEN** the signal holds `true`

#### Scenario: Handler sets the signal
- **WHEN** a handler sets the signal to `false`
- **THEN** the box is unchecked

### Requirement: Number binding
`{ Bind(signal)... }` on a `number` or `range` input, with a `Signal[int]` or
`Signal[float64]`, SHALL show the signal's text form and write the field's
value to the signal when it parses as the signal's type. Text that does not
parse SHALL leave the signal unchanged.

#### Scenario: Valid number
- **WHEN** a number input is bound to a `Signal[int]` and the user enters `42`
- **THEN** the signal holds `42`

#### Scenario: Invalid number text
- **WHEN** a number input is bound to a `Signal[int]` holding `42` and the field's value becomes `4.5` or empty
- **THEN** the signal still holds `42`

#### Scenario: Range moved
- **WHEN** a range input is bound to a `Signal[float64]` and the user moves it to `0.25`
- **THEN** the signal holds `0.25`

#### Scenario: Signal set by a handler
- **WHEN** a handler sets a bound `Signal[float64]` to `1.5`
- **THEN** the field shows `1.5`

### Requirement: Select binding
`{ Bind(signal)... }` on a `select`, with a `Signal[string]`, SHALL write the
chosen option's value to the signal when the user chooses, and select the
option whose value equals the signal when the signal changes.

#### Scenario: User chooses
- **WHEN** the user chooses the option with value `b`
- **THEN** the signal holds `b`

#### Scenario: Handler sets the signal
- **WHEN** a handler sets the signal to `c`
- **THEN** the option with value `c` is selected

### Requirement: Radio group binding
`{ BindGroup(signal, value)... }` on a radio button SHALL check the button
when the signal equals `value` and SHALL set the signal to `value` when the
user selects the button. When the signal changes, exactly the buttons of the
group whose value equals it SHALL be checked.

#### Scenario: User selects
- **WHEN** three radio buttons are bound with values `s`, `m` and `l` and the user selects `m`
- **THEN** the signal holds `m`

#### Scenario: Handler sets the signal
- **WHEN** a handler sets the signal to `l`
- **THEN** the button `l` is checked and `s` and `m` are not

### Requirement: Initial content of text areas and selects
The signal SHALL be the source of truth for every field bound with `Bind`:
at start the runtime SHALL write the signal's value into a bound `textarea`
and select the option of a bound `select` whose value equals the signal.
What the author writes as a `textarea`'s content or as `selected` on an
option SHALL only show before the runtime starts or without JavaScript, and
should agree with the signal's initial value.

#### Scenario: Without JavaScript
- **WHEN** a page renders `<textarea { Bind(note)... }>hi</textarea>` and a bound `select` whose option `b` has `selected`, with `note` holding `hi` and the select's signal holding `b`, and is loaded with JavaScript disabled
- **THEN** the text area shows `hi` and the option `b` is selected

#### Scenario: Signal wins at start
- **WHEN** the template writes `selected` on option `a` while the select's signal holds `b`, and the runtime starts
- **THEN** the option `b` is selected

#### Scenario: Kept in step after start
- **WHEN** the runtime has started on that page and the user chooses the option `c`
- **THEN** the select's signal holds `c`

### Requirement: Pending state of a procedure
`p.Pending()` SHALL be `false` on the server. In the browser it SHALL be
`true` while at least one call of `p` from the page is under way and `false`
otherwise, and expressions that read it SHALL update when it changes.

#### Scenario: Button disabled while saving
- **WHEN** `<button { Attr("disabled", save.Pending())... }>` starts a call of `save`
- **THEN** the button is disabled until the result arrives and enabled afterwards

#### Scenario: Server render
- **WHEN** the page is rendered
- **THEN** the button has no `disabled` attribute

#### Scenario: Two calls at once
- **WHEN** two calls of `save` are under way and the first one ends
- **THEN** `save.Pending()` stays `true` until the second one ends

### Requirement: Failure state of a procedure
`p.Failed()` SHALL be the empty string on the server. In the browser it SHALL
hold a short non-empty text for the most recent call of `p` that ended in
failure, and SHALL become empty when a call of `p` succeeds. Starting a call
SHALL NOT clear it, so the message stays visible during a retry. It SHALL
never contain the server's panic text.

#### Scenario: Failure shown
- **WHEN** a call of `save` fails and the page shows `@Text(save.Failed())`
- **THEN** the text is not empty

#### Scenario: Panic text not shown
- **WHEN** the server function of `save` panics with the message `db password wrong`
- **THEN** `save.Failed()` is a short text that does not contain `db password wrong`

#### Scenario: Kept during a retry
- **WHEN** the visitor then starts another call of `save` and it is still under way
- **THEN** the text still shows the failure

#### Scenario: Failure cleared by a success
- **WHEN** that call succeeds
- **THEN** the text is empty

### Requirement: Derived value that reads no state
A `Derived` whose expression reads no signal, derived value or procedure
state SHALL be reported as a warning at the expression and SHALL stay a
constant on the page. Generation SHALL NOT fail.

#### Scenario: Constant derived value
- **WHEN** a template writes `{{ fixed := Derived(ctx, start * 2) }}` with `start` a parameter
- **THEN** generation succeeds with a warning that the derived value never changes, and the page carries it as a constant

### Requirement: Effect function and watched value
The function given to `Effect` SHALL be a function literal, and its watched
value SHALL read state. A function that is not a literal, and a watched
value that reads no state, SHALL be errors at the template position, the
second because such an effect can never run.

#### Scenario: Function that is not a literal
- **WHEN** a template writes `@Effect(n.Get(), apply)` with `apply` a declared function
- **THEN** generation fails at `apply`, saying the function has to be a function literal

#### Scenario: Value reads no state
- **WHEN** a template writes `@Effect(start, func(v int) { n.Set(v) })` with `start` a parameter
- **THEN** generation fails at `start`, saying the effect can never run

### Requirement: Effect only where markup is allowed
An `Effect` renders a comment, so it SHALL be an error where only text is
allowed: inside `textarea`, `title`, `script` and `style`, and directly inside
the table and select elements where reactive text is refused.

#### Scenario: Effect in a textarea
- **WHEN** a template writes `<textarea>@Effect(n.Get(), func(v int) { n.Set(v) })</textarea>`
- **THEN** generation fails at the effect, saying it cannot stand inside `<textarea>`

### Requirement: Plain class and style that read state
A plain `class={ ... }` or `style={ ... }` attribute whose expression reads
state renders once on the server and does not follow the state. Generation
SHALL report a warning at the attribute and SHALL NOT fail.

#### Scenario: Class that reads a signal
- **WHEN** a template writes `<p class={ If(on.Get(), "a", "b") }>`
- **THEN** generation succeeds with a warning at the attribute that class does not follow state

### Requirement: Derived values and procedure state count as state
Every check of the generator that depends on whether an expression reads
state SHALL treat a read of a derived value or of a procedure's `Pending` or
`Failed` like a read of a signal: the warnings for a plain `if`, `for`,
`class` or `style` that reads state, and the failures for an expression that
cannot be translated.

#### Scenario: Plain if over a derived value
- **WHEN** a template writes `if total.Get() > 10 { ... }` with `total` a derived value
- **THEN** generation warns, as for a signal, that the condition is rendered once

#### Scenario: Untranslatable expression over procedure state
- **WHEN** a template writes `{ strings.ToUpper(save.Failed()) }`
- **THEN** generation fails at the call, as it would for a signal

### Requirement: Values of another render are refused
`Bind` and `BindGroup` SHALL refuse a signal that belongs to another render,
and a derived value SHALL refuse to capture a signal of another render. The
refusal SHALL be an error naming the call.

#### Scenario: Signal kept from an earlier request
- **WHEN** a component calls `Bind(s)` with `s` created in an earlier request and stored in a package variable
- **THEN** the render fails with an error naming `Bind`

#### Scenario: Derived value over a foreign signal
- **WHEN** `Derived(ctx, other.Get() + 1)` captures a signal of another render
- **THEN** the render fails with an error naming `Derived`

### Requirement: An effect reached through a component
An `Effect` reached through a component that is placed where only text is
allowed (inside `textarea`, `title`, `script` or `style`) SHALL write nothing,
since generation cannot see the placement.

#### Scenario: Component in a textarea
- **WHEN** a component whose body is an `Effect` is placed inside a `<textarea>`
- **THEN** the textarea's content holds no comment

### Requirement: Class and Style are direct spreads
`Class` and `Style` SHALL be accepted only as a direct spread on an element.
Any other use SHALL be an error at the call. `class` SHALL be refused as the
name of a reactive attribute, since `Class` renders the whole attribute.

#### Scenario: Class outside a spread
- **WHEN** a template writes `{{ c := Class("card", "on", a.Get()) }}`
- **THEN** generation fails at the call, saying `Class` is a spread on an element

#### Scenario: Attr named class
- **WHEN** a template writes `<p { Attr("class", c.Get())... }>`
- **THEN** generation fails at the marker, pointing to `Class`

### Requirement: The effect's value is evaluated once on the server
The watched expression of an `Effect` SHALL be evaluated once at render, and
a failure there SHALL fail the render, like any reactive text. It stays part
of the compiled program, so a name or import used only there stays used. The
effect's function SHALL never run on the server.

#### Scenario: Import used only in the watched value
- **WHEN** an imported package is used only inside the first argument of an `Effect`
- **THEN** the generated file builds without an unused import error

#### Scenario: Watched value fails
- **WHEN** the watched expression divides by zero at render
- **THEN** the render fails, as it does for a reactive text

### Requirement: State reached through any expression
State reached through any expression SHALL count as reading state for every
check of the generator: a method that returns a signal, and an element of a
slice of signals, as much as a plain variable.

#### Scenario: Signal from a method
- **WHEN** a template writes `if cart.Total().Get() > 10 { ... }` with `Total` a method that returns a signal
- **THEN** generation warns, as for a plain signal, that the condition is rendered once

#### Scenario: Element of a slice of signals
- **WHEN** a template writes `{ rows[i].Get() }` with `rows` a slice of signals
- **THEN** the expression is reactive and is translated or rejected like any reactive text

### Requirement: Class and Style spread alone
On an element with `Class` or `Style`, no other spread of attributes SHALL be
accepted except the framework's own forms. Any other spread SHALL be an error
at the spread.

#### Scenario: Foreign spread beside Class
- **WHEN** a template writes `<p { Class("a", "b", on.Get())... } { attrs... }>` with `attrs` a `templ.Attributes`
- **THEN** generation fails at the second spread

### Requirement: Marker calls outside templates
A marker call in Go code outside a template SHALL fail the render with a
message that the call has to stand in a template. Only `Bind` and
`BindGroup` have forms for Go helpers: `ref.BindRef(ctx, s)` and
`ref.BindGroupRef(ctx, s, value)`, and `ref.BindContentRef` for a `textarea`,
in package `github.com/yspoof/templstack/rx/ref`.

#### Scenario: Text in a plain Go function
- **WHEN** a `.go` file calls `rx.Text(count.Get())` as a plain Go expression
- **THEN** the render fails, and the error says that the call has to stand in a template

#### Scenario: Bind in a Go helper
- **WHEN** a Go helper returns `ref.BindRef(ctx, name)` for a spread on an input
- **THEN** the input is bound like one written with `Bind`

### Requirement: A render runs on one goroutine
A render SHALL run on one goroutine; a component SHALL NOT render parts of
one page concurrently.

#### Scenario: Parts rendered together
- **WHEN** a component starts a goroutine that renders part of the page with the page's context
- **THEN** that use is outside the supported rules and the framework does not guarantee identities or the token

### Requirement: Integer number fields
A number field bound to a `Signal[int]` SHALL refuse the text `1e3`, text
with surrounding spaces, and values beyond 64 bits, and keep the signal's old
value.

#### Scenario: Exponent text
- **WHEN** the visitor enters `1e3` in an integer field holding `42`
- **THEN** the signal still holds `42`

#### Scenario: Beyond 64 bits
- **WHEN** the visitor enters `9223372036854775808`
- **THEN** the signal keeps its old value

### Requirement: Float number fields
A number field bound to a `Signal[float64]` SHALL refuse `Infinity` and `NaN`
and keep the old value.

#### Scenario: Infinity
- **WHEN** the visitor enters `Infinity` in a float field holding `1.5`
- **THEN** the signal still holds `1.5`

### Requirement: A focused number field keeps the visitor's text
While a number field has focus, the runtime SHALL NOT rewrite text that
already means the signal's value.

#### Scenario: Trailing zero
- **WHEN** the visitor types `1.50` in a focused float field
- **THEN** the field keeps `1.50` while the signal holds `1.5`

### Requirement: Checkbox writes on change
A bound checkbox SHALL write its state to the signal on the `change` event.

#### Scenario: Toggle
- **WHEN** the visitor clicks a bound checkbox
- **THEN** the signal is written when `change` fires

### Requirement: Unsupported binding pairs are skipped
A binding of a signal type to an element that has no form for it (a multiple
`select`, a file input, a radio group with a signal that is not a string)
SHALL be skipped and reported in the console.

#### Scenario: Multiple select
- **WHEN** `Bind` is used on a `select` with the `multiple` attribute
- **THEN** the binding is skipped and the console holds a report

### Requirement: Empty style value
A style value of the empty string SHALL remove the property.

#### Scenario: Value becomes empty
- **WHEN** a reactive `width` changes from `40%` to the empty string
- **THEN** the element has no `width` property of its own

### Requirement: Toggles trust the server at start
Class and style toggles SHALL trust the attribute the server wrote at start
and SHALL NOT rewrite it on the first run.

#### Scenario: First run
- **WHEN** the runtime starts on a page with a class toggle
- **THEN** the element's `class` attribute is unchanged until a signal changes

### Requirement: Effect whose start value could not be computed
An effect whose watched value could not be computed at start SHALL run its
function on the first value that computes.

#### Scenario: Value fails then works
- **WHEN** the watched expression throws at start and computes `5` after a change
- **THEN** the effect's function runs once with `5`

### Requirement: Failure texts
`p.Failed()` SHALL be one of `status N` (N the HTTP status), `network` or
`malformed response`.

#### Scenario: Server answers 500
- **WHEN** a call of `save` is answered with status 500
- **THEN** `save.Failed()` is `status 500`

#### Scenario: Network failure
- **WHEN** the request cannot be sent
- **THEN** `save.Failed()` is `network`
