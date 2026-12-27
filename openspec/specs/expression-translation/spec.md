# expression-translation Specification

## Purpose

Turns a type-checked Go reactive expression into JavaScript source that the
browser can run, and reports precisely what it cannot translate.

## Requirements

### Requirement: Translation of a type-checked expression
The translator SHALL accept one Go expression together with the type
information and the syntax of the package that contains it, and return
JavaScript source for it. It SHALL NOT need the expression to be compiled or
run. For the same input it SHALL always return the same output.

#### Scenario: Expression inside a larger file
- **WHEN** the translator is given an expression node from a type-checked Go file
- **THEN** it returns JavaScript source for that expression only

#### Scenario: Repeatable output
- **WHEN** the same expression is translated twice
- **THEN** both outputs are byte-for-byte equal

#### Scenario: Function declared in another file of the package
- **WHEN** an expression calls a function declared in another file of the same package
- **THEN** the translator reads that function's body from the package's syntax and translates it

### Requirement: Captured names become parameters
The output SHALL be one JavaScript function expression. Each variable the Go
expression uses but does not declare is a capture, but for a variable whose
fields are captured one by one as field paths. The function SHALL take
one parameter per capture, in the order of first use, and return the value of
the Go expression. The translator SHALL return the list of captures in that
same order, each with its Go expression and type.

#### Scenario: Two captures
- **WHEN** `count.Get() + step` is translated, where `count` and `step` are declared outside the expression
- **THEN** the output is a function of two parameters, and the capture list is `count`, then `step`

#### Scenario: No captures
- **WHEN** `1 + 2` is translated
- **THEN** the output is a function of no parameters that returns the `int` value `3`

#### Scenario: Capture used twice
- **WHEN** `n * n` is translated with `n` declared outside
- **THEN** the capture list holds `n` once

#### Scenario: Function literal as the expression
- **WHEN** `func() { count.Set(0) }` is translated with `count` declared outside
- **THEN** calling the output with a signal returns a function, and calling that function sets the signal to `0`

### Requirement: Captures are limited to transferable types
A capture SHALL have one of the types `bool`, `int`, `float64` or `string`, a
struct or slice type accepted as a value type by the reactive expression
vocabulary (none holding an integer type other than `int`), `rx.Signal[T]` or `rx.Computed[T]` of a value type, a procedure
`ui.Proc0` to `ui.Proc3` or stream `ui.Stream0` to `ui.Stream3`, a shard
`ui.Shard0` to `ui.Shard3`, an `ElementRef`, a `Form[T]`, or a named type
of the value types. A capture of any other type, including a function and an
integer type other than `int`, SHALL be rejected, with `use int and convert at
the boundary, as int(id)`. Under `BrowserLocals`, a capture that is a local of
the browser's own render SHALL have any integer type, and a template's
parameter of a function type SHALL be a capture of code `x`. A constant SHALL
NOT be a capture.

#### Scenario: Function capture rejected
- **WHEN** an expression calls a function variable declared outside the expression
- **THEN** the expression is rejected and the message names the variable

#### Scenario: Constant not captured
- **WHEN** `n + limit` is translated with `limit` a constant declared outside
- **THEN** the capture list holds only `n`

#### Scenario: Struct capture
- **WHEN** an expression reads `profile.Name` with `profile` a struct declared outside
- **THEN** the capture list holds `profile.Name`, a string

#### Scenario: Struct used as a value
- **WHEN** an expression passes `profile`, a struct declared outside, to a function
- **THEN** the capture list holds `profile`

#### Scenario: Shard capture
- **WHEN** a handler calls `results.Refresh()` with `results` a `ui.Shard1[rx.Signal[string]]` of the package
- **THEN** the capture list holds `results`

#### Scenario: A sized integer capture
- **WHEN** an expression reads `listing.Count`, an `int64`, `files`, a `[]File` with a field `Size int64`, or `rx.Signal[[]int64]` is a parameter
- **THEN** the errors are `capturing listing.Count of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)`, `capturing files of type []rejected.File with the field File.Size of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)` and `parameter of type rx.Signal[[]int64]`

### Requirement: Captures are read-only
An assignment to a capture SHALL be rejected, in every assignment form. The
browser receives a copy of the value, so a write there could not reach the
variable on the server. State that changes belongs in a signal.

#### Scenario: Assignment to a capture
- **WHEN** `func() { total = total + 1 }` is translated with `total` declared outside the expression
- **THEN** the expression is rejected and the message names `total`

#### Scenario: Increment of a capture
- **WHEN** `func() { total++ }` is translated with `total` declared outside the expression
- **THEN** the expression is rejected

### Requirement: Values in JavaScript
Translated code SHALL represent `bool` as a JavaScript boolean, `float64` as
a number, `string` as a string, `int` as a `BigInt` within the 64-bit signed
range, every other integer type but `uintptr` as a `BigInt` within its own
range, a struct as a plain object keyed by the Go field names, a slice as an
array, and a signal as an object with `get()` and `set(value)`. Parameters
SHALL be passed and results returned in this form. Translated code SHALL NOT
change an object or array it receives or creates; a change to a struct
builds a new object.

#### Scenario: Integer result
- **WHEN** the translation of `n + 1` is called with the `BigInt` `1n`
- **THEN** it returns the `BigInt` `2n`

#### Scenario: Signal parameter
- **WHEN** the translation of `count.Get()` is called with an object whose `get()` returns `7n`
- **THEN** it returns `7n`

#### Scenario: Frozen input
- **WHEN** the translation of a function literal that assigns a field of its struct parameter is called with a frozen object
- **THEN** it runs without error and the object is unchanged

### Requirement: Self-contained output
Translated code SHALL refer to nothing but its own parameters, its own local
names, the functions it defines and one fixed name for the browser helper
module. It SHALL be valid in a JavaScript module in strict mode and SHALL NOT
use `eval` or `new Function`. The helper module SHALL have no dependencies
and need no build step.

#### Scenario: Helper module supplied by the caller
- **WHEN** a caller binds the fixed helper name to the browser helper module and evaluates the output
- **THEN** the output runs without any other global name defined by the framework

#### Scenario: Called function inside the output
- **WHEN** the translation of an expression that calls a package function is evaluated with only the helper name bound
- **THEN** it runs and returns the Go result

### Requirement: Go names are safe in JavaScript
Every Go name SHALL map to a JavaScript name that is not a reserved word and
that keeps Go's scoping: two different Go variables with the same name SHALL
NOT be confused, including when an inner declaration reads the outer variable
of the same name.

#### Scenario: Reserved word as a name
- **WHEN** an expression uses a variable named `class` or `new`
- **THEN** the output is valid JavaScript and gives the same result as Go

#### Scenario: Letter that JavaScript does not accept in a name
- **WHEN** an expression uses a variable whose name holds a non-ASCII letter, such as `é`, `名前` or U+2E2F
- **THEN** the output is valid JavaScript and gives the same result as Go

#### Scenario: Blank identifier
- **WHEN** a function literal has a parameter named `_` or assigns to `_`
- **THEN** the output is valid JavaScript and the assigned expression is still evaluated

### Requirement: Rejections are reported with positions
When an expression contains anything outside the reactive expression
vocabulary, the translator SHALL return no JavaScript. It SHALL report every
rejected construct in the expression, each with its source position and a
message that names the construct.

#### Scenario: Two problems in one expression
- **WHEN** `strings.ToUpper(name) + string(items[0])` is translated
- **THEN** the translator reports at least two errors, each with a different position, and returns no JavaScript

#### Scenario: Message names the construct
- **WHEN** `s[0]` is translated with `s` of type `string`
- **THEN** the error message says that indexing a string is not supported

### Requirement: Capture types are described
The translator SHALL return, for each capture, a descriptor of its full
type: `i`, `f`, `t` and `b` for `int`, `float64`, `string` and `bool`; a
slice as its element's descriptor in brackets; a struct as its fields in
declaration order, each `name:descriptor`, separated by commas, in braces; a
signal or derived value as `s` followed by the descriptor of its value; a
procedure or stream as `p`; a shard as `h`; a ref as `r`; a form as `F`. A
named type SHALL be described as its underlying type.

#### Scenario: Slice of structs
- **WHEN** an expression captures `users` of type `[]User` with `type User struct { Name string; Tags []string }`
- **THEN** its descriptor is `[{Name:t,Tags:[t]}]`

#### Scenario: Signal of a slice
- **WHEN** an expression captures a `rx.Signal[[]int]`
- **THEN** its descriptor is `s[i]`

#### Scenario: Shard
- **WHEN** an expression reads `results.Pending()` with `results` a `ui.Shard2[rx.Signal[string], int]`
- **THEN** the descriptor of `results` is `h` and the expression is `(results) => results.pending()`

### Requirement: Reactivity is reported
The translator SHALL report whether the value of an expression can change in
the browser: true when it reads a signal, a derived value, or the `Pending`
or `Failed` of a procedure or a shard, and false otherwise, so a caller can
render a value that cannot change once and without a binding.

#### Scenario: Procedure state is reactive
- **WHEN** `save.Pending()` is translated
- **THEN** the expression is reported as reactive

#### Scenario: Shard state is reactive
- **WHEN** `results.Failed()` is translated
- **THEN** the expression is reported as reactive

#### Scenario: Scalar captures only
- **WHEN** `a + b` is translated with `a` and `b` of type `int`
- **THEN** the expression is reported as not reactive

### Requirement: Navigation calls are translated
In a handler or effect function, `ui.Go(x)` SHALL translate to a call of the
helper module's `go` with `x` and the value `false`, `ui.Replace(x)` to the
same call with `true`, and `ui.Back()` to a call of its `back`. A constant
argument that is an absolute URL SHALL add a third argument `true`, which
lets the browser load it; without it the browser accepts paths only. They SHALL
need no capture, SHALL NOT make the function asynchronous, and the output
SHALL stay self-contained.

#### Scenario: Go
- **WHEN** `func() { ui.Go("/posts/" + id.Get()) }` is translated
- **THEN** the output calls `$.go` with the concatenated path and `false`

#### Scenario: Replace
- **WHEN** `func() { ui.Replace("/a") }` is translated
- **THEN** the output calls `$.go("/a", true)` in the same form

#### Scenario: Constant external URL
- **WHEN** `func() { ui.Go("https://pay.example/checkout") }` is translated
- **THEN** the output calls `$.go("https://pay.example/checkout", false, true)`

#### Scenario: Back
- **WHEN** `func() { ui.Back() }` is translated
- **THEN** the output calls `$.back()`

#### Scenario: Pinned output
- **WHEN** the same source is translated twice
- **THEN** both outputs equal the golden file byte for byte

### Requirement: Navigation calls are rejected where they cannot run
The same calls anywhere but a handler or effect function SHALL be rejected
with the message "navigating outside a handler", and a call with a constant
argument that the destination rule refuses SHALL be rejected with a message
that names the argument.

#### Scenario: Outside a handler
- **WHEN** `ui.Go("/a")` is translated as a reactive value
- **THEN** the translation is rejected with "navigating outside a handler" and its position

#### Scenario: Refused constant
- **WHEN** `func() { ui.Go("//evil.example") }` is translated
- **THEN** the translation is rejected and the message names `//evil.example`

### Requirement: Shard refresh translation
`x.Refresh()` on a shard capture SHALL translate to a call of the capture's
`refresh` method, not awaited, and SHALL count as a call with effects in the
evaluation-order rules. The server SHALL write a shard capture's payload as
the shard's name.

#### Scenario: Translated call
- **WHEN** `func() { results.Refresh() }` is translated
- **THEN** the output calls `results.refresh()` in a function that is not `async`

#### Scenario: Payload
- **WHEN** a page renders a handler that captures the shard `hello.results`
- **THEN** the capture's payload entry is the string `hello.results`

### Requirement: Translating Dispatch and Detail
`Dispatch` SHALL be translated in an event handler, a root function
literal with no parameter or one `rx.Event` parameter, to a call of the
helper `dispatch` with the handler's event and the arguments; a handler
without an event parameter SHALL get one. `Dispatch` outside a handler, an
`Effect` function or a trigger SHALL be rejected. `e.Detail()` SHALL be
translated like `e.Key()`.

#### Scenario: Handler without an event parameter
- **WHEN** the handler `func() { Dispatch("todo:saved") }` is translated
- **THEN** the result is `() => (e$) => { $.dispatch(e$, "todo:saved"); }`

#### Scenario: Effect function
- **WHEN** an `Effect` function calls `Dispatch("todo:saved")`
- **THEN** generation succeeds (see "Translating Dispatch in an Effect function")

#### Scenario: Reactive value
- **WHEN** a reactive text calls `Dispatch("todo:saved")`
- **THEN** generation fails with "dispatching outside a handler"

### Requirement: Dispatch names are checked at generation
The name of `Dispatch` SHALL be a constant that follows the application event
name rule, and `Dispatch` SHALL take at most one detail; anything else SHALL
be rejected with a message naming the construct.

#### Scenario: Two details
- **WHEN** a handler calls `Dispatch("todo:saved", "a", "b")`
- **THEN** generation fails with a message about the detail

#### Scenario: Name refused
- **WHEN** a handler calls `Dispatch("click")`
- **THEN** generation fails and the message gives the name rule

#### Scenario: Name not a constant
- **WHEN** a handler calls `Dispatch(name)` with `name` a variable
- **THEN** generation fails with a message that the name must be a constant

### Requirement: Translating Each
`s.Each(args..., func(v V) { ... })` SHALL be translated, where a procedure
`Call` may stand, to an awaited call of the stream's `each` with the
arguments and the function. Its last argument SHALL be a function literal,
which is a nested literal: it may not call a procedure or a stream. `Pending`
and `Failed` of a stream SHALL be translated as those of a procedure.

#### Scenario: Each in a handler
- **WHEN** the handler `func() { feed.Each(q.Get(), func(r string) { rows.Set(r) }); done.Set(true) }` is translated
- **THEN** the result is `(feed, q, rows, done) => async () => { (await feed.each(q.get(), (r) => { rows.set(r); })); done.set(true); }`

#### Scenario: Function value as last argument
- **WHEN** a handler calls `feed.Each(q.Get(), show)` with `show` a variable
- **THEN** generation fails with a message that the last argument must be a function literal

#### Scenario: Each outside a handler
- **WHEN** a reactive value calls `feed.Each`
- **THEN** generation fails with "calling a procedure outside a handler"

#### Scenario: Call in the function of Each
- **WHEN** the function of `Each` calls a procedure
- **THEN** generation fails with "calling a procedure in a nested function literal"

### Requirement: Handlers of two ints
A handler of type `func(int, int)`, the function of `on.SizeChange`, SHALL be
translated with its two parameters in order, receiving 64-bit integers.

#### Scenario: Width and height
- **WHEN** `on.SizeChange(func(w, h int) { area.Set(w * h) })` gets 200 and 50
- **THEN** `area` holds 10000

### Requirement: Ref methods in handlers and effect functions
A call of a method of an `ElementRef` SHALL be translated in a handler or an
effect function, to the method of the decoded ref, with the ref a capture
of type `r`; anywhere else, and any other use of a ref, SHALL be refused.

#### Scenario: Focus in a handler
- **WHEN** a handler is `func() { field.Focus() }`
- **THEN** its JavaScript calls `field.focus()` and its capture type is `r`

#### Scenario: Ref in a reactive value
- **WHEN** a reactive text reads a ref
- **THEN** generation fails

### Requirement: Optimistic value translation
`x.SetOptimistic(v)` SHALL translate to a call of the signal's `optimistic`
method with the value and the run, not awaited. A root literal that uses it
SHALL declare the run as one more parameter, `run$`, a name no Go
identifier can take: after its own parameters, and after the event slot
when it is a handler without parameters. The output of a literal that does
not use it SHALL be unchanged.

#### Scenario: Translated call
- **WHEN** `func() { done.SetOptimistic(true) }` is translated
- **THEN** the output is `(done) => (e$, run$) => { done.optimistic(true, run$); }`, not `async` because of it

#### Scenario: Handler with an event
- **WHEN** `func(e Event) { title.SetOptimistic(e.Value()) }` is translated
- **THEN** the run follows the event: `(e, run$)`

#### Scenario: Effect function
- **WHEN** an `Effect` function `func(q string) { query.SetOptimistic(q) }` is translated
- **THEN** the run follows the value: `(q, run$)`

#### Scenario: Handler without it
- **WHEN** an existing handler that does not call `SetOptimistic` is translated
- **THEN** its output is byte-identical to the output before this change

### Requirement: Form state in expressions
A form value captured by an expression SHALL be described as a form capture.
`f.Error(x)`, `f.Pending()`, `f.Failed()`, `f.Progress()`, `f.Sent()` and
`f.Total()` SHALL translate to reads of the page's form state and count as
reactive reads, in any reactive expression and in handlers. `f.Name(r, i, x)`
SHALL translate to the name the server gives. `f.Values(...)` and
`f.Attrs()` inside a reactive expression or a handler SHALL be rejected with
a message that they run on the server only.

#### Scenario: Error text
- **WHEN** a template writes `<span>{ signup.Error("Email") }</span>`
- **THEN** the span is a reactive text that follows the form's errors in the browser

#### Scenario: Pending attribute
- **WHEN** a template writes `disabled?={ signup.Pending() }`
- **THEN** the attribute follows the form's pending state

