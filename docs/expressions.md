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
| `int8` to `int64`, `uint` to `uint64` | in translated code; only `int` travels (`docs/values.md`) |
| named types over those four | behave as the underlying type |
| structs, slices | of these types; see "Structs and slices" |
| `Signal[T]`, `Computed[T]` | `T` as above; `Computed` is read-only |
| function literals | parameters and result use the types above |

Operators:

| Operand type | Operators |
| --- | --- |
| integers | `+ - * / %`, unary `-`, `== != < <= > >=`, wrapping at the type's width |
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
| `append(s, v...)`, `make([]T, n)` | in the forms whose result does not depend on capacity; see `docs/values.md` |
| `min(a, b, ...)`, `max(a, b, ...)` | Go's result for integers, floats and strings |
| `float64(i)` | nearest `float64` to an integer, ties to even |
| `int8(i)`, `uint64(i)`, ... | Go's conversion between integer types; see `docs/values.md` |
| `T(x)` | conversion between types with the same underlying type |
| `If(cond, a, b)` | `a` when `cond` is true, else `b`; both are evaluated, see "`If` evaluates both values" |
| `Format(v)` | `string`, the text form of a scalar; see "Text form" |
| `s.Get()`, `s.Set(v)` | read and write a `Signal` |
| `s.SetOptimistic(v)` | show a guess for a `Signal`; a statement of the handler's or `Effect` function's own body (`docs/reactivity.md`) |
| `e.Value()`, `e.Checked()`, `e.Key()`, `e.Detail()`, `e.Open()`, `e.ScrollLeft()` and the other scroll and size methods, `e.ClientX()` and the other pointer methods, `e.CtrlKey()` and the other modifier keys | read the handler's `Event`; see "Events" |
| `ui.Go(to)`, `ui.Replace(to)`, `ui.Back()`, `ui.BackOr(to)` | start a navigation in the browser, adding an entry, replacing the current one, going back, or back with `to` when there is no entry to go back to (`docs/redirects.md`); only in a handler or the function of an `Effect`, elsewhere `navigating outside a handler` |
| `DetailOf(e, fallback)` | the detail of the handler's `Event` as a value of `fallback`'s type, else `fallback` (`docs/handlers.md`, "Details that are not texts") |
| `Dispatch(name)`, `Dispatch(name, detail)` | dispatch an event of the application, `detail` a text or another value that travels; only in a handler or the function of an `Effect` (`docs/handlers.md`) |
| `r.Focus()`, `r.FocusFirst(selector)`, `r.FocusLast(selector)`, `r.Blur()`, `r.Select()`, `r.ScrollIntoView(options...)`, `r.Click()`, `r.ShowModal()`, `r.Show()`, `r.Close()`, `r.ShowPopover()`, `r.ShowPopoverAt(anchor)`, `r.HidePopover()`, `r.Reset()`, `r.RequestSubmit()`, `r.RequestFullscreen()`, `r.ScrollToChild(i, options...)` | act on the element of an `ElementRef` `r`; only in a handler or the function of an `Effect` (`docs/refs.md`) |
| `ElementByID("loadButton").Focus()`, and the other methods of a ref | act on the element with that id, found at the call; a constant id, the call written at once, only in a handler or the function of an `Effect` (`docs/refs.md`) |
| `p.Call(args)` | call the procedure `p` and wait for its result; see "Procedure calls" |
| `ui.CopyText(text)` | `bool`: copy text to the clipboard and wait for the browser; see `docs/browsercalls.md` |
| `ui.CopyTextOf(ref)` | `bool`: copy the text of the ref's element (an input's value) to the clipboard and wait for the browser; see `docs/browsercalls.md` |
| `ui.After(d, func() { ... })` | run a function once after a constant delay; see `docs/browsercalls.md` |
| `ui.AfterKeyed(key, d, func() { ... })` | the same, with one pending timer per constant key; see `docs/browsercalls.md` |
| `ui.Vibrate(d...)` | vibrate the device with constant durations; see `docs/browsercalls.md` |
| `ui.PostToWorker(message)` | post a string to the page's service worker; see `docs/browsercalls.md` |
| `ui.ExitFullscreen()` | leave fullscreen; see `docs/browsercalls.md` |
| `s.Each(args..., func(v V) { ... })` | read the stream `s`, where `p.Call` may stand (`docs/handlers.md`) |
| `sh.Refresh()` | render the shard `sh` again; only in a handler or the function of an `Effect` (`docs/shards.md`) |
| `res.Get(ctx, args...)`, `res.Refresh()` | read the resource `res`: in an expression, the page's copy, followed; in a handler or an `Effect` function, waiting for the server when the page holds none; `Refresh` asks again, only there (`docs/resources.md`) |
| `p.Pending()`, `p.Failed()` | `bool` and `string`: state of the calls of a procedure or stream `p`, of the requests of a shard or resource `p`, or of the submissions of a form `p`; allowed in any expression; see "Derived values and procedure state" |
| `f.Error(field)` | `string`, the message of a field of the form `f` for the submission the page shows (`docs/forms.md`) |
| `f.Progress()`, `f.Sent()`, `f.Total()` | `float64`, `int` and `int`: the share of the submission's body sent so far, from 0 to 1, and the bytes sent and in all, for a form with a file field; 0 on the server and otherwise (`docs/formuploads.md`, File uploads); allowed in any expression |
| `f.Name(rows, i, field)` | `string`, the name of field `field` of row `i` of the row field `rows`, `Items.2.Price`: the same text as on the server. An index outside 0 to 999, also one the browser computes, say from a signal, panics there as on the server: the console names the binding, block or handler that failed (`ui: form: Name: row 1000 is outside 0 to 999`), a binding keeps its old text, a block is not rendered again and a handler stops. That the path is a row's field, only the server checks for parts that are not constant: `f.Name("Items", 0, fld.Get())` with `""` or `"Prize"` gives `Items.0.` or `Items.0.Prize` in the browser, whose `Error` is `""`, where the server panics. For a row the page renders, it follows that row's error (`docs/formrows.md`, "Rows") |
| `f.Reset()` | a statement that clears the errors and `Failed()` of a form `f`, the values of its controls kept; only in a handler, elsewhere `Reset belongs in a handler` (`docs/forms.md`) |
| `f.Cancel()` | a statement that stops the submission of a form under way; only in a handler, elsewhere `Cancel belongs in a handler` (`docs/formuploads.md`, File uploads) |
| `f(args)` | call of a function value declared inside the expression |
| `lineTotal(a, b)` | call of a function of the same package; see "Package functions" in `docs/functions.md` |
| `masks.CPF(s)` | call of an exported function of another package of the same module, under the same rules; see "Functions of other packages" in `docs/functions.md` |
| `strings.HasPrefix`, `HasSuffix`, `Contains`, `ContainsAny`, `Index`, `ReplaceAll`, `Split`, `TrimSpace`, `TrimPrefix`, `Join`, `strconv.Itoa`, `strconv.FormatBool` | Go's result; see "Strings and parsing" in `docs/functions.md` |
| `format.Date`, `Number`, `Decimal`, `Money`, `Fixed`, `Plural`, `UpperFirst` | `string`, the same text on both sides, `""` for an argument out of the domain; see `docs/format.md` |
| `strings.ToUpper`, `strings.ToLower`, `url.QueryEscape`, `url.PathEscape`, `templ.URL` | Go's result, from twins on Go's own tables (Go's Unicode case mapping, not JavaScript's); see `docs/format.md` |
| `ParseInt(s)` | a `ParsedInt{Value int; OK bool}`; see "Strings and parsing" in `docs/functions.md` |
| `ParseDecimal(s, places)` | a `ParsedInt`: the decimal text `s` times 10^`places`; see "Strings and parsing" in `docs/functions.md` |
| `func() T { ... }()` | a function literal called in place |

