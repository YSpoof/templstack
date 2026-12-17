# Reactive expressions

A reactive expression is a piece of Go that runs on the server for the first
render and in the browser for every update. The browser does not run Go. The
framework translates the expression to JavaScript. The guarantee: for the same
input values, both sides give the same outcome. An outcome is a value of the
same type and exact content, or a panic with the same message, plus the same
final value in every signal the expression wrote. Anything that cannot keep
this guarantee is rejected when the expression is translated.

In a templ file a reactive expression is a plain templ expression that reads
state, such as `{ count.Get() + 1 }` or `hidden?={ !open.Get() }`, or the
function literal given to an `on.` function. `docs/templates.md` shows how to
write them.

## Vocabulary

Types:

| Type | Notes |
| --- | --- |
| `bool`, `int`, `float64`, `string` | `int` is always 64 bits |
| named types over those four | behave as the underlying type |
| structs, slices | of these types; see "Structs and slices" |
| `Signal[T]`, `Computed[T]` | `T` as above; `Computed` is read-only |
| function literals | parameters and result use the types above |

Operators:

| Operand type | Operators |
| --- | --- |
| `int` | `+ - * / %`, unary `-`, `== != < <= > >=` |
| `float64` | `+ - * /`, unary `-`, `== != < <= > >=` |
| `string` | `+`, `== != < <= > >=` |
| `bool` | `&& \|\| !`, `== !=` |
| struct without a slice | `== !=`, field by field |

Comparison operands have the same type. `&&` and `||` skip the right operand
when the left one decides the result.

Calls:

| Call | Result |
| --- | --- |
| `len(s)` | `int`, the length of a string in UTF-8 bytes, or of a slice |
| `Append`, `With`, `Without` | a new slice; see "Structs and slices" |
| `float64(i)` | nearest `float64` to an `int`, ties to even |
| `T(x)` | conversion between types with the same underlying type |
| `If(cond, a, b)` | `a` when `cond` is true, else `b`; both are evaluated, see "`If` evaluates both values" |
| `Format(v)` | `string`, the text form of a scalar; see "Text form" |
| `s.Get()`, `s.Set(v)` | read and write a `Signal` |
| `s.SetOptimistic(v)` | show a guess for a `Signal`; a statement of the handler's or `Effect` function's own body (`docs/reactivity.md`) |
| `e.Value()`, `e.Checked()`, `e.Key()`, `e.Detail()`, `e.Open()`, `e.ScrollLeft()` and the other scroll and size methods, `e.ClientX()` and the other pointer methods | read the handler's `Event`; see "Events" |
| `ui.Go(to)`, `ui.Replace(to)`, `ui.Back()`, `ui.BackOr(to)` | start a navigation in the browser, adding an entry, replacing the current one, going back, or back with `to` when there is no entry to go back to (`docs/redirects.md`); only in a handler or the function of an `Effect`, elsewhere `navigating outside a handler` |
| `Dispatch(name)`, `Dispatch(name, detail)` | dispatch an event of the application; only in a handler or the function of an `Effect` (`docs/reactivity.md`) |
| `r.Focus()`, `r.FocusFirst(selector)`, `r.FocusLast(selector)`, `r.Blur()`, `r.Select()`, `r.ScrollIntoView(options...)`, `r.Click()`, `r.ShowModal()`, `r.Show()`, `r.Close()`, `r.ShowPopover()`, `r.ShowPopoverAt(anchor)`, `r.HidePopover()`, `r.Reset()`, `r.RequestSubmit()`, `r.RequestFullscreen()`, `r.ScrollToChild(i, options...)` | act on the element of an `ElementRef` `r`; only in a handler or the function of an `Effect` (`docs/refs.md`) |
| `ElementByID("loadButton").Focus()`, and the other methods of a ref | act on the element with that id, found at the call; a constant id, the call written at once, only in a handler or the function of an `Effect` (`docs/refs.md`) |
| `p.Call(args)` | call the procedure `p` and wait for its result; see "Procedure calls" |
| `ui.CopyText(text)` | `bool`: copy text to the clipboard and wait for the browser; see `docs/browsercalls.md` |
| `ui.After(d, func() { ... })` | run a function once after a constant delay; see `docs/browsercalls.md` |
| `ui.AfterKeyed(key, d, func() { ... })` | the same, with one pending timer per constant key; see `docs/browsercalls.md` |
| `ui.Vibrate(d...)` | vibrate the device with constant durations; see `docs/browsercalls.md` |
| `ui.PostToWorker(message)` | post a string to the page's service worker; see `docs/browsercalls.md` |
| `ui.ExitFullscreen()` | leave fullscreen; see `docs/browsercalls.md` |
| `s.Each(args..., func(v V) { ... })` | read the stream `s`, where `p.Call` may stand (`docs/reactivity.md`) |
| `sh.Refresh()` | render the shard `sh` again; only in a handler or the function of an `Effect` (`docs/shards.md`) |
| `res.Get(ctx, args...)`, `res.Refresh()` | read the resource `res`: in an expression, the page's copy, followed; in a handler or an `Effect` function, waiting for the server when the page holds none; `Refresh` asks again, only there (`docs/resources.md`) |
| `p.Pending()`, `p.Failed()` | `bool` and `string`: state of the calls of a procedure or stream `p`, of the requests of a shard or resource `p`, or of the submissions of a form `p`; allowed in any expression; see "Derived values and procedure state" |
| `f.Error(field)` | `string`, the message of a field of the form `f` for the submission the page shows (`docs/forms.md`) |
| `f.Progress()`, `f.Sent()`, `f.Total()` | `float64`, `int` and `int`: the share of the submission's body sent so far, from 0 to 1, and the bytes sent and in all, for a form with a file field; 0 on the server and otherwise (`docs/forms.md`, File uploads); allowed in any expression |
| `f.Name(rows, i, field)` | `string`, the name of field `field` of row `i` of the row field `rows`, `Items.2.Price`: the same text as on the server. The browser builds it by concatenation and checks nothing: the server checks `Name` only for the values of its own render, so an index the browser computes, say from a signal, of -1 or 1000 gives `Items.-1.Price` or `Items.1000.Price` silently, and `{ order.Error(order.Name("Items", i, "Price")) }` is then `""`. For a row the page renders, it follows that row's error (`docs/forms.md`, "Rows") |
| `f.Reset()` | a statement that clears the errors and `Failed()` of a form `f`, the values of its controls kept; only in a handler, elsewhere `Reset belongs in a handler` (`docs/forms.md`) |
| `f.Cancel()` | a statement that stops the submission of a form under way; only in a handler, elsewhere `Cancel belongs in a handler` (`docs/forms.md`, File uploads) |
| `f(args)` | call of a function value declared inside the expression |
| `lineTotal(a, b)` | call of a function of the same package; see "Package functions" in `docs/functions.md` |
| `masks.CPF(s)` | call of an exported function of another package of the same module, under the same rules; see "Functions of other packages" in `docs/functions.md` |
| `strings.HasPrefix`, `HasSuffix`, `Contains`, `Index`, `ReplaceAll`, `Split`, `TrimSpace`, `Join`, `strconv.Itoa` | Go's result; see "Strings and parsing" in `docs/functions.md` |
| `ParseInt(s)` | a `ParsedInt{Value int; OK bool}`; see "Strings and parsing" in `docs/functions.md` |
| `ParseDecimal(s, places)` | a `ParsedInt`: the decimal text `s` times 10^`places`; see "Strings and parsing" in `docs/functions.md` |
| `func() T { ... }()` | a function literal called in place |

