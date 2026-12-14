# Design

## Context

The reactive vocabulary covers scalars, signals of scalars, function literals
and procedures. The user asked for nested state: structs and slices. The
rules below were decided with the user; this document records how the
translator and the harness keep the guarantee that an accepted expression
gives the same outcome in Go and in JavaScript.

## Goals / Non-Goals

**Goals:** structs and slices with Go's value semantics, proven by the
coherence harness; a type description of every capture for the later wire
format.

**Non-Goals:** maps, pointers, arrays, embedded fields, struct tags, method
calls, interfaces, slice mutation, the wire format and the runtime.

## Decisions

### 1. Values are immutable in JavaScript instead of copied

A struct is a plain object keyed by field name, a slice an array. Go copies a
struct on assignment, call, return, capture, composite literal and signal
access. The translation never changes an object or array after creating it,
so sharing one is indistinguishable from copying it, and no copy is needed at
any of those points. The only change Go allows here, a field assignment on a
local struct variable, builds a new object and rebinds the variable:

```js
p = $.put("Rio", p, "Home", "City")   // p.Home.City = "Rio"
```

`$.put` copies the objects along the path (spread, so a slice field stays
shared, as in Go) and leaves the rest shared. A closure that assigns the field
rebinds the enclosing variable, so it sees and changes the same variable as
in Go.

Why not copy at the boundaries, as first planned: a copy at every boundary is
easy to miss in one place, and a missed copy is a silent mismatch. With
immutability there is one rule, enforced by the harness: inputs are frozen
with `Object.freeze`, so any in-place change throws and fails the case.

The new value is the first argument of `$.put`, so it is computed before the
variable is read again. Go assigns only after evaluating the right side, so a
call on the right side that changes another field of the same variable keeps
that change on both sides.

### 2. Slices are read-only

Accepted: literals (without index keys), `len`, `s[i]` to read, `range`.
Rejected: element assignment, `append`, slicing, `copy`, `clear`, `make`,
`cap`. After `append`, whether two slices share a backing array depends on
capacity, and capacity growth is not specified by the language, so no
translation can match it. `rx.Append`, `rx.With` and `rx.Without` cover the
common updates; each returns a new slice that shares nothing with its input,
in Go (`rx/collection.go`) and in JavaScript (`browser/expr.js`).

A nil and an empty slice are both an empty array. `nil` stays rejected
everywhere, so the difference cannot be observed.

### 3. Range loops

```js
for (let range$ = s, for$ = 0n; for$ < range$.length; for$++) { let i = for$; let v = range$[for$]; { body } }
```

The slice is evaluated once into `range$`; `i` and `v` are declared per
iteration, so closures keep their iteration's values and an assignment to
`i` does not change the loop. `range` and `for` are Go keywords, so the
hidden names never meet a Go name. Range over strings, integers, maps, and
the `=` form are rejected.

### 4. Index panics and evaluation order

`$.index(s, i)` panics with Go's messages, measured by running Go in the
harness: `runtime error: index out of range [5] with length 3` and, for a
negative index, `runtime error: index out of range [-1]`. A negative constant
index does not compile in Go, so it never reaches the translator.

The order rules compare two orders of the operations whose order can be
seen: indexes and divisions, which may panic, and calls of function values,
procedures, `rx.With` and `rx.Without`, which may panic or change state.
JavaScript runs them left to right, each operation after its operands. Go's
compiler, measured in `TestGoOrderOfPanics`, moves every call of a function
or method (not a conversion, not a builtin such as `len`) ahead of the rest
of its expression together with its arguments; inside a call's arguments
the nested calls run before the other arguments; `&&` and `||` move ahead
like calls; everything else runs left to right. The translator simulates
that order (`goOrder` in `order.go`) and rejects an index or a division whose
place differs between the two orders. Two divisions panic alike and never
conflict.

Measured on a slice `b` of length 1, an empty `a`, `j = 3`, `i = 0`:
`b[j] + rx.If(c, a[i], 0)`, `10/d + rx.If(c, a[i], 0)` and
`b[j] + len(rx.Append(a, a[i]))` panic on `a[i]`;
`rx.If(c, a[i], rx.If(c, b[j], 0))` panics on `b[j]`; `s[j] + zero.Get()`
runs `Get` first; `len(s) + s[j]` and a conversion stay in place; an in-place
literal call runs first. These are rejected where JavaScript differs; the
call-first shapes such as `rx.If(c, s[i], 0) + s[j]` and `s[i] + s[j]` are
accepted, and coherence cases with two different panics pin them, so a
toolchain that changes the order fails the suite.

