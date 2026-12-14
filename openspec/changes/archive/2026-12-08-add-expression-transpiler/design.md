# Design

## Context

Empty repository apart from `scripts/capped.sh`, `docs/context.md` and
OpenSpec. See `proposal.md` for motivation and `docs/context.md` for the
Topcoat research this design draws on.

Constraints: Go 1.27, standard library only, plain JavaScript modules with no
build step, every run through a capped script, no test files outside the
project.

Facts measured on this machine before writing this design:

- `go/types` with `importer.ForCompiler(fset, "source", nil)` type-checks a
  snippet that imports a package of the same module, including the generic
  `Signal[T]` and `If[T]`. It records the folded value of every constant
  expression (`1 << 40`, `7 / 2`) and the final type of untyped constants.
- `BigInt.asIntN(64, x)` reproduces Go's wrap-around, including
  `MinInt64 / -1`. BigInt `/` and `%` truncate toward zero like Go. BigInt
  division by zero throws `RangeError`.
- `Number(9007199254740993n)` rounds to even, like Go's `float64(int)`.
- JavaScript `<` on strings disagrees with Go: `"" < "😀"` is true in
  Go and false in JavaScript.
- `int(f)` for a not-a-number or out-of-range `float64` returns `MinInt64` on
  amd64. The Go specification leaves this to the implementation.
- `a*b + c` on `float64` gives the same result as JavaScript on amd64 with
  `GOAMD64=v1`. A fused multiply-add gives a different result for
  `0.1*10 - 1`.
- `node --input-type=module -` runs a module from standard input and can
  import a `file://` URL.

## Goals / Non-Goals

**Goals:**

- A translator small enough to read in one sitting, driven only by the syntax
  tree and `go/types` information.
- A test harness in which the Go compiler and the translator read the same
  source text, so a test case cannot say one thing to Go and another to the
  translator.
- Translated code that a later change can place in a static JavaScript module,
  so pages need no `eval`.

**Non-Goals:**

- Readable or minimal JavaScript output. Correct first.
- Speed of the translator or of BigInt arithmetic.
- 32-bit servers.
- Any part of rendering, the reactive runtime, or the wire format.

## Decisions

### 1. Layout

```
go.mod                        module github.com/yspoof/templstack, go 1.27
ui/                           user-facing: Signal[T], NewSignal, If
internal/gosrc/               parse and type-check one package directory
internal/transpile/           the translator
internal/coherence/           harness (tests only)
internal/coherence/cases/     test cases, ordinary compiled Go
browser/expr.js               helpers the translated code calls
scripts/test.sh               build, vet, format check, tests, all capped
```

The translator is `internal`: the generator (a later change) is its only
user, and nothing here is ready to be public API. `ui` is public because user
code names `ui.Signal` and `ui.If`.

`internal/gosrc` exists because both test suites and the later generator need
"give me the files and type information of this directory". It wraps
`go/parser` and `go/types` with the source importer.

Alternative: put `Signal` and `If` in the root package (`templstack.If`). Rejected
for now: the placeholder name makes every expression longer, and `ui.If` is
the spelling the user accepted.

### 2. Translator input and output

```go
// Expr translates one type-checked expression.
func Expr(info *types.Info, e ast.Expr) (JS, error)

type JS struct {
    Source   string       // "(count, step) => $.add(count.get(), step)"
    Captures []*types.Var // in parameter order
}
```

The output is one arrow function whose parameters are the captures. A
function literal is not special: `func() { count.Set(0) }` becomes
`(count) => () => { count.set(0n); }`.

A capture is an identifier that resolves to a `*types.Var` whose declaration
lies outside the source range of the expression. Order is first use.

Why a function of the captures, and not Topcoat's inlined
`cx.hydrate(<json>)`: Topcoat ships each expression's JavaScript inside the
HTML and compiles it with `new Function`. Because this framework generates
code ahead of time, a later change can emit every expression once into a
static module and let the HTML carry only an expression number and the
capture values. That is smaller, cacheable and needs no `unsafe-eval` in a
Content-Security-Policy. A function of the captures supports both designs, so
this change does not have to decide.

### 3. Type-directed emission

The translator never infers types. For each node it asks `info.Types`:

- If the node has a constant value, emit that value as a literal of the
  node's type (default type for an untyped constant) and do not descend.
  This is how `7 / 2` becomes `3n` and `x + 1` with a `float64` `x` gets `1`
  rather than `1n`. A constant whose type is outside the vocabulary is
  rejected.
- Otherwise switch on the node kind and on the underlying type of the
  operands.

Value mapping:

| Go | JavaScript |
| --- | --- |
| `bool` | boolean |
| `float64` | number |
| `string` | string |
| `int` | `BigInt`, always inside the signed 64-bit range |
| `ui.Signal[T]` | object with `get()` and `set(v)` |
| `func` | arrow function |

Operator mapping:

