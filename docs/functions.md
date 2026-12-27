# Functions in expressions

A reactive expression, a handler and a called function may call functions: the
ones declared in the same package, the exported ones of the other packages of
the same module, the methods of their types (see "Methods"), the mapped calls
of packages `strings` and `strconv`, and `ParseInt` and `ParseDecimal`. `docs/expressions.md` has the
rest of the vocabulary and the rules every expression follows.

## Package functions

A reactive expression, a handler and a called function may call a function
declared at package level in the same package, in a `.go` file or in a
template, by its name. The function's body is translated with the expression,
so the server and the browser run the same code:

```go
// money.go
func lineTotal(cents, milli int) int { return (cents*milli + 500) / 1000 }
```

```templ
<p>{ lineTotal(price.Get(), qty.Get()) }</p>
```

Shape of the JavaScript (`internal/transpile/funcs_test.go`):

```js
(price, qty) => { const lineTotal = (cents, milli) => { return $.div($.add($.mul(cents, milli), 500n), 1000n); }; return lineTotal(price.get(), qty.get()); }
```

Each expression defines every function it reaches, directly or through other
functions, once, callers before callees, and then returns its value. Each
expression carries its own copy: two expressions that call `lineTotal` hold it
twice. An expression inside a component is copied with the component's browser
form, once into each `.templ` file whose view or blocks render the component
(into that file's table when a block calls it, else as a constant of the
view): call sites within one file cost nothing more, the number of files is
what counts. An expression that calls no package function is
translated as before. The function's parameters and locals are no captures.

A called function:

- has no type parameters and exactly one result, unnamed (a method: see
  "Methods"; a variadic parameter: see "Variadic functions");
- takes and returns value types only: `bool`, `int` and the other integer
  types but `uintptr` (`docs/values.md`), `float64`, `string`, structs,
  slices, and named types of these, such as `type Cents int`; a parameter
  may also be a function of such values, given a function value
  (`docs/values.md`, "Function values");