#### Scenario: Values in a handler
- **WHEN** a handler reads `signup.Values(Signup{})`
- **THEN** generation fails with a message that `Values` runs on the server only

#### Scenario: Progress value
- **WHEN** a template writes `<progress value={ upload.Progress() }>`
- **THEN** the attribute follows the upload's progress in the browser, and is `0` in the page the server renders

#### Scenario: Error of a row's field
- **WHEN** a row loop writes `<span>{ order.Error(order.Name("Items", i, "Price")) }</span>`
- **THEN** the span follows the error of `Items.N.Price` of that row in the browser, and the server renders the same text

#### Scenario: Same name on both sides
- **WHEN** `order.Name("Items", 12, "Price")` is computed on the server and in the browser
- **THEN** both give `Items.12.Price`

### Requirement: Translating PreventDefault
`e.PreventDefault()` SHALL be translated to `e.preventDefault()` on the
handler's event view, and the result SHALL report that the handler prevents.
It SHALL be accepted only as a statement of the root handler literal's own
body, also inside its `if` and `for` blocks, after no call that waits,
resource reads included, in source order, and
in no loop that holds one. Each other place SHALL be rejected with a message
that it would run after the event was handled.

#### Scenario: Before a procedure call
- **WHEN** the handler `func(e Event) { e.PreventDefault(); count.Set(double.Call(1)) }` is translated
- **THEN** the result is `(count, double) => async (e) => { e.preventDefault(); count.set((await double.call(1n))); }`

#### Scenario: After a procedure call
- **WHEN** a handler calls `double.Call(1)` and then `e.PreventDefault()`
- **THEN** translation fails, saying `e.PreventDefault()` would run after the event was handled

#### Scenario: After a resource read
- **WHEN** a handler reads `rows.Get(ctx, 1)` and then calls `e.PreventDefault()`
- **THEN** translation fails, saying the handler waits for a procedure call, a stream, ui.CopyText or a resource read before it

#### Scenario: In a nested function literal
- **WHEN** a handler calls `e.PreventDefault()` inside a function literal of its own
- **THEN** translation fails, saying a nested function literal may run at any time

#### Scenario: In a loop that waits
- **WHEN** a handler's `for` loop calls `e.PreventDefault()` and a stream's `Each`
- **THEN** translation fails, saying a later pass of the loop comes after the wait

#### Scenario: Wait in another branch
- **WHEN** a handler calls `double.Call(1)` in the `if` branch and `e.PreventDefault()` in the `else` branch
- **THEN** translation fails, as source order decides, saying the handler waits before it

#### Scenario: After a shared function that waits
- **WHEN** a handler calls `save()`, a shared function that calls a procedure, and then `e.PreventDefault()`
- **THEN** translation fails, saying `save`, called before it, waits for a procedure call, a stream, ui.CopyText or a resource read

#### Scenario: Shared function that waits later in a loop
- **WHEN** a handler writes `for i := 0; i < 2; i++ { e.PreventDefault(); save() }`, where `save` is a shared function that calls a procedure
- **THEN** translation fails, saying `save`, called in the loop around it, waits for a procedure call, a stream, ui.CopyText or a resource read

#### Scenario: Shared function given as the handler
- **WHEN** `on.KeyDown(submit)` is translated, where `submit` is `func(e Event) { e.PreventDefault(); save.Call(text.Get()) }`
- **THEN** the call is accepted, as in a handler literal of the same body, and the result reports that the handler prevents

#### Scenario: After ui.CopyText imported with a dot
- **WHEN** a file imports `ui` with a dot and a handler calls `CopyText("x")` and then `e.PreventDefault()`
- **THEN** translation fails, saying `e.PreventDefault()` would run after the event was handled

### Requirement: Field paths are captured on their own
When an expression reads exported fields selected by value from a struct
variable declared outside it and does not use the variable itself as a
value, each such field path SHALL be one capture of the field's type, once
per expression. A struct that can be captured as a whole and that the
expression also uses as a value SHALL be captured whole, once, with no
capture of its paths. Each expression decides on its own.

#### Scenario: Form and name of an options struct
- **WHEN** `o.Form.Error(o.Name) != ""` is translated with `o` a struct declared outside holding a `ui.Form[T]` and a `string` field `Name`
- **THEN** the captures are `o.Form`, a form, then `o.Name`, a string, and the output is `(o_Form, o_Name) => (o_Form.error(o_Name) !== "")`

#### Scenario: Same path twice, two variables
- **WHEN** an expression reads `opts.Name` twice and `other.Form` once, `opts` and `other` both such structs
- **THEN** `opts.Name` is one capture and `other.Form` another

#### Scenario: Signal path in a handler
- **WHEN** `func() { o.Value.Set("") }` is translated with `o.Value` a `rx.Signal[string]` field of such a struct
- **THEN** the capture is `o.Value`, a signal, and the handler sets it

#### Scenario: Fields of a struct that can be captured whole
- **WHEN** `size.Width + size.Height` is translated with `size` a struct of value fields declared outside
- **THEN** the captures are `size.Width` and `size.Height`, two `int`s

#### Scenario: Nested path and sub-struct
- **WHEN** an expression reads `r.Owner.Name` and another compares `r.Owner == s.Owner`, `Owner` a struct field
- **THEN** the first captures `r.Owner.Name`, a string, and the second `r.Owner` and `s.Owner`, structs

#### Scenario: Struct captured whole
- **WHEN** `sameSize(size, other)` is translated with `size` and `other` structs of value fields declared outside and `sameSize` a function of the package
- **THEN** the capture list holds `size` and `other`, as before

#### Scenario: Loop variable read by a field
- **WHEN** `func() { pick.Set(r.ID) }` is translated with `r` the variable of a `for` over rows of eight fields
- **THEN** the captures are `pick` and `r.ID`, an `int`, and the marker of each row carries the id, not the row

#### Scenario: Struct used whole and by fields
- **WHEN** an expression passes `row` to a function and reads `row.ID`
- **THEN** the capture list holds `row` once, and no path of it

#### Scenario: Field of a struct holding a value that cannot travel
- **WHEN** an expression reads `s.ID` of a struct `s` that also holds a `time.Time`
- **THEN** the capture is `s.ID`, and an expression that uses `s` itself as a value is rejected

#### Scenario: Same result on both sides
- **WHEN** a coherence case reads value fields, a nested struct and a slice index through field paths of a struct with an unexported field
- **THEN** Go and JavaScript give the same value or the same panic for each input

### Requirement: Field paths that cannot be captured are rejected
A field path through a pointer, a field selection from anything but a
variable of the package, and a path whose own type cannot be captured SHALL
be rejected
with a message that names the path, and for its type the field that keeps it
from being captured, and says what to pass instead.

#### Scenario: Path through a pointer
- **WHEN** an expression reads `o.Form.Error(o.Name)` with `o` a `*FieldOptions`
- **THEN** it is rejected with `reading o.Form through a pointer is not supported in a reactive expression; pass the struct by value, or the field itself as a parameter`

#### Scenario: Path of a type that cannot be captured
- **WHEN** an expression compares `opts.Nested`, a struct holding a form, used as a value
- **THEN** it is rejected with a message that starts `capturing opts.Nested of type` and names `the field Form of type ui.Form[...]`

#### Scenario: Field of a function result
- **WHEN** an expression reads `options().Form.Error("Email")`
- **THEN** it is rejected with `reading options().Form, which is no field path of a variable, is not supported in a reactive expression; read it from a parameter or a variable, as o.Form`

#### Scenario: Field of a variable of another package
- **WHEN** an expression reads `procpkg.Opts.Form.Error(procpkg.Opts.Name)` with `procpkg.Opts` a struct holding a form
- **THEN** it is rejected with `reading procpkg.Opts.Form, a field of a variable of another package, is not supported in a reactive expression; pass it as a parameter or read it through a variable of this package`

### Requirement: Resetting a form in a handler
`f.Reset()` SHALL translate, as a statement of a handler only, to clearing
the form's errors and `Failed()` on the page. Anywhere else in a reactive
expression it SHALL be rejected with a message that `Reset` belongs in a
handler.

#### Scenario: Reset in a handler
- **WHEN** a template writes a click handler whose body is `add.Reset()`
- **THEN** the click clears the form's errors and `Failed()`

#### Scenario: Reset in an expression
- **WHEN** a reactive expression that is no handler calls `add.Reset()`
- **THEN** generation fails with a message that `Reset` belongs in a handler

### Requirement: Called functions travel with the expression
The output of an expression that calls package functions SHALL define each
function it reaches, directly or through other functions, once, inside its
own source, before the value is returned. Every expression SHALL carry its
own copy. A called function's parameters and locals SHALL NOT become
captures. The output of an expression that calls none SHALL be unchanged.

#### Scenario: One definition per expression
- **WHEN** `lineTotal(a, b) + lineTotal(c, d)` is translated
- **THEN** the output defines `lineTotal` once and calls it twice

#### Scenario: Chain of functions
- **WHEN** an expression calls `total`, which calls `lineTotal`
- **THEN** the output defines both functions and runs without any other name

#### Scenario: Locals are not captures
- **WHEN** `lineTotal(price.Get(), 3)` is translated, where `lineTotal` declares the local `p`
- **THEN** the capture list holds only `price`

#### Scenario: Expression without calls
- **WHEN** an expression that calls no package function is translated
- **THEN** its output is byte-identical to the output before this change

### Requirement: Rejections in a called function are reported at the call
A rejection found in the body of a called function SHALL be reported at the
position of the call in the expression, with a message that names the
function, the rejected construct and the construct's position in the
function's file, or in its template when the file is generated from one.

#### Scenario: Function in another file
- **WHEN** a template calls `lineTotal`, declared in `money.go`, whose body reads a package variable
- **THEN** generation fails at the call in the template, and the message names `lineTotal`, the variable and `money.go` with its line

#### Scenario: Function in another template
- **WHEN** a template calls `lineTotal`, declared in another template of the package, whose body reads a package variable
- **THEN** generation fails at the call, and the message names `lineTotal` and the line of the other template

#### Scenario: Two expressions calling one rejected function
- **WHEN** two expressions of a template call the same rejected function
- **THEN** generation reports an error at each call

### Requirement: Cancelling a form in a handler
`f.Cancel()` SHALL translate, as a statement of a handler only, to stopping
the form's submission under way. Anywhere else in a reactive expression it
SHALL be rejected with a message that `Cancel` belongs in a handler.

#### Scenario: Cancel in a handler
- **WHEN** a template writes a click handler whose body is `upload.Cancel()`
- **THEN** the click stops the form's submission

#### Scenario: Cancel in an expression
- **WHEN** a reactive expression that is no handler calls `upload.Cancel()`
- **THEN** generation fails with a message that `Cancel` belongs in a handler

### Requirement: Each in a trigger handler
`s.Each(...)` in the handler of a trigger (`on.Visible`, `on.Interval`,
`on.SizeChange`) SHALL be translated as in an event handler, with the same
rules, so a stream starts without a click.

#### Scenario: Stream started when visible
- **WHEN** a template holds `on.Visible(func() { Ticks.Each(func(v int) { n.Set(v) }) }, on.Once)`
- **THEN** generation succeeds and the trigger's expression is `(Ticks, n) => async () => { (await Ticks.each((v) => { n.set(v); })); }`

### Requirement: Shared functions travel with the handler
A handler that calls a shared function SHALL define it, and every shared
function it reaches through it, once, inside its own body, before its first
statement. Each handler SHALL carry its own copy. A handler given a shared
function as its function SHALL translate as the literal of that function
written in its place; a shared function used as a value SHALL NOT. The output of a handler that reaches no shared
function SHALL be unchanged.

#### Scenario: Called twice in one handler
- **WHEN** a handler calls `choose()` in both branches of an `if`
- **THEN** its output defines `choose` once and calls it twice

#### Scenario: Two handlers
- **WHEN** two handlers of a template call `choose`
- **THEN** each handler's output defines `choose`

#### Scenario: Given as the handler
- **WHEN** `on.Click(reset)` is translated, with `reset` declared as `func() { count.Set(0) }`
- **THEN** its output equals the output of `on.Click(func() { count.Set(0) })`

#### Scenario: Used as a value
- **WHEN** the value `label` of `Derived(ctx, label)` is translated, with `label` a shared function
- **THEN** translation fails, saying only handlers may use `label`

#### Scenario: Handler without shared functions
- **WHEN** a handler that reaches no shared function is translated
- **THEN** its output is byte-identical to the output before this change

### Requirement: Rules inside a shared function
A shared function's body SHALL be translated under the rules of each handler
that reaches it: what that handler's own body may do, it may do, and what it
may not, it may not. Its parameters and its result SHALL be value types, with
at most one result. The function itself, its parameters and its locals
SHALL NOT be captures; what it reads from outside SHALL be.

#### Scenario: Dispatch from a shared function
- **WHEN** a click handler calls `announce`, a shared function that calls `rx.Dispatch("item-added")`
- **THEN** the handler's output defines `announce` inside the handler's body, where it dispatches `item-added` through the handler's event view

#### Scenario: Signal parameter
- **WHEN** a handler calls `bump(count)`, with `bump` declared as `func(s Signal[int]) { s.Set(s.Get() + 1) }`
- **THEN** translation fails, naming the parameter `s` of `bump` and its type

#### Scenario: Evaluation order inside the body
- **WHEN** a shared function returns `a + f()`, where `a` is its local and `f` a literal of its own that assigns `a`
- **THEN** translation fails and the message starts with the function's name and names `a`

#### Scenario: Float products in a shared function
- **WHEN** `on.Click(scale)` is translated, with `scale` declared as `func() { x.Set(a.Get() * b.Get()) }` over `float64` signals
- **THEN** translation succeeds, the result lists no float products, and the generated form passes `scale` unchanged

#### Scenario: Locals are not captures
- **WHEN** a handler calls `choose`, which declares the local `v`
- **THEN** the capture list does not hold `v`

#### Scenario: Shared function not captured
- **WHEN** the handler `func() { choose() }` is translated, where `choose` is a shared function that reads `typed` and sets `chosen`
- **THEN** the capture list holds `typed` and `chosen`, in the order `choose` first uses them, and not `choose`

### Requirement: Shared functions that wait
A shared function that calls a procedure, reads a stream with `Each`, or
calls a shared function that waits, SHALL wait in the browser, and each call
of it SHALL wait for it to finish before the handler goes on. A nested
function literal SHALL NOT call a shared function that waits.

#### Scenario: Statement after the call
- **WHEN** a handler runs `save(); done.Set(true)`, where `save` calls a procedure
- **THEN** `done` is set after the procedure's answer, as in Go

#### Scenario: Waiting call in a nested literal
- **WHEN** a handler declares `later := func() { save() }`, where `save` calls a procedure
- **THEN** translation fails, saying `save` waits and cannot be called in a nested function literal

### Requirement: Optimistic values in shared functions
A shared function that calls `SetOptimistic`, or calls a shared function
that does, SHALL NOT be called from a nested function literal, as
`SetOptimistic` written there is refused. The refusal SHALL name the
function and say it sets an optimistic value.

#### Scenario: Optimistic value from a stream callback
- **WHEN** a handler calls `hold()` inside the callback of a stream's `Each`, where `hold` calls `likes.SetOptimistic(1)`
- **THEN** translation fails, saying `hold` sets an optimistic value and cannot be called in a nested function literal

#### Scenario: Optimistic value in the handler's body
- **WHEN** a handler calls `hold()` as a statement of its own body
- **THEN** translation succeeds and the output's definition of `hold` sets the value with the run the handler takes

### Requirement: Event parameter of a shared function
A shared function with an `Event` parameter SHALL be accepted only as a
handler's function. A call of it SHALL be rejected with a message that
gives it to the handler as its function or passes it what it reads from
the event.

#### Scenario: Calling a function that takes the event
- **WHEN** a handler writes `func(e Event) { submit(e) }`, with `submit` a shared function of type `func(Event)`
- **THEN** translation fails at the call, naming `submit` and showing `on.KeyDown(submit)`

### Requirement: Rejections in a shared function are reported at the use
A rejection found in the body of a shared function SHALL be reported at the
handler's use of the function, the call or the name given as the handler,
with a message that names the function, the rejected construct and the
construct's position in the template. Every handler that reaches the
function SHALL report its own error.

#### Scenario: Unsupported call in a shared function
- **WHEN** two handlers call `choose`, whose body calls `strings.ToUpper`
- **THEN** generation fails at each call of `choose`, and each message starts with `in function choose:`, names `strings.ToUpper` and gives its line in the template

#### Scenario: Error in a function reached through another
- **WHEN** a handler calls `choose`, which calls the shared function `clear`, whose body calls `strings.ToUpper`
- **THEN** generation fails at the handler's call of `choose`, and the message starts with `in function clear:`

#### Scenario: Error in a function given as the handler
- **WHEN** a template writes `on.Click(choose)`, whose body calls `strings.ToUpper`
- **THEN** generation fails at `choose` in the handler's call, and the message starts with `in function choose:`

### Requirement: Handlers of a framework value
The function of `on.Flash` or `on.Failure`, of type `func(on.FlashMessage)` or
`func(on.RequestFailure)`, SHALL be translated with its one parameter, an
object with the struct's field names, `Status` a 64-bit integer; field reads
SHALL give the same results in Go and in the browser. The parameter may be
unnamed.