A library call outside this table is refused: `cmp.Or(f.Error(""), other)` gives
`calling cmp.Or is not supported in a reactive expression`. Write
`If(f.Error("") != "", f.Error(""), other)`.

Statements inside a function literal: declaration with `:=` or `var` (a `var`
without a value starts at the zero value), assignment with `=`, `+=`, `-=`,
`*=`, `/=`, `%=`, `++` and `--`, `if` with optional initializer and `else`,
`for` in three forms (`for {}`, `for cond {}` and `for init; cond; post {}`),
`for` over a slice, `switch`, `break`, `continue`, `return`, nested blocks and
call statements. A function
literal has any number of parameters and at most one result. It sees and
changes the local variables of the literals around it.

`switch` runs as in Go: with a tag (compared as `==` compares, the tag
evaluated once) or without one, with an optional initializer, cases tried top
to bottom until one matches, `default` anywhere, no fall-through, and `break`
ends the switch, also inside a `for`. `fallthrough` is rejected (repeat the
statements, or list several values in one case), and so is the type switch
(switch on a value, or use `if`).

## Values in JavaScript

| Go | JavaScript |
| --- | --- |
| `bool` | boolean |
| `float64` | number |
| `string` | string |
| `int` | `BigInt`, always inside the signed 64-bit range |
| struct | object with the same field names |
| slice | array |
| `Signal[T]` | object with `get()` and `set(value)` |
| function literal | arrow function |

The output is one arrow function. Every variable the expression uses but does
not declare is a capture, and becomes one parameter in order of first use. A
constant is never a capture. A capture must be a `bool`, `int`, `float64`,
`string`, struct, slice, `Signal[T]` or `Computed[T]` (or a named type over the
scalars). Only `int` and `float64` are numbers: `int32`, `uint` and `float32`
are rejected. The translator returns the capture list next to the source.

```templ
<p>{ count.Get() + step }</p>
```

Here `count` is a `Signal[int]` and `step` is an `int`.

Shape of the JavaScript (`internal/transpile/transpile_test.go`):

