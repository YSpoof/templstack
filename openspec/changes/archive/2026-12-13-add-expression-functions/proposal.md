# Proposal

## Why

An order page keeps money as integer cents and quantities as integer
thousandths, rounded half-up. Its total must be one Go function that the
server runs and the browser runs translated, and it must read input such as
`1.234,56`. Today a reactive expression cannot call a named function and has
no way to search, split or parse a string, so the logic is copied into a
function literal per expression or written twice.

## What Changes

- A reactive expression or handler may call a package-level function of its
  own package. The function's body is translated with the expression. The
  function takes and returns value types only, has one result, and reads
  nothing but its parameters: no package variables, no signals, no
  procedures, no navigation, no recursion, no build constraints on its
  file. Each rejection names the function
  and the construct, and is reported at the call in the template.
- Mapped standard calls: `strings.HasPrefix`, `strings.HasSuffix`,
  `strings.Contains`, `strings.Index`, `strings.ReplaceAll`, `strings.Split`,
  `strings.TrimSpace`, `strings.Join` and `strconv.Itoa`, with the Go result
  on both sides, including byte offsets, empty separators and Go's set of
  white space.
- `rx.ParseInt(s)` returns `rx.ParsedInt{Value int; OK bool}`: decimal ASCII
  digits with an optional sign, in the 64-bit range. It is the vocabulary's
  only parser; Go's two-result functions stay out.
- A non-constant `float64` product inside a called function must stand in an
  explicit `float64(...)` conversion, and `*=` on floats is refused there,
  because the generator cannot rewrite the function's file to stop fused
  multiply-add.
- Documentation: `docs/expressions.md` gains package functions, the mapped
  calls and the parsing example for `1.234,56`.

Not in this change: case mapping, `fmt.Sprintf` with float verbs, string
indexing or slicing, a decimal parser in `rx`, and functions of other
packages of the module (the later step).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `reactive-expressions`: calls of package functions, the mapped string and
  integer calls, `ParseInt`, the order rule for calls of functions that may
  panic, the vocabulary package names.
- `expression-translation`: translated output may hold local function
  definitions; the body of a called function is translated with the
  expression, and its rejections are reported at the call.

## Impact

- Code: `internal/transpile` (new `funcs.go`, `stdcall.go`; `call.go`,
  `expr.go`, `stmt.go`, `order.go`, `transpile.go`), `browser/expr.js` (new
  helpers), `rx` (new `parse.go`, `exported_test.go` list),
  `internal/templgen` (`value.go`, `implicit.go`, `rewrite.go`: pass the
  package's files, place errors of a called body), `internal/coherence`
  (harness passes the files; new case files).
- API: `transpile.Expr` takes the package's files.
  `rx.ParseInt` and `rx.ParsedInt` are two new names that a dot import
  brings into every template package.
- Output: an expression that calls no package function is byte-identical to
  today. One that does carries a copy of each function it reaches.
- No new dependency.