#### Scenario: Status as an int
- **WHEN** `func(f on.RequestFailure) { code.Set(f.Status / 100) }` gets `Status` 503
- **THEN** `code` holds 5 in Go and in the browser

#### Scenario: Unnamed parameter
- **WHEN** `func(on.RequestFailure) { n.Set(n.Get() + 1) }` is translated
- **THEN** the output is valid JavaScript and `n` grows by one per call

#### Scenario: Struct built from the value
- **WHEN** `func(f on.FlashMessage) { toasts.Set(Append(toasts.Get(), toast{Kind: f.Kind, Text: f.Text})) }` gets `{ Kind: "info", Text: "Saved" }`
- **THEN** `toasts` ends with that toast, in Go and in the browser alike

### Requirement: Framework value handlers are handlers
The function of `on.Flash` or `on.Failure` SHALL count as a handler for
`Reset` and `Cancel` of a form, which are translated there. The signature
alone SHALL NOT decide: an `Effect` function of the same struct type SHALL
still refuse them. `Dispatch` in such a handler SHALL be rejected with
"rx.Dispatch needs the event of an element; on.Flash and on.Failure have
none".

#### Scenario: Reset in a failure handler
- **WHEN** a template writes `on.Failure(func(f on.RequestFailure) { signUp.Reset() })`
- **THEN** generation succeeds

#### Scenario: Reset in an Effect of the same type
- **WHEN** an `Effect` function of type `func(on.FlashMessage)` calls `signUp.Reset()`
- **THEN** generation fails with a message that `Reset` belongs in a handler

#### Scenario: Dispatch in a failure handler
- **WHEN** a template writes `on.Failure(func(f on.RequestFailure) { Dispatch("app:down") })`
- **THEN** generation fails at `Dispatch` with "rx.Dispatch needs the event of an element; on.Flash and on.Failure have none"

### Requirement: ElementByID method calls in handlers and effect functions
`ElementByID(id).Method()` SHALL be translated in a handler, a trigger, an
effect function and a shared handler function to the method of the
element found by the id, the id a string literal of the generated
JavaScript, with no capture. In a package function and anywhere outside a
handler it SHALL be refused.

#### Scenario: Focus in a handler
- **WHEN** a handler is `func() { ElementByID("loadButton").Focus() }`
- **THEN** its JavaScript calls `$.byID("loadButton").focus()` and it has no capture

#### Scenario: In a package function
- **WHEN** a handler calls a package function that calls `ElementByID("loadButton").Focus()`
- **THEN** generation fails with "acting on an element outside a handler"

### Requirement: Translating the element-reading event methods
`e.Open()`, `e.ScrollLeft()`, `e.ScrollTop()`, `e.ScrollWidth()`,
`e.ScrollHeight()`, `e.ClientWidth()` and `e.ClientHeight()` on the root
literal's `Event` SHALL translate to calls of the event view's `open`,
`scrollLeft`, `scrollTop`, `scrollWidth`, `scrollHeight`, `clientWidth` and
`clientHeight`, like `e.Value()`. Any other use of the event SHALL stay
refused, with a message that says only its methods may be called.

#### Scenario: Open in a toggle handler
- **WHEN** `func(e Event) { if !e.Open() { saved.Set(true) } }` is translated
- **THEN** the output is `(saved) => (e) => { if ((!e.open())) { saved.set(true); } }`

#### Scenario: Scroll position
- **WHEN** `func(e Event) { at.Set(slideAt(e.ScrollLeft(), e.ClientWidth())) }` is translated
- **THEN** the output passes `e.scrollLeft()` and `e.clientWidth()` to the package function

#### Scenario: Event stored
- **WHEN** `func(e Event) { x := e; _ = x }` is translated
- **THEN** it is refused with "using the event e except to call its methods"

### Requirement: Ref methods with an argument
A call of `ScrollToChild(i)` on an element reference or on
`ElementByID(id)` SHALL translate to the decoded ref's `scrollToChild`
with the translated argument, then the options as `ScrollIntoView`
translates them, under the placement rules of the other ref methods. Ref
methods without arguments SHALL keep their output.

#### Scenario: ScrollToChild on a ref
- **WHEN** `func() { track.ScrollToChild(current.Get()) }` is translated
- **THEN** the output calls `track.scrollToChild(current.get())`

#### Scenario: ScrollToChild by id
- **WHEN** `func() { ElementByID("track").ScrollToChild(2) }` is translated
- **THEN** the output calls `$.byID("track").scrollToChild(2n)`

#### Scenario: ScrollToChild centred and smooth
- **WHEN** `func() { panel.ScrollToChild(at.Get(), AlignCenter, Smooth) }` is translated
- **THEN** the output calls `panel.scrollToChild(at.get(), "center", "smooth")`

### Requirement: Translating ui.CopyText
`ui.CopyText(text)` SHALL translate to `(await $.copyText(run$, text))`, a
`bool`, with the run the root literal declares, and make the root literal
asynchronous, as a procedure call does. It SHALL count as a wait for the
placement of `e.PreventDefault()` and for shared functions. It SHALL be
refused in a nested function literal, outside a handler or `Effect`
function, and in a package function.

#### Scenario: Copy as a condition
- **WHEN** `func() { if ui.CopyText(code.Get()) { copied.Set(true) } else { failed.Set(true) } }` is translated
- **THEN** the output is an `async` handler `(e$, run$)` whose condition is `(await $.copyText(run$, code.get()))`

#### Scenario: Copy in a nested literal
- **WHEN** `func() { later := func() { ui.CopyText("x") }; later() }` is translated
- **THEN** it is refused with "calling ui.CopyText in a nested function literal"

#### Scenario: Copy in a reactive value
- **WHEN** `ui.CopyText("x")` is translated as a reactive value
- **THEN** it is refused with "calling ui.CopyText outside a handler"

### Requirement: Translating ui.After
`ui.After(d, fn)` SHALL translate to `$.after(run$, site, ms, fn)`: the
run the root literal declares, a number unique to the call site within the
root literal, the delay in milliseconds and the translated literal. It
SHALL stand in a handler or an `Effect` function, nested literals
included, and be refused elsewhere with "calling ui.After outside a
handler".

#### Scenario: Revert after a delay
- **WHEN** `func() { copied.Set(true); ui.After(2500*time.Millisecond, func() { copied.Set(false) }) }` is translated
- **THEN** the output is `(copied) => (e$, run$) => { copied.set(true); $.after(run$, 1, 2500, () => { copied.set(false); }); }`

#### Scenario: Two call sites
- **WHEN** a handler calls `ui.After` twice
- **THEN** the two calls carry the site numbers 1 and 2

### Requirement: The delay and function of ui.After are checked
The delay of `ui.After` SHALL be a constant whole number of milliseconds
from 100ms to 1h, the bounds of `on.Interval`, and the function SHALL be
a function literal written in the call. Anything else SHALL be refused
with a message that names the rule.

#### Scenario: Delay not constant
- **WHEN** `func() { ui.After(wait, func() {}) }` is translated with `wait` a variable
- **THEN** it is refused with "the delay of ui.After has to be a constant, such as 2*time.Second"

#### Scenario: Delay too short
- **WHEN** `func() { ui.After(10*time.Millisecond, func() {}) }` is translated
- **THEN** it is refused with a message that names 100ms to 1h

#### Scenario: Function by name
- **WHEN** `func() { ui.After(time.Second, reset) }` is translated
- **THEN** it is refused with "ui.After takes a function literal, as ui.After(2*time.Second, func() { ... })"

### Requirement: Translating ui.Vibrate
`ui.Vibrate(d...)` SHALL translate to `$.vibrate([ms, ...])` with each
duration in milliseconds. It SHALL take from 1 to 16 constant durations,
each a whole number of milliseconds from 0 to 10s, written as arguments,
not a slice. It SHALL stand in a handler, also of `on.Flash`, or an
`Effect` function, and be refused elsewhere.

#### Scenario: A pattern
- **WHEN** `func() { ui.Vibrate(100*time.Millisecond, 50*time.Millisecond, 100*time.Millisecond) }` is translated
- **THEN** the output calls `$.vibrate([100, 50, 100])`

#### Scenario: Too many steps
- **WHEN** `ui.Vibrate` is called with 17 durations
- **THEN** it is refused with "ui.Vibrate takes from 1 to 16 durations"

#### Scenario: A step too long
- **WHEN** `func() { ui.Vibrate(11*time.Second) }` is translated
- **THEN** it is refused with a message that names 0 to 10s

### Requirement: Translating ui.PostToWorker
`ui.PostToWorker(message)` SHALL translate to `$.postToWorker(message)`
with any string expression, not awaited. It SHALL stand in a handler,
trigger or `Effect` function, and be refused elsewhere with "calling
ui.PostToWorker outside a handler".

#### Scenario: Post on mount
- **WHEN** `func() { ui.PostToWorker("warm:" + page.Get()) }` is translated
- **THEN** the output calls `$.postToWorker(("warm:" + page.get()))`

#### Scenario: Post in a reactive value
- **WHEN** a package function calls `ui.PostToWorker("x")` and a reactive value calls that function
- **THEN** the translation is refused

### Requirement: Functions of another package travel with the expression
A function of another package that an expression reaches SHALL be defined
in the expression's output as a function of its own package is, once per
expression, under the name of its package, `$` and its name, such as
`masks$CPF`. A function reached directly and through another function SHALL
be defined once.

#### Scenario: Qualified name
- **WHEN** an expression calls `masks.CPF(s)`, and `CPF` calls `Digits` of `masks`
- **THEN** the output defines `masks$CPF` and `masks$Digits` once each and returns `masks$CPF(s)`

#### Scenario: Reached twice
- **WHEN** an expression calls `masks.Digits(s)` and `masks.CPF(s)`, which calls `Digits` too
- **THEN** the output defines `masks$Digits` once

### Requirement: Messages about functions of another package
A message about a function of another package SHALL name it qualified with
its package name, such as `calling generic function masks.Pick` or `in
function masks.CPF`. Using it other than by calling it SHALL be rejected
with `using function masks.CPF except to call it`. When its package does
not type-check, the message SHALL say so and give the first error.

#### Scenario: Function value
- **WHEN** an expression passes `masks.CPF` as a value
- **THEN** the expression is rejected with `using function masks.CPF except to call it is not supported in a reactive expression`

#### Scenario: Helper that does not type-check
- **WHEN** an expression calls `masks.CPF`, and the package `masks` does not type-check
- **THEN** the message is `calling masks.CPF, whose package does not type-check:` followed by the first error

### Requirement: Places in another package
The place a rejection in a body of another package names SHALL be the
file's path relative to the module's root, with line and column, such as
`internal/masks/masks.go:7:30`. A function declared in a template of
another package SHALL be reported at its generated Go file.

#### Scenario: Package variable read by a helper
- **WHEN** a template calls `masks.CPF`, whose body reads the package variable `table` at `internal/masks/masks.go:7:30`
- **THEN** generation fails at the call with `in function masks.CPF: using package variable table is not supported in a reactive expression (at internal/masks/masks.go:7:30)`

### Requirement: Translating Dispatch in an Effect function
In a root function literal without a result that is not an event handler,
the function of an `Effect` or of `on.SizeChange`, `Dispatch` SHALL be
translated to a call of `dispatch` with the run the runtime passes, which
the literal then takes as its last parameter.

#### Scenario: Effect function
- **WHEN** the `Effect` function `func(v string) { Dispatch("app:status", v) }` is translated
- **THEN** the result is `() => (v, run$) => { $.dispatch(run$, "app:status", v); }`

### Requirement: Translating the pointer position methods
`e.ClientX()`, `e.ClientY()`, `e.PageX()` and `e.PageY()` on the root
literal's `Event` SHALL translate to calls of the event view's `clientX`,
`clientY`, `pageX` and `pageY`, like `e.Key()`, also in a handler of
`on.Window` or `on.Document`.

#### Scenario: Menu at the pointer
- **WHEN** `func(e Event) { x.Set(e.ClientX()); y.Set(e.ClientY()) }` is translated
- **THEN** the output is `(x, y) => (e) => { x.set(e.clientX()); y.set(e.clientY()); }`

### Requirement: Translating the ScrollIntoView options
`ScrollIntoView` on a ref or on `ElementByID(id)` SHALL take the options
`AlignNearest`, `AlignCenter`, `AlignStart`, `AlignEnd` and `Smooth` of
package `rx`, written in the call, at most one alignment and one `Smooth`,
as string arguments: the alignment's word first (`nearest` when only
`Smooth` is given), then `smooth`. Without options the output SHALL stay
`scrollIntoView()`. Anything else SHALL be refused, listing the options.

#### Scenario: Centred and smooth
- **WHEN** `func() { item.ScrollIntoView(AlignCenter, Smooth) }` is translated
- **THEN** the output calls `item.scrollIntoView("center", "smooth")`

#### Scenario: Smooth only, by id
- **WHEN** `func() { ElementByID("list").ScrollIntoView(Smooth) }` is translated
- **THEN** the output calls `$.byID("list").scrollIntoView("nearest", "smooth")`

#### Scenario: Option held in a variable
- **WHEN** `func() { o := AlignCenter; item.ScrollIntoView(o) }` is translated
- **THEN** it is refused with a message that lists the options

#### Scenario: Two alignments
- **WHEN** `func() { item.ScrollIntoView(AlignStart, AlignEnd) }` is translated
- **THEN** it is refused with a message that ScrollIntoView takes one alignment

### Requirement: Translating ui.ExitFullscreen
`ui.ExitFullscreen()` SHALL translate to `$.exitFullscreen()` in a handler,
a trigger or an `Effect` function, under the placement rules of the other
browser calls of package `ui`, and be refused elsewhere.

#### Scenario: Exit button
- **WHEN** `func() { ui.ExitFullscreen() }` is translated
- **THEN** the output is `() => () => { $.exitFullscreen(); }`

#### Scenario: Reactive value
- **WHEN** a reactive text calls `ui.ExitFullscreen()`
- **THEN** generation fails with "calling ui.ExitFullscreen outside a handler"

### Requirement: Translating TargetMatches
`e.TargetMatches(selector)` on the root literal's `Event` SHALL translate to
the event view's `targetMatches` with the selector, a `bool`, also in a
handler of `on.Window` or `on.Document`. The selector SHALL be a constant
string that is not empty; anything else SHALL be refused.

#### Scenario: A button inside a list
- **WHEN** `func(e Event) { if e.TargetMatches("button, a") { hits.Set(hits.Get() + 1) } }` is translated
- **THEN** the condition is `e.targetMatches("button, a")`

#### Scenario: Selector held in a variable
- **WHEN** a handler calls `e.TargetMatches(sel)` with `sel` a variable
- **THEN** generation fails, saying the selector of TargetMatches is a constant string

### Requirement: Translating ui.BackOr
`ui.BackOr(to)` SHALL translate to `$.backOr(to)`, with the argument `true`
added for a constant absolute URL, under the rules of `ui.Go` and
`ui.Replace`: only in a handler or an `Effect` function, a constant
destination checked against the destination rule.

#### Scenario: Back to the list
- **WHEN** `func() { ui.BackOr("/list") }` is translated
- **THEN** the output is `() => () => { $.backOr("/list"); }`

#### Scenario: Refused destination
- **WHEN** a handler calls `ui.BackOr("//evil.example")`
- **THEN** generation fails, naming the destination rule

### Requirement: Translating resource reads
A resource of package `ui` SHALL be captured with code and descriptor `q`.
`q.Get(ctx, args...)` SHALL be `q.get(args...)`, reactive even with
constant arguments; in a handler or an Effect function, in the root
literal's own body, it SHALL be `(await q.fetch(run$, args...))`, which makes
the literal async and takes the run. The context, `ctx` or
`templstackref.Consumed(ctx)`, SHALL be checked and never captured.

#### Scenario: A read in a text
- **WHEN** `posts.Get(ctx, page.Get())` is translated
- **THEN** the result is `(posts, page) => posts.get(page.get())`, codes `qs`, types `["q","si"]`, and reactive

#### Scenario: Constant arguments
- **WHEN** `quote.Get(ctx).Title` is translated
- **THEN** the result is `(quote) => quote.get().Title` and reactive

#### Scenario: The generator's consumer form
- **WHEN** `posts.Get(templstackref.Consumed(ctx), page.Get())` is translated
- **THEN** the result is the one of `posts.Get(ctx, page.Get())`

#### Scenario: A read in a handler
- **WHEN** the handler `func() { label.Set(quote.Get(ctx).Title) }` is translated
- **THEN** the result is `(label, quote) => async (e$, run$) => { label.set((await quote.fetch(run$)).Title); }`

#### Scenario: A procedure call and a resource read
- **WHEN** the handler `func() { count.Set(double.Call(pair.Get(ctx, count.Get(), "a"))) }` is translated
- **THEN** the result is `(count, double, pair) => async (e$, run$) => { count.set((await double.call((await pair.fetch(run$, count.get(), "a"))))); }`, codes `spq`

#### Scenario: An Effect
- **WHEN** an Effect's compute expression is `quote.Get(ctx).ID + page.Get()` and its function `func(v int) { posts.Refresh(); count.Set(pair.Get(ctx, v, "x")) }`
- **THEN** they translate to `(quote, page) => $.add(quote.get().ID, page.get())` and `(posts, count, pair) => async (v, run$) => { posts.refresh(); count.set((await pair.fetch(run$, v, "x"))); }`