| Go | JavaScript |
| --- | --- |
| `int` `+ - * / %`, unary `-` | `$.add $.sub $.mul $.div $.rem $.neg` |
| `float64` `+ - * /`, unary `-` | the same operator |
| `string` `+` | `+` |
| `==` `!=` (all types) | `===` `!==` |
| `<` `<=` `>` `>=` on `int`, `float64` | the same operator |
| `<` `<=` `>` `>=` on `string` | `$.cmp(a, b) < 0` and so on |
| `&&` `\|\|` `!` | the same operator |
| `len(s)` | `$.len(s)` |
| `float64(i)` | `$.float(i)` |
| `ui.If(c, a, b)` | `$.cond(c, a, b)` |
| `s.Get()`, `s.Set(v)` | `s.get()`, `s.set(v)` |

Conversion goes through a helper rather than the global `Number`, so the
output names nothing but its own variables and `$`, and a Go variable called
`Number` cannot break it.

Every binary operator expression is emitted inside parentheses, so the
translator needs no precedence table. Negative literals are parenthesized.

Integers as BigInt with helper calls, rather than JavaScript numbers: the user
chose exact results. Topcoat wraps every value in a class; here only `int`
needs help, and a helper call per operation keeps all 64-bit rules in one
file. Helper calls rather than inline `BigInt.asIntN(64, a + b)`: shorter
output, and division by zero can throw the framework's own `Panic` with Go's
message instead of a bare `RangeError`, so the harness can tell a Go-equivalent
panic from a translator bug.

`ui.If` is a function call with eager arguments on both sides, not a `?:`,
because Go evaluates both arguments. The user accepted this when choosing the
helper over a superset `if` expression.

### 4. Names

Every Go object gets its own JavaScript identifier: the Go name, plus `$` and
a counter when the name was already used by another object in the same
expression or is reserved in JavaScript (`class` becomes `class$`, a second
`x` becomes `x$1`). `$` cannot appear in a Go identifier, so generated names
never collide with user names, and the helper module is bound to the bare
name `$`. Unique names remove the one scoping difference that matters: in Go
`x := x + 1` reads the outer `x`; in JavaScript `let x = x + 1` is an error.

ASCII names pass through unchanged otherwise. A non-ASCII rune is replaced by
`$` and its hexadecimal code point, because Go accepts a few letters that
JavaScript does not allow in an identifier (U+2E2F, for one).

### 5. Statements

All locals are declared with `let`. `if init; cond { }` becomes a block
holding the initializer and the `if`. The three-clause `for` maps to
JavaScript's `for (let ...; ...; ...)`. `var x T` emits the zero value (`false`,
`0n`, `0`, `""`); a `var` of function type without a value is rejected, and so
is any later assignment to a function variable. Together they make nil
function calls and recursion impossible: a literal cannot name the variable
it is being assigned to. A nested literal may not take or return a function
either. Without that rule, wrappers that apply a function twice double the
call depth with every line, and the browser's stack is far smaller than
Go's. With it, the depth of calls cannot exceed the number of literals in the
source.

Whether a loop variable is shared or copied per iteration (Go changed this in
1.22) cannot be observed inside the vocabulary: with function variables bound
once and no collections, a function literal made in one iteration cannot be
kept for a later one, and leaving the loop with `return` skips the post
statement. No version check is therefore needed. This has to be revisited
when function values can be stored, for example in a slice.

### 5a. Evaluation order

Go fixes the order of function calls in an expression (left to right) but not
the order of a variable read against a call that changes the variable. The
Go compiler evaluates calls first; JavaScript goes strictly left to right.
The translator therefore rejects the one pattern where this shows: a read of
a variable that some nested literal assigns, next to a call of a function
value, in the same expression. A read inside the call's own callee or
arguments is safe, because both languages evaluate those before the call.
Signal reads are method calls and therefore ordered. An integer division or
remainder is treated like such a read, because its panic is not ordered
against calls either: in `10/d + bump()` Go runs `bump` before it panics.

Alternative: hoist calls into temporaries, as the Go compiler does. Rejected:
it copies one compiler's choice for behavior the language leaves open, and
makes the output harder to read.

### 6. Errors

```go
type Error struct {
    Pos token.Pos
    Msg string
}
```

The translator walks the whole expression, collects every rejection and
returns them joined with `errors.Join`. The caller owns the `token.FileSet`
and formats positions. On any error the `JS` value is empty.

Rejection is by allow-list: a `switch` over node kinds whose default branch
reports "X is not supported in a reactive expression". A construct added to
Go later is rejected without anyone remembering to forbid it.

### 7. Go side of `ui`

```go
type Signal[T any] struct{ state *T }   // small handle, copied freely
func NewSignal[T any](initial T) Signal[T]
func (s Signal[T]) Get() T
func (s Signal[T]) Set(v T)
func If[T any](cond bool, then, otherwise T) T
```

`Set` works on the server. Topcoat panics there, but handlers are simply never
called during a render, and the harness needs a working `Set` to compare final
signal values. `NewSignal` will change shape when rendering needs a request
and an identity; that is stated in the doc comment.