```js
(count, step) => $.add(count.get(), step)
```

### Field paths

A struct variable that an expression reads only through its fields is not
captured: each field path the expression reads is, on its own, as a variable
of the field's type would be. In a list,
`on.Click(func() { pick.Set(r.ID) })` captures `pick` and `r.ID`, an `int`:
each row's marker carries the id, not the row, so copying the field by hand
(`{{ id := r.ID }}`) no longer makes a page smaller. `r.Owner.Name` captures
the string; `r.Owner` read as a value, the struct `Owner`. A path read twice
in one expression is one capture; `a.ID` and `b.ID` are two. The value of
each path is taken at render, where the variable's was; the other fields of
the struct do not travel. So a struct that cannot be captured as a whole,
because a field is a form, a signal, a procedure, a `time.Time` or another
non-value, or is unexported, embedded or tagged, still works through the
fields it reads: `o.Form.Error(o.Name)` with `o FieldOptions` captures
`o.Form`, a form, and `o.Name`, a string; deeper paths work alike
(`o.Inner.Form`).

```js
(pick, r_ID) => () => { pick.set(r_ID); }
(o_Form, o_Name) => (o_Form.error(o_Name) !== "")
```

An expression that also uses the variable itself as a value, passing it on
(`picked.Set(r)`) or comparing it whole, captures it whole, once, and reads
every field from it in the browser; a struct that cannot be captured whole
is rejected at that use. Each expression decides
on its own: on one button, `picked.Set(r)` captures `r` and
`picked.Get().ID == r.ID` captures `r.ID`.

A path is exported fields selected from a variable declared outside the
expression, nothing else: a method call, an index or a function result in the
chain is rejected (`reading options().Form, which is no field path of a
variable`), and so is a variable of another package (`reading pkg.Opts.Form,
a field of a variable of another package`), which is never captured as a
value. So is a path through a pointer (`o *FieldOptions`), which would
be read once on the server while Go reads it at each run: `reading o.Form
through a pointer`; pass the struct by value or the field itself. A path whose
own type cannot be captured is rejected naming it, its type and the field
that keeps it from being captured (`capturing o.Inner of type Inner with the
field Form of type ui.Form[SignUp]`), and a form, procedure or shard path
only works as the receiver of its methods, as a variable does
(`internal/transpile/testdata/rejected/paths.go`).

`$` is the helper module `browser/expr.js`. Output refers to nothing else and
uses no `eval`. A function literal as the whole expression becomes a function
returning a function: `func() { count.Set(0) }` gives
`(count) => () => { count.set(0n); }`.

## Text form

Wherever a reactive value is shown (`{ count.Get() }`, `value={ name.Get() }`),
it is written in its text form. The text is identical on the server and in the
browser. A reactive `{ f }` of a float prints it. A static one prints templ's
formatting, which can differ. `Format(v)` returns the text form explicitly, for
example `{ Format(f) }` in a template. Inside a reactive expression it is a
call like any other: `Format(pct.Get()) + "%"`.

| Type | Text form |
| --- | --- |
| `int` | decimal |
| `bool` | `true` or `false` |
| `string` | the string itself |
| `float64` | as JavaScript writes a number |

A `float64` is written with the shortest digits that read back as the same
value. The result has no exponent from `1e-6` up to below `1e21`; from `1e21`
upward and below `1e-6` it uses exponent notation with an explicit sign for
positive exponents. Not-a-number, positive and negative infinity are `NaN`,
`Infinity` and `-Infinity`. Negative zero is `0`.

| Value | Text |
| --- | --- |
| `100.0` | `100` |
| `0.000001` | `0.000001` |
| `1.5e-7` | `1.5e-7` |
| `1e21` | `1e+21` |
| negative zero | `0` |

The integer `9007199254740993` stays exact: `9007199254740993`.

## Differences you must know

### `If` evaluates both values

`If` is a function. Go evaluates both arguments, so the browser does too.

```go
If(n != 0, 10/n, 0) // panics when n is 0, on both sides
```

To skip a branch, compute the value in a statement of a function literal
with `if`, or keep it in a signal.

### `int(f)` is rejected

Go leaves the result of `int(f)` to the implementation when `f` is not a
number or out of range. It differs between processor architectures, so no
single JavaScript result can match.

```go
int(f) // rejected, f is float64
```

Only `float64(i)` is allowed.

### Strings: no indexing, no slicing, bytes for `len`

`len` counts UTF-8 bytes, as in Go. JavaScript counts UTF-16 units, so the
translation does not use `.length`. Strings compare by code point, which is
Go's byte order.

```go
len(s) // 10 for "héllo😀" on both sides (coherence input, inputs_test.go)
s[0]   // rejected
s[1:]  // rejected: slicing a string
```