### Requirement: Resource refresh, state and order
`q.Refresh()` SHALL be translated to `q.refresh()`, not awaited, only where
a shard's `Refresh` is accepted; `Pending()` and `Failed()` SHALL be
translated as a procedure's. In a handler a resource read SHALL count as a
call that waits, for the evaluation order and for `e.PreventDefault()`;
elsewhere it SHALL order as a signal's `Get`.

#### Scenario: Refresh outside a handler
- **WHEN** an expression calls `rows.Refresh()` in a literal called in place
- **THEN** translation fails: refreshing a resource outside a handler

#### Scenario: Division beside a read in a handler
- **WHEN** the handler `func(d int) { count.Set(10/d + rows.Get(ctx, d)) }` is translated
- **THEN** translation fails: integer division beside a call, && or || that Go runs first

#### Scenario: Division beside a read in an expression
- **WHEN** `10/n + pair.Get(ctx, 1, "a")` is translated
- **THEN** the result is `(n, pair) => $.add($.div(10n, n), pair.get(1n, "a"))`

### Requirement: Refused resource uses
Creating a resource, a `Get` in a nested literal of a handler, a `Get` in
the body of a called package function, another context, the resource used
as a plain value and a result type without a browser form SHALL each be
rejected with a message naming it.

#### Scenario: A nested literal
- **WHEN** a handler reads a resource in a function literal of its own
- **THEN** translation fails: reading a resource in a nested function literal

#### Scenario: Another context
- **WHEN** `rows.Get(context.Background(), 1)` is translated
- **THEN** translation fails: passing a context other than the component's ctx to a resource

#### Scenario: A called function
- **WHEN** an expression calls a package function whose body reads a resource
- **THEN** translation fails: reading a resource inside a called function

#### Scenario: Creating a resource
- **WHEN** an expression calls `ui.NewResource0`
- **THEN** translation fails: creating a resource

#### Scenario: A plain use
- **WHEN** a handler writes `r := rows`
- **THEN** translation fails: using the resource rows except to call Get, Pending, Failed or Refresh

### Requirement: Translating TargetData
`e.TargetData(selector, name)` SHALL translate to the event view's
`targetData` with both constants. A selector that is not a constant string
that is not empty, a name that is not a constant of lower-case letters,
digits and hyphens, or one starting with `ts-` or `templstack-` SHALL be
refused.

#### Scenario: Row key of a delegated click
- **WHEN** `func(e Event) { picked.Set(e.TargetData("li", "key")) }` is translated
- **THEN** the output calls `e.targetData("li", "key")`

#### Scenario: Name in upper case
- **WHEN** a handler calls `e.TargetData("li", "Key")`
- **THEN** generation fails, saying the name is lower-case letters, digits and hyphens

#### Scenario: A framework marker
- **WHEN** a handler calls `e.TargetData("input", "ts-ref")`
- **THEN** generation fails, saying the name may not start with ts- or templstack-

### Requirement: Translating the pointer facts
`e.PointerType()`, `e.Button()` and `e.Buttons()` SHALL translate to the
event view's `pointerType`, `button` and `buttons`, also in a handler of
`on.Window` or `on.Document`.

#### Scenario: Pen only
- **WHEN** `func(e Event) { if e.PointerType() == "pen" { n.Set(e.Buttons()) } }` is translated
- **THEN** the output reads `e.pointerType()` and `e.buttons()`

### Requirement: Translating ShowPopoverAt
`r.ShowPopoverAt(anchor)` on a ref or on `ElementByID(id)`, with `anchor`
a ref or `ElementByID(id)`, SHALL translate to the decoded ref's
`showPopoverAt` with the anchor's decoded ref.

#### Scenario: Menu beside its button
- **WHEN** `func() { menu.ShowPopoverAt(opener) }` is translated
- **THEN** the output calls `menu.showPopoverAt(opener)`

### Requirement: Translating ui.AfterKeyed
`ui.AfterKeyed(key, d, fn)` SHALL translate to
`$.afterKeyed(run$, key, ms, fn)`, with the delay and function rules of
`ui.After` and a key that is a constant string that is not empty.

#### Scenario: Hold after any scroll
- **WHEN** `func() { held.Set(true); ui.AfterKeyed("hold", 3*time.Second, func() { held.Set(false) }) }` is translated
- **THEN** the output calls `$.afterKeyed(run$, "hold", 3000, () => { held.set(false); })`

#### Scenario: Key in a variable
- **WHEN** a handler calls `ui.AfterKeyed(key, time.Second, func() {})` with `key` a variable
- **THEN** generation fails, saying the key is a constant string that is not empty

### Requirement: Translating FocusFirst and FocusLast
A call of `FocusFirst(selector)` or `FocusLast(selector)` on an element
reference or on `ElementByID(id)` SHALL translate to the decoded ref's
`focusFirst` or `focusLast` with the selector, under the placement rules of
the other ref methods. A selector that is not a constant string that is not
empty SHALL be refused.

#### Scenario: FocusFirst on a ref
- **WHEN** `func() { menu.FocusFirst("[role=menuitem]") }` is translated
- **THEN** the output calls `menu.focusFirst("[role=menuitem]")`

#### Scenario: FocusLast on a ref
- **WHEN** `func() { menu.FocusLast("[role=menuitem]") }` is translated
- **THEN** the output calls `menu.focusLast("[role=menuitem]")`

#### Scenario: FocusFirst by id
- **WHEN** `func() { ElementByID("menu").FocusFirst("a, button") }` is translated
- **THEN** the output calls `$.byID("menu").focusFirst("a, button")`

#### Scenario: Selector in a variable
- **WHEN** a handler calls `menu.FocusFirst(s)` with a variable `s`
- **THEN** generation fails, saying the selector is a constant string that is not empty

#### Scenario: Empty selector
- **WHEN** a handler calls `menu.FocusLast("")`
- **THEN** generation fails, saying the selector is a constant string that is not empty

### Requirement: Translating template-level statements
`transpile.Statements` SHALL translate a list of statements written at the
level of a template to one arrow function of its captures that runs them and
returns the final values of `JS.Out`, in order: `(c0, c1) => { ...; return
[x, y]; }`. `Out` SHALL list the locals the statements declare at their top
level and those declared before them that they assign, in order of first
appearance. A variable declared before the list SHALL be assigned only when
the caller's `owns` predicate says the template owns it (one declared at
template level in the same component, and in a block inside the block); it
is then a capture whose final value `Out` lists. The list SHALL accept
declarations (`:=`, `var`, with the zero value of a scalar type, `const`),
assignment and update (`=`, `op=`, `++`, `--`) of owned locals and of its own
locals, `if` with `else`, an expression `switch`, `for` and `range` loops,
a struct value assigned whole, reads of state, and calls of functions of the
package inside expressions, whose definitions SHALL come before the
statements. It SHALL fail with every error found, joined, and give a zero
`JS`, and fail at once for no type information.

#### Scenario: Declarations
- **WHEN** the list `a := p + 1; var b int; b = a * 2; const c = 3; var d = "x" + strconv.Itoa(c)` is translated
- **THEN** the source is `(p) => { let a = $.add(p, 1n); let b = 0n; b = $.mul(a, 2n); let d = ("x" + $.itoa(3n)); b; d; return [a, b, d]; }`, `Out` is `a`, `b`, `d` and the capture is `p`

#### Scenario: Owned updates
- **WHEN** the list `n += p; n++; n--; label = label + "!"` updates the template's `n` and `label`
- **THEN** the captures are `n`, `p`, `label` and `Out` is `n`, `label`

#### Scenario: If, else if and else
- **WHEN** the list assigns `label` in an `if`, an `else if` and an `else`
- **THEN** the translation is one `if ... else if ... else` and `Out` is `label`

#### Scenario: Scoped variables
- **WHEN** an `if` declares `y` and assigns the owned `x` and `n` from it
- **THEN** `y` is not in `Out` and `x` and `n` are, in order of first appearance

#### Scenario: Order of Out
- **WHEN** a list assigns `n` and then declares `m := n`
- **THEN** `Out` is `n`, `m`

#### Scenario: A struct assigned whole
- **WHEN** a list assigns `it = item{Name: "a", Count: p}`
- **THEN** the source is `(it, p) => { it = ({Name: "a", Count: p}); return [it]; }`

#### Scenario: Reading state
- **WHEN** a list declares `v := s.Get() + 1`
- **THEN** the source reads `s.get()` and `v` is in `Out`

#### Scenario: A call of a function of the package
- **WHEN** a list declares `v := effect(p)` and `name := it.Name`
- **THEN** the definition of `effect` comes before the statements in the source

#### Scenario: Nil arguments and testdata
- **WHEN** `Statements` is given every block of the testdata packages, with no owned locals, or no type information
- **THEN** it does not panic and fails for no type information

### Requirement: Initializers are scoped to their node
The initializer of an `if` or `switch` SHALL be translated as a list whose
`Out` are the variables it declares, which the caller scopes to the node as
Go does. The initializer of a three-clause `for`, whose variables the caller
declares with `let` in the loop's header, SHALL be translated the same way,
and its post statement SHALL be translated as a list that owns them.

#### Scenario: An if initializer
- **WHEN** a list `if v := p * 2; v > 3 { r = v }` is translated
- **THEN** `v` lives in a block around the `if` and `Out` holds `r` only

#### Scenario: A switch initializer and tag
- **WHEN** a list `switch q := p % 3; { ... }`, or a `switch` on a tag with `case 1, 2`, is translated
- **THEN** the initializer shares the block of a `switch (true)` and the tag is evaluated once

#### Scenario: Run in Go and in JavaScript
- **WHEN** `IfInit`, `SwitchInit` and `SwitchTag` run in Go and, translated, in Node
- **THEN** their results are equal for every row

### Requirement: Loops in a template's statements
`for` with three clauses SHALL translate with `let` in the header, so that
each iteration has its own variable as in Go 1.22, and with its post
statement in the header; its condition SHALL be evaluated before every
iteration. `for cond`, `for range n` and `for i := range n` over an `int`
SHALL translate, `n` evaluated once; a range over a slice SHALL declare its
index and value per iteration. A change of an iteration variable in the
body SHALL not change the loop of a range. An `int` SHALL be a BigInt that
wraps at 64 bits, so loops that overflow give Go's result. A range over an
`int` SHALL also be accepted inside a function literal, with the same
translation as in a list.

#### Scenario: Three clauses
- **WHEN** `for i := 0; i < p; i++ { s += i }` is translated
- **THEN** the source is `for (let i = 0n; (i < p); i = $.add(i, 1n)) { s = $.add(s, i); }`

#### Scenario: A condition only
- **WHEN** `for k > 1 { k /= 2 }` is translated
- **THEN** the source is `for (; (k > 1n);) { k = $.div(k, 2n); }`

#### Scenario: Ranging an int
- **WHEN** `for i := range p { s += i }` and `for range 3 { s++ }` are translated
- **THEN** each is a loop over a counter of its own that holds the operand once, and `i` is declared per iteration

#### Scenario: Ranging a slice
- **WHEN** `for i, name := range names { all += strconv.Itoa(i) + name }` is translated
- **THEN** the loop holds `names` once and declares `i` and `name` per iteration

#### Scenario: The bound is evaluated once
- **WHEN** a loop `for i := range m { m = 0; s += i }` runs in Go and in Node
- **THEN** both give the same result for every row

#### Scenario: A condition each time
- **WHEN** `for i := 0; i < m; i++` changes `m` in its body
- **THEN** Go and Node give the same result

#### Scenario: A changed loop variable
- **WHEN** a three-clause loop changes `i` in its body and the post statement increments it
- **THEN** the next iteration sees the change, in Go and in Node

#### Scenario: Handlers keep their iteration's variable
- **WHEN** a loop creates one handler per iteration, called after the loop, over a three-clause loop and over `range n`
- **THEN** each handler keeps the value of its own iteration, in Go and in Node, and writing the post statement at the end of the body instead gives another result for some row

#### Scenario: Wrapping at 64 bits
- **WHEN** a loop squares an `int` three times, for `math.MaxInt64`, `math.MinInt64` and `1<<40`
- **THEN** Go and Node give the same result

#### Scenario: A panic
- **WHEN** a loop divides by a divisor that reaches zero
- **THEN** Go and Node both fail, and the outcome is `panic`

#### Scenario: Break and continue of its own loops
- **WHEN** a list uses `break` and `continue` inside its own `for`, or `break` in its own `switch`
- **THEN** it translates and Go and Node give the same result

### Requirement: The operand of a template's range node
`transpile.Range` SHALL translate the operand of a `range` loop of a
template, whose body the caller writes: a slice, or an `int` over which the
loop counts from 0 to n-1. The operand SHALL be written as an arrow function
of its captures; the caller SHALL evaluate it once. A range assigning to
existing variables (`for i = range ...`) SHALL be refused with `range loop
assigning to existing variables`. `Range` SHALL fail, and not panic, for no
type information or no statement.

#### Scenario: A slice
- **WHEN** the operand of `for i, name := range names` is translated
- **THEN** the source is `(names) => names`

#### Scenario: An int
- **WHEN** the operand of `for i := range p + 1` is translated
- **THEN** the source is `(p) => $.add(p, 1n)`

#### Scenario: Assigning to existing variables
- **WHEN** `for i = range names` is translated
- **THEN** the error says `range loop assigning to existing variables`

### Requirement: Operands of a range that are refused
A range over a map, a channel or a function iterator SHALL be refused, by
`Statements`, by `Range` and inside a function literal, and a range over a
string by `Statements` and `Range` (a function ranges over the runes of a
string: "Ranging over a string"), with what to write instead: a map, because
its order differs between runs; a string, because a template's own loop runs
over a slice or an `int` (range `strings.Split(s, "")`, or range over the
string in a function the template calls); a channel, because a render cannot
wait on one (load the values in a resource); a function iterator, because it
runs Go code the browser does not have (collect its values into a slice). A
sized integer operand SHALL be refused where it is captured, with `use int and
convert at the boundary, as int(id)`.

#### Scenario: A map
- **WHEN** `for k := range m` has a map operand
- **THEN** the error contains `a map's order differs between runs`

#### Scenario: A string
- **WHEN** `for _, r := range s` has a string operand
- **THEN** the error reads `range loop over string is not supported in a reactive expression: a template's own loop runs over a slice or an int; range strings.Split(s, "")`, whose elements are its characters, or range over the string in a function the template calls

#### Scenario: A channel
- **WHEN** `for v := range c` has a channel operand
- **THEN** the error contains `range loop over chan int is not supported`

#### Scenario: A function iterator
- **WHEN** `for v := range seq` has a function operand
- **THEN** the error contains `a function iterator`

#### Scenario: A sized integer in a function literal
- **WHEN** a template's statements or a function literal range over a captured `int64`, or over a captured `uint8`, in a loop with or without an index
- **THEN** the error reads `capturing p of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)` (`uint8` for the second)

#### Scenario: Refused by Range
- **WHEN** the header of a loop over a map is given to `Range`
- **THEN** it returns the same error

### Requirement: A template's statements run no effects
A template-level statement SHALL NOT run a call for its effect, SHALL NOT
take two values from one expression, and SHALL NOT assign several values
in one statement; each SHALL be refused with its own message.

#### Scenario: Two values from one expression
- **WHEN** a list holds `a, err := strconv.Atoi(s)`, `v, ok := m["k"]` or `var a, err = strconv.Atoi(s)`
- **THEN** the error reads `a, err := strconv.Atoi(s) takes two values from one expression, which a template cannot: load the data in a resource, whose errors are cx.Fail`, with the statement's own text

#### Scenario: Several values in one statement
- **WHEN** a list holds `a, b := p, 2`
- **THEN** the error reads `a, b := p, 2 assigns several values in one statement: write one assignment per statement`

#### Scenario: A call for its effect
- **WHEN** a list holds the statement `effect(p)` or `s.Set(1)`
- **THEN** the error reads `calls effect for its effect: a template cannot run a call for its effect`, or `calls s.Set for its effect`

### Requirement: A template writes only its own whole locals
A template-level statement SHALL write only a local of its own or one the
template owns, as a whole. A write to a field, an element, a package
variable, a parameter, a state or a variable outside the template SHALL be
refused naming the variable and what to write instead.

#### Scenario: A field
- **WHEN** a list holds `it.Name = "x"` or `it.Count++`
- **THEN** the error reads `writes the field it.Name: a template writes only whole locals`, or names `it.Count`

#### Scenario: An element
- **WHEN** a list holds `xs[0] = 2`
- **THEN** the error reads `writes the element xs[0]: a template writes only whole locals`

#### Scenario: A package variable
- **WHEN** a list holds `counter = 1`
- **THEN** the error reads `writes package variable counter, which every render shares: declare a local`

#### Scenario: A parameter
- **WHEN** a list holds `p++` for a parameter `p`
- **THEN** the error reads `writes parameter p: declare a local`

#### Scenario: A variable outside the template
- **WHEN** a list holds `capturedN = 1` for a variable the template does not own
- **THEN** the error reads `writes capturedN, which this template does not own: declare a local`

