# Values in translated code

Reactive expressions, handlers and the functions they call are translated
to JavaScript (`docs/expressions.md`, `docs/functions.md`). This file says
how their values behave on both sides: integers, floats, strings, optional
values, structs and slices. Every rule here gives the same result in the browser as in Go,
or is refused when the code is translated.

## Integers

Every Go integer type but `uintptr` is a `BigInt` in the browser, always
inside its type's range: `int`, `int8`, `int16`, `int32` (`rune`),
`int64`, `uint`, `uint8` (`byte`), `uint16`, `uint32`, `uint64`. `int` and
`uint` have 64 bits: 32-bit servers are not supported, `ui` does not
compile there.

`+`, `-`, `*` and unary `-` wrap in two's complement at the type's width,
as in Go: `int8(127) + 1` is `-128`, `uint8(0) - 1` is `255`. `/` and `%`
truncate toward zero. A zero divisor panics with
`runtime error: integer divide by zero`. The smallest value of a signed type
divided by `-1` is itself, as in Go. Values above 2^53 stay exact.

```go
a + b // a = 9223372036854775807, b = 1 gives -9223372036854775808
```

Comparisons compare values: `uint64(1<<63) > 0` is true.

### Conversions

| Conversion | Result |
| --- | --- |
| `T(i)`, both integer types | Go's: the value when `T` holds it, else wrapped: `int8(200)` is `-56`, `uint8(-1)` is `255`, `int(uint64(1<<63))` is the smallest `int` |
| `float64(i)`, any integer type | the nearest `float64`, ties to even: `float64(uint64(1<<63 + 1024))` is `2^63` |
| `int(f)`, any integer type of a `float64` | refused |
| `T(x)` between types with the same underlying type | the value |

Go leaves the result of `int(f)` to the implementation when `f` is not a
number or out of range. It differs between processor architectures, so no
single JavaScript result can match:

```
conversion from float64 to int is not supported in a reactive expression: Go's result for a float out of range or not a number depends on the processor; keep the value an integer from the start, or show the float with format.Fixed
```

### Only `int` travels

The values that cross between the server and the browser (captures,
signals, procedure arguments and results, resources) are encoded in a wire
format with one integer type, `int`. Another integer type is a value of
translated code only: a local, a parameter or result of a called function,
a field of a struct the code builds. A capture of one, a signal holding
one, and a parameter or result of the root function literal are refused
with what to write:

```
capturing listing.Count of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)
parameter of type int32 is not supported in a reactive expression; use int and convert at the boundary, as int(id)
```

Give the template an `int`, converting where the data is loaded: a view
type with `Count int`. Where the browser renders a template itself
(`docs/pageviews.md`), a capture that is a local of that render, or a
parameter of a component it calls, never crosses the wire: the generator
lets such a capture have any integer type (`transpile.BrowserLocals`).

`uintptr` and `float32` are refused everywhere (`use int`, `use float64`).

## The wire form of values

A value that crosses between the server and the browser is a JSON text read
by its type, not by its shape: a procedure call's body is an array of
arguments, one per parameter, each read as its parameter's type
(`internal/render/values.go`, `DecodeValue`; `browser/wireValues.js`,
`encodeArgument`). The vocabulary is `int`, `float64`, `string`, `bool`,
the optional values `*int`, `*float64`, `*string`, `*bool`, and slices and
structs of these.

| Go | JSON | Notes |
| --- | --- | --- |
| `int` | a string: `"21"`, `"-9223372036854775808"` | digits with an optional `-`, no leading zeros, `"-0"` and `"+1"` refused; 64 bits |
| `float64` | a string: `"1.5"`, `"-0"`, `"NaN"`, `"Infinity"` | as JavaScript's `String(n)` writes it: `"1e+21"`, never `"1.50"` or `"1e5"` |
| `string` | a string | valid UTF-8; the server refuses to send any other text ("Strings", below), and the browser sends a lone surrogate as U+FFFD |
| `bool` | `true`, `false` | the one scalar that is a JSON value |
| slice | an array: `["1","2"]`, `[]` | a nil slice is `[]`, so is an empty one; the decoder gives an empty, non-nil slice |
| struct | an object: `{"Name":"Ann","Age":"30"}` | exactly its exported fields under their Go names, any order; a missing, unknown or repeated field is refused; file fields never travel |
| `*bool`, `*int`, `*float64`, `*string` | `null` or the scalar's form: `true`, `"3"` | anywhere a value goes; each decoded one is a pointer of its own |
| `time.Time`, `int64`, `uint`, `float32`, maps, other pointers | none | no wire form: a procedure, shard or signal of that type panics at start (`type time.Time is not a value of the reactive vocabulary`); send `int(t.Unix())` or a string and convert |