To take a string apart, use the mapped calls of "Strings and parsing" in
`docs/functions.md`:
`strings.Split`, `strings.Index` (an offset in bytes), `strings.TrimSpace`.

### `int` is 64 bits and wraps

`+`, `-`, `*` and unary `-` wrap in two's complement. `/` and `%` truncate
toward zero. A zero divisor panics with
`runtime error: integer divide by zero`. Values above 2^53 stay exact.

```go
a + b // a = 9223372036854775807, b = 1 gives -9223372036854775808
```

32-bit servers are not supported: `ui` does not compile there.

### Constants are folded with Go's rules

Go evaluates a constant expression before anything runs. Both sides see only
the result. This also allows operators that are not in the vocabulary, as long
as the whole subexpression is constant.

```go
7 / 2      // 3, not 3.5 (coherence case constIntDivision)
n + 1<<40  // accepted, adds 1099511627776 (constShift)
```

An untyped constant takes the type Go gives it: next to a `float64`, the `1`
in `x + 1` is a number.

### Assigning to a captured variable is rejected

A capture is passed by value. Writing to it would change a copy in the browser
and the variable on the server. State that must change belongs in a signal.

```go
func() { n++ } // rejected: assigning to captured variable n
func() { count.Set(count.Get() + 1) }
```

Variables declared inside the literal or one around it can be assigned.

### Order of evaluation

Go runs the calls in an expression left to right, and so does the browser. Go
does not say whether a variable is read before or after a call that changes
it. That pattern is rejected: store the value in its own statement first. An
integer division next to such a call is rejected for the same reason, because
Go may run the call before the division panics.

```go
func() int {
	a := 1
	f := func() int { a = 10; return 0 }
	return a + f() // rejected: reading a next to a call that may change it
}
```

Go runs every call, with its arguments, and every `&&` and `||` ahead of the
other operands. An index or a division beside such a call is rejected when that
order differs from the browser's left to right. Two indexes, or an index and a
division, side by side are accepted, and so is a call that comes first. From the
case tables of `internal/coherence` and `internal/transpile`:

```go
func(s []int, i, j int) int { return s[i] + s[j] }         // accepted
func(s []int, i, d int) int { return s[i] + 10/d }         // accepted
func(a, b []int, i, j int, c bool) int { return b[j] + If(c, a[i], 0) }
// rejected: indexing beside a call, && or || that Go runs first
func(a []int, i, d int, c bool) int { return 10/d + If(c, a[i], 0) }
// rejected: integer division beside a call, && or || that Go runs first
```

### Function variables are bound once

A function variable gets its value where it is declared. Assigning to it later
is rejected, so a function literal can never call itself. A function literal
inside another one cannot take or return a function. Both rules keep the depth
of calls small: the browser's stack is much smaller than Go's.

```go
func() int {
	f := func(k int) int { return 0 }
	f = func(k int) int { return 1 + f(k-1) } // rejected: assigning to function variable f
	return f(3)
}
```

### Fused multiply-add

On arm64, riscv64, ppc64, s390x and on amd64 with `GOAMD64=v3`, Go may fuse
`a*b + c` into one operation with one rounding. JavaScript never does. The
last bit of the result can then differ: `0.1*10 - 1` gives a different value
when fused.

```go
a*b + c // float64 operands, may differ in the last bit on some architectures
```

The server side is Go as written, so the translator cannot prevent this by
itself. Go defines an explicit conversion, `float64(a*b) + c`, as preventing
fusion. `templstack generate` wraps every floating-point product in a reactive
expression that way, so the server cannot fuse it. Floating-point products in
other Go code are not changed; in a called function the conversion has to be
written (see "Package functions" in `docs/functions.md`). The harness runs on
amd64 with `GOAMD64=v1`, where no fusion happens; `TestFused`
(`internal/coherence/fused_test.go`) runs the called functions' float cases
again built with `GOAMD64=v3`, where an unwrapped `a*b + c` does fuse.

## Events

An event handler is a function literal that is the whole argument of an `on.`
function (`on.Click`, `on.Input`, ...), spread on an element. It may take one
parameter of type `Event`:

```templ
<input { on.Input(func(e Event) { name.Set(e.Value()) })... }/>
```