#### Scenario: A state
- **WHEN** a list holds `s = t` for a state `s`
- **THEN** the error reads `replaces the state s: a template cannot; call its Set in a handler or an effect`

### Requirement: A template runs every statement
A template-level statement SHALL NOT `return`, `goto`, use a label, `defer`
or start a goroutine with `go`, and SHALL NOT `break` or `continue` a loop or
switch of the template itself outside the list, since a render runs every
statement of its `{{ }}`. Each SHALL be refused with its own message. A
`break` or `continue` of a loop or switch inside the list SHALL be allowed. A
function literal among other statements SHALL be refused: a handler is
declared alone, as `{{ h := func() { … } }}`.

#### Scenario: Return
- **WHEN** a list holds `if p > 0 { return }`
- **THEN** the error reads `return at template level: a render runs every statement of its {{ }}; use if and else`

#### Scenario: A label
- **WHEN** a list holds a labeled loop with `break again`
- **THEN** the error reads `label at template level`

#### Scenario: Defer
- **WHEN** a list holds `defer effect(1)`
- **THEN** the error reads `defer at template level: a render starts no goroutine and defers nothing`

#### Scenario: Go
- **WHEN** a list holds `go effect(1)`
- **THEN** the error reads `go at template level`

#### Scenario: A break of the template's own loop
- **WHEN** a list holds `break` and the enclosing loop is the template's own `for`, outside the list
- **THEN** the error reads `break of a loop or switch outside its {{ }}: a template cannot end its own loops`

#### Scenario: A break inside the list
- **WHEN** a list holds `for { switch n { case 1: break }; break }`
- **THEN** it translates, and `Out` is empty

#### Scenario: A function literal among statements
- **WHEN** a list holds `h := func() int { return 1 }`
- **THEN** the error reads `a function literal among other statements of a template: declare a handler alone`

### Requirement: The format vocabulary translates to twins
A call of a function of package `github.com/yspoof/templstack/format` in an expression SHALL translate to a call of its twin in `browser/format.js`, found by the function the call names whatever alias the package is imported under, and the constants it names (`format.DMY`, `format.PT`, `format.BRL`) SHALL reach the browser as their values. `strings.ToUpper`, `strings.ToLower`, `url.QueryEscape`, `url.PathEscape` and `templ.URL` SHALL translate to their twins, and the conversion `templ.SafeURL(s)` to `s`. A call of a standard function with no twin (`strings.Title`, `strings.EqualFold`, `url.Values`) SHALL be refused.

#### Scenario: Case and escape calls
- **WHEN** `strings.ToUpper(s) + strings.ToLower(label.Get())` is translated, and so are `"/q/" + url.PathEscape(s) + "?q=" + url.QueryEscape(t)` and `templ.URL(s)`
- **THEN** the sources are `(s, label) => ($.toUpper(s) + $.toLower(label.get()))`, `(s, t) => ((("/q/" + $.pathEscape(s)) + "?q=") + $.queryEscape(t))` and `(s) => $.url(s)`

#### Scenario: Functions of the package
- **WHEN** `format.Date(n, format.DMY, -180)` and `format.Date(n, s, 0)` are translated
- **THEN** the sources are `(n) => $.date(n, "dmy", (-180n))` and `(n, s) => $.date(n, s, 0n)`

#### Scenario: Numbers, words and an alias
- **WHEN** an expression calls `format.Decimal`, `format.Money` and `format.Fixed`, another `format.Number`, `format.Plural` and `format.UpperFirst`, and a third calls `format.Number` through an alias of the package
- **THEN** the sources are `(n, x) => (($.decimal(n, 2n, "pt") + $.money(n, "brl")) + $.fixed(x, 2n, "en"))`, `(n, s) => (($.number(n, "plain") + $.plural(n, "item", "itens")) + $.upperFirst(s))` and `(n) => $.number(n, "pt")`

#### Scenario: Every function reaches the browser
- **WHEN** an exported function of package `format` has no `stdCalls` entry, or its helper is not exported by `browser/format.js` or not re-exported by `browser/expr.js`
- **THEN** `TestEveryFormatFunction` fails naming it

#### Scenario: A call with no twin
- **WHEN** an expression calls `strings.Title(s)` or `strings.EqualFold(s, "a")`, or builds `url.Values{}`
- **THEN** translation fails with `calling strings.Title is not supported`, `calling strings.EqualFold is not supported` and a message naming `url.Values`

### Requirement: Constant arguments of the format types
A constant argument of type `format.Layout`, `format.Style` or `format.Currency` that is none of the package's constants SHALL be a translation error naming the function, the value and the type: `format.Date: "02 Jan" is not one of the constants of format.Layout`. The conversion of a constant (`format.Layout("dmy ")`, `format.Style("PT")`) SHALL be checked the same way. A value that is not constant SHALL be checked when the call runs, and give `""`.

#### Scenario: A layout
- **WHEN** `format.Date(n, "02 Jan", 0)` and `format.Date(n, format.Layout("dmy "), 0)` are translated
- **THEN** the errors are `format.Date: "02 Jan" is not one of the constants of format.Layout` and `format.Date: "dmy " is not one of the constants of format.Layout`

#### Scenario: A style
- **WHEN** `format.Number(n, "pt-BR")` and `format.Fixed(f, 2, format.Style("PT"))` are translated
- **THEN** the errors are `format.Number: "pt-BR" is not one of the constants of format.Style` and `format.Fixed: "PT" is not one of the constants of format.Style`

#### Scenario: A currency
- **WHEN** `format.Money(n, "eur")` is translated
- **THEN** the error is `format.Money: "eur" is not one of the constants of format.Currency`

### Requirement: Methods of module types are functions of their receiver
A method with a value receiver, declared on a named type of the expression's package or of a package of the module that `Sources` gives, SHALL be translated as a function whose first parameter is the receiver, named after its type and its name, `Money$Label`, and defined once per expression as a function is. The forms `x.M(...)`, the method expression `T.M(x, ...)`, a receiver that is a field (captured as a field path), an element, the result of a call or a signal's value SHALL give the same function. A method's body SHALL follow every rule of a called function, the receiver counting as a parameter, and a method SHALL call other methods and functions. Two types with a method of one name, and a method and a function of one name, SHALL be separate functions.

#### Scenario: A call and a method expression
- **WHEN** `money.Label()` and `Money.Label(money)` are translated, `Label` calling the method `Units`, which calls the function `units`
- **THEN** both give `(money) => { const Money$Label = (m) => { return ("$" + Money$Units(m)); }; const Money$Units = (m$1) => { return units(m$1.Cents); }; const units = (c) => { return ("u" + $.text($.div(c, 100n))); }; return Money$Label(money); }` and capture `money`

#### Scenario: A field, an element and a chain
- **WHEN** `priced.Price.Label()`, `monies[at].Label()` and `amount.Double().Double()` are translated
- **THEN** the receivers are the capture `priced_Price` (a field path, expression `priced.Price`), `$.index(monies, at)` and `Amount$Double(Amount$Double(amount))`

#### Scenario: A signal's value
- **WHEN** `Amount(count.Get()).Double()` is translated
- **THEN** the output is `(count) => { const Amount$Double = (a) => { return $.mul(a, 2n); }; return Amount$Double(count.get()); }`

#### Scenario: A method name two types share
- **WHEN** `money.Label() + phase.Label()` is translated, `Money` a struct and `Phase` a string
- **THEN** the output defines `Money$Label` and `Phase$Label`, two functions

#### Scenario: A method and a function of one name
- **WHEN** `wallet.Total() + Total(wallet)` is translated, `Total` a method of the slice type `Wallet` and a function
- **THEN** the output defines `Wallet$Total` and `Total`, and calls each

### Requirement: Promoted methods
A method promoted from an embedded field, `card.Label()` for `type Card struct{ Money }`, SHALL be called on that field: `Money$Label(card_Money)`, with `card.Money` captured as a field path. A struct with an embedded field is no value the browser holds, so the receiver SHALL be a variable of the template or a field path of one. The field SHALL be captured under the rule of every capture: a signal, a type that travels, or, under `BrowserLocals`, any value. Otherwise the expression SHALL be refused, naming the field, as `capturing stockCard.Stock of type T with the field Stock.Units of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)`; so also for a marker whose value reads no state, which the server alone would compute.

#### Scenario: A promoted method
- **WHEN** `labeled.Label()` is translated, `Label` promoted from the embedded `Money` of `labeled`
- **THEN** the output calls `Money$Label(labeled_Money)`, captures `Money` with the expression `labeled.Money`

#### Scenario: Promoted, run
- **WHEN** the program `MethodPromoted` calls `c.Label()` and `c.Money.Units()` on a `Card` and runs in Go and in Node
- **THEN** both give the same text for a card with 1234 cents and for the zero card

#### Scenario: A field that does not travel
- **WHEN** `stockCard.Count()` is translated, `Count` promoted from the embedded `Stock`, whose `Units` is an `int64`
- **THEN** the error is `capturing stockCard.Stock of type rejected.Stock with the field Stock.Units of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)` (`internal/transpile` `TestRejected`, `testdata/rejected/methods.go`)

#### Scenario: A field that does not travel, under BrowserLocals
- **WHEN** the same kind of receiver is translated under `BrowserLocals`
- **THEN** it is accepted, its capture of code `n` (`internal/transpile` `TestPromotedSized`)

### Requirement: Methods of other packages of the module
A method of a type of another package of the module SHALL be named after its package, its type and its name, `masks$Mask$Apply`, and defined once per expression under the rules of the functions of other packages.

#### Scenario: Another package's method
- **WHEN** `m.Apply(s)` and `masks.Mask.Apply(m, s)` are translated
- **THEN** both give `(m$1, s$1) => { const masks$Mask$Apply = (m, s) => { return s; }; return masks$Mask$Apply(m$1, s$1); }`

#### Scenario: A method that calls the package's function
- **WHEN** `item.Label()` is translated, a method of `masks.Item` that calls `masks.Tag`
- **THEN** the output defines `masks$Item$Label` and `masks$Tag` and returns `masks$Item$Label(item)`

### Requirement: The receiver is a copy
A method's receiver SHALL be a copy, as in Go: a method that assigns to its receiver's field SHALL change its own copy only.

#### Scenario: A method that changes its receiver
- **WHEN** the program `MethodCopy` calls `m.Doubled()` twice on a `Money{Cents: n}` and writes `m.Cents` and the two results, and runs in Go and in Node
- **THEN** both write the same text for 0, 3 and -4: the caller's cents stay

### Requirement: Methods give Go's results
A method of a struct, a named `int`, `float64`, `bool`, `string` or a slice type SHALL give the result Go gives, for each value of a run table: 64-bit wrapping of a named `int`, the run-time panic of an integer division by zero in a method, methods that call methods and functions, and the loop of a slice type's method over its entries.

#### Scenario: Structs and calls of methods
- **WHEN** `MethodStruct` calls `m.Label()` (which calls `Units` and a function) and `Money.Label(...)` for 0, 5, 1234, -1234 and -7
- **THEN** Node gives Go's text for each

#### Scenario: A named int at the 64-bit edges
- **WHEN** `MethodInt` chains `Times`, `Plus` and `Half` of a named int for 0, 7, -7, the largest and the smallest `int` and 2^62
- **THEN** Node gives Go's result for each

#### Scenario: A division by zero
- **WHEN** `MethodPanics` divides by the argument inside a method for 0, 3 and -7
- **THEN** Node and Go agree, the zero giving the same outcome (a panic) in both

#### Scenario: Scalar types
- **WHEN** `MethodScalars` calls methods of a named `float64`, `bool` and `string` for 0, 1, 3, 4 and 9
- **THEN** Node gives Go's text for each

#### Scenario: A slice type
- **WHEN** `MethodSlice` calls the method of a slice type that loops over its entries calling a method of each, and an element's method, for 0, 2 and -5
- **THEN** Node gives Go's result for each

### Requirement: Methods that cannot be translated
A method SHALL be refused, naming what stops it and what to write instead, when: it has a pointer receiver (`the method Bill.Add has a pointer receiver: a template calls methods with value receivers only; declare it on Bill, or write a function`, also when a function called from the expression calls it, in which case the message starts `in function viaAdd:`); it is called through a pointer (`calling billp.Total through a pointer is not supported in a reactive expression; pass the value`, also the method expression `(*Bill).Total(billp)`); it is called through an interface (`calling stringer.String through an interface, whose method is chosen at run time, is not supported in a reactive expression; call it on a value of its concrete type`); it is promoted through an embedded pointer (`calling pointCard.Total, promoted through the embedded pointer *Bill, is not supported`) or from an unexported embedded field (`calling hiddenCard.Get, promoted from the unexported embedded field inner, is not supported`); it is a method of a generic type (`calling method Box.Get of the generic type Box is not supported`); its receiver's type has an unexported field (`receiver of Hidden.Len of type rejected.Hidden with the unexported field secret of rejected.Hidden is not supported`); its body reads a package variable (`in method Bill.Rated: using package variable rate is not supported`) or calls itself through other methods (`in method Num.Odd: recursive call of Num.Even through Num.Odd is not supported`); or it is used other than by calling it, as a method value or a method expression kept in a variable (`using method Bill.Total except to call it`). A rejection in a method's body SHALL name the method.

#### Scenario: A pointer receiver
- **WHEN** `bill.Add(1)` is translated, `Add` declared on `*Bill`, and `viaAdd(bill)` whose body calls it
- **THEN** the errors are `the method Bill.Add has a pointer receiver: a template calls methods with value receivers only; declare it on Bill, or write a function` and `in function viaAdd: the method Bill.Add has a pointer receiver...`

#### Scenario: Through a pointer
- **WHEN** `billp.Total()` and `(*Bill).Total(billp)` are translated, `billp` a `*Bill`
- **THEN** the errors are `calling billp.Total through a pointer is not supported in a reactive expression; pass the value` and one that starts `calling (*Bill).Total through a pointer is not supported`

#### Scenario: Through an interface
- **WHEN** `stringer.String()` and `labeler.Label()` are translated, `stringer` a `fmt.Stringer` and `labeler` an interface of the package
- **THEN** the errors say `calling stringer.String through an interface, whose method is chosen at run time, is not supported` and `calling labeler.Label through an interface`

#### Scenario: Promoted from a pointer or an unexported field
- **WHEN** `pointCard.Total()` and `hiddenCard.Get()` are translated
- **THEN** the errors are `calling pointCard.Total, promoted through the embedded pointer *Bill, is not supported` and `calling hiddenCard.Get, promoted from the unexported embedded field inner, is not supported`

#### Scenario: A generic type and a hidden field
- **WHEN** `boxed.Get()` and `hidden.Len()` are translated
- **THEN** the errors are `calling method Box.Get of the generic type Box is not supported` and `receiver of Hidden.Len of type rejected.Hidden with the unexported field secret of rejected.Hidden is not supported`

#### Scenario: A body that is refused
- **WHEN** `bill.Rated()` is translated, reading a package variable, and `Num(3).Even()`, whose `Even` and `Odd` call each other
- **THEN** the errors are `in method Bill.Rated: using package variable rate is not supported` and `in method Num.Odd: recursive call of Num.Even through Num.Odd is not supported`

#### Scenario: A method that is not called
- **WHEN** `f := bill.Total; return f()` and `f := Bill.Total; return f(bill)` are translated
- **THEN** both errors read `using method Bill.Total except to call it`

#### Scenario: A pointer receiver of another package
- **WHEN** `m.Grow()` is translated, `Grow` declared on `*masks.Mask`
- **THEN** the error is `the method masks.Mask.Grow has a pointer receiver: a template calls methods with value receivers only; declare it on Mask, or write a function`

### Requirement: Every integer type translates with Go's wrapping
Translated code SHALL hold every Go integer type but `uintptr` (`int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64` and the types named over them, `rune` and `byte` included) as a `BigInt` always inside its type's range; `int` and `uint` have 64 bits. `+`, `-`, `*` and unary `-` SHALL wrap in two's complement at the type's width (`int8(127) + 1` is `-128`, `uint8(0) - 1` is `255`); `/` and `%` SHALL truncate toward zero, the smallest value of a signed type divided by `-1` is itself, and a zero divisor SHALL panic with `runtime error: integer divide by zero`. A conversion between integer types SHALL give Go's value: the value when the target holds it, else wrapped (`int8(200)` is `-56`, `uint8(-1)` is `255`, `int(uint64(1<<63))` the smallest `int`). `float64(i)` of any integer type SHALL give the nearest `float64`, ties to even. A typed constant beyond the `int64` range (`uint64`) SHALL be exact. The assignment operators, `++` and `--` SHALL wrap too, comparisons compare values (`uint64(1<<63) > 0` is true), and a range over a sized integer inside a function counts in that type. A struct the code builds MAY hold sized integers in its fields.

#### Scenario: Conversions at every edge
- **WHEN** `int`, `int8`, `int16`, `int32`, `int64`, `uint8`, `uint16`, `uint32` and `uint64` conversions of the integers around each type's limits run in Go and, translated, in Node (`Narrow`, `Widen`)
- **THEN** every result is equal

#### Scenario: Arithmetic at each width
- **WHEN** the arithmetic of an `int8`, `uint8`, `int16`, `uint16`, `int32`, `uint32`, `int64` and `uint64`, division by zero and `MinInt64 / -1` included, runs in Go and in Node (`Arith8`, `ArithU8`, `Arith16`, `ArithU16`, `Arith32`, `ArithU32`, `Arith64`, `ArithU64`)
- **THEN** each value, and each panic with its message, is equal