A library call outside this table is refused: `cmp.Or(f.Error(""), other)` gives
`calling cmp.Or is not supported in a reactive expression`. Write
`If(f.Error("") != "", f.Error(""), other)`.

Statements inside a function literal: declaration with `:=` or `var` (a `var`
without a value starts at the zero value), assignment with `=` (also of
several values, `a, b = b, a`), `+=`, `-=`,
`*=`, `/=`, `%=`, `++` and `--`, `if` with optional initializer and `else`,
`for` in three forms (`for {}`, `for cond {}` and `for init; cond; post {}`),
`for` over a slice, an `int` (`for i := range n` and `for range n`, as in Go
1.22: the operand is evaluated once, `i` counts from 0 to n-1, and changing `i`
in the body does not change the loop) or a string's runes (`docs/values.md`), `switch`, `break`, `continue`,
`return`, nested blocks and call statements, `panic` of a `string` among
them: the browser throws a panic with the same message, and a panic of
another type is refused (`panic of a value of type int`). A function
literal has any number of parameters and at most one result. It sees and
changes the local variables of the literals around it.

Three things are refused in a function literal, because the server runs the
code and compares it with the browser:

- `x *= y` on floats, where the server runs the code (a value's literal, a
  function value, a template's statements): Go may fuse the product with a
  later addition and the browser cannot. The message is `x *= on float64 is not
  supported in a reactive expression: Go may fuse the product with an addition
  after it; write x = x * y`. In a handler `*=` stays.
- `return append(s, x)` of a variable `s` of the function around the literal:
  each call may write into the same array. Copy first, `s := append([]T{},
  x...)` (the message: `append to s, a variable of the function around the one
  that returns the result, is not supported in a reactive expression`).
- `Set` of a signal in a reactive expression whose root is not a handler,
  trigger, `Effect` or `Derived` function literal: `setting a signal outside a
  handler`. A value is computed on the server and again in the browser, and one
  that wrote state would show another text there.

`switch` runs as in Go: with a tag (compared as `==` compares, the tag
evaluated once) or without one, with an optional initializer, cases tried top
to bottom until one matches, `default` anywhere, no fall-through, and `break`
ends the switch, also inside a `for`. `fallthrough` is rejected (repeat the
statements, or list several values in one case), and so is the type switch
(switch on a value, or use `if`).

### Statements in templates

A template's `{{ }}`, and the initializer and post statements of its `if`,
`switch` and `for`, allow what a function literal allows, but write only the
template's own locals: declared at template level in the same component and,
in a block, inside the block. Refused, with the message's advice:

- `a, err := f()`, `v, ok := m[k]`, `var a, b = f()`: takes two values from
  one expression; load the data in a resource, whose errors are `cx.Fail`;
- `a, b := x, y`: write one assignment per statement;
- a call for its effect (`f(x)`, `s.Set(v)`): a render has no effects; compute
  a value with it, or call it in a handler or an effect;
- `p.Name = …`, `xs[i] = …`: a template writes only whole locals; declare a
  local with the new value;
- writing a package variable (declare a local), a parameter (declare a local,
  as `x := p`, and write it), a state (call its `Set` in a handler or an
  effect), a capture from outside the block (declare a local);
- `return`, `goto`, labels (use `if` and `else`), `defer`, `go` (use an
  effect), `break` or `continue` of the template's own loop (wrap the markup in
  `if`), a function literal among other statements (declare a handler alone).