| Method | Result |
| --- | --- |
| `e.Value()` | `string`, the value of the element the handler is attached to |
| `e.Checked()` | `bool`, the checked state of that element |
| `e.Key()` | `string`, the key of a keyboard event |
| `e.Detail()` | `string`, the detail of an event of the application (`docs/reactivity.md`) |
| `e.Open()` | `bool`, in an `on.Toggle` handler: whether the element is open now; in an `on.BeforeToggle` handler: whether it is going to be |
| `e.ScrollLeft()`, `e.ScrollTop()` | `int`, how far that element is scrolled |
| `e.ScrollWidth()`, `e.ScrollHeight()` | `int`, the size of its content |
| `e.ClientWidth()`, `e.ClientHeight()` | `int`, the size of its visible area |
| `e.ClientX()`, `e.ClientY()` | `int`, where the pointer was, from the top left of the window's visible area |
| `e.PageX()`, `e.PageY()` | `int`, the same from the top left of the whole page |
| `e.PointerType()` | `string`, `"mouse"`, `"touch"` or `"pen"` for a pointer event, "" for another event |
| `e.Button()`, `e.Buttons()` | `int`, the button that changed and the buttons held down, as the DOM numbers them |
| `e.TargetMatches(selector)` | `bool`, whether the event started on or inside an element that matches the constant CSS selector, below the handler's element |
| `e.TargetData(selector, name)` | `string`, the attribute `data-NAME` of that element, "" without one |
| `e.PreventDefault()` | a statement: prevents the event's default action (`docs/handleroptions.md`) |

The event is a snapshot taken when the event fires: later changes to the
element do not change it, which matters when the handler waits for a procedure
call. `Value()` and `Checked()` read the element the handler is attached to,
not the element the event started on. Each result is empty or false when the
element or event has none. In JavaScript the methods are `e.value()`,
`e.checked()`, `e.key()`, `e.detail()`, `e.open()`, `e.scrollLeft()`,
`e.clientX()` and the other scroll, size and pointer methods by the same
names, `e.targetMatches(selector)`, `e.targetData(selector, name)` and
`e.preventDefault()`.

`e.Open()` reads the toggle event's new state: true when a popover was shown,
a `<details>` opened or a `<dialog>` shown, false when it closed. In an engine
whose toggle event has no state (a `<details>` without `ToggleEvent`) it reads
the element's `open` property, when the handler first asks: a handler that
waits reads it first. A popover that saves a draft when it closes:

```templ
<div popover { on.Toggle(func(e Event) { if !e.Open() { saved.Set(true) } })... }>
```

In an `on.BeforeToggle` handler, which fires before the state changes, `e.Open()`
is the state it goes to. Prefer it to `on.Toggle` to keep a signal that a click
reads: `toggle` arrives later (`docs/refs.md`, "A popover beside its opener").

The scroll and size methods return the element's property of the same name,
rounded to an `int`. Reading them may force the browser to lay the page out,
so they are read once, all six, the first time the handler calls one of
them, and stay fixed for that run: read them before the handler waits for a
procedure call. A throttled or debounced handler reads them when it runs, so
`on.Scroll(..., on.Throttle(100*time.Millisecond))` sees the position of its
run. A carousel's dot follows a scroll by hand (`examples/carousel`):

```templ
<div { on.ScrollEnd(func(e Event) { at.Set(slideAt(e.ScrollLeft(), e.ClientWidth())) })... }>
```

The pointer methods read the event's `clientX`, `clientY`, `pageX` and
`pageY`, rounded to an `int`, all four once, the first time the handler
calls one of them; 0 for an event without them, as a key. A menu opens at
the pointer (`examples/carousel`):

```templ
<div { on.ContextMenu(func(e Event) { x.Set(e.ClientX()); y.Set(e.ClientY()); menu.Set(true) }, on.Prevent)... }>
<menu hidden?={ !menu.Get() } { Style("position: fixed", "left", Format(x.Get())+"px", "top", Format(y.Get())+"px")... }>
```

In Chrome the keyboard's context menu (Shift+F10, the menu key) is also a `contextmenu` event, with pointer type `mouse`, at the centre of the focused element, so one handler covers mouse and keyboard; its `e.Button()` is -1, where a right click has 2 (`browser/e2e/contextmenukey_e2e_test.go`).