#### Scenario: Comparisons, floats and assignment operators
- **WHEN** comparisons of mixed unsigned values, `float64` of each integer type, and `+=`, `*=`, `/=`, `++` on a `uint8` and an `int16` run in both
- **THEN** the results are equal (`Compare`, `FloatOf`, `Update`)

#### Scenario: A range over a sized integer and typed constants
- **WHEN** `for i := range int8(n)` sums `int(i) * 2`, a `uint64` constant `1<<64 - 1` is divided, added to and subtracted from, and a struct with an `int8` and a `uint64` field is built and bumped
- **THEN** the results are equal in Go and Node (`RangeSized`, `SizedConstants`, `SizedFields`)

#### Scenario: The helpers without Go
- **WHEN** `$.intN(8, 128n)`, `$.uintN(8, -1n)` and `$.uintN(64, $.mul(2n ** 63n, 3n))` are called
- **THEN** they give `-128n`, `255n` and `2n ** 63n`

### Requirement: A float never converts to an integer
A conversion from `float64` to any integer type SHALL be refused, since Go leaves the result for a float out of range or not a number to the implementation, which differs between processors: `conversion from float64 to int is not supported in a reactive expression: Go's result for a float out of range or not a number depends on the processor; keep the value an integer from the start, or show the float with format.Fixed`. The conversion of an integer to `float64` SHALL be accepted. `uintptr` and `float32` SHALL be refused everywhere, with `use int` and `use float64`.

#### Scenario: int of a float
- **WHEN** `int(f)` and `int(int32(f) + 1)` are translated with `f` a `float64`
- **THEN** the errors contain `conversion from float64 to int is not supported in a reactive expression: Go's result for a float out of range or not a number depends on the processor` and `conversion from float64 to int32`

#### Scenario: uintptr and float32
- **WHEN** `var p uintptr` and the constant `float32(1)` are translated
- **THEN** the errors are `var of type uintptr is not supported in a reactive expression; use int` and `a constant of type float32 is not supported in a reactive expression; use float64`

### Requirement: Only int travels
A value that crosses between the server and the browser (a capture, a signal's value, a parameter or result of the root function literal, the values of a form, the result of a resource) SHALL NOT hold an integer type other than `int`, anywhere inside it. Each such use SHALL be refused with what to write: `capturing X of type T is not supported in a reactive expression; use int and convert at the boundary, as int(id)` for a capture, `parameter of type T ...`, `result of type int8 is not supported in a reactive expression; use int`, and, for a form's values, `F.Values of T, whose input has no JavaScript form`. A sized integer SHALL be a value of translated code only: a local, a parameter or result of a called function, a field of a struct the code builds. The descriptor of a type that holds a sized integer SHALL be the unsupported one.

#### Scenario: A capture
- **WHEN** an expression reads `listing.Count`, a field of type `int64` of a struct in a package variable
- **THEN** the error is `capturing listing.Count of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)`

#### Scenario: A parameter and a result
- **WHEN** a function literal takes `rx.Signal[[]int64]`, takes `n int64`, or returns an `int8`
- **THEN** the errors are `parameter of type rx.Signal[[]int64]`, `parameter of type int64` and `result of type int8 is not supported in a reactive expression; use int`

#### Scenario: A form's values
- **WHEN** `sizedForm.Values(sizedInput{})` is translated with `sizedInput` holding `Size int64`
- **THEN** the error contains `sizedForm.Values of rejected.sizedInput, whose input has no JavaScript form`

#### Scenario: Formatting a sized value
- **WHEN** `rx.Format` is given a captured `int64` or a parameter of type `int64`
- **THEN** the errors are `capturing wide of type int64` and `parameter of type int64`

#### Scenario: A statement's capture
- **WHEN** a template's statements range over a captured `int64`, or over a captured `uint8`, with or without an index
- **THEN** the error is `capturing p of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)`, `uint8` for the second

### Requirement: A struct or slice that does not travel names its field
A refusal of a struct or a slice that is no value type SHALL name the field that keeps it from being one, and say what to write, at a capture, `len`, a range, a literal, a parameter, a variable or a read of a field: `the field T.F of type X` for a field of a type that does not travel (a time, a pointer, a component, an id), `the unexported field F of T`, `the embedded field F of T`, `the tagged field F of T`, and, for a field of a sized integer type, the conversion advice of "Only int travels". The field SHALL be found inside a struct or slice a field holds, of the same package. The text of a field that is no value type SHALL end with `; the browser holds bools, integers, floats, strings and structs and slices of these: give the template a view type of the fields it reads, a time as an int of milliseconds or a ready string, an id as a string`. `&x` SHALL be refused with `taking the address of a value is not supported in a reactive expression: pointers do not travel; pass the value`.

#### Scenario: A slice of structs with a time
- **WHEN** an expression takes `len(posts)` with `posts []Post` and `Post` has `CreatedAt time.Time`
- **THEN** the error begins `len of []rejected.Post with the field Post.CreatedAt of type time.Time is not supported in a reactive expression; the browser holds`

#### Scenario: Each way a field stops a struct
- **WHEN** `parents []Category` (a `*Post` field), `PopoverOptions{}` (a `templ.Component` field), a parameter `Post`, a range over `posts`, a `Tagged`, an `Embedding`, a `Hidden` (an unexported field) and a `Ticket` (an embedded field) are translated
- **THEN** each error names its field and kind: `capturing parents of type []rejected.Category with the field Category.Cover of type *rejected.Post`, `composite literal of type rejected.PopoverOptions with the field PopoverOptions.Actions of type templ.Component`, `parameter of type rejected.Post with the field Post.CreatedAt of type time.Time`, `range loop over []rejected.Post with the field Post.CreatedAt of type time.Time`, `reading a field of rejected.Hidden with the unexported field secret of rejected.Hidden`, and `parameter of type rejected.Ticket with the embedded field Bill of rejected.Ticket`

#### Scenario: A sized integer inside a slice
- **WHEN** an expression takes `len(files)` with `files []File` and `File` has `Size int64`
- **THEN** the error is `capturing files of type []rejected.File with the field File.Size of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)`

#### Scenario: Literals and addresses
- **WHEN** `map[string]int{"a": 1}`, `[2]int{1, 2}`, `&Panel{}` and a function that takes `&a` are translated
- **THEN** the errors are `composite literal of type map[string]int is not supported in a reactive expression; build a slice of structs`, `composite literal of type [2]int is not supported in a reactive expression; build a slice`, and `taking the address of a value is not supported in a reactive expression: pointers do not travel; pass the value`

### Requirement: Struct literals of the module's types
A struct literal of a type of the module SHALL translate with keys or positions, nested and with the element type left out in a slice literal; a field left out SHALL be its zero value (`false`, `0`, `""`, an empty slice, a struct of zero fields). Its elements SHALL be evaluated in source order, so the first to panic is Go's. It SHALL stand anywhere a value does: an argument, a declaration, a returned value.

#### Scenario: The literal programs
- **WHEN** a slice of keyed, positional, empty, elided and reordered literals is built, literals are passed to a called function, declared and returned, and a literal whose elements panic (`Size{H: s[n], W: 10 / (n - 1)}`) is built, in Go and in Node
- **THEN** the values and the panics are equal (`Literals`, `LiteralArgs`, `LiteralDecl`, `LiteralOrder`)

### Requirement: Slices are built only in forms whose result does not depend on capacity
In the browser a slice SHALL be an array that is never changed: every operation that makes a slice makes a new array. The translator SHALL accept `s[i]` to read (an index out of range panics with `runtime error: index out of range [5] with length 3`), and `append` only where its result cannot depend on a slice's capacity: `append(s, v)`, `append(s, a, b)`, `append(s, t...)` and `append(s)` in the statement `s = append(s, ...)` or in `return append(s, ...)`, where `s` is a local variable that only ever holds a slice made where it is declared (every assignment to it a literal, `nil`, `make`, a `var` without a value, or such an append of it); and `append(x, ...)` anywhere when `x` is a literal, `nil` or `make`. `make([]T, n)` and `make([]T, n, c)` SHALL be accepted as the whole value of a declaration, an assignment or a `return`: `n` zero values, a negative `n` panicking with `runtime error: makeslice: len out of range` and a `c` below `n` with `runtime error: makeslice: cap out of range`. `nil` where a slice is expected SHALL be an empty slice. A copy taken before an append SHALL never see what is appended later. A template's own local MAY be grown statement by statement in its loop.

#### Scenario: Accepted forms
- **WHEN** a paginator builds `[]pageEntry` with `append` in a loop and after `min` and `max`, a function appends one value, several, a spread slice and nothing to a slice made with `make([]int, 0, n+2)`, keeps `held := s` before appending, and a function returns `append([]string(nil), "x")` and `append([]string{}, a...)`
- **THEN** the results are equal in Go and in Node, for the paginator's every row (`Paginate`, `Grow`, `Made`)

#### Scenario: The panics of make
- **WHEN** `make([]string, n)` runs with `n` negative, and `make([]int, 2, n)` with `n` below 2
- **THEN** each panics with Go's message in both (`Made`, `MadeCap`), and `$.make(-1n, 0n)` and `$.make(2n, 0n, 1n)` throw `runtime error: makeslice: len out of range` and `runtime error: makeslice: cap out of range`

#### Scenario: A template grows its own local
- **WHEN** a template's loop runs `out = append(out, i*i)`
- **THEN** the result is Go's (`TemplateAppend`)

### Requirement: Slices that depend on capacity are refused with what to write
An `append` whose result may share its array with another slice, depending on capacity, SHALL be refused: one whose result goes to another variable, with `append to s, whose result goes to another variable, is not supported in a reactive expression: Go may share the array of s with the result, depending on its capacity; write s = append(s, ...)`; one to a slice that holds a slice from elsewhere (a parameter, a call's result, another variable, a range variable), with `append to s, which holds a slice from elsewhere (a parameter, a call's result, another variable), is not supported in a reactive expression: its array may be shared, depending on its capacity; copy it first, as s := append([]T{}, s...)`; one to a field or an element, with `append to u.Tags is not supported in a reactive expression: only a local variable can grow; build the slice in one, s = append(s, x), and use s`; and the bytes of a string, with `appending the bytes of a string`. `make` inside an expression SHALL be refused with `calling make inside an expression is not supported in a reactive expression; make the slice in its own statement, as s := make([]int, n)`. An assignment to `s[i]`, slicing a slice, `copy`, `clear`, `cap`, a comparison with `nil` and a slice literal with indexes SHALL stay refused; slicing says `slicing a []string is not supported in a reactive expression; build the part with a loop and append`.

#### Scenario: Each refusal
- **WHEN** the functions of `testdata/rejected/appends.go` and `composite.go` are translated: `t := append(s, 1)`, `u := s; u = append(u, 1)`, `append(u.Tags, "x")`, an append to a range variable, to `s := scores`, of a string's bytes, `append(s, 1)` of a parameter, `len(make([]int, 3))`, `s[1:]`, `copy`, `clear`, `cap`, `s == nil`, `[]int{2: 1}`
- **THEN** each error contains its text above

#### Scenario: A call of make beside an operation
- **WHEN** `a[i] + len(sized(n))` is translated with `sized` a function that makes a slice
- **THEN** the error says `indexing beside a call, && or || that Go runs first`

### Requirement: Several values in one assignment, min and max
`a, b = b, a`, `a, b := x, y` and `c, a = a, c` in a function body SHALL compute every value first and assign left to right, as Go does; each target SHALL be a plain variable or `_`. A `:=` that declares every target but its blanks, as `_, j := n, 0`, SHALL be one declaration, also in the initializer of a loop. `a, b := f()` and `v, ok := m[k]` SHALL be refused with `assigning several values from one call is not supported in a reactive expression: every function the browser calls has one result; return a struct`, a target that is not a variable with `assigning to u.Name among several values is not supported in a reactive expression; assign it in its own statement`, and a write to a captured variable among them as a write to a capture. `min(a, b, ...)` and `max(a, b, ...)` of integers, floats and strings SHALL give Go's result: a float not-a-number makes the result not-a-number, `min(-0.0, 0.0)` is `-0.0`, strings order by bytes. `min` of a `float32` SHALL be refused with `calling min on float32`.

#### Scenario: Swaps
- **WHEN** `a, b = b, a`, `c, d := a*2, b*2` and `c, a = a, c` run, then `min(a, b, c)` and `max(a, b, c, d)`, in Go and in Node
- **THEN** the results are equal (`Swap`)

#### Scenario: A declaration beside a blank
- **WHEN** a called function loops `for _, j := n, 0; j < 3; j++` and writes `if _, k := s, n; k > 0`, run in Go and in Node
- **THEN** the module loads and the results are equal (`internal/transpile` `TestStatementsRunMore`, `BlankInit`)

#### Scenario: Floats and strings
- **WHEN** `min` and `max` run over floats with negative zero and not-a-number, and over `""`, `"\U0001F600"`, `"é"` and `"e"`
- **THEN** the results are equal (`MinMax`, `MinText`), and `$.min(-0, 0)` is `-0`, `$.min(1, NaN)` is not-a-number and `$.min("", "\u{1F600}")` is `""`

#### Scenario: The refusals
- **WHEN** `a, b := table["x"]`, `u.Name, v = "x", 2` and `n, b = a, b` with `n` captured are translated
- **THEN** the errors are `assigning several values from one call is not supported in a reactive expression: every function the browser calls has one result; return a struct`, `assigning to u.Name among several values is not supported in a reactive expression; assign it in its own statement` and `assigning to captured variable n`

### Requirement: Ranging over a string and string of an integer
`for i, r := range s` over a string in a function SHALL run over the runes as Go does: `i` the byte offset where each starts, an `int`, and `r` the rune, an `int32`; `for i := range s` takes the offsets, `for range s` counts the runes. A lone surrogate SHALL count as U+FFFD of three bytes, as `len` and the wire see it. `string(r)` of a `rune` (`int32`) or a `byte` SHALL be the rune's UTF-8 text, U+FFFD for a surrogate, a value outside Unicode or a negative one. A template's own `for` over a string SHALL be refused ("Operands of a range that are refused").

#### Scenario: Offsets and runes
- **WHEN** a function ranges over `""`, `"aé€😀�z"`, `"héllo😀"` and the string of a rune of every UTF-8 width, a surrogate and a value outside Unicode, collecting offsets and runes
- **THEN** the results are equal in Go and in Node (`Runes`), and `$.runes("aé€😀")` is `[[0n, 97n], [1n, 233n], [3n, 8364n], [6n, 128512n]]` and `$.runes("\ud800x")` is `[[0n, 0xfffdn], [3n, 120n]]`

#### Scenario: String of an integer
- **WHEN** `string(rune(n))`, `string(rune(0xd800))`, `string(rune(0x110000))`, `string(rune(-1))`, `string(int32(n) + 0x41)` and a string rebuilt by `out += string(r)` run, and a rune is cubed as an `int32`
- **THEN** the results are equal (`FromRune`, `RuneType`), and `$.fromRune(0x1f600n)` is `😀` and `$.fromRune(0xdfffn)` is U+FFFD

### Requirement: Indexing and slicing a string are refused
`s[i]` and `s[i:j]` of a string SHALL be refused, since Go reads and cuts bytes, which may be part of a character and make a text the browser cannot hold: `indexing a string is not supported in a reactive expression: Go reads a byte, which may be part of a character; range over its runes, or use strings.HasPrefix or strings.Index` and `slicing a string is not supported in a reactive expression: Go cuts bytes, and a cut inside a character makes a text the browser cannot hold; take it apart with strings.Split or strings.Index and strings.ReplaceAll, or range over its runes`.

#### Scenario: Index and slice
- **WHEN** `s[0] == 'a'` and `s[1:]` are translated with `s` a string
- **THEN** the errors begin `indexing a string is not supported in a reactive expression: Go reads a byte` and `slicing a string is not supported in a reactive expression: Go cuts bytes, and a cut inside a character makes a text the browser cannot hold; take it apart with strings.Split`

### Requirement: Function values
A parameter of a function type of a called function, or of a template the browser renders, SHALL take a function value: a function of the module named by itself (`pageLink`, `links.Page`), a function literal, or a function parameter passed on. Its parameters and its one result SHALL be values, and it SHALL be pure by the rules of a called function: a literal may capture values, never a signal, a form, a procedure or another handle, and cannot navigate, dispatch or act on an element. `transpile.FuncValue` SHALL translate such a value as a function, a definition and its name or an arrow function over its captures, and calling it (`link(page)`) SHALL run it on both sides, a panic of the value the same on both. Under `BrowserLocals` a call of a template's parameter of a function type SHALL be translated as a call of a capture of code `x`; without it the call SHALL be refused with `capturing link of type func(page int) string`, since a function cannot travel. A function of the module given by its name that reaches a function taking a function SHALL be refused, since the recursion rule sees calls, not values; a literal cannot name itself and SHALL be accepted. The refusals SHALL be: `the method order.Label as a value is not supported in a reactive expression; write a function literal that calls it`; `the function strings.ToUpper as a value is not supported in a reactive expression: only functions of this module translate; write a function literal`; `the function selfLink as a value, which calls a function taking a function, is not supported in a reactive expression: the browser could recurse through it; give a function literal`; `a function value of type func(xs ...int) int is not supported in a reactive expression: its parameters and its one result must be values, as func(page int) string`; a literal that takes a signal; `capturing count of type rx.Signal[int] in a function value is not supported in a reactive expression: a function given as a value reads only values; pass what it reads as a parameter`; and navigation outside a handler.

#### Scenario: The values run
- **WHEN** a function passes `PageLink` by name, a literal capturing a local, and a function parameter on to a function that calls it for each page, in Go and in Node
- **THEN** the results are equal (`FuncValues`), and a value that indexes out of range panics with the same message on both (`FuncValuePanics`)

#### Scenario: As the generator gives them
- **WHEN** `FuncValue` translates `PageLink` and a literal `func(p int) string { return base + strconv.Itoa(p*n) }` under `BrowserLocals`, and each is run in Node
- **THEN** the first has no capture and its source defines `PageLink`, the second has codes `ti`, and the results are `run.PageLink(2)` and `/x/6`

#### Scenario: A template's function parameter
- **WHEN** `link(page + 1)` is translated with `link` a `func(page int) string` parameter of the template, under `BrowserLocals`, and without it
- **THEN** the first is `(link, page) => link($.add(page, 1n))` with codes `xi`, the second fails with `capturing link of type func(page int) string`

#### Scenario: Each refusal
- **WHEN** `order.Label`, `strings.ToUpper`, `selfLink`, `sum`, `func(c rx.Signal[int]) {}`, `func() int { return count.Get() }`, `func() { count.Set(1) }`, `func() { ui.Go("/") }` are given as function values, and a function literal passes a captured function parameter on in a call
- **THEN** each error contains its text above, the last `parameter of type func(int) string`, and `navigating outside a handler`

### Requirement: Variadic functions and methods
A called function or method of the module SHALL be translated when it ends with
a variadic parameter of a value type, `func joined(prefix string, parts
...string) string`, and has one result as any called function has. The body
SHALL see the values as one slice of that type (`len(parts)`, `parts[i]`,
`range parts`, `joined(prefix, parts...)`); a call SHALL give none, one or many
values, or a slice with `...`, which the body receives as it is; no values SHALL
give a nil slice, which behaves as an empty one. A method SHALL be called as
`b.Tag("a", "b")`, as a method expression (`Bag.Tag(b, "c")`) and with a slice,
and a function of structs SHALL take the values. Go and JavaScript SHALL give the
same result and the same panic for an index out of range, nil included. The
refusals SHALL be: `in function grown: append to xs, which holds a slice from
elsewhere`, since the parameter's array may be the caller's; `parameter ps of
pointers of type []**int`, a variadic parameter of a type that does not travel as
any parameter (a pointer to a pointer); `variadic function literal`; and `calling variadic function add is
not supported` for a variadic shared function, called or passed as a handler.

#### Scenario: The calls run
- **WHEN** functions and methods with a variadic parameter are called with no, one and many values, a slice, a nil slice and `nil...`, pass their values on, index them out of range, and a method is called as a method expression
- **THEN** Go and Node give the same results and the same panics (`internal/transpile` `TestVariadicsRun`)

#### Scenario: The refusals
- **WHEN** a function appends to its variadic parameter, takes `...**int`, a function literal takes `...int`, and a shared function is variadic
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`, `TestSharedRejected`)

