# Proposal

## Why

Real page state is rarely a single scalar: a form is a struct, a todo list is
a slice of structs. Today a reactive expression accepts only `bool`, `int`,
`float64`, `string` and signals of them, so such state has to be split into
many signals or kept out of the browser. The user asked for nested state.

## What Changes

- Reactive expressions accept structs whose fields are all exported and of
  value types, slices of value types, named types of both, nesting in any
  combination, and `rx.Signal[T]` of them.
- Structs keep Go's value semantics: an assignment, call, return, capture or
  signal access behaves as a copy. A field of a local struct variable can be
  assigned, also through nested struct fields.
- Slices are read-only inside expressions: literals, `len`, indexing to read
  and `for ... range`. New pure helpers `rx.Append`, `rx.With` and
  `rx.Without` return a new slice for the common updates.
- `==` and `!=` compare structs without slices field by field.
- Indexing out of range panics with Go's message on both sides.
- The translator describes the full type of every capture (`JS.Types`), so
  the later wire format can encode composite values.
- The coherence harness gets composite inputs and outcomes.
- Derived values: `rx.Derived(ctx, value)` gives a `rx.Computed[T]` that
  expressions read like a signal and cannot write.
- Procedure state: `Pending()` and `Failed()` on procedures, readable in any
  reactive expression.

- Typed values on the wire: type descriptors, the JSON form of every value
  of the vocabulary, strict decoding on both sides, frozen values in the
  browser (`internal/render/values.go`, `browser/wire.js`).

Not in this change: maps, pointers, arrays, embedded fields, struct tags,
calls of methods, interfaces, element assignment, `append`, slicing.
Still open inside it: the page payload and the generator using descriptors,
and procedures and shards carrying typed values on the server.

## Capabilities

### New Capabilities

- `typed-values`: the wire form of values between server and browser,
  shared by the page payload, procedures and shards. It is its own
  capability because it is a contract of the transport, not part of the
  expression language, and three capabilities rely on it.

### Modified Capabilities

- `reactive-expressions`: structs, slices, the helpers, range loops, index
  panics.
- `expression-translation`: composite captures and their type descriptors.

## Impact

- Code: `internal/transpile`, `internal/coherence`, `browser/expr.js`,
  `browser/wire.js`, new `rx/collection.go`, `rx/derived.go`,
  `internal/render/values.go`.
- Public API: `rx.Append`, `rx.With`, `rx.Without`, `rx.Computed`,
  `rx.Derived`, `Pending` and `Failed` on procedures; `transpile.JS.Types`.
- Until the page payload and the generator use descriptors, the generator
  must reject composite captures.