- reads only its parameters, its locals and constants, none that depends on
  the build target, as `runtime.GOOS` does (`docs/expressions.md`, "Constants
  are folded with Go's rules"; pass it as an argument from a variable): a
  variable of any package is rejected, so no signal, procedure, shard, form
  or element reference reaches the body, and it cannot navigate (`ui.Go`,
  `ui.Replace`, `ui.Back`), `Dispatch` or act on an element (`ElementByID`). Same arguments, same result: the
  call is reactive only through its arguments, read at the call;
- does not call itself, directly or through other functions;
- is declared in a file without build constraints: no `//go:build` or
  `// +build` line and no `GOOS` or `GOARCH` suffix in its name
  (`money_linux.go`), since the server may be built with another file than
  the one translated.

Otherwise its body accepts what a function literal's body accepts
(`docs/expressions.md`), `switch` included. A function of another module or of
the standard library other than the mapped calls below (see "Functions of other
packages"), and a function used as a value other than as an argument of a
function parameter (`f := lineTotal`) are rejected.

A rejection inside a called function is reported at the call in the
template. The message names the function (or the method, `in method
Order.Total:`) and the construct, and ends with the
construct's own place: its file, line and column, or its template's when the
function is declared in a template. Every expression that reaches the function
reports it:

```
page.templ:12:8: in function readRate: using package variable rate is not supported in a reactive expression (at money.go:7:30)
```

The rejections, with their tests in
`internal/transpile/testdata/rejected/funcs.go`:

```
calling generic function pick
parameter ps of pointers of type []**int
in function grown: append to xs, which holds a slice from elsewhere
calling split, which does not return exactly one result
calling named, which has a named result
parameter s of show of type rx.Signal[int]
in function pointer: taking the address of a value
calling rate, declared in money_linux.go, a file with build constraints,
using function lineTotal except to call it
in function readRate: using package variable rate
in function leave: navigating
in function announce: dispatching
in function odd: recursive call of even through odd
```

Order of evaluation: a call of a package function counts as a call that can
panic when its body, a literal in it or a function it calls holds a slice
index, an integer division or remainder by a value that is not a constant,
`With` or `Without`. Go runs it ahead of the rest of its expression, inlined
or not (`TestGoOrderOfPanics`):

```go
10/d + perUnit(a, n)   // rejected: perUnit divides by n
10/d + lineTotal(a, b) // accepted: lineTotal divides by a constant only
perUnit(a, n) + s[j]   // accepted: the call comes first on both sides
```

Floating-point products: the generator wraps the products of the expression
it rewrites, but not those in a function's file. In a called function a
product of two `float64` values that is not a constant must therefore be the
whole argument of a conversion, `float64(a*b)` or to a named float type, and
`x *= y` on floats is rejected:

```go
func fused(a, b, c float64) float64 { return float64(a*b) + c } // accepted
func raw(a, b, c float64) float64 { return a*b + c }            // rejected: write float64(a * b)
```

## Variadic functions

A called function or method may end with a variadic parameter of a value
type, `func joined(prefix string, parts ...string) string`. As in Go, the body
sees the values as one slice of that type: `len(parts)`, `parts[i]`, `range
parts`, and passing them on as `joined(prefix, parts...)`. A call gives none,
one or many values, `joined("x")`, `joined("x", a, b)`, or a slice with `...`,
`joined("x", names...)`, which the body receives as it is. No values give a
nil slice, which behaves as an empty one (`docs/values.md`). The body may not
append to the parameter, whose array may be the caller's (`append to parts,
which holds a slice from elsewhere`); a parameter of a type that does not
travel is rejected as any parameter is (`parameter ps of pointers of type
[]**int`). A variadic function literal, a variadic function value and a
variadic shared function variable stay rejected. Programs:
`internal/transpile/testdata/run/variadics.go`.

## Methods

A method with a value receiver is called as a function whose first parameter
is the receiver: `order.Total()` and the method expression
`Order.Total(order)` are `Order$Total(order)` in the JavaScript. It is
declared on a named type of the module whose underlying type is a value type:
a struct, `int`, `float64`, `string`, `bool`, a slice of those, or a named type
of these. Its body follows every rule of a called function, the receiver
counting as a parameter, and a rejection in it names the method:

```go
// money.go
type Money struct{ Cents int }

func (m Money) Label() string { return "$" + strconv.Itoa(m.Cents/100) + "," + pad(m.Cents%100) }

type Cents int

func (c Cents) Double() Cents { return c * 2 }
```

```templ
<p>{ price.Get().Label() }</p>
<p>{ rx.Format(int(Cents(qty.Get()).Double().Double())) }</p>
```

The receiver may be any expression of the type: a variable, a field
(`order.Customer.Name()`, the field captured on its own as a field path), an
element (`rows[i].Label()`), the result of another call (`a.B().C()`). A method
may call other methods and functions, inside translated functions too; methods
and functions that call each other back are rejected as recursion. Two types
with a method of the same name, and a method and a function of the same name,
are separate functions: `Money$Label`, `Phase$Label`, `Total`. A method of a
type of another package of the module follows "Functions of other packages":
its body is public, and it is named after its package, `masks$Mask$Apply`.

The receiver is a copy, as in Go. A method that assigns to its receiver's
field changes its own copy only; the caller's value stays:

```go
func (m Money) Doubled() int {
	m.Cents *= 2 // m is the method's copy
	return m.Cents
}
```

A method promoted from an embedded field, `card.Label()` for
`type Card struct{ Money }`, is called on that field: `Money$Label(card_Money)`,
with `card.Money` captured as a field path. A struct with an embedded field is
no value type, so `card` itself never reaches the browser; it must be a variable
of the template or a field path of one. The embedded field travels, so its type
must be one that does (`docs/values.md`): one with an `int64` field is refused,
naming the field; make it an `int`.

Rejected, with their tests in `internal/transpile/testdata/rejected/methods.go`:

```
the method Bill.Add has a pointer receiver: a template calls methods with value receivers only; declare it on Bill, or write a function
calling billp.Total through a pointer is not supported in a reactive expression; pass the value
calling stringer.String through an interface, whose method is chosen at run time, is not supported in a reactive expression; call it on a value of its concrete type
calling card.Total, promoted through the embedded pointer *Bill, is not supported in a reactive expression
calling card.Get, promoted from the unexported embedded field inner, is not supported in a reactive expression
capturing stockCard.Stock of type app.Stock with the field Stock.Units of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)
calling method Box.Get of the generic type Box is not supported in a reactive expression
receiver of Hidden.Len of type app.Hidden with the unexported field secret of app.Hidden is not supported in a reactive expression
in method Bill.Rated: using package variable rate is not supported in a reactive expression
in method Num.Odd: recursive call of Num.Even through Num.Odd is not supported in a reactive expression
using method Bill.Total except to call it is not supported in a reactive expression
```

A pointer receiver may change the caller's value, which in the browser is a
copy, so the page would differ from the server's. Pointers are no values the
browser holds: a call through one, `p.Total()` with `p *Bill` or a method
promoted through an embedded pointer, is rejected as reading a field through
one is. A call through an interface (`fmt.Stringer`, an interface of the
application) runs the method of the value's dynamic type, which the
translation cannot know. Methods of the standard library and of other modules
are rejected as their functions are (`calling d.String is not supported`).
Templ does not call `String()` for `{ v }`; write `{ v.String() }`, which
translates when `String` is such a method.

## Functions of other packages

A reactive expression, a handler and a called function may also call an
exported function declared at package level in another package of the same
module: the module whose `go.mod` holds the page's package. Helpers that many
pages need, such as input masks, live in one package instead of a copy in
each page package (`examples/shared_funcs`):

```go
// internal/masks/masks.go
package masks

func CPF(s string) string { ... digits(s) ... }

func digits(s string) string { ... }
```

```templ
<input { Bind(cpf)... } { on.Input(func(e Event) { cpf.Set(masks.CPF(e.Value())) })... }/>
```

Such a function follows every rule of a function of the page's own package:
its signature, a body that reads only its parameters, its locals and
constants, no recursion, no build constraints. It may call any function of its
own package, exported or not, and the exported functions of the other packages
of the module. The generator reads its body from the package's source, checked
again with its bodies, only for a package a translated call reaches.

The typed links of a route tree (`docs/typedlinks.md`) are such
functions: `links.PostsPost(p.ID)`, `links.TagsTag(name)` and
`links.Files(parts...)` translate, panics included
(`internal/transpile/testdata/run/links.go`), and so does an optional string,
`links.Docs(lang)` with a `*string` the page was given or `links.Docs(nil)`;
taking an address, `links.Docs(&code)`, does not. A link whose parameter has a
type of the application, `links.ColorsColor(colors.Hex("e8590c"))`, is rejected
(`calling links.ColorsColor, whose parameter hex has a type of the
application`): it writes the value with `MarshalText` and checks it with
`UnmarshalText`, which run on the server only. An optional `*int` is no value
of the browser (`parameter page of links.PostsPost of type *int`).

Only code that runs in the browser anyway may call them: a handler, an
explicit reactive construct (`Derived`, `Effect`, a marker such as `Attr`),
and a plain expression that reads state. Where that applies is the server's
plain render, of markup outside any block and any page's view (a layout, a
page marked `//templstack:server`): there a plain expression that reads no
state is rendered by the server, as before, and its call is never translated.
Inside a block (`docs/structure.md`) or a page's view (`docs/pageviews.md`)
every `{ expr }` is translated, whatever it reads: its call follows the rules
above or is reported, and a function with a `switch` translates there as any
other (above). In a shard, so is an expression that reads only signal arguments: `<b>{
money.Format(total.Get()) }</b>` in `templ Cart(total Signal[int])` stays
server-rendered and follows `total` by the shard's render
(`internal/templgen/testdata/golden/crossshard`).

A package belongs to the module when its import path is under the module's
path and the nearest `go.mod` above its directory is the page's: a nested
module below the application, with its own `go.mod`, is another module, built
at the version the application requires, and a vendored copy of another
module is another module.

Everything the call reaches is public. The body of the function, of every
function it reaches, unexported ones and those of third packages of the
module included, and every constant they read, of any package, become part
of the page's JavaScript, which anyone can read. Never call from reactive code
a function that holds a secret or a rule that must stay on the server; call a
procedure (`docs/server.md`) instead.

Testing: a Go test of the helper covers Go only. The framework checks its own
translation rules on both sides (`internal/coherence`), not your helper's
result in the browser: keep helpers to what the rules of this file cover, and
test a page that uses them in a browser when the result matters, as
`examples/shared_funcs` does.

The output names it after its package: `masks$CPF` (`$` cannot occur in a Go
name). As for a function of the page's package, each expression defines every
function it reaches once, and carries its own copy:

```js
(raw) => { const masks$CPF = (s) => { ... masks$digits(s) ... }; const masks$digits = (s$1) => { ... }; return masks$CPF(raw.get()); }
```

Messages name the function with its package's name, and a rejection in its
body ends with the place of the construct relative to the module's root:

```
page.templ:12:8: in function masks.CPF: using package variable table is not supported in a reactive expression (at internal/masks/masks.go:7:30)
calling generic function masks.Pick is not supported in a reactive expression
using function masks.CPF except to call it is not supported in a reactive expression
calling masks.CPF, whose package does not type-check: /app/internal/masks/masks.go:9:9: undefined: x
```

The last one gives the first error of the package's check, with the file's
full path; `go build` gives the same error.

A function declared in a template of another package is allowed too; its
place then points into that package's generated Go file, such as
`internal/masks/masks_templ.go:14:3`, since the generator reads the generated
Go of other packages, not their templates.

What stays out, with the message of a function no rule allows, `calling
uuid.NewString is not supported in a reactive expression`:

- a package of another module, also one of the same workspace: its source and
  version are those its own module chose, not the application's, and may
  change without the application's source changing;
- the standard library beyond the mapped calls below: their Go source is the
  toolchain's, and the mapped helpers give Go's result where JavaScript
  differs; the case, escape and URL calls of `docs/format.md` are mapped too;
- the framework's own packages (`rx`, `ui`, `on` and the others of
  `github.com/yspoof/templstack`) beyond their mapped calls: their functions
  run on the server only, or have a browser form of their own.

