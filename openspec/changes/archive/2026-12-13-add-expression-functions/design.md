# Design

## Context

See `proposal.md` for the motivation. The current state that shapes the
approach:

- `transpile.Expr(info, expr)` gets type information and one expression,
  never a file. A call of a named function is rejected at the end of the
  dispatch in `internal/transpile/call.go` with `calling <name>`. Only a
  function literal called in place and a function-typed local are called.
- Only the package being generated has function bodies:
  `internal/gosrc/gosrc.go` checks imported packages with
  `IgnoreFuncBodies: true`. `gosrc.Package.Files` holds the syntax of every
  file of the package, the generated `_templ.go` files included.
- `inside(obj)` (`internal/transpile/transpile.go`) decides local versus
  capture by position against the root expression's range. A function body
  lies outside that range, so its parameters and locals would become
  captures.
- `checkOrder` (`internal/transpile/order.go`) walks the root expression
  only. `seen` counts a call as ordered when it can run a literal
  (`valueCall`) or is `rx.With`/`rx.Without`.
- Handler-only calls decide by the root alone: `navCall` and `procCall`
  accept when the root is a function literal, `dispatchCall` when it is a
  handler. Inside a called function this test says nothing.
- Float products: the translator lists them in `JS.FloatProducts`, and
  `internal/templgen/value.go` (`wrapped`) rewrites the expression's text so
  each is wrapped in a conversion that stops fused multiply-add. A called
  function's body is in the user's file, which the generator does not
  rewrite.
- Errors: `translationErrors` reports each `transpile.Error` at its `Pos`,
  and `file.errorAt` (`internal/templgen/templgen.go`) maps that position
  through the current template's source map without looking at the file
  name. A position in another Go file would land on a wrong template line.
- Emission: `rewriter.add` appends `[source, [descriptors]]` to a per-file
  table, registered with `RegisterScript`; `ui/assets.go` joins all tables
  of the program into one `exprs.js`. The framework does not compress it.
- Integers are `BigInt`; a struct is a plain object keyed by Go field names.

## Goals / Non-Goals

**Goals:**

- One Go function, used by the server and translated for the browser, with
  the coherence guarantee extended to its body.
- Rejections inside a function that point at the right file and line.
- Mapped string calls whose Go and JavaScript results agree on every input
  the vocabulary can build.

**Non-Goals:**

- Functions of other packages of the module. They need their bodies, which
  means checking those packages with bodies and a rule for generated code of
  another package. This is the later step.
- Sharing one copy of a function between expressions (decision 1).
- Methods, generic functions, closures stored in values.
- A decimal parser, case mapping, `fmt.Sprintf` with float verbs, string
  indexing or slicing.

## Decisions

### 1. A called function is defined inside each expression that reaches it

An expression that calls package functions gets a block body that defines
each function it reaches once, then returns the value:

```js
(price, qty) => {
  const lineTotal = (cents, milli) => $.div($.add($.mul(cents, milli), 500n), 1000n);
  return lineTotal(price.get(), qty.get());
}
```

Definitions come in the order the functions are first reached, callers
before callees. Arrow functions bound with `const` are fine in any order:
none is called before the `return`. An expression that calls none keeps its
current output byte for byte.

Rule for a function used by many expressions on one page: each expression
carries its own copy, and a copy includes every function the expression
reaches. `exprs.js` holds every table of the program, so a chain used by N
expressions is written N times.

Threshold: task 5.3 measures the `parseCents` plus `pow10` chain in 1, 10
and 50 expressions, raw and gzip. The framework serves `exprs.js`
uncompressed, so raw size decides: the shared-table follow-up is opened
when 50 expressions add more than 100 KiB raw to `exprs.js`, or more than
10 KiB gzip, whichever comes first. Below that, a page with 50 calls of
the largest realistic helper costs less than one small image.

Measured (task 5.3): `parseCents(s)` with its chain translates to 1417
bytes, of which the definitions of `parseCents` and `pow10` are 1397. In
a table of entries as the generator writes it (`[source, ["t"]]`), compared
with the same entries calling without definitions, gzip at the best level:

| Expressions | Raw added | Gzip added |
| --- | --- | --- |
| 1 | 1397 B | 518 B |
| 10 | 13970 B (13.6 KiB) | 618 B |
| 50 | 69850 B (68.2 KiB) | 952 B |

