# Proposal

## Why

Translated code knew one integer type, `int`, one way to build a slice (a
literal) and no way to take a string apart or to pass a function as a value.
An application's paginator (`append`, `make`, `min`, `max`, a function passed
to a component), a `uint8` or a `rune` in a helper, and `for _, r := range s`
could not be translated, so the page that used them stayed on the server. And
a struct that does not travel was refused with a message that named the type,
not the field that kept it from travelling.

## What Changes

- Every integer type but `uintptr` translates with Go's wrapping: conversions
  between them, arithmetic at the type's width, constants beyond the `int64`
  range (`uint64`), `float64(i)`. `int(f)` of a float is refused, since Go's
  result for a float out of range depends on the processor.
- Only `int` travels: a sized integer is refused as a capture, a signal's
  value, a parameter or result of a root function literal, a form's values or
  a resource's result, with the rewrite to write. Where the browser renders a
  template (`BrowserLocals`), a capture that is a local of that render may
  have any integer type.
- A refusal of a struct or a slice that does not travel names the field that
  keeps it from travelling and says what to write.
- The slice model: `append` only where its result cannot depend on a slice's
  capacity (each accepted form, each refusal with its message), `make`, `nil`
  slices; several values in one assignment; `min` and `max`.
- `for i, r := range s` over a string in a function (byte offsets and runes, a
  lone surrogate as U+FFFD), `string(r)` of a `rune` or a `byte`; indexing and
  slicing a string stay refused, with a message that says what to write.
- Function values: a parameter of a function type takes a function of the
  module by its name, a literal, or a function parameter passed on
  (`transpile.FuncValue`, and a call of a template's function parameter under
  `BrowserLocals`); each refusal has its message.
- Go and JavaScript give equal results for every program of the run tables.

## Capabilities

### Modified Capabilities

- `expression-translation`: added requirements for integers, what travels,
  slices, strings and function values; modified the captures, the values and
  the refused range operands.

## Out of scope

The generator's use of `FuncValue` and `BrowserLocals` (the components that
take a function parameter), `uintptr` and `float32` (refused), slicing a
slice, `copy`, `clear`, `cap`, maps and arrays, and `int(f)` of a float.