## Strings and parsing

These standard calls are translated to helpers of `browser/expr.js` that give
Go's result. They are recognized by the function they name, so `strings`
imported under another name works too:

| Call | Result on both sides |
| --- | --- |
| `strings.HasPrefix(s, p)`, `HasSuffix`, `Contains` | `bool` |
| `strings.ContainsAny(s, chars)` | `bool`: whether `s` holds a code point of `chars`, `false` for an empty `chars` |
| `strings.Index(s, sub)` | the offset of the first match in UTF-8 bytes, `0` for an empty `sub`, `-1` for none: `6` for `","` in `"é😀,5"` |
| `strings.ReplaceAll(s, old, new)` | `new` inserted as it is, `$&` too; an empty `old` matches at the start and after each code point: `"-a-😀-"` for `"a😀"` and `"-"` |
| `strings.Split(s, sep)` | `[""]` for an empty `s`; an empty `sep` cuts between code points, `[]` for an empty `s` |
| `strings.TrimSpace(s)` | without Go's white space at both ends: tab, line feed, vertical tab, form feed, carriage return, space, U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F, U+3000; U+FEFF stays |
| `strings.TrimPrefix(s, p)` | `s` without `p` once, when it starts with it |
| `strings.Join(parts, sep)` | `""` for no parts |
| `strconv.Itoa(n)` | decimal, `-9223372036854775808` for the smallest `int` |
| `strconv.FormatBool(b)` | `"true"` or `"false"`: the value of an ARIA state (`docs/templates.md`) |