At 50 expressions both are below the threshold (100 KiB raw, 10 KiB gzip):
the shared table is not opened. The copies compress almost entirely, so the
raw size is the cost while `exprs.js` is served uncompressed.
`examples/money`, where two expressions reach seven and five functions,
registers 4.7 KB of script for its page.

Alternative refused: one definition per generated file, in the table. The
entry `[source, descriptors]` would need a third part or a table header, the
loader in the browser would bind the functions before the entries, the
`RegisterScript` check for identical sources would have to compare the
functions too, and the rule "output refers to nothing but its parameters,
its locals and `$`" would no longer hold for one entry. That is a change of
four components to save bytes no one has measured yet. It stays the
follow-up if the measurement of task 5.3 shows a real page where the copies
matter.

Alternative refused: an immediately called wrapper that defines the
functions once when `exprs.js` loads. The source would no longer be an arrow
function of the captures, which the harness, the goldens and
`JS.Source`'s contract rely on. A new arrow per evaluation costs little.

### 2. The translator gets the package's files and switches scope per body

`transpile.Expr(info, files, expr)` gains the package's files. The
translator builds, on the first call of a package function only, a map from
`*types.Func` to `*ast.FuncDecl` through `info.Defs`, from declarations
with `Recv == nil` only: `info.Defs` maps method names to `*types.Func` too,
and a method found there would be translated as a function. The map also
records each declaration's file. The three callers
pass what they already hold: `r.pkg.Files` in `templgen/value.go`, the
package's files in `templgen/implicit.go`, `pkg.Files` in the coherence
harness. Transpile tests pass their test file.

A call is a package function call when the callee is a `*types.Func` found
in that map. A function of another package is not in it and keeps the
current message `calling pkg.F`; so does a method, called as `x.M()` or as
a method expression `T.M(x)`.

