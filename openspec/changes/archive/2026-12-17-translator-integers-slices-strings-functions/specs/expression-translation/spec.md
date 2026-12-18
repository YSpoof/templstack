# Spec Delta

## ADDED Requirements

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
`a, b = b, a`, `a, b := x, y` and `c, a = a, c` in a function body SHALL compute every value first and assign left to right, as Go does; each target SHALL be a plain variable or `_`. `a, b := f()` and `v, ok := m[k]` SHALL be refused with `assigning several values from one call is not supported in a reactive expression: every function the browser calls has one result; return a struct`, a target that is not a variable with `assigning to u.Name among several values is not supported in a reactive expression; assign it in its own statement`, and a write to a captured variable among them as a write to a capture. `min(a, b, ...)` and `max(a, b, ...)` of integers, floats and strings SHALL give Go's result: a float not-a-number makes the result not-a-number, `min(-0.0, 0.0)` is `-0.0`, strings order by bytes. `min` of a `float32` SHALL be refused with `calling min on float32`.

#### Scenario: Swaps
- **WHEN** `a, b = b, a`, `c, d := a*2, b*2` and `c, a = a, c` run, then `min(a, b, c)` and `max(a, b, c, d)`, in Go and in Node
- **THEN** the results are equal (`Swap`)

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

## MODIFIED Requirements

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