They neither panic nor change state. A string whose result would not fit in
memory (`ReplaceAll` of a huge text) panics in Go and fails otherwise in the
browser; no real input gets there.

`ParseInt(s)` (`rx.ParseInt`) reads a decimal `int`: ASCII digits after an
optional `+` or `-`, within the 64-bit range. It returns a `ParsedInt`
(`rx.ParsedInt`): `Value` and `OK` true, or `Value` 0 and `OK` false for
anything else, including `""`, `"-"`, spaces, `1_000`, `0x10` and other digits
than ASCII. Go's functions with two results, such as `strconv.Atoi`, are
rejected. `ParseInt`, `ParseDecimal` and `ParsedInt` come into every package
that imports `rx` with a dot; a package with its own `ParseInt` or
`ParseDecimal` no longer compiles.

`ParseDecimal(s, places)` (`rx.ParseDecimal`) reads a decimal text as an
`int` times 10^`places`: `ParseDecimal("12.5", 2)` is `1250`, the cents of
12.50. It returns the same `ParsedInt`; `Value` 0 and `OK` false for:

- a text that is not a number of the grammar the form decoding accepts for a
  `float64` field, after the same trim of space, tab, line feed, form feed and
  carriage return at both ends: an optional `-`, digits with an optional
  fraction (`12.5`) or a fraction alone (`.5`), an optional exponent (`1e3`,
  `1E3`, `1e+3`, `125e-2`). So no `+` (unlike `ParseInt`), no `5.`, no `Inf`
  or `NaN`, no `0x10`, no `1_000`, no other digits, no other space, and not
  `""`, the text of an empty input, which counts 0 as the form decoding leaves
  the field;
