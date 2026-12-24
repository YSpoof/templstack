## Why

An `<input>` written by hand whose `type` was not written as a constant in the
tag counted as one that may be a password input, so
`{ templ.Attributes{"type": kind()}... }` with `kind()` returning `"date"` kept
the values of every form of that input type off the page of a failed
submission. The note about it did not say what a visitor sees.

## What Changes

- Generation follows the type of a hand-written input to every value it may
  have: through `if` attributes, literal `templ.Attributes`, attributes held in
  a local or returned by a function, functions and methods of the package,
  local variables, keys added to the attributes and a component's string
  parameter.
- A value is certain only where nothing can change what templ writes: no string
  type of its own, no map that lists itself, nothing of some builds only, no
  component that renders itself, no binding.
- The `name` and the `type` are the first of each that the tag writes, in the
  order templ renders them, character references of constants decoded.
- A password seen, also as a guess, registers every name seen that is a field.
  The form's values are withheld where registering does not cover the input.
- What a component that renders itself passes to its own parameters counts as
  a guess, for the type and the name.
- A path of `f.Field` on a password input that is only a guess is registered
  and the values are withheld.
- The note of withheld values says first what a visitor sees, and names a
  generic form's component and type parameter. The note of an input that
  cannot be registered says it too.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`: MODIFIED "A password input written by hand is sensitive" and "An
  input the generator cannot read keeps a form's values off the page"; ADDED
  "Generation reads a hand-written input's type through constants", "A type
  generation cannot follow may be a password's", "An input's name and type are
  the first that the tag writes", "What a hand-written input registers and
  withholds" and "The notes about hand-written password inputs say first what a
  visitor sees".

## Impact

`internal/templgen/literaltypes.go`, `internal/templgen/literalpasswords.go`,
`internal/templgen/literalcalls.go`, `internal/templgen/blockpublic.go`,
`internal/templgen/passwords.go`, `internal/templgen/componentform.go`,
`internal/transpile/funcs.go`, `cmd/templstack/withheld.go`,
`internal/templgen/pagetest`, `docs/formfields.md`, `docs/securityforms.md`.
Specification only: no code is changed here.