### 5. Equality

`==` and `!=` on structs without slices become `$.equal`, which compares
field by field with `===`: a not-a-number field makes the structs unequal and
negative zero equals zero, as in Go. Go itself rejects `==` on slices and on
structs containing them.

### 6. Capture types

`JS.Types` holds one descriptor per capture:

```
type   = "i" | "f" | "t" | "b"           int, float64, string, bool
       | "[" type "]"                     slice
       | "{" [ field { "," field } ] "}"  struct, in field order
       | "s" type                         signal holding type
       | "p"                              procedure
field  = name ":" type
```

Field names are Go identifiers and contain none of `[]{}:,`. `JS.Codes` keeps
its letters and uses `c` for a struct or slice capture; the descriptor says
which.

### 7. Harness

A slice travels as `["slice", [element, ...]]` and a struct as
`["struct", [[name, value], ...]]`, each element and field tagged as a scalar
is, so a number where Go has an int is still a mismatch. Go re-encodes both
sides' values with the fields sorted by name, so values stay comparable with
`==` and JavaScript's key order does not matter.

Inputs stay small: a struct gets three values, in which field `j` of value `k`
takes the first, middle or last boundary value of its type by `(j + k) mod 3`;
a slice is empty, has one element (the first) or three (first, middle,
last). Signals of composite types need a constructor in `signalMakers`,
because reflect cannot instantiate the generic `rx.State`.

### 8. Derived values

`rx.Computed[T]` holds on the server the value given to `rx.Derived`, with an
identity taken from the render context like a signal; the browser recomputes
it. The translator treats it as a signal without `Set`: capture code `s`, the
signal's descriptor, `Get` translated to `get()`. Assigning to a variable that
holds one is rejected as a write to a read-only value. The harness passes a
frozen object with `get` only.

Payload: a `Derived` written into the page without a reference is a
signal entry `[id, code, value]`, so the browser holds it constant. The
generator rewrites `Derived(ctx, expr)` into `DerivedRef(ctx, ref, value,
captures...)`, whose entry is `[id, "=", REF, PAYLOAD]` as `browser/wire.js`
reads it; `render.DerivedEntry` builds that entry.

### 9. Procedure state

`Pending()` and `Failed()` on the procedure types return false and the empty
string on the server; the browser gives them their meaning. They translate to
`p.pending()` and `p.failed()`, are allowed in any expression, are not
awaited and order like a signal's `Get`.

### 10. Reactivity

`JS.Reactive` is true when the expression reads a signal or derived value
(`Get`) or a procedure's `Pending` or `Failed`, anywhere in the expression.
A caller renders a value that is not reactive once. Looking for `s` in
`JS.Codes` would miss `save.Pending()`.

### 11. One place for package paths

The vocabulary is recognized by package path and name through `inPackage`
and the constants `rxPath` (signals, derived values, `If`, `Event`, the
slice helpers) and `uiPath` (procedures) in `internal/transpile/types.go`, so a move of signals and
derived values to another package changes only that place.

### 12. `Format` inside reactive expressions

`Format(x)` is accepted in reactive expressions and translated to `$.text`,
the text form of `docs/expressions.md`, so `Format(pct.Get()) + "%"` works as
a style value. It follows the order rule of any call: Go moves a call ahead
of the rest of its expression, so an index or division beside it is judged
as beside any other call. Implemented in the translator (`internal/transpile/call.go`).

## Risks / Trade-offs

- [Compiler order] The order rules follow the Go compiler, not the
  specification, which leaves the order open. → Pinned by coherence cases
  and `TestGoOrderOfPanics`.
- [Cost] `$.put` and the helpers copy, O(size) per change. → Acceptable for
  page state; a persistent structure can replace them without changing the
  vocabulary.
- [Deep types] Types nested more than eight levels and recursive types are
  rejected by the depth guard of the type check.
- [Wire format] A composite capture cannot reach the browser until the wire
  format change; until then the generator must reject it.