### Requirement: panic of a string
A called function SHALL be translated when it calls `panic` with a value of type
`string`: the browser SHALL throw a `Panic` (`$.panic`) whose message is the
string, the message Go gives, and a panic SHALL keep its place among the effects
of an expression, so that of two calls that panic the first one's panic is the
result in both. A `panic` of a value of any other type SHALL be refused with
`panic of a value of type T is not supported in a reactive expression; panic with
a string, as panic("...")`, since the message would print by fmt's rules or a
`String` or `Error` method. `recover` SHALL stay refused.

#### Scenario: Panics run
- **WHEN** a function panics with a message that names its argument, one call is made before another that would panic too, and texts are refused by a call that panics
- **THEN** Go and Node give the same value or the same panic message, the first of two panics (`internal/transpile` `TestPanicsRun`; `browser/test/exprLinks.test.mjs`, the panic is a `Panic` with the message)

#### Scenario: A panic of an int
- **WHEN** a called function calls `panic(n)` with an `int`
- **THEN** the call is rejected `in function withPanic: panic of a value of type int is not supported in a reactive expression; panic with a string` (`internal/transpile` `TestRejected`)

### Requirement: strings.ContainsAny and strings.TrimPrefix
`strings.ContainsAny(s, chars)` SHALL give `true` when `s` holds a code point of
`chars`, `false` for an empty `chars` and for an empty `s`, over code points of
several widths; `strings.TrimPrefix(s, p)` SHALL remove `p` once when `s` starts
with it, and give `s` for an empty or an absent `p`: both as Go does, in the
browser too.

#### Scenario: Both results
- **WHEN** `ContainsAny` runs over `x😀` with `é`, `😀q`, an empty set and `ab`, and `TrimPrefix` over repeated, absent, whole, empty and wide prefixes
- **THEN** Go and Node give the same results (`internal/transpile` `TestPanicsRun`: `AnyOf`, `Trimmed`; `browser/test/exprLinks.test.mjs`)

### Requirement: Typed links in an expression
The link functions of a route tree's links file (`links_templstack.go`, with its
generated header) SHALL be translated as functions of another package when each
parameter has the type `string`, `int`, a rest of `string` or an optional
`*string`: `links.UsersUserLikes(user)`, `links.PostsPost(p.ID)`,
`links.Files(parts...)`, `links.Docs(lang)`, a link beside a more specific
route, at the root (where `_templstack` is refused) and in a slash tree, the
helpers they call included. Go and JavaScript SHALL give the same URL, escaped as
a path segment, or the same panic message for the values the page refuses. A link
with a parameter of a type of the application, generic or named, or an optional
one of such a type, SHALL be refused at the call, `calling links.ColorsColor, whose
parameter hex has a type of the application, is not supported in a reactive
expression: the link writes it with MarshalText and checks it with
UnmarshalText, which run on the server only; to link to the page from the
browser, give its parameter the type string or int`; a link with an optional
parameter of another type than `*string` SHALL be refused as any pointer
parameter (`parameter P of links.F of type *int is not supported in a reactive
expression`), and `links.Docs(&x)` as any address.

#### Scenario: Links run
- **WHEN** links of a string, an int and a rest parameter, beside `/files/new`, at the root and in a slash tree, are called with plain values, values to escape (`a b?#%é😀`), empty, `.`, `..`, with a slash, a backslash and a NUL, and `_templstack`
- **THEN** Go and Node give the same URL or the same panic (`internal/transpile` `TestLinksRun`)

#### Scenario: The programs copy the goldens
- **WHEN** the functions of `testdata/run/links.go` are compared with the links files of `internal/routes`' goldens
- **THEN** each is a copy, doc comment included (`internal/transpile` `TestLinkCopiesCurrent`)

#### Scenario: A link of a type of the application
- **WHEN** an expression calls a link taking a type parameter constrained to `encoding.TextMarshaler`, a named type, and an optional one
- **THEN** each is rejected with `calling NAME, whose parameter P has a type of the application` and the message above (`internal/transpile` `TestRejected`, `testdata/rejected/links_templstack.go`)

#### Scenario: An optional link
- **WHEN** the page `links.Home` calls `links.Docs(nil)` and `links.Docs(&portuguese)`
- **THEN** `-explain=all` lists `taking the address of a value is not supported in a reactive expression: pointers do not travel; pass the value` at the second call only (`cmd/templstack` `TestExamplesExplainAll`)

### Requirement: The URL of a file of a set
`SET.URL(NAME)`, `SET` a package-level variable of type `*ui.FileSet` (of the
package or of another, `assets.Static`) and `NAME` a constant string, SHALL be
translated as `$.file(ID)`: no capture, not reactive, also inside a text
(`"url(" + $.file(ID) + ")"`). ID SHALL be 16 hexadecimal digits of a SHA-256
over the variable's package path and name and the file's name, so it depends on
those alone, is the same for the same pair and differs for another package, set
variable or file; it names no package in the browser's code. The translator
SHALL refuse a name that is not a constant (`static.URL(fileName): the file's
name is not a constant: return the URL from the resource (static.URL(name) in
the resource's function), or write the constant name`), the call inside the body
of a called function (`in function logo: calling static.URL inside a called
function: write it in the template`), and a set that is no package variable
(`calling local.URL is not supported in a reactive expression`).

#### Scenario: A constant name
- **WHEN** `static.URL("logo.png")`, `Static.URL("app.css")` of another package, a constant name with a space and `"url(" + static.URL("x.svg") + ")"` are translated
- **THEN** each gives `() => $.file("ID")` with no capture and not reactive, the text keeping its concatenation (`internal/transpile` `TestFileURL`)

#### Scenario: The identity
- **WHEN** identities are made for two packages with a set variable of one name, two variables of one package, two names, and one pair twice
- **THEN** each differs from the others, is 16 digits long, and the same pair gives the same identity (`internal/transpile` `TestFileID`)

#### Scenario: The refusals
- **WHEN** an expression calls `static.URL(fileName)`, `logo()` whose body calls `static.URL("logo.png")`, and `local.URL("a.png")` of a parameter
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`)

### Requirement: A float product assignment is refused where the server runs the code
`x *= y` and `u.X *= k` on `float64` SHALL be refused where the server runs the
code as written (a derived value's literal, a function value, a template's
statements), since Go may fuse the product with an addition after it, also one
of a later statement. The error SHALL read `x *= on float64 is not supported in
a reactive expression: Go may fuse the product with an addition after it; write
x = x * b`, naming the target and the operand as written (`u.X = u.X * (k +
1)`). A handler and a shared function body, which only the browser runs, SHALL
keep `x *= y`.

#### Scenario: A derived value's literal
- **WHEN** `func(a, b, c float64) float64 { x := a; x *= b; return x + c }` and `func(u struct{ X float64 }, k float64) float64 { u.X *= k + 1; return u.X }` are translated
- **THEN** the errors are `x *= on float64 is not supported in a reactive expression: Go may fuse the product with an addition after it; write x = x * b` and the same for `u.X`, ending `write u.X = u.X * (k + 1)` (`internal/transpile` `TestRejected`)

#### Scenario: A template's statements
- **WHEN** a statement block of a template does `x := f; x *= f`
- **THEN** the error ends `write x = x * f` (`internal/transpile` `TestStatementsRejected`)

#### Scenario: A handler
- **WHEN** a handler does `v := fa.Get(); v *= fb.Get(); fx.Set(v + 1)`
- **THEN** it translates to `(fa, fb, fx) => () => { let v = fa.get(); v = (v * fb.get()); fx.set((v + 1)); }` (`internal/transpile` `TestHandlerTimes`)

### Requirement: A literal does not return append of a variable around it
`return append(s, x)` in a function literal SHALL be refused when `s` is a
variable of the function around the literal, since each call may write into the
one array and Go's earlier result then holds what the later call wrote, while
the browser's arrays are separate. The error SHALL read `append to s, a variable
of the function around the one that returns the result, is not supported in a
reactive expression: each call may write into the same array, depending on its
capacity; copy it first, as c := append([]T{}, s...)`. The returned form
SHALL need `s` to be a variable of the function that returns. A copy made so,
`s := append([]T{}, x...)`, SHALL be a fresh slice that can grow by `s =
append(s, v)`, and the copy and the variable both SHALL give Go's result.

#### Scenario: The refused literal
- **WHEN** `more := func(x int) []int { return append(s, x) }` is translated with `s := make([]int, 0, 8)` of the function around it
- **THEN** the error is the one above (`internal/transpile` `TestRejected`: `testdata/rejected/appends.go`)

#### Scenario: Copies and the variable itself
- **WHEN** a literal appends to a copy it makes (`c := []int{}; c = append(c, s...); return append(c, x)`) and another appends to `s` itself and returns it, and `s := append([]int{}, xs...)` grows and is held and grown again
- **THEN** Go and the browser give the same lengths and elements (`internal/transpile` `TestAppendsRun`: programs `ClosureCopies`, `CopyThenGrow`)

### Requirement: A reactive value sets no signal
`Set` SHALL be accepted only where its root is a function literal (a handler, a
trigger, an `Effect`'s function), as navigation and procedure calls are. A
value the server computes once and the browser computes again whenever a signal
it read changes (`rx.Format(func() int { count.Set(...); return ... }())`)
SHALL be refused with `setting a signal outside a handler`.

#### Scenario: Set in a literal called in place
- **WHEN** `rx.Format(func() int { count.Set(count.Get() + 1); return count.Get() }())` and `rx.If(func() bool { count.Set(1); return true }(), "a", "b")` are translated
- **THEN** each error contains `setting a signal outside a handler` (`internal/transpile` `TestRejected`, variable `Sets`)

### Requirement: nil for a function parameter is refused, for a slice parameter it is empty
An untyped `nil` given for a parameter of a function type SHALL be refused, as
any expression that is no function value, with `the function value nil is not
supported in a reactive expression; give a function of this module by its name,
or a function literal`, not a failure of the translator. An untyped `nil` given
for a slice parameter SHALL be an empty slice at every call of a translated
function: a package function, a shared function, a literal called in place and a
function variable.

#### Scenario: nil for a function
- **WHEN** `func(n int) string { return pager(n, nil) }` is translated
- **THEN** the error contains the message above (`internal/transpile` `TestFuncValuesRejected`)

#### Scenario: nil for a slice
- **WHEN** a handler calls a shared function `tally(nil)`, a literal `func(xs []int) int { return len(xs) }(nil)` and a function variable `size(nil)`
- **THEN** each passes `[]` as the argument: `tally([])`, `(...)([])` and `size([])` (`internal/transpile` `TestNilArguments`)

### Requirement: Optional values
A `*bool`, `*int`, `*float64` and `*string` (unnamed) SHALL be an optional value,
held by translated code as `null` or its scalar, wherever a value is held: a
struct field, a slice element, a signal's content, a capture, a parameter, a
result and a local. The translator SHALL describe a capture of one as `?b`,
`?i`, `?f` or `?t` and one inside a struct, a slice or a signal by the
descriptor of that value (capability `typed-values`, requirement "Optional
values travel"); compare it with `nil` on either side (`==` and `!=`); translate
`nil` given where an optional value is expected (an assignment, an argument,
a result, a struct field, a zero value as `var q *string`, `make([]*int, n)`, a
field a struct literal leaves out, a literal `nil` for a procedure's argument and for
the argument of a resource's `Get`) as `null`; translate `*p` as a dereference
that panics for `null` with `runtime error: invalid memory address or nil
pointer dereference` as Go does; translate `switch p { case nil: ... }`, in a
statement, as a comparison with `null`; and let a function take, return and pass
one on. Pointer identity SHALL never show, so it SHALL refuse: comparing two
optional values, with `==`, `!=` or a `case` that names another (`comparing two
optional strings is not supported in a reactive expression: Go compares the
pointers; compare each with nil, then their values`, with `bools` or `ints` for
those); `==` and `!=` on a struct that holds one, also nested (`comparing two
rejected.Choice values, which hold optional values, is not supported in a
reactive expression: Go compares the pointers inside; compare the fields`);
assigning through one, `*p = x`, `*p++` and `*p += 1` (`assigning to *lang is
not supported in a reactive expression`); `**p` (`pointer dereference is not
supported in a reactive expression`); `&x` and `&s.F` (`taking the address of a
value is not supported in a reactive expression: the browser holds no pointers;
pass the value`); `new(v)` (`calling new is not supported in a reactive
expression`); a call of a method with a pointer receiver (`the method Level.Up
has a pointer receiver: ...`); reading a field of a pointer to a struct (`reading
spot.X through a pointer is not supported`); a named pointer type
(`a named pointer type does not travel; use *bool`); and a `*float32`. A pointer
to a sized integer SHALL follow the rule of its scalar (requirement
"Only int travels"): a value of translated code only,
refused as a capture, never on the wire.

#### Scenario: Programs run
- **WHEN** functions give a value after a nil check or a default, compare with nil on both sides, dereference without a check, pass the value and `nil` on, hold it in variables whose zero value is nil, and return one, each with nil, `""`, `en` and `pt-BR é😀`
- **THEN** Go and Node give the same result, or the same panic for nil (`internal/transpile` `TestOptionalRun`)

#### Scenario: Every scalar, at depth
- **WHEN** functions read, copy, rebuild, assign, dereference (`*c.News`, `*c.Count + 1`) and show the fields of a struct of a `*bool`, `*int`, `*float64` and `*string` (all nil; `false`, `0`, `0.0`, `""`; `true`, `-1`, `1.5`, `x`; the largest `int`), walk and rebuild slices of `*int` (nil, `[nil]`, `[0, nil, -1, max]`), read a slice of `*float64` and pass a `*bool` to a function and back, as Go and Node
- **THEN** each gives the same result in both, or the same panic for nil (`internal/transpile` `TestOptionalValuesRun`: `ChoiceRead`, `ChoiceBack`, `ChoiceZero`, `ChoiceAssign`, `ChoiceDeref`, `ChoiceDerefInt`, `ChoiceText`, `OptionalBoolPass`, `OptionalInts`, `OptionalIntsBack`, `OptionalFloats`)

#### Scenario: A switch with case nil
- **WHEN** a function switches on a `*bool` with `case nil` and a `default`, on a `*int` with `case nil` alone, and on nothing with `case c.Rate == nil` then `case *c.Rate > 1`, for the choices above
- **THEN** Go and Node give the same result (`internal/transpile` `TestOptionalValuesRun`: `ChoiceSwitch`)

#### Scenario: The descriptor
- **WHEN** a `*string` capture, nil or not, is described
- **THEN** its descriptor is `?t` (`rx/ref` `TestCaptureTypeOptionalString`)

#### Scenario: Captured values
- **WHEN** a handler captures a `*bool`, a `*int`, a `*float64`, a `*bool` field of a struct, a `[]*int`, a signal of `*bool` and a signal of `[]` of a struct of the four optional scalars, and another `Set`s a signal of `*bool` to `nil`
- **THEN** the types are `?b`, `?i`, `?f`, `?b`, `[?i]`, `s?b` and `s[{News:?b,Count:?i,Rate:?f,Note:?t}]` with the codes `oooocss`, and the set writes `.set(null)` (`internal/transpile` `TestOptionalValuesCaptured`)

#### Scenario: An optional of a sized integer
- **WHEN** an expression captures a `*int64`, with and without the browser's locals
- **THEN** the first is refused with `capturing wide of type *int64`, and the second has the capture code `n` (`internal/transpile` `TestOptionalValuesCaptured`)

#### Scenario: Refused uses
- **WHEN** an expression compares two optional strings, bools or ints with `==` or `!=`, a `switch` has a `case` that names another optional bool, two structs that hold an optional value or a struct that holds one in a struct are compared, `*lang = "x"`, `*agree = true`, `*optCount++` and `*optCount += 1` are written, `&s` and `&choice.News` are taken, `**deep`, `spot.X` of a `*Spot`, `new(v)`, `level.Up()` of a pointer receiver, `wrapped != nil` of a named pointer type, a `*float32` and `rx.Signal[*string]{}`
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`, `testdata/rejected/optional.go`)