- a number with a part finer than `places`, by value, not by the digits
  written: `1.500` is `150` and `1050e-3` is `105` with 2 places, `1.005` and
  `1e-3` are not `OK`;
- a result outside the signed 64-bit range of `int` (`"92233720368547758.07"`
  is the largest with 2 places), a text over 64 bytes, and `places` outside 0
  to 18. A zero number is `0` whatever its exponent (`0e999999`).

Digits are read as digits on both sides, with no float arithmetic, and it never
panics. A text it accepts the form decoding accepts for a `float64` field, with
the same number; a text the decoding refuses it refuses
(`browser/testdata/decimals.json` is the table both sides are tested with).
Writing cents back as text is integer arithmetic in a package function
(`money` in `examples/form_rows`).

A text of another grammar is application code built from these calls, in a
package function that the server and the browser share. This one reads a
localized text, `1.234,56`, as the cents `123456`, and rounds
(`internal/coherence/cases/parse.go`):

```go
// parseCents reads "1.234,56", "1234,5" or "-0,50" as cents. Groups of
// thousands have three digits; decimals past the second round half away
// from zero. OK is false for anything else.
func parseCents(s string) rx.ParsedInt {
	parts := strings.Split(strings.TrimSpace(s), ",")
	if len(parts) > 2 || len(parts) == 2 && len(parts[1]) == 0 {
		return rx.ParsedInt{}
	}
	groups := strings.Split(parts[0], ".")
	for i, g := range groups {
		digits := len(g)
		if i == 0 && (strings.HasPrefix(g, "-") || strings.HasPrefix(g, "+")) {
			digits--
		}
		if digits == 0 || i > 0 && digits != 3 || i == 0 && len(groups) > 1 && digits > 3 {
			return rx.ParsedInt{}
		}
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	digits := strings.Join(groups, "") + frac
	if len(digits) > 16 { // keeps value * 100 inside int
		return rx.ParsedInt{}
	}
	n := rx.ParseInt(digits)
	if !n.OK {
		return rx.ParsedInt{}
	}
	if len(frac) <= 2 {
		return rx.ParsedInt{Value: n.Value * pow10(2-len(frac)), OK: true}
	}
	p := pow10(len(frac) - 2)
	q := n.Value / p
	r := n.Value % p
	if 2*r >= p {
		q++
	} else if -2*r >= p {
		q--
	}
	return rx.ParsedInt{Value: q, OK: true}
}

func pow10(n int) int {
	p := 1
	for i := 0; i < n; i++ {
		p *= 10
	}
	return p
}
```

The sign stays in the first group, so it covers the decimals too: `-0,50`
reads `-050`, which is `-50` cents. `1,-5` fails `ParseInt`, and `1.5` fails
the group rule instead of turning into `15`. `examples/money` builds a whole
order line this way.
