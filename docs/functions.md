# Functions in expressions

A reactive expression, a handler and a called function may call functions: the
ones declared in the same package, the exported ones of the other packages of
the same module, the mapped calls of packages `strings` and `strconv`, and
`ParseInt` and `ParseDecimal`. `docs/expressions.md` has the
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
twice in the page's script. An expression that calls no package function is
translated as before. The function's parameters and locals are no captures.

A called function:

- has no receiver, no type parameters, no variadic parameter, and exactly one
  result, unnamed;
- takes and returns value types only: `bool`, `int`, `float64`, `string`,
  structs, slices, and named types of these, such as `type Cents int`;
- reads only its parameters, its locals and the package's constants: a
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
(`docs/expressions.md`), `switch` included. A method (`order.Total()`,
`Order.Total(order)`), a function of another module or of the standard library
other than the mapped calls below (see "Functions of other packages"), and a
function used as a value (`f := lineTotal`) are rejected.

A rejection inside a called function is reported at the call in the
template. The message names the function and the construct, and ends with the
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
calling variadic function sum
calling split, which does not return exactly one result
calling named, which has a named result
parameter s of show of type rx.Signal[int]
result of pointer of type *int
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

Only code that runs in the browser anyway may call them: a handler, an
explicit reactive construct (`Derived`, `Effect`, a marker such as `Attr`),
and a plain expression that reads state. A plain expression that reads no
state is rendered by the server, as before, and its call is never translated.
In a shard, so is an expression that reads only signal arguments: `<b>{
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
  differs;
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
| `strings.Index(s, sub)` | the offset of the first match in UTF-8 bytes, `0` for an empty `sub`, `-1` for none: `6` for `","` in `"é😀,5"` |
| `strings.ReplaceAll(s, old, new)` | `new` inserted as it is, `$&` too; an empty `old` matches at the start and after each code point: `"-a-😀-"` for `"a😀"` and `"-"` |
| `strings.Split(s, sep)` | `[""]` for an empty `s`; an empty `sep` cuts between code points, `[]` for an empty `s` |
| `strings.TrimSpace(s)` | without Go's white space at both ends: tab, line feed, vertical tab, form feed, carriage return, space, U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F, U+3000; U+FEFF stays |
| `strings.Join(parts, sep)` | `""` for no parts |
| `strconv.Itoa(n)` | decimal, `-9223372036854775808` for the smallest `int` |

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