`e.PointerType()` reads the event's `pointerType`, "" for an event that is
not a pointer event; `e.Button()` and `e.Buttons()` read `button` (0 the
main button, 2 the secondary one) and `buttons` (a bit per button held: 1,
2, 4; a pen's tip is 1) with the rule of the position reads: once, 0 where
the event has none. A handler cannot wait for a later event, such as the
`pointerup` of a press: a long press is a signal that the press sets and the
release clears, and a timer that reads it (`docs/browsercalls.md`, "Waiting
a moment"):

```templ
<button { on.PointerDown(func() { held.Set(true); ui.After(600*time.Millisecond, func() { if held.Get() { menu.Set(true) } }) })... } { on.PointerUp(func() { held.Set(false) })... }>
```

A press restarts the pending timer of the same call site, so a quick second
press does not open the menu early.

`e.TargetMatches("button, a")` tells a click on a button or a link of a list
from a click on its empty space, with one handler on the list:

```templ
<ul { on.Click(func(e Event) { if e.TargetMatches("button, a") { picked.Set(true) } })... }>
```

It looks from the element the event started on, its target as the handler's
element sees it, up through its ancestors, to the handler's element, which
does not count: a list that matches the selector itself is no match. A click
inside a custom element's shadow root counts as a click on the custom
element (`e.TargetMatches("my-item")`); the shadow content (a `button` in
it) is not matched. In a handler of
`on.Window` or `on.Document` every ancestor counts. The browser matches
(`closest`) when the handler calls it: call it before the handler waits.
The selector is a constant string that is not empty (`the selector of
TargetMatches is a constant string that is not empty, as
e.TargetMatches("button, a")`); one the browser cannot parse makes the
handler fail there, reported in the console.

`e.TargetData(selector, name)` reads the row a click came from, with one
handler on a list whose rows any package may render:

```templ
<ul { on.Click(func(e Event) { picked.Set(e.TargetData("li", "key")) })... }>
	<li data-key="7"><button>Play</button></li>
</ul>
```

It finds the element as `TargetMatches` does, the nearest match, and returns
its attribute `data-NAME`: `"7"` for a click on the button, `""` for a click
on empty space of the list or on an `li` without `data-key`. In JavaScript it
is `e.targetData("li", "key")`. The name is a constant of lower-case letters,
digits and hyphens, so only `data-*` attributes are read (`the name of
TargetData is a constant of lower-case letters, digits and hyphens, as
e.TargetData("li", "track-id") for data-track-id`), and not one of the
framework's markers (`the name of TargetData may not start with ts- or
templstack-`); the selector follows the
rule of `TargetMatches`. `on.NotEditable`
(`docs/handleroptions.md`) is the fixed form for typing, which
also keeps `on.Prevent` from acting.

The methods that read the element (`Value`, `Checked`, `Open` and the scroll
and size methods) are refused in a handler of `on.Window` or `on.Document`,
which has no element; the pointer methods read the event and stand there
too.

`e.PreventDefault()` acts on the live event, not on the snapshot, so it
stands only where the event is still being handled: in the handler's own
body, also inside its `if` and `for` blocks, before the first procedure
`Call` or stream `Each` in source order, also when the wait is in another
branch (one that returns, or the `if` of an `else`) or in a loop that has
ended, and not in a loop that holds one. Anywhere else, such as a nested
function literal, it is rejected:

```
e.PreventDefault() would run after the event was handled: the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it; call it first
e.PreventDefault() would run after the event was handled: a nested function literal may run at any time; call it in the handler's own body
e.PreventDefault() would run after the event was handled: the loop around it waits for a procedure call, a stream, ui.CopyText or a resource read, so a later pass comes after the wait; call it before the loop
```

`Event` is allowed only as the parameter of the literal that is the whole
expression. A nested function literal that declares one is rejected. On the
server the type exists so that templates type-check; its methods return zero
values and handlers never run there.

### Handlers of a flash or a failure

The function of `on.Flash` and `on.Failure` (`docs/triggers.md`) takes the
framework's value instead of an `Event`: `on.FlashMessage` (`Kind`, `Text`)
or `on.RequestFailure` (`Kind`, `Name`, `Status int`, `Reason`; `Status` 0
without an answer). In JavaScript it is an object with those fields, `Status`
a `BigInt`, a copy per handler; the parameter may be unnamed. It is a
handler: `Reset` and `Cancel` stand there, not in an `Effect` function of the
same type. `Dispatch` is refused there:
`rx.Dispatch needs the event of an element; on.Flash and on.Failure have none`.

## Structs and slices

A struct is a value type when all its fields are exported, none is embedded or
tagged, and each field is a value type. So is a slice of a value type. They
nest up to 8 levels. A struct is copied when assigned, passed, returned,
captured or read from a signal, as in Go; a slice inside it is shared by the
copies. A field of a struct variable declared in the expression can be assigned
(`p.Home.City = name`, `p.Age++`). A struct literal takes keys or positions; a
field left out is zero. `==` compares structs without a slice field, field by
field: a not-a-number field makes them unequal.

A slice is read-only. Allowed: literals, `len`, `s[i]`, `for i, v := range s`
(each `v` a copy), and `Append`, `With(s, i, v)` and `Without(s, i)`, which
return a new slice that shares nothing with the old. A nil slice and an empty
one behave alike, so comparing with `nil` is rejected. An index out of range
panics on both sides with Go's message, `runtime error: index out of range [5]
with length 3` (`[-1]` for a negative index); `With` and `Without` do too.

Refused, with the message as the translator prints it after the position:

```
assigning to s[0] is not supported in a reactive expression
calling u.Shout is not supported in a reactive expression
parameter of type *rejected.User is not supported in a reactive expression
```

Slicing, maps, arrays, `append` and unexported fields are refused in the same
form (`internal/transpile/testdata/rejected/composite.go`).

## Derived values and procedure state

`Derived(ctx, expr)` creates a `Computed[T]`, a read-only value: `Get()` returns
it, and in the browser it is computed again when a signal `expr` reads changes.
Assigning to it is rejected. `p.Pending()` and `p.Failed()` on a procedure or a
shard are readable in any reactive expression, also outside a handler; on the
server they are `false` and `""`. A shard may be used in an expression only for
these two calls: anything else is refused with `using the shard x except to read
Pending or Failed`. Both work in templates: `docs/reactivity.md` is the guide
(`internal/transpile/testdata/api/state.go` for the translator's cases).

## Procedure calls

A procedure is a server function declared with `ui.NewProc0` to
`ui.NewProc3` (`docs/server.md`). A handler calls it with `p.Call(args)`.
Arguments and result are scalars, structs and slices, and values arrive
exactly: an `int` above 2^53 and any `float64` are unchanged.

```templ
<button { on.Click(func() { count.Set(double.Call(count.Get())) })... }>x2</button>
```

Here `double` is a procedure (`internal/transpile/testdata/api/api.go`). The
handler waits for the result. Statements after the call run when it has
arrived. Other handlers may run meanwhile and change signals, so a value read
before the call may be stale after it. If the call fails or the server function
panics, the handler stops at the call and the failure is reported in the
browser's console.

A procedure is a capture. A call is allowed only in a handler, in a statement
of its own body or inside an expression there. It is rejected:

- in reactive text or a reactive attribute: `{ double.Call(n.Get()) }` (`calling
  a procedure outside a handler`);
- in a nested function literal;
- next to an integer division, as `10/d + double.Call(d)`. A procedure call is
  treated like a call of a function value in "Order of evaluation".

## Browser calls

`ui.CopyText`, `ui.After`, `ui.AfterKeyed`, `ui.Vibrate`, `ui.PostToWorker`
and `ui.ExitFullscreen` use an ability of the browser from a handler:
`docs/browsercalls.md`.

## Package functions

The functions an expression may call (the package's own, the `strings` and
`strconv` helpers, `ParseInt`, `ParseDecimal`) are in `docs/functions.md`.

## Shared handler functions

A template component may set a local variable once to a function literal and
use it from several of its handlers, triggers and `Effect` functions, also in
a children block: called in a handler's body, or given by name as the
handler (`docs/reactivity.md`, "Shared handler functions"):

```templ
{{ choose := func() { chosen.Set(typed.Get()); typed.Set("") } }}
<input { Bind(typed)... } { on.KeyDown(choose, on.Keys("enter"), on.Prevent)... }/>
<input { on.KeyDown(func(e Event) { if e.Key() == "Enter" { e.PreventDefault(); choose() } })... }/>
```

A handler that calls one defines it, and every shared function it reaches
through it, once, at the start of its own body, in the order first reached.
Each handler carries its own copy (`sharedTwoB` below; `sharedCall`,
`sharedTwice`, `sharedChain` in `internal/transpile/shared_test.go`):

```js
(chosen, typed) => (e) => { const choose = () => { chosen.set(typed.get()); typed.set(""); }; if ((e.key() === "Enter")) { e.preventDefault(); choose(); } }
```

A name given as the handler translates as its literal written in place:
`on.Click(reset)` gives the entry of `on.Click(func() { count.Set(0) })`
(`TestSharedByName`). A handler that reaches no shared function is translated
as before.

The body runs at the handler's own level, under the rules of each handler
that reaches it: it may read and set signals, call procedures, read streams,
dispatch, navigate, use element references and forms, set optimistic values,
and call package functions and other shared functions declared before it
(`sharedDispatch`, `sharedPkgFunc`, `sharedHold`). In an `Effect` function it
may do what the effect function may (`sharedEffect`). Its parameters and its
result are value types, with at most one unnamed result; the function, its
parameters and its locals are no captures (`sharedLocal`, `sharedResult`).

- Waiting: a shared function that calls a procedure, reads a stream with
  `Each`, or calls a shared function that waits, waits; each call of it
  waits too, and the handler becomes `async` (`sharedSave`,
  `sharedSaveChain`). `e.PreventDefault()` after such a call, or in a loop
  that holds one, is rejected, as after a procedure call. A nested function
  literal may not call a shared function that waits or that sets an
  optimistic value. This is decided from the source, before the call is
  translated.
- The event: a shared function that takes an `Event` can only be given as the
  handler, `on.KeyDown(submit)`; a call `submit(e)` is rejected. Pass it what
  it reads instead, as `e.Value()`.
- Captures: what the body reads from outside is captured by each handler, at
  the place the handler is written, as for a literal written there: a
  variable assigned between two handlers passes the value it has at each
  (`show` in `internal/templgen/testdata/golden/sharedhandlers`; each pass of
  a loop has its own function, `sharedLoop`). A name of the body that means another variable at the
  handler (declared again in a block between them) is rejected; a local of
  the handler's own body with the same name does not count
  (`sharedOwnLocal`, `sharedLaterName`).
- The value is fixed: the variable must be set once, to a literal of its
  component, with `:=` or `var` and no named function type (a method of
  that type could change it). Since it never changes, Go code of the server that passes or
  calls it runs the same body, as ordinary Go that nothing compares with the
  browser.
- Floating-point products: a shared body runs as a handler, only in the
  browser, so no server render is compared with it; its products need no
  conversion (`sharedFloat`, `sharedFloatName`) and `*=` is accepted
  (`sharedTimes`; coherence case `sharedFloatAssign`).
- Values: `Text`, `Attr`, `Derived`, `Class`, `Style` and an `Effect`'s
  watched value cannot use a shared function. A value calls a package
  function with values instead.

A rejection inside a shared body is reported at the handler's use of the
function, the call or the name, in the form of package functions
(`internal/templgen/testdata/errors/sharedhandlers`):

```
shared.templ:32:21: in function upper: calling strings.ToUpper is not supported in a reactive expression (at shared.templ:31:34)
```

The rejections, with their tests in
`internal/transpile/testdata/rejected/shared.go`:

```
capturing fn of type func() is not supported in a reactive expression; a handler shares only a function variable set once to a function literal of its component
sharing function variable choose, which is assigned again, (at the assignment)
sharing function variable choose, whose address is taken, (at the &)
sharing function variable act of the named type rejected.Act is not supported in a reactive expression; declare it with := and a function literal
recursive function variable again, which calls itself directly or through another function,
calling variadic function add
label is a shared handler function: only handlers may use it; a reactive value may call a package function instead
using shared function label except to call it
parameter s of bump of type rx.Signal[int]
calling two, which returns more than one result,
calling submit, which takes an Event: give it to the handler as on.KeyDown(submit), or pass it what it reads, as e.Value()
e.PreventDefault() would run after the event was handled: save, called before it, waits for a procedure call, a stream, ui.CopyText or a resource read; call it first
calling save, which waits for a procedure call, a stream, ui.CopyText or a resource read, in a nested function literal
calling hold, which sets an optimistic value, in a nested function literal
in function choose: chosen names another variable at this handler; rename one of them
in function bad: reading a next to a call that may change it
```

## What is rejected

Anything not named above is rejected, including:
- types: arrays, maps, pointers, interfaces, channels, other integer and float
  types, structs with unexported, embedded or tagged fields, and functions
  captured from outside;
- operators: bit operators on non-constant values, `%` on `float64`;
- statements: the type switch, `fallthrough`, `range` over anything but a
  slice, `defer`, `go`, labels, `goto`, multiple assignment, multiple results,
  assignment to a captured variable or to a function variable;
- expressions: indexing and slicing a string, slicing a slice, `append`,
  `copy`, `make`, conversions other than the ones listed, calls to any function
  or method not listed (`strings.ToUpper(name)`) and functions of the package
  that break the rules of "Package functions" in `docs/functions.md`;
- function variables: one that is not set once to a function literal of its
  component (a parameter, a call result, a package variable, two names in one
  declaration, assigned again, redeclared, assigned by `range`, or whose
  address is taken), a shared function used in a value, used other than by a
  call, or called with an `Event`, and the other rules of "Shared handler
  functions".

The translator reports every rejected construct of an expression, not only the
first. It returns no JavaScript when there is any error. Each error has a
source position and a message that names the construct. Example:

```
indexing a string is not supported in a reactive expression
calling strings.ToUpper is not supported in a reactive expression
```

Each is printed after its `file.templ:line:column:` position
(`internal/transpile/testdata/rejected/rejected.go`).

`templstack generate` works in stages and stops after the first stage that finds
problems: template syntax, then Go type errors, then the rejections in plain
templ expressions that read state (all of them, in every file of the package),
then the rejections in marker calls such as `Derived`, `Effect`, `Class` and
`Style`. A rejection in a marker call therefore shows only after the earlier
ones are fixed. A package that imports a failed package is not checked at all.

## How agreement is tested

Each case is an ordinary Go function in `internal/coherence/cases`. The Go
compiler compiles it and the translator translates the same source text. Both
run over fixed boundary values of each parameter type: for `int` the extremes
and values around 2^53, for `float64` not-a-number, infinities, zeros and
subnormals, for `string` empty, non-ASCII and astral text. The outcome is the
value or panic message plus final signal values. Floats compare by bit
pattern. A JavaScript error that is not a `Panic` fails the test. Rejections
are tested from `internal/transpile/testdata/rejected`. A handler that calls
`e.PreventDefault()` (case `eventPreventOnEnter`) compares only the statements
around the call: on the server it does nothing, so whether the browser
prevented is tested in `browser/e2e/prevent_e2e_test.go` instead. Run `scripts/test.sh`.