Numbers are strings because a JSON number is a double: it loses an integer
beyond 2^53 and cannot say `NaN`, `Infinity` or `-0`. A client that sends
`21`, `"021"`, `"1e3"` for an int or `1.5` for a float64 gets a 400 naming
the argument (`argument 1: ...`): the decoder is strict, as the browser's is,
and `null` is no value but an optional one's. A negative number is the same
string with its minus sign. Inside the page's signal table, an HTML
comment, `-`, `<`, `>` and `&` are written as the escapes `\u002d`, `\u003c`,
`\u003e` and `\u0026`: JSON reads them as the characters, so a hand-written
reader that parses the table as JSON needs no special case.

A hand-written test or client sends `["21","a",true]` for `(int, string,
bool)`, not `[21,"a",true]`. The forms are pinned by `TestBrowserExamples`,
`TestCanonicalNumbers` and `TestDecodeIsStrict` (`internal/render`) and
`browser/test/runtime.types.test.mjs`, `wire.optional.test.mjs`; the
optional values by the table `browser/testdata/optionals.json`, which both
sides read. The wire
format is not a compatibility promise (`docs/testing.md`, "What is
promised"): prefer the test client's helpers to a hand-built body.

## Optional values

`*bool`, `*int`, `*float64` and `*string` are optional values: `nil`, or a
value (a form's "A choice that must be made", `docs/formfields.md`). The
browser holds `null` or the scalar, in a struct field, a slice element, a
signal, a capture, a procedure's argument and result and a resource's
result alike. `p == nil`, `p != nil`, `*p` (`nil` panics with Go's
`invalid memory address or nil pointer dereference` on both sides),
`p != nil && *p`, `*p == 3`, `switch p { case nil: … }` (a statement or a
template's `switch`), passing `p` on, `nil` as an argument (`r.Get(ctx,
nil)`) and a zero value (`nil`: a field left out, `var p *bool`,
`make([]*int, n)`) behave as in Go.

Go's pointer identity never travels, so what would show it is refused:

```
comparing two optional bools is not supported in a reactive expression: Go compares the pointers; compare each with nil, then their values
comparing two app.Choice values, which hold optional values, is not supported in a reactive expression: Go compares the pointers inside; compare the fields
assigning to *p is not supported in a reactive expression
taking the address of a value is not supported in a reactive expression: the browser holds no pointers; pass the value
calling new is not supported in a reactive expression
```

`*p = x`, `*p++` and `*p += 1` are assignments to `*p`; `switch p { case q:
… }` of two optionals is a comparison of pointers, refused as `==` is.

A pointer to anything else (a struct, a slice, a pointer) and `*float32`
are no values. A named pointer type (`type P *int`) is none either, on
both sides: `capturing p of type app.P is not supported in a reactive
expression; a named pointer type does not travel; use *int`, and the
server's `type app.P is not a value of the reactive vocabulary: a named
pointer type does not travel; use *int`. A pointer to `int64` or another
sized integer follows its scalar: a value of translated code only, never
on the wire ("Only `int` travels").

## Floats

`float64` is a JavaScript number. `+ - * /` round as Go's do; Go may fuse a
product with an addition on some architectures ("Fused multiply-add",
below). `%` on floats is refused.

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

## Strings

A string is valid UTF-8 in translated code: a constant that is not is
refused by the generator. `len` counts UTF-8 bytes, as in Go. Strings compare
by code point, which is Go's byte order.

A value the browser computes with may not hold text that is not valid UTF-8,
in no field, element or optional value: the browser would read U+FFFD where
the server has the bytes, and `len`, `==` and a row's key would differ between
the two. The server refuses to send it, as it refuses a type outside the
vocabulary, and the error names the place, never the text: `signal 0:
value[3].Agent holds text that is not valid UTF-8: the browser would read
another text; pass it through ui.ValidText where it enters`.

| The value | The answer |
| --- | --- |
| a signal, a captured local, a shard's argument, a resource's result the browser follows, in a page | 500 with the error page, logged, `ui.OnError` told |
| a value a marker captures, on a page marked `csr=false` | the same 500, though no browser code reads it, as for a type outside the vocabulary; a resource's result is shown |
| any of these in a shard's answer; a procedure's result | 500, logged with the name |
| a resource's result, from its endpoint or in a mutation's answer | that set fails with 500, logged; the others stand |
| a value a stream sends | `send` returns the error, and the stream ends failed |
| the message of `ui.Invalid`, the input of `ui.Again` | 500, logged with the form's name |
| a text of `ui.ProblemText` | the English text stands, logged with the form's name |

`ui.ValidText(s)` returns `s` with U+FFFD for what is not valid UTF-8, as the
browser's decoder reads it. Call it where text of unknown origin enters the
application: a row another program wrote, a request header
(`ui.ValidText(r.UserAgent())`), a file name. What the browser itself sends
(arguments, form fields) is checked already.

Text that is only shown and never travels as a value, such as `{ agent }`
that reads no state, needs none of this: both sides show U+FFFD. The detail
of an event (`cx.Emit`, `ui.Emit`) and the message of `rx.ConfirmLeave` are read
by the browser alone, and are sent with U+FFFD.

```go
len(s) // 10 for "héllo😀" on both sides (coherence input, inputs_test.go)
```

`for i, r := range s` runs over the runes, as Go does: `i` is the byte
offset where each starts, an `int`, and `r` the rune, an `int32`;
`for i := range s` takes the offsets only. A lone surrogate, which only a
value from the page can hold, counts as U+FFFD of three bytes, as `len` and
the wire see it. `string(r)` of a `rune` (`int32`) or a `byte` is the
rune's UTF-8 text, U+FFFD for a surrogate or a value outside Unicode, as in
Go; of another integer type it is refused, as `go vet` refuses it
(`write string(rune(n)) for the character, or strconv.Itoa(n) for the
digits`).

```go
for i, r := range "é😀" { ... } // i 0 then 2, r 233 then 128512
```

A template's own `for` over a string is refused, since its loops run over
slices and integers: `range strings.Split(s, "")`, whose elements are its
characters, or range over the string in a function the template calls.

Indexing and slicing a string stay refused. Go cuts bytes: `s[1:]` of
`"é"` is a string of one byte that is no UTF-8, which the browser cannot
hold, and templ writes those bytes to the page as they are, where the
browser reads them as U+FFFD. No JavaScript string gives the same result,
so the message says what to write instead:

```
slicing a string is not supported in a reactive expression: Go cuts bytes, and a cut inside a character makes a text the browser cannot hold; take it apart with strings.Split or strings.Index and strings.ReplaceAll, or range over its runes
indexing a string is not supported in a reactive expression: Go reads a byte, which may be part of a character; range over its runes, or use strings.HasPrefix or strings.Index
```

A slice of whole characters is built by ranging: `out += string(r)` for
each rune wanted.

To take a string apart, use the mapped calls of "Strings and parsing" in
`docs/functions.md`:
`strings.Split`, `strings.Index` (an offset in bytes), `strings.TrimSpace`.
To change its case, `strings.ToUpper`, `strings.ToLower` or
`format.UpperFirst` (`docs/format.md`).

## Structs and slices

A struct is a value type when all its fields are exported, none is embedded or
tagged, and each field is a value type. So is a slice of a value type. They
nest up to 8 levels. A struct is copied when assigned, passed, returned,
captured or read from a signal, as in Go. A field of a struct variable
declared in the expression can be assigned (`p.Home.City = name`, `p.Age++`).
`==` compares structs without a slice field, field by field: a
not-a-number field makes them unequal.

A struct literal of the module's types takes keys or positions, also nested
and with the element type left out in a slice literal
(`[]Option{{Title: "a"}, {}}`); a field left out is its zero value: `false`,
`0`, `""`, an empty slice, a struct of zero fields. Its elements are
evaluated in source order, as in Go. It stands anywhere a value does: an
argument of a component or a function, a declaration, a returned value.

A struct that is no value type names the field that keeps it from one, and
so does a slice of it, at a capture, `len`, `range`, a literal or a
parameter:

```
len of []catalog.Post with the field Post.ID of type uuid.UUID is not supported in a reactive expression; the browser holds bools, integers, floats, strings, optional ones (*bool, *int, *float64, *string) and structs and slices of these: give the template a view type of the fields it reads, a time as an int of milliseconds or a ready string, an id as a string
composite literal of type components.PopoverOptions with the field PopoverOptions.Actions of type templ.Component is not supported in a reactive expression; ...
```

### The slice model

In the browser a slice is an array that is never changed: every operation
that makes a slice makes a new array, and sharing one between two variables
stands in for Go's copy. Go's slices share their array instead, and what a
program sees through two slices of one array depends on their capacity,
which the browser does not have. So the translator accepts only the forms
whose result cannot depend on capacity:

- `s[i]` reads; an assignment to `s[i]` is refused (build the new slice
  with `With(s, i, v)`). An index out of range panics with Go's message,
  `runtime error: index out of range [5] with length 3` (`[-1]` for a
  negative index).
- `append(s, v)`, `append(s, a, b)` and `append(s, t...)` in the
  statement `s = append(s, ...)` or in `return append(s, ...)`, where `s` is
  a local variable that only ever holds a slice made where it is declared:
  every assignment to it is a literal, `nil`, `make`, a `var` without a
  value, or such an append of it. Only then does no other slice share its
  array beyond its length: a copy taken before (`held := s`) never sees
  what is appended later, on both sides.
- `append(x, ...)` anywhere when `x` is a literal, `nil` or `make`: a new
  array, `append([]int{}, p...)` to copy `p`.
- `make([]T, n)` and `make([]T, n, c)` as the whole value of a declaration,
  an assignment or a `return`: `n` zero values; a negative `n` panics with
  `runtime error: makeslice: len out of range` and a `c` below `n` with
  `runtime error: makeslice: cap out of range`, as in Go. The capacity is
  otherwise unused. A length the memory cannot hold fails in Go and fails
  otherwise in the browser; no real input gets there.
- `nil` where a slice is expected (`s = nil`, `return nil`, an argument, a
  field of a literal) is an empty slice. A nil slice and an empty one behave
  alike, so comparing with `nil` is refused.
- `rx.Append`, `With(s, i, v)` and `Without(s, i)` return a new slice that
  shares nothing with the old; `With` and `Without` panic on a bad index.

Refused, with what to write:

```
append to s, whose result goes to another variable, is not supported in a reactive expression: Go may share the array of s with the result, depending on its capacity; write s = append(s, ...)
append to p, which holds a slice from elsewhere (a parameter, a call's result, another variable), is not supported in a reactive expression: its array may be shared, depending on its capacity; copy it first, as s := append([]T{}, p...)
append to u.Tags is not supported in a reactive expression: only a local variable can grow; build the slice in one, s = append(s, x), and use s
calling make inside an expression is not supported in a reactive expression; make the slice in its own statement, as s := make([]int, n)
```

Slicing a slice (`s[1:]`), `copy`, `clear`, `cap`, maps and arrays are
refused (`internal/transpile/testdata/rejected/composite.go`).

### Several values in one assignment

`a, b = b, a` and `start, end := 2, 4` in a function body compute every
value first, then assign left to right, as in Go. Each target is a plain
variable or `_`; `a, b := f()` and `v, ok := m[k]` are refused
(`assigning several values from one call`), as every call has one result. A
template's own `{{ }}` takes one assignment per statement.

### `min` and `max`

`min(a, b, ...)` and `max(a, b, ...)` of integers, floats and strings give
Go's result: a float not-a-number makes the result not-a-number,
`min(-0.0, 0.0)` is `-0.0`, strings order by bytes.

## Function values

A parameter of a function type takes a function value: a component's
`link func(page int) string`, or a parameter of a called function. The
argument is a function of the module named by itself (`pageLink`,
`links.Page`), a function literal, or a function parameter passed on. Its
parameters and result are values, and it is pure by the rules of a called
function (`docs/functions.md`): a literal may capture values, never a
signal, a form, a procedure or another handle, and it cannot navigate,
dispatch or act on an element. Calling it (`link(page)`) runs it on both
sides.

A function cannot travel: the wire format has no form for one. A
component's function parameter reaches the browser only where the browser
renders the template (`docs/pageviews.md`), as the translated function the
generator passes along; elsewhere a reactive expression that calls it is
refused (`capturing link of type func(page int) string ...; a function
reaches the browser only where the browser renders the template`), and the
server renders the call.

```templ
@Paginator(page, total, func(p int) string { return "/posts?page=" + strconv.Itoa(p) })
```

In a block or a page's view the generator passes the translated function
to the component's browser form, which calls it as a local; a capture of
the function itself in a block's or a view's captures, or in a reactive
expression a marker binds, stays refused: those cross the wire.

A function of the module given by its name may not reach a function that
takes a function: the browser's stack is much smaller than Go's, and a
function that passed itself on as a value would recurse past the recursion
rule, which sees calls, not values. A literal cannot name itself, so it may. Refused, with their messages:

```
the method o.Label as a value is not supported in a reactive expression; write a function literal that calls it
the function strings.ToUpper as a value is not supported in a reactive expression: only functions of this module translate; write a function literal
the function selfLink as a value, which calls a function taking a function, is not supported in a reactive expression: the browser could recurse through it; give a function literal
a function value of type func(xs ...int) int is not supported in a reactive expression: its parameters and its one result must be values, as func(page int) string
capturing count of type rx.Signal[int] in a function value is not supported in a reactive expression: a function given as a value reads only values; pass what it reads as a parameter
```

The tests are in `internal/transpile/testdata/funcvalues`.

A function stored in a struct field or a slice is no value type, and a
function variable other than a parameter follows "Function variables are
bound once" in `docs/expressions.md`.