#### Scenario: A handler that captures one
- **WHEN** a handler `func() { shown.Set(*lang) }` captures a signal and the optional string `lang`
- **THEN** its source is `(shown, lang) => () => { shown.set($.deref(lang)); }`, its capture codes are `so` and its types `st` and `?t`, with and without the browser's locals (`internal/transpile` `TestOptionalStringCaptured`)

#### Scenario: A function value that captures one
- **WHEN** a function value returns `"/" + n` for a nil `lang` and `"/" + *lang + "/" + n` otherwise, and Node runs it with `null`, `"en"` and `""`
- **THEN** its capture code is `o` and its type `?t`, and the results are `/2`, `/en/2` and `//2`, those of Go (`internal/transpile` `TestOptionalStringInFuncValue`)

### Requirement: Typed links of an optional string
The link function the route generator writes for a page whose last parameter
is an optional `*string` SHALL write it with `templstackOptionalString`, not
generic, nothing for nil and `/` and the escaped string otherwise, so that the
browser translates it. A call of it with a `*string` the view was given, or
with `nil`, SHALL give the URL, or the panic for a value the page refuses
(empty, `.`, `..`, a slash, a backslash, a NUL byte, a URL a more specific
route serves), of the Go function; `&x` SHALL be refused as any address.

#### Scenario: The generated helper
- **WHEN** a tree has `templ Docs(lang *string)`
- **THEN** its link is `Docs(lang *string)`, written `"/docs"+templstackOptionalString("Docs", "lang", lang)` (`internal/routes` `TestGolden`: the `links_templstack.go` goldens)

#### Scenario: The link runs
- **WHEN** `LinkDocs` is called with nil, `en`, `a b?#%é😀`, empty, `.`, `..`, `a/b`, `a\b`, a NUL byte, `intro` beside a route `/docs/intro`, and `...`
- **THEN** Go and Node give the same URL or the same panic (`internal/transpile` `TestLinksRun`, program `LinkDocs`; `TestLinkCopiesCurrent`)

### Requirement: Values of an input with file fields
`f.Values(initial)` of a form whose input holds a file field or a stored file
field SHALL translate, with a descriptor of the input without those fields
(`typed-values`), and give every other field back. A read of a left-out field,
through `f.Values(...)` or through a variable of the input's type, SHALL stop
with `reads FIELD of EXPR, a stored file field, which does not reach the
browser: show it from a resource` (`a file field` for a file field); so SHALL a
struct literal that sets one (`sets FIELD of T, a stored file field, which does
not reach the browser: leave it out of the literal`) and `==` on such a struct,
which Go compares with them. A literal that leaves them out SHALL translate.

#### Scenario: Reading what travels
- **WHEN** `upload.Values(upIn).Title` and the literal `Upload{Title: s}` are translated, with `Upload` holding `Title`, a stored file field and a file field
- **THEN** the sources are `(upload, upIn) => $.formValues(upload, upIn, "{Title:t}").Title` and `(s) => ({Title: s})` (`internal/transpile` `TestLeftOutFields`)

#### Scenario: Reading what does not travel
- **WHEN** an expression reads `upload.Values(upIn).Doc.Name`, `upload.Values(upIn).Avatar`, `upIn.Doc.Name`, builds `Upload{Title: s, Doc: ui.StoredFile{Name: s}}` or compares `upIn == Upload{}`
- **THEN** each is refused, with the messages above for the first four (`reads Doc of upload.Values(upIn), a stored file field, ...`, `reads Avatar of upload.Values(upIn), a file field, ...`, `reads Doc of upIn, a stored file field, ...`, `sets Doc of api.Upload, a stored file field, ...`) (`internal/transpile` `TestLeftOutFields`)

### Requirement: strconv.FormatBool translates
`strconv.FormatBool(b)` SHALL translate to a call of `$.formatBool` and give
`"true"` or `"false"` in the browser, as Go does. An ARIA state written
`aria-NAME={ strconv.FormatBool(cond) }`, or `aria-NAME={ If(cond, "page",
"false") }`, SHALL be a binding that follows state in a view, as on the
server.

#### Scenario: The call
- **WHEN** `strconv.FormatBool(flag.Get())` is translated
- **THEN** the source is `(flag) => $.formatBool(flag.get())` (`internal/transpile` `TestStdSources`: `stdFormatBool`)

#### Scenario: Both values
- **WHEN** `$.formatBool` gets `true` and `false`
- **THEN** it gives `"true"` and `"false"` (`browser/test/expr.test.mjs` `formatBool`)

#### Scenario: An ARIA state in a view
- **WHEN** a page's view writes `aria-current={ If(n == current.Get(), "page", "false") }` in a loop and `aria-busy={ strconv.FormatBool(results.Pending()) }` on a section
- **THEN** each is a `b.attr` binding of the view that reads the state (`internal/templgen` `TestAriaStates`)

#### Scenario: aria-pressed over a state
- **WHEN** a page's view writes `aria-pressed={ strconv.FormatBool(pressed.Get()) }` on a button over a state, and `aria-hidden={ strconv.FormatBool(true) }` over a constant
- **THEN** the first is a reactive attribute that follows the state (`b.attr("aria-pressed", false, ..., [v_pressed])`) and the second is written once as an escaped value (`b.esc($.formatBool(true))`), with no warning (`internal/templgen` `TestAriaPressedFromState`, `testdata/ariapressed`)

### Requirement: A struct value has one spelling
A struct literal SHALL translate to an object holding every field of its
type in the order the type declares them, a field left out as its zero
value, however the literal is written: two literals of one value SHALL be
one text, the server's order. The elements SHALL still run in source order:
when two that call a function or may panic would change places, they SHALL
be passed in source order to a function called in place that builds the
object.

#### Scenario: Literals of one value
- **WHEN** `Point{X: 1, Y: 2}`, `Point{Y: 2, X: 1}` and `Point{1, 2}` are translated, and likewise a partial, a full and a positional `User` and a slice of a struct nesting both
- **THEN** each group translates to one text, the fields in the type's order (`internal/transpile` `TestLiteralSpelling`, `TestCompositeSources` `keyedLiteral`)

#### Scenario: Elements that run code
- **WHEN** `Point{Y: s[i], X: s[i+1]}` and `Point{Y: s[0], X: 1}` are translated, and `Size{H: element(s, n+1), W: element(s, n)}` and `Size{H: s[n], W: 10 / (n - 1)}` run in Go and in Node
- **THEN** the first passes both indexes in source order to a function called in place, the second moves its one index, and the values and panics are Go's (`TestLiteralCallOrder`, `TestLiteralsRun` `LiteralCalls`, `LiteralOrder`)

#### Scenario: Declarations of one key in another field order
- **WHEN** a handle declares `rx.NewMemoryState("k", Point{X: 1, Y: 2, Name: "p"})` and a page `Memory(ctx, "k", kit.Point{Name: "p", Y: 2, X: 1})`, and a slice of such literals likewise
- **THEN** generation reports no disagreement (`internal/templgen` `TestStoredAgreementFieldOrder`), and the browser carries both initial values as one text (`browser/test/blockIsland.order.test.mjs`)

### Requirement: Translating ui.CopyTextOf
`ui.CopyTextOf(ref)` SHALL translate to `(await $.copyText(run$, ref))` with
the ref's object, a `bool`, as `ui.CopyText` does: with the run the root
literal declares, making it asynchronous, counting as a wait for
`e.PreventDefault()` and for shared functions. It SHALL be refused in a
nested function literal, outside a handler or `Effect` function and in a
package function, as `ui.CopyText` is.

#### Scenario: Copy a ref, an id, a condition, an Effect
- **WHEN** a handler copies a captured ref and sets a signal, copies `rx.ElementByID("invite")`, uses the answer as a condition, and an `Effect` function copies a ref
- **THEN** each is `(await $.copyText(run$, …))` with the ref's object, `$.byID("invite")` for the id, in an `async` handler or Effect function (`internal/transpile` `TestCopyTextOf`)

#### Scenario: Refused where ui.CopyText is
- **WHEN** `ui.CopyTextOf` is translated as a reactive value, in a nested function literal, in a package function a handler calls, or before `e.PreventDefault()`
- **THEN** it is refused: "calling ui.CopyTextOf outside a handler", "calling ui.CopyTextOf in a nested function literal", "calling ui.CopyTextOf in a package function", "would run after the event was handled" (`internal/transpile` `testdata/rejected/copytextof.go`)

### Requirement: A resource read takes nil for an optional argument
A call `r.Get(ctx, nil, 1)` of a resource whose argument is an optional value SHALL
translate with `null` for the literal `nil`, as any argument of that type.

#### Scenario: A literal nil argument
- **WHEN** an expression adds `picks.Get(ctx, nil, 1)` and `picks.Get(ctx, nil, 2)` of a resource of a `*bool` and an `int`
- **THEN** it is `(picks) => $.add(picks.get(null, 1n), picks.get(null, 2n))`, reactive (`internal/transpile` `TestResourceSources`: the case `resourceNil`)

### Requirement: Translating the modifier keys
`e.CtrlKey()`, `e.ShiftKey()`, `e.AltKey()` and `e.MetaKey()` SHALL translate
to the event view's `ctrlKey`, `shiftKey`, `altKey` and `metaKey`, wherever a
pointer fact of the event translates, also in a handler of `on.Window` or
`on.Document`.

#### Scenario: A click that a modifier leaves alone
- **WHEN** `func(e rx.Event) { if e.TargetMatches("a") && !e.CtrlKey() && !e.MetaKey() && !e.ShiftKey() || e.AltKey() { count.Set(1) } }` is translated
- **THEN** the output reads `e.ctrlKey()`, `e.metaKey()`, `e.shiftKey()` and `e.altKey()` (`internal/transpile` `TestEventSources`: `modifiedClick`)

### Requirement: A constant of the build target is refused where its JavaScript is kept
The generated code holds the value a constant has where the generator runs,
while the server may be built for another target. An expression that reads a
constant whose value depends on the target SHALL be refused wherever its
JavaScript is kept: an expression that reads state, a handler, and everything
in a block or view that the browser renders, with `the constant NAME depends on
the target the binary is built for: ...; read it from a variable, whose value
the server sends`; where only a constant can stand (a name, a key, an option's
constant, a handle's initial value) the text SHALL end `write a constant`, `a
key` or `a value` `that is the same on every target` instead. Such a constant is `runtime.GOOS` or `GOARCH`,
`os.PathSeparator`, `PathListSeparator`, `DevNull` or one of the `os.O_*` flags
that differ, `filepath.Separator` or `ListSeparator`, any constant of package
`syscall`, any constant declared in a file with a build line or a `_GOOS` or
`_GOARCH` name (a file that only imports `"C"` is none), and a constant whose
declaration reads one of these; `len` and `cap` of an array depend on its
length alone. A constant that depends on the width of `int` alone, such as
`math.MaxInt` or `strconv.IntSize`, SHALL be translated: the framework does not
compile where `int` has fewer than 64 bits. A marker's value that reads no
state, which the server renders once, SHALL be accepted, as SHALL the options
and names of a handler or a toggle outside a block and a view, which stay the
server's Go. Limit: the declaration
of a constant is read in the expression's package and in the packages of the
module; a constant that another package derives from one of these, outside a
file with build constraints, SHALL be translated.

#### Scenario: Constants of the target
- **WHEN** an expression reads `runtime.GOOS`, `os.PathSeparator`, `syscall.O_CREAT`, a constant of the package or of the module derived from them, the length of an array of such a length, or a constant of a file with build constraints
- **THEN** it is refused naming the constant and what it reads (`internal/transpile` `TestTargetConstant`, `TestTargetConstantFiles`, `TestTargetConstantUndottedModule`)

#### Scenario: Constants the same everywhere
- **WHEN** an expression reads durations, `math.Pi`, `math.MaxInt`, `strconv.IntSize`, array lengths, the module's own plain constants, or a constant another package derives from one of the target
- **THEN** it is translated to the value (`TestEveryTargetConstant`)

#### Scenario: A value rendered once
- **WHEN** a page's `Class`, `Style`, `Attr` or `Text` that reads no state reads `runtime.GOOS`
- **THEN** generation gives no warning and the generated code is the same as for any other constant (`internal/templgen` `TestTargetConstantRenderedOnce`)

#### Scenario: In a block, or with state
- **WHEN** such a marker stands in a block, or its value reads state
- **THEN** the block stops with the message, or generation fails with it (`internal/templgen` `TestTargetConstantInBlock`, `TestTargetConstantReactive`)

### Requirement: A constant the generator folds is the same on every target
Where the generator itself writes a constant's value into a block, a page's
view or a handle, a constant that depends on the build target SHALL be refused
with the translator's message: the names of `Keep`, `Attr` and `Attrs`, the
names of server and custom events, the delays and keys of `on.Interval`,
`on.Debounce`, `on.Throttle` and `on.Keys`, the static text and the names of
`Class` and `Style`, the delay of `rx.Debounce`, the keys of a spread literal,
and a shard's name and the durations of its options. The block or view SHALL
stop, a view's stop naming the place of a declaration it uses; a handle's key
or initial value SHALL be an error of generation at its use.

#### Scenario: In a block
- **WHEN** a block, or a component it calls, folds one of these from a constant declared in a file of one target
- **THEN** the block stops naming the constant, and with a constant of every target it is built with the value (`internal/templgen` `TestTargetConstantFolded`)

#### Scenario: In a page's view
- **WHEN** a page places or holds a shard, or listens to a server event, whose name or option duration is such a constant
- **THEN** the page has no view, the stop standing at the use and naming the declaration (`TestTargetConstantFoldedInView`)

#### Scenario: In a handle
- **WHEN** the key or the initial value of a handle's declaration is such a constant and a page uses the handle
- **THEN** generation fails at the use, naming the handle and the constant (`TestTargetConstantInHandle`)

#### Scenario: Outside a block
- **WHEN** a handler's options and a toggle's names outside every block read such constants
- **THEN** generation gives no warning and the server's Go holds the expressions (`TestTargetConstantOutsideBlock`)

### Requirement: The server's Go holds no value of a build-target constant
Generated server Go SHALL NOT hold the value a constant of the build target
has where the generator runs: `Keep`'s names SHALL be written as the template
writes them, and a key of URL state that the seed of a `State` or `LiveState`
reads SHALL be refused at the key. A key that no seed reads is the server's
own. One exception: the registration of a password input's path
(`gen.RegisterPasswords`) SHALL hold the path this build has, with the input
type's values withheld ("A password path of the build target withholds its
values" of capability `forms`).

#### Scenario: Keep's names
- **WHEN** a page spreads `Keep` with such a constant and `"data-"+runtime.GOOS`
- **THEN** the generated Go passes the expressions (`internal/templgen` `TestTargetConstantInServerGo`)

#### Scenario: A seed's key
- **WHEN** a `State` is seeded from `Query`, `QueryFlag` or a `Derived` of one whose key is such a constant
- **THEN** generation fails once at the key, and with a constant of every target the key stands in `SeedKeys` (`TestTargetConstantInServerGo`)

#### Scenario: A password input's path
- **WHEN** a password input's path is a constant of the build target
- **THEN** the generated Go registers this build's path and withholds the input type's values, and generation succeeds with a note (`internal/templgen` `TestTargetConstantInPasswordPath`)