Build constraints: `gosrc` picks files with `build.Default`, the host's
`GOOS` and `GOARCH` and no tags. A function in `money_linux.go` beside
`money_windows.go`, or under `//go:build prod`, could get a browser body
that differs from the one the server is built with. A called function whose
file has a `//go:build` or `// +build` line, or a `GOOS` or `GOARCH` suffix
in its name (`go/build`'s rule), is rejected.

Scope: the translator holds a current range (`start`, `end`) and a current
function (`fn`). Translating a body saves them, sets the range to the
declaration (parameters included) and `fn` to the function, translates, and
restores them. `inside` keeps its position test against the current range.
`names` and `used` stay shared, so every JavaScript name of the output is
unique and no local of one function can shadow another function's name.
The body is translated as a nested literal (`literals` is raised), so the
nested-literal rules apply: no function-typed parameters or results in
literals inside it, no procedure calls. The root-only state (`async`,
`event`, `run`) is never touched inside a body.

Each function is translated once per expression and remembered by its
`*types.Func`. A second call, from the expression or another function,
reuses the name.

Evaluation order inside the body: `checkOrder` runs once per translated
function with the same rules, with two differences for a body. The root-unit
check (`checkUnit(written, root)` in `order.go`) is skipped: it skips only a
`*ast.FuncLit`, so with a `FuncDecl` as root it would put the divisions,
indexes and calls of all statements into one unit and reject code whose
statements are ordered. Only the statement walk runs. `closureWritten`
treats the `FuncDecl` as the outermost literal, so an assignment in the
body to the body's own local is not a closure write, and one in a literal
inside it is. Both take an `ast.Node` instead of an `ast.Expr`. The root's
own check does not walk into bodies: they are elsewhere in the file.

Alternative refused: a fresh translator per function, merged afterwards.
Name uniqueness, reactivity and errors would have to be merged by hand,
and the shared name table gives uniqueness for free.

Alternative refused: re-parsing the declaring file by position. The syntax
is already loaded; parsing again would also need the file set.

### 3. Restriction list and messages

Each message is the construct below followed by the existing suffix
` is not supported in a reactive expression`.

| Rejected | Where | Construct text |
| --- | --- | --- |
| Method of a package type | call | `calling order.Total` (unchanged) |
| Function of another package, not mapped | call | `calling pkg.F` (unchanged) |
| Declaration without a body | call | `calling F, which has no Go body` |
| Type parameters | call | `calling generic function F` |
| Variadic parameter | call | `calling variadic function F` |
| No result or several | call | `calling F, which does not return exactly one result` |
| Named result | call | `calling F, which has a named result` |
| Parameter type not a value type | call | `parameter x of F of type T` |
| Result type not a value type | call | `result of F of type T` |
| Function used other than in a call | use | `using function F except to call it` |
| Variable of any package read, written or captured | body | `using package variable v in function F` (`pkg.v` for another package) |
| File with a build constraint or a `GOOS`/`GOARCH` name suffix | call | `calling F, declared in a file with build constraints` |
| Float compound assignment `x *= y` | body | `float64 *= in function F; write x = float64(x*y)` |
| Call back to a function on the chain | body | `recursive call of F` or `recursive call of F through G, H` |
| `ui.Go`, `ui.Replace`, `ui.Back` | body | `navigating in function F` |
| `Dispatch` | body | `dispatching in function F` |
| Procedure, stream, shard, ref, form, `SetOptimistic` | body | `using <kind> in function F` |
| Unwrapped float product | body | `multiplying float64 values in function F outside float64(...)` |

Package variables are rejected in `addCapture` (`expr.go`) whenever a body
is being translated, not only in `ident`: `procReceiver` (`proc.go`) calls
`addCapture` directly for `Pending`, `Failed` and calls on a procedure or
shard, including a qualified `pkg.Var`. Every capture route passes through
`addCapture`, so this one check covers them all.

The procedure, stream, shard, ref and form row is then a guard: a body sees
only its parameters, its locals and package variables, and the first two
are value types. A test pins it with `save.Pending()` on a package-level
procedure, which hits the package-variable row first.

The signature checks happen at the call, so a bad function is reported once
per call with the call's position. The body checks report the construct's
own position (decision 7).

Alternative refused: allowing zero results. A function without a result and
without state has no effect; allowing it would only invite handler code
that cannot work.

### 4. No signals inside a called function

Parameters and results are value types only, and package variables are
refused, so a function cannot read or set a signal. The reactive reads stay
at the call site, where the template author sees them, and a function is
pure: same arguments, same result. The order check then treats it as a
call that cannot change any variable (decision 6).

Alternative refused: signal parameters. A hidden `Get` would make the
expression reactive through a body in another file, a `Set` would make a
value expression write state, and the order check would have to treat
every such call as one that changes variables.

### 5. Call depth is bounded by acyclicity

The translator keeps the chain of functions being translated. A call of a
function on the chain is rejected (decision 3). Parameters cannot be
functions, so a function cannot be applied to itself either. The depth of
calls is then at most the number of package functions plus the function
literals in the source, the same kind of bound the archived transpiler
design gives for literals.

Alternative refused: a fixed depth limit. Any number would be arbitrary,
would reject legitimate code at some depth, and adds nothing to the
guarantee once cycles are impossible.

### 6. Order: a package function call is ordered when it can panic

Go moves every real call ahead of the rest of its expression; `realCall`
already covers package functions. `seen` adds a package function call when
the function can panic: its body, a literal in it, or a function it calls
holds a slice index, an integer division or remainder whose divisor is not a
constant, `rx.With` or `rx.Without`. The answer is computed once per
function and remembered. The walk marks a function as in progress before it
looks at the body and treats a function in progress as "cannot panic":
`Expr` runs `checkOrder` even after errors, so a recursive pair would
otherwise loop until the stack overflows, which `recover` cannot catch. The
cycle itself is rejected anyway (decision 5). A package function call is
never a `valueCall`: it cannot change a variable of the caller.

The mapped standard calls and `rx.ParseInt` are never `seen`: they neither
panic nor change state.

Uncertain: the Go compiler inlines small functions before it fixes the
order. The order pass treats an inlined call as a call, but this has to be
measured, not assumed: task 1.4 adds an inlinable and a non-inlinable
panicking function to `TestGoOrderOfPanics` and the coherence cases.
Profile-guided optimization changes only which calls get inlined, by
raising the budget for hot ones; it adds no third state. A call is either
inlined or not, and both states are measured, so PGO cannot change the
result. Task 1.4 also runs the inlined form with `-gcflags=-l=4` (more
inlining) to cover a larger body inlined, as PGO would.

Alternative refused: every package function call is `seen`. It rejects
`10/d + lineTotal(a, b)`, where nothing can differ.

### 7. Errors in a body are reported at the call

`transpile.Error` gains `At token.Pos`: the construct's own position when
it is in a called body, invalid otherwise. `Pos` becomes the position of
the outermost call in the root expression that leads to the body. The
message names the function holding the construct. `translationErrors` in
`internal/templgen` reports at `Pos` and, when `At` is valid, appends the
position of `At`:

- in a plain `.go` file: its file, line and column (`money.go:12:5`);
- in a generated `_templ.go` file: the template position, through the
  source map of the template that owns that file, which may be another
  template than the one being generated.

Today `implicitPass.errorAt` maps through its own `*token.File` only and
`rewriter.errorAt` through its own file's source map. `translationErrors`
therefore gets the package's `FileSet` and a lookup from generated Go file
name to its template file (`file`, with its source map). The generator
builds the lookup for every template of the package before the passes run.
Uncertain: whether every template's source map exists before the first
file's passes run; task 1.3 checks this and, if not, generates all
templates first. The coherence harness's `positioned()` prints `At` next to
`Pos` the same way, with the `FileSet` it already has.

Every expression that reaches a rejected function reports its own error.

Alternative refused: reporting at the body's position. `errorAt` maps by
line and column in the current template only, so a position in another file
would point at an unrelated template line.

### 8. Float products inside a body need an explicit conversion

A non-constant `float64` product in a body is accepted only when it is the
whole argument of a conversion to `float64` or a named float type. Such
products are not added to `JS.FloatProducts`, whose positions belong to the
expression the generator rewrites. The conversion translates to nothing.

A float compound assignment `x *= y` builds no `*ast.BinaryExpr`: it goes
through `assign`, `update` and `fieldUpdate` to `operator` in `stmt.go`, so
neither `t.products` nor the conversion check sees it. Inside a body it is
rejected with a message that asks for `x = float64(x*y)`.

Follow-up outside this change: the same hole exists today in root handler
literals. `func() { x := a.Get(); x *= b; total.Set(x + c) }` is accepted,
its product is not in `JS.FloatProducts`, and the generator cannot wrap a
compound assignment in a conversion. The fix (reject or rewrite `*=` on
floats in every literal) changes behavior of accepted code and belongs to
its own change.

The harness runs with `GOAMD64=v1`, where nothing fuses, so it cannot see
a broken conversion. Task 2.7 runs the float cases' Go side again built
with `GOAMD64=v3`, with a negative control: an unwrapped `a*b + c` case
must differ from JavaScript there, or the run proves nothing and fails. On
a machine without the v3 features (`fma`, `avx2`, `bmi1`, `bmi2`, read from
`/proc/cpuinfo`), or not amd64 Linux, the test skips and logs which feature
is missing.

Alternative refused: rewriting the function's file. The generator owns the
generated files only. Alternative refused: accepting the risk. On arm64,
ppc64, s390x, riscv64 and amd64 `v3` the server's result could differ in
the last bit, which breaks the project rule.

### 9. Mapped standard calls

Recognized by the callee object (`inPackage(fn, "strings", name)`), so an
import under another name works. Each maps to a helper of `browser/expr.js`:

| Go | Helper | Rule |
| --- | --- | --- |
| `strings.HasPrefix(s, p)` | `$.hasPrefix` | `s.startsWith(p)` |
| `strings.HasSuffix(s, p)` | `$.hasSuffix` | `s.endsWith(p)` |
| `strings.Contains(s, p)` | `$.contains` | `s.includes(p)` |
| `strings.Index(s, p)` | `$.index8` | `i = s.indexOf(p)`; `-1n` when `i < 0`, else the UTF-8 length of `s.slice(0, i)` |
| `strings.ReplaceAll(s, o, n)` | `$.replaceAll` | `o !== ""`: `s.split(o).join(n)`; `o === ""`: `n` when `s` is empty, else `n + Array.from(s).join(n) + n` |
| `strings.Split(s, sep)` | `$.split` | `sep === ""`: `Array.from(s)`; else `s.split(sep)` |
| `strings.TrimSpace(s)` | `$.trimSpace` | replace `^[set]+` and `[set]+$` with `""`, set listed below |
| `strings.Join(a, sep)` | `$.join` | `a.join(sep)` |
| `strconv.Itoa(n)` | `$.itoa` | `String(n)` |

The set of `TrimSpace`: `\t \n \v \f \r`, space, U+0085, U+00A0, U+1680,
U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F, U+3000. This is Go's
`unicode.IsSpace`; JavaScript's `trim` adds U+FEFF and lacks U+0085.

Why the rules hold: the vocabulary cannot build a string that is not valid
Unicode (no indexing, no slicing). UTF-8 and UTF-16 are both
self-synchronizing on valid text, so prefix, suffix and substring tests
agree and a match starts at a code point on both sides. Only offsets
differ, which `$.index8` converts. `split(o).join(n)` replaces
non-overlapping matches left to right, as Go does, and avoids
`String.prototype.replaceAll`, whose replacement text treats `$&`, `$1` and
`$$` as patterns. `Array.from` cuts between code points, as Go cuts between
UTF-8 sequences.

Helpers rather than inline method calls: one file holds every Go rule, and
`node --test` can check each helper directly.

Alternative refused: rejecting an empty constant separator. A
non-constant empty separator would still reach the browser, so the code
point rule is needed anyway.

### 10. `rx.ParseInt` and no second helper

```go
// ParsedInt is the result of ParseInt.
type ParsedInt struct {
	Value int
	OK    bool
}

// ParseInt reads s as a decimal int: ASCII digits after an optional + or
// -, within the 64-bit range. Otherwise OK is false and Value is 0.
func ParseInt(s string) ParsedInt
```

Go side: `strconv.ParseInt(s, 10, 64)`, which with base 10 accepts no
underscores and no prefix; on error the result is `ParsedInt{}`, because
`strconv` returns the range limit on overflow. JavaScript side:
`$.parseInteger(s)` tests `^[+-]?[0-9]+$`, then `BigInt(s)` and the range;
the test comes first because `BigInt` accepts spaces and prefixes. Named
`parseInteger` so it does not read like the global `parseInt`.

Alternative refused: mapping `strconv.Atoi`. Two results need multiple
assignment, which the vocabulary rejects, and its error value has no form
in the browser. Alternative refused: a sentinel such as `-1`, which is a
valid number.

A second helper is not needed. The application's input is handled by a
package function built from the mapped calls:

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
reads `-050`, which is `-50` cents. A sign in the decimals (`1,-5`) fails
`ParseInt`. `1.5` fails the group rule instead of turning into `15`.

Alternative refused: `rx.ParseDecimal(s, places)`. It would fix one
locale's separators and one rounding rule into the vocabulary, while the
function above keeps both in application code that both sides share.

### 11. Tests

- Coherence: one case file per area in `internal/coherence/cases`
  (`pkgfunc.go` with its package functions, `stringfuncs.go`,
  `parse.go`). A case such as `func(n int) int { return helper(n) }` works
  once the harness passes the files. A case runs one expression, so
copies across expressions are tested by the generator golden (task 4.1),
not by coherence cases. String boundary inputs gain
  `"\u0085a　"`, `"﻿a "`, `"$&"`, `"a,b,"`, `"1.234,56"`,
  `"-0,50"`.
- Rejections: `internal/transpile/testdata/rejected` gets one file per
  row of decision 3, each pinning the message.
- Goldens: a file in `internal/transpile/testdata/api` pins the output
  shape of decision 1.
- Helpers: `browser/expr.test.mjs` checks each new helper on its
  boundaries without Go.

## Risks / Trade-offs

- [Copies grow `exprs.js`] A large function used by many expressions is
  written many times. → Measured in task 5.3; the per-file table of
  decision 1 is the follow-up.
- [Inlining and order] The order rule for package functions rests on Go
  treating an inlined call like a call. → Pinned by the cases of task 1.4;
  if they fail, every package function call becomes `seen`.
- [Dot-import names] `ParseInt` and `ParsedInt` enter every template
  package that dot-imports `rx`; a package with its own `ParseInt` stops
  compiling. → Listed in `rx/exported_test.go` and the docs; the error is
  the Go compiler's own.
- [Hidden errors] A body error appears at every call. → Each message names
  the function and its file line, so the fix is one place.
- [`strings.ReplaceAll` on huge results] Go panics when the result would
  overflow `int`; the browser runs out of memory differently. → Out of
  reach of real input; recorded in `docs/expressions.md`.
- [Invalid UTF-8 from the server] A captured Go string with invalid UTF-8
  reaches the browser changed, as for `len` today. → Unchanged; belongs to
  the wire format.

## Migration Plan

Additive. Existing outputs stay byte-identical (golden tests). Applications
regenerate to use the new calls. Rollback is reverting the change; no
stored data depends on it.

## Open Questions

- Rounding of negative halves in the `parseCents` example: half away from
  zero (shown) or toward positive infinity. Application code, not the
  vocabulary, so it changes no spec; the docs follow the application's
  choice. Decided: away from zero, as `examples/money` does.
