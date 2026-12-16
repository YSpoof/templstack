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
vocabulary, `rx.Signal[T]` or `rx.Computed[T]` of a value type, a procedure
`ui.Proc0` to `ui.Proc3` or stream `ui.Stream0` to `ui.Stream3`, a shard
`ui.Shard0` to `ui.Shard3`, an `ElementRef`, a `Form[T]`, or a named type
of the value types. A capture of any other type, including a function, SHALL
be rejected. A constant SHALL NOT be a capture.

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