`ui` carries `const _ uint = 1 << 63`, with a comment, so a 32-bit build fails
at compile time instead of disagreeing with the browser at run time.

### 8. Coherence harness

A case is a function literal in a map in `internal/coherence/cases`:

```go
var Int = map[string]any{
    "intAdd": func(a, b int) int { return a + b },
    "intDiv": func(a, b int) int { return a / b },
}
```

The test:

1. Loads the package source with `gosrc` and finds each `"key": func...`
   entry. It fails if the keys found in source and the keys in the compiled
   maps differ.
2. Translates each function literal.
3. Builds inputs: the cross product of fixed boundary values for each
   parameter type. A `ui.Signal[T]` parameter is a signal starting at each
   boundary value of `T`.
4. Go side: calls the compiled function through `reflect`, recovering panics.
5. JavaScript side: sends one module to `node` on standard input. It imports
   `browser/expr.js` by `file://` URL, runs every case over the same inputs
   and prints one JSON line per case. No file is written.
6. Decodes both sides into the same Go structure and compares.

Outcome per call: the result or the panic message, plus the final value of
every signal parameter. Values travel as tagged pairs: `["int","-3"]`,
`["float","8000000000000000"]` (bit pattern, every not-a-number value written
as `nan`), `["string","…"]`, `["bool",true]`. A JavaScript exception that is
not a `Panic` always fails the test.

Boundary values:

- `int`: `MinInt64`, `MinInt64+1`, `-2^53-1`, `-2`, `-1`, `0`, `1`, `2`, `3`,
  `2^53`, `2^53+1`, `MaxInt64-1`, `MaxInt64`.
- `float64`: not-a-number, both infinities, both zeros, `±1`, `0.1`, `0.5`,
  `1.5`, `-1.5`, `2^53`, `1e21`, the smallest subnormal, the largest finite.
- `string`: empty, `"a"`, `"b"`, `"ab"`, `"é"`, `""`, `"😀"`,
  `"a\x00"`, `"héllo😀"`.
- `bool`: both.

Why cases are compiled Go and not strings: with strings, the test would have
to compile Go at test time or keep a second, hand-written copy of every case.
Here the compiler and the translator read the same bytes.

Alternative: random inputs. Rejected for now; Topcoat also uses fixed
boundaries, and failures stay reproducible. Go's native fuzzing can be added
later without changing the harness.

Rejections are tested the same way without running anything:
`internal/transpile/testdata/rejected/*.go` holds function literals with a
`// want "text"` comment on the entry's line; the test type-checks the
directory, translates each literal and expects an error containing the text
at that line.

### 9. Scripts

`scripts/test.sh` is the only entry point:

1. `gofmt -l` must print nothing; `node --check browser/expr.js`.
2. Under the build cap (`CAP_MEM=4G`, `nice -n 3`, `-p 4`): `go vet ./...`
   and `go test -run '^$' ./...`, which compiles every test binary.
3. Under the test cap (1G): `go test ./...`, reusing the build cache.

The coherence test fails with a clear message when `node` is missing. It does
not skip, because a skipped coherence test proves nothing.

## Risks / Trade-offs

- [Fused multiply-add] Go may fuse `a*b + c` on arm64, riscv64, ppc64, s390x
  and on amd64 with `GOAMD64=v3`; JavaScript never does, so results can differ
  in the last bit. → Out of this change's reach, because the server side of an
  expression is the user's Go as written. The generator change must wrap each
  floating-point product in `float64(...)`, which the Go specification defines
  as preventing fusion. Recorded in `docs/context.md`. The harness runs on
  amd64 `v1`, where no fusion happens.
- [Both branches of `ui.If` run] `ui.If(n != 0, total/n, 0)` panics when `n`
  is zero. → Documented in the function's doc comment and in
  `docs/expressions.md`; the superset `if` expression is the planned answer.
- [Strings that are not valid Unicode] A Go string may hold invalid UTF-8 and
  a JavaScript string a lone surrogate; neither can cross unchanged. → With no
  indexing or slicing, expressions cannot create such strings from valid
  ones. Handling at the server/browser boundary belongs to the wire-format
  change.
- [`node` required for tests] → Stated in the README; the test fails loudly
  without it.
- [Source importer speed] Type-checking dependencies from source may be slow
  for large applications. → Irrelevant at this size; revisit in the generator
  change.
- [Order of evaluation] The rejection in decision 5a is conservative: it also
  refuses expressions where the call does not in fact change the variable. →
  The fix for the user is one extra statement that stores the value first.
- [BigInt cost] Slower than numbers and not accepted by `JSON.stringify`. →
  Accepted for exactness; the wire format change must encode integers as
  strings, as Topcoat does.

## Open Questions

- Final name of the `ui` package and of the helper functions. Renaming is
  mechanical.
- Whether `Panic` in an event handler should be reported to the user in some
  way. Belongs to the reactive runtime change.