URL state (`Query`, `QueryFlag`, a handle's `Use`) is never written while
rendering, in any template: a page marked `//templstack:server`, a layout, an
error page and a shard too, where a render may `Set` a `State`. The address
would not follow, so a load of `?page=99` and a navigation in place to it would
show different pages. Clamp into a local and render from it (for a value that
is no number, compute a local):

```templ
{{ p := Query(ctx, "page", 1) }}
{{ n := min(p.Get(), last) }}
<p>Page { n }</p>
```

Or redirect to the corrected address: `@ui.Redirect(to)` in a page marked
`//templstack:server`, a layout, an error page or a shard, `cx.Redirect(to)` in
a resource. A shard sets no argument either, whatever its kind
(`docs/shards.md`, "A shard does not set its arguments").

Stored state (`LocalStorage`, `SessionStorage`, `Memory`, a handle's `Use`) is
not `Set` while rendering either, as the server has no store
(`docs/storedstate.md`, "Writing"), and `SetOptimistic` runs while rendering on
no signal at all.

`templstack generate` refuses such a `Set`, whatever condition decides at run
time that it runs, in a template and in every Go function of a package that
holds templates, whatever it returns. It follows the signal, in the package,
through variables, the parameters of components and shards, a Go function that
sets its parameter, and a field of a struct the same function fills. The error
stands at the `Set`, or at the call of a Go function that sets its parameter.
It follows the signal into the other packages of the module that hold templates
too: a call that gives URL state, stored state, a leader signal or a shard's argument to a
component or a function there that sets it is refused at that call, however many
packages lie between, and so is a shard made of such a component; a call that
gives a `State` is fine. A `SetOptimistic` is refused where it is written,
whatever its signal.

A `Set` of a parameter of an exported component, or of an exported Go function
that returns one, is a warning unless other packages of the same run
(`templstack generate`, a whole module) call it and each of their calls is
checked: a kit generated alone and a component nobody uses have callers the run
does not know, and one may give URL state or stored state. A call is checked when
the generator follows its signal to where it is made, and finds neither. These
are not checked, and keep the warning:

- an element (`all[0]`), a loop's variable, what a helper returns, a field of a
  struct passed on or that is also given a value other than a struct literal;
- a setter held as a value (`f := kit.Tell`), or a component or function that
  gives its parameter to one: the calls of `f` are not seen;
- URL state or stored state given in a function literal that nothing the
  generator follows calls;
- a call read before the package it calls, in a run over several modules: their
  packages are read in the order of their directories' names, but for a package
  after those it imports in its own module.

Give the component the signal itself, and call it by its name. A run given some
directories warns only of the packages in them, and counts only their calls.

Generation does not refuse either state in any of the calls above, nor does it see
what a package without templates calls, a component of another module that the
run does not generate, a method called through an interface, a method value
(`f := p.Set`), a literal given to a helper, or a struct changed through a
pointer; such a call does not keep the warning either. There the render's panic
is what is left: the server panics at the `Set`, in a page render and in a shard
request, where a signal of URL state is refused as the shard's argument.

### Telling a later component while rendering

A page declares a `State` and gives it to its components; one sets it while it
renders, and those rendered after it read it:

```templ
{{ modelsOpen := State(ctx, false) }}
@models.Dialogs(modelsOpen)
@machines.DialogsAfter(modelsOpen)
```

`Dialogs` holds `{{ open.Set(shown.Get() != "") }}`, and `DialogsAfter` reads its
parameter in an `if` or a text. The components may be of other packages.

The order is the render's. What is rendered before the `Set` shows the value
from before it, and nothing goes back to correct it. In the browser the signal
starts from the value it had where the render first gave it to a marker (a
text, a block, a `Bind`, a handler that uses it, a shard's argument), and the
page keeps what the server wrote until the signal changes. So `Set` it before anything shows or
uses it, in the component that sets it too: then the page and the browser agree.
After a text that showed `false`, a `Set(true)` shows `true` in the texts below
it while the browser holds `false`: a handler reads `false`, and setting `false`
changes nothing.

- The signal is a `State` of the page, or of the component that places the
  others: never URL state, never stored state, and never an argument of a shard.
- A statement that calls `Set` runs on the server only: the page is marked
  `//templstack:server`, and the component that sets it stands outside every
  `if`, `for` and `switch` over state.
- A navigation that changes a render key starts this `State` again from its seed,
  and the render sets it again (`docs/urlstate.md`, "Which State is kept").

## Values in JavaScript

| Go | JavaScript |
| --- | --- |
| `bool` | boolean |
| `float64` | number |
| `string` | string |
| `int`, other integer types | `BigInt`, always inside the type's range |
| struct | object with the same field names |
| slice | array |
| `Signal[T]` | object with `get()` and `set(value)` |
| function literal | arrow function |

The output is one arrow function. Every variable the expression uses but does
not declare is a capture, and becomes one parameter in order of first use. A
constant is never a capture. A capture must be a `bool`, `int`, `float64`,
`string`, struct, slice, `Signal[T]` or `Computed[T]` (or a named type over the
scalars). Only `int` and `float64` travel as numbers: a capture of another
integer type, or of `float32`, is rejected (`docs/values.md`). The translator
returns the capture list next to the source.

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
fields it reads: `o.Form.Error(o.Name)`, with `o` a struct that holds a form
and a name, captures `o.Form`, a form, and `o.Name`, a string; deeper paths
work alike (`o.Inner.Form`). That is so where the server renders the
template and a marker binds the expression; a view or a block cannot build
a struct that holds a form or a signal, so the page that passes one is not
universal (`docs/bindings.md`, "Shared field components").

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
value. So is a path through a pointer (`o *Options`), which would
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

### Numbers, strings, structs and slices

How integers wrap, which conversions exist, what `len` of a string counts, how
structs and slices behave and "Fused multiply-add" are in `docs/values.md`.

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

A constant that depends on the target the program is built for is refused, as
the browser would get the generating machine's value: `runtime.GOOS`, `GOARCH`;
`os.PathSeparator`, `PathListSeparator`, `DevNull`, `O_APPEND`, `O_CREATE`,
`O_EXCL`, `O_SYNC`, `O_TRUNC`; `filepath.Separator`, `ListSeparator`; all of
`syscall`; one declared in a file with a build line or a `GOOS` or `GOARCH`
suffix (`log/syslog.LOG_ERR`); one derived from these in the application's
module (elsewhere it is not found). `math.MaxInt` and `strconv.IntSize` stay: an
`int` has 64 bits on every server. The refusal covers handlers and expressions
that read state, on a page marked `//templstack:server` too, and all that a block
or a page's view renders, names and options included (`docs/structurebodies.md`).
A handle's key or initial value, and a `Query` key that a `State`'s seed reads,
are errors of generation. Read it from a variable, which the server sends: a
parameter, a local outside the block, a function's result, in a view a resource's
field. Outside both, a value that reads no state (`@Text(runtime.GOOS)`), a name
or an option (`on.Debounce(Wait)`) is the server's own and may stay.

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

## Events

The `Event` of a handler and its methods: `docs/expressionhandlers.md`.

## Structs and slices

Structs, slices and their literals, `append`, `rx.Append`, `With` and
`Without`: `docs/values.md`.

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
before the call may be stale after it. If the call fails (`timeout` past its
[time limit](timelimits.md)) or the server function panics, the handler stops
at the call and the failure is reported in the browser's console. A call whose
page is released (the visitor follows a link in place) or that its policy
drops or replaces stops the handler silently: statements after `.Call()` may
never run, so nothing that must happen belongs there.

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

One function literal used by several handlers: `docs/expressionhandlers.md`.

## What is rejected

Anything not named above is rejected, including:
- types: arrays, maps, pointers but optional values (`*bool`, `*int`,
  `*float64`, `*string`: `docs/values.md`), interfaces, channels, `uintptr`, `float32`,
  integer types other than `int` where a value travels (`docs/values.md`),
  function values except as arguments of function parameters
  (`docs/values.md`, "Function values"), structs with unexported, embedded
  or tagged fields;
- operators: bit operators on non-constant values, `%` on `float64`;
- statements: the type switch, `fallthrough`, `range` over anything but a
  slice, an `int` or a string (a map: "a map's order differs between runs;
  range a slice in the order wanted"; a string in a template's own loop:
  "range strings.Split(s, \"\")"; a channel: "load the values
  in a resource"; a function iterator: "collect its values into a slice where
  the data is loaded"), `defer`, `go`,
  labels, `goto`, several values from one call (`a, b := f()`; `a, b = x, y`
  is allowed, `docs/values.md`), multiple results, assignment to a
  captured variable or to a function variable;
- expressions: indexing and slicing a string, slicing a slice, `append` and
  `make` outside the forms of `docs/values.md`, `copy`, conversions other than the ones listed, calls to any function
  or method not listed (`fmt.Sprint(name)`), a constant of the build target
  ("Constants are folded with Go's rules") and functions of the package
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
calling fmt.Sprint is not supported in a reactive expression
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
